package handler

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/quanttide/qtcloud-provider/internal/auth"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// allowedOrigins 是读接口的 CORS 白名单：门户与两端客户端，其余来源不回写头，由浏览器拒绝。
var allowedOrigins = []string{
	"https://cloud.quanttide.com",
	"https://lite.cloud.quanttide.com",
	"https://studio.cloud.quanttide.com",
}

var namePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// validName 校验租户、项目、类别与集合标识：小写字母、数字与连字符，首字符为字母或数字。
func validName(s string) bool {
	return namePattern.MatchString(s)
}

// validResourceName 校验资源文件名：非空、不含 /、非 . 或 ..。
func validResourceName(s string) bool {
	return s != "" && s != "." && s != ".." && !strings.Contains(s, "/")
}

func originAllowed(origin string) bool {
	for _, o := range allowedOrigins {
		if o == origin {
			return true
		}
	}
	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}
	host := parsed.Hostname()
	return host == "localhost" || host == "127.0.0.1"
}

func allowOrigin(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin != "" && originAllowed(origin) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Add("Vary", "Origin")
	}
}

func writeJSON(w http.ResponseWriter, r *http.Request, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	allowOrigin(w, r)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeRaw(w http.ResponseWriter, r *http.Request, status int, contentType string, raw []byte) {
	w.Header().Set("Content-Type", contentType)
	allowOrigin(w, r)
	w.WriteHeader(status)
	_, _ = w.Write(raw)
}

func writeError(w http.ResponseWriter, r *http.Request, status int, code, msg string) {
	writeJSON(w, r, status, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": msg,
		},
	})
}

// markDeprecated 给过渡接口回带弃用头：命中断言与网关排查都能看到，v0.2.0 删除。
func markDeprecated(w http.ResponseWriter, hint string) {
	w.Header().Set("Deprecation", "true")
	if hint != "" {
		w.Header().Set("X-Qtcloud-Deprecation", hint)
	}
}

// deprecated 包一层弃用头，不改变处理逻辑。
func deprecated(h http.HandlerFunc, hint string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		markDeprecated(w, hint)
		h(w, r)
	}
}

func preflight(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin != "" && !originAllowed(origin) {
		writeError(w, r, http.StatusForbidden, "forbidden", "origin 不在白名单")
		return
	}
	allowOrigin(w, r)
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, If-Match, X-Qtcloud-Tenant")
	w.Header().Set("Access-Control-Max-Age", "600")
	w.WriteHeader(http.StatusNoContent)
}

// Auth 封装管理口令、身份云 JWT / PAT 与项目级 agent 凭据的统一鉴权入口。
type Auth struct {
	AdminToken string
	Verifier   *auth.Verifier
	PATs       *auth.PATVerifier
	Tenants    *auth.Tenants
	Tokens     *auth.Tokens
}

// NewAuth 构造鉴权器。
func NewAuth(adminToken string, verifier *auth.Verifier, pats *auth.PATVerifier, tenants *auth.Tenants, tokens *auth.Tokens) *Auth {
	return &Auth{
		AdminToken: adminToken,
		Verifier:   verifier,
		PATs:       pats,
		Tenants:    tenants,
		Tokens:     tokens,
	}
}

// verifyUserToken 校验用户级凭据：qtpat_ 前缀走身份云 /userinfo，其余按 RS256 JWT 本地验签。
func (a *Auth) verifyUserToken(ctx context.Context, token string) (*auth.Claims, error) {
	if strings.HasPrefix(token, auth.PATPrefix) {
		if a == nil || a.PATs == nil {
			return nil, auth.ErrUnauthorized
		}
		return a.PATs.Verify(ctx, token)
	}
	if a == nil || a.Verifier == nil {
		return nil, auth.ErrUnauthorized
	}
	return a.Verifier.Verify(token)
}

func bearerToken(r *http.Request) string {
	h := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(h) > 7 && strings.EqualFold(h[:7], "Bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

func (a *Auth) isAdminToken(token string) bool {
	if a == nil || a.AdminToken == "" || token == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(token), []byte(a.AdminToken)) == 1
}

// AuthenticateAdmin 校验平台级管理口令；若携带有效非管理凭据则回 403，缺失或无效回 401。
func (a *Auth) AuthenticateAdmin(r *http.Request) (*auth.Principal, int, string, string) {
	token := bearerToken(r)
	if token == "" {
		return nil, http.StatusUnauthorized, "unauthorized", "缺少管理口令"
	}
	if a.isAdminToken(token) {
		return &auth.Principal{Kind: "admin_token", Role: "admin_token"}, 0, "", ""
	}
	// 区分“凭据有效但无权限（403）”与“凭据无效（401）”
	if a != nil && a.Tokens != nil && strings.HasPrefix(token, auth.AgentTokenPrefix) {
		if _, _, _, err := a.Tokens.Verify(token); err == nil {
			return nil, http.StatusForbidden, "forbidden", "该接口仅允许管理口令访问"
		}
	}
	if a != nil && a.Tenants != nil {
		if claims, err := a.verifyUserToken(r.Context(), token); err == nil {
			if list, listErr := a.Tenants.ListForSub(claims.Sub); listErr == nil && len(list) > 0 {
				return nil, http.StatusForbidden, "forbidden", "该接口仅允许管理口令访问"
			}
		}
	}
	return nil, http.StatusUnauthorized, "unauthorized", "管理口令无效或未配置"
}

// AuthenticateAny 校验任意有效凭据（管理口令 / agent 凭据 / 身份云 JWT），不强制租户头。
func (a *Auth) AuthenticateAny(r *http.Request) (*auth.Principal, int, string, string) {
	token := bearerToken(r)
	if token == "" {
		return nil, http.StatusUnauthorized, "unauthorized", "缺少 Authorization Bearer 凭据"
	}
	if a.isAdminToken(token) {
		return &auth.Principal{Kind: "admin_token", Role: "admin_token"}, 0, "", ""
	}
	if strings.HasPrefix(token, auth.AgentTokenPrefix) {
		if a == nil || a.Tokens == nil {
			return nil, http.StatusUnauthorized, "unauthorized", "agent 凭据无效"
		}
		tenant, project, tokenID, err := a.Tokens.Verify(token)
		if err != nil {
			return mapAuthError(err)
		}
		return &auth.Principal{
			Kind:    "agent",
			Tenant:  tenant,
			Project: project,
			Role:    "agent",
			TokenID: tokenID,
		}, 0, "", ""
	}
	if strings.HasPrefix(token, auth.PATPrefix) {
		if a == nil || a.PATs == nil {
			return nil, http.StatusUnauthorized, "unauthorized", "凭据无效"
		}
	} else if a == nil || a.Verifier == nil || a.Tenants == nil {
		return nil, http.StatusUnauthorized, "unauthorized", "身份云公钥或 JWKS 未配置"
	}
	claims, err := a.verifyUserToken(r.Context(), token)
	if err != nil {
		return mapAuthError(err)
	}
	return &auth.Principal{
		Kind: "user",
		Sub:  claims.Sub,
	}, 0, "", ""
}

// AuthenticateTenant 校验凭据并按 X-Qtcloud-Tenant 三态解析目标租户与角色。
func (a *Auth) AuthenticateTenant(r *http.Request) (*auth.Principal, int, string, string) {
	token := bearerToken(r)
	if token == "" {
		return nil, http.StatusUnauthorized, "unauthorized", "缺少 Authorization Bearer 凭据"
	}
	headerTenant := strings.TrimSpace(r.Header.Get("X-Qtcloud-Tenant"))

	if a.isAdminToken(token) {
		if headerTenant == "" {
			return nil, http.StatusBadRequest, "tenant_required", "管理口令请求必须携带 X-Qtcloud-Tenant"
		}
		if !validName(headerTenant) {
			return nil, http.StatusBadRequest, "invalid_request", "租户名不合法"
		}
		return &auth.Principal{
			Kind:   "admin_token",
			Tenant: headerTenant,
			Role:   "admin_token",
		}, 0, "", ""
	}

	if strings.HasPrefix(token, auth.AgentTokenPrefix) {
		if a == nil || a.Tokens == nil {
			return nil, http.StatusUnauthorized, "unauthorized", "agent 凭据无效"
		}
		tenant, project, tokenID, err := a.Tokens.Verify(token)
		if err != nil {
			return mapAuthError(err)
		}
		if headerTenant != "" && headerTenant != tenant {
			return nil, http.StatusForbidden, "forbidden", "agent 凭据无权访问该租户"
		}
		return &auth.Principal{
			Kind:    "agent",
			Tenant:  tenant,
			Project: project,
			Role:    "agent",
			TokenID: tokenID,
		}, 0, "", ""
	}

	if strings.HasPrefix(token, auth.PATPrefix) {
		if a == nil || a.PATs == nil || a.Tenants == nil {
			return nil, http.StatusUnauthorized, "unauthorized", "凭据无效"
		}
	} else if a == nil || a.Verifier == nil || a.Tenants == nil {
		return nil, http.StatusUnauthorized, "unauthorized", "身份云公钥或 JWKS 未配置"
	}
	claims, err := a.verifyUserToken(r.Context(), token)
	if err != nil {
		return mapAuthError(err)
	}
	tenant, role, err := a.Tenants.ResolveUserTenant(claims.Sub, headerTenant)
	if err != nil {
		return mapAuthError(err)
	}
	return &auth.Principal{
		Kind:   "user",
		Sub:    claims.Sub,
		Tenant: tenant,
		Role:   role,
	}, 0, "", ""
}

var authErrorMapper = identity.ErrorMapper{Rules: []identity.ErrorRule{
	{Match: identity.Is(auth.ErrTokenExpired), Status: http.StatusUnauthorized, Code: "token_expired", Message: "凭据已过期"},
	{Match: identity.Is(auth.ErrTenantRequired), Status: http.StatusBadRequest, Code: "tenant_required", Message: "凭据对应多个租户，请携带 X-Qtcloud-Tenant"},
	{Match: identity.Is(auth.ErrForbidden), Status: http.StatusForbidden, Code: "forbidden", Message: "无权访问该租户或资源"},
	{Match: identity.Is(auth.ErrUpstreamUnavailable), Status: http.StatusBadGateway, Code: "auth_upstream_unavailable", Message: "上游身份服务不可用"},
	{Match: func(error) bool { return true }, Status: http.StatusUnauthorized, Code: "unauthorized", Message: "凭据无效"},
}}

func mapAuthError(err error) (*auth.Principal, int, string, string) {
	status, code, msg := authErrorMapper.Map(err)
	return nil, status, code, msg
}
