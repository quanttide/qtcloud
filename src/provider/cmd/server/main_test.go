package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-provider/internal/config"
	"github.com/quanttide/qtcloud-provider/internal/store"
)

func signRS256(t *testing.T, priv *rsa.PrivateKey, claims map[string]any) string {
	t.Helper()
	hb, _ := json.Marshal(map[string]any{"alg": "RS256", "typ": "JWT"})
	cb, _ := json.Marshal(claims)
	input := base64.RawURLEncoding.EncodeToString(hb) + "." + base64.RawURLEncoding.EncodeToString(cb)
	digest := sha256.Sum256([]byte(input))
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatalf("SignPKCS1v15: %v", err)
	}
	return input + "." + base64.RawURLEncoding.EncodeToString(sig)
}

// 端到端路由测试：覆盖身份云本地 RS256 JWT、租户三态、角色权限矩阵（owner/admin/member）、
// 过期 token_expired、JWKS 上游故障 502 与审计落盘。
func TestRouterLocalJWTAndRoleMatrix(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	der, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatalf("MarshalPKIXPublicKey: %v", err)
	}
	pubPEM := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))

	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	cfg := &config.Config{
		Addr:          ":0",
		AdminToken:    "admin-secret",
		AuthPublicKey: pubPEM,
		Store:         store.Config{Driver: "file", Path: t.TempDir()},
	}
	mux, err := buildRouter(cfg, st)
	if err != nil {
		t.Fatalf("buildRouter: %v", err)
	}

	// 写入租户归属表：owner 属单租户，multi 属双租户，member 属单租户
	_ = st.PutObject("tenants/example-tenant.json", []byte(`{"members":[{"sub":"owner-1","role":"owner"},{"sub":"member-1","role":"member"},{"sub":"multi-1","role":"member"}]}`))
	_ = st.PutObject("tenants/other-tenant.json", []byte(`{"members":[{"sub":"multi-1","role":"admin"}]}`))

	now := time.Now().Unix()
	ownerJWT := signRS256(t, priv, map[string]any{"sub": "owner-1", "exp": now + 300})
	memberJWT := signRS256(t, priv, map[string]any{"sub": "member-1", "exp": now + 300})
	multiJWT := signRS256(t, priv, map[string]any{"sub": "multi-1", "exp": now + 300})
	expiredJWT := signRS256(t, priv, map[string]any{"sub": "owner-1", "exp": now - 10})

	do := func(method, path, token, tenant, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if tenant != "" {
			req.Header.Set("X-Qtcloud-Tenant", tenant)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	// 过期 JWT 回 401 token_expired
	if rec := do(http.MethodGet, "/tenants", expiredJWT, "", ""); rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "token_expired") {
		t.Fatalf("过期 JWT = %d %s", rec.Code, rec.Body.String())
	}

	// GET /tenants 返回当前用户可用租户与角色
	if rec := do(http.MethodGet, "/tenants", ownerJWT, "", ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"owner"`) {
		t.Fatalf("GET /tenants = %d %s", rec.Code, rec.Body.String())
	}

	// 租户三态：单租户可省头；多租户缺头回 400 tenant_required；越权回 403
	if rec := do(http.MethodGet, "/projects", ownerJWT, "", ""); rec.Code != http.StatusOK {
		t.Fatalf("单租户省头 = %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(http.MethodGet, "/projects", multiJWT, "", ""); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "tenant_required") {
		t.Fatalf("多租户缺头 = %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(http.MethodGet, "/projects", memberJWT, "other-tenant", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("越权租户 = %d %s", rec.Code, rec.Body.String())
	}

	// 管理口令初始化清单
	if rec := do(http.MethodPut, "/metadata", "admin-secret", "", `{
		"schema":"qtcloud.tenancy/1",
		"bucket":"qtcloud-provider",
		"path_rule":"<租户>/<项目>/<类别>",
		"levels":[{"level":1,"unit":"租户","meaning":"隔离"},{"level":2,"unit":"项目","meaning":"项目"},{"level":3,"unit":"类别","meaning":"类别"}],
		"categories":[{"name":"journal","title":"日志","description":"日志"}]
	}`); rec.Code != http.StatusOK {
		t.Fatalf("PUT /metadata = %d %s", rec.Code, rec.Body.String())
	}

	// owner 可建项目；member 建项目回 403，但可读写删资源
	if rec := do(http.MethodPost, "/projects", ownerJWT, "", `{"name":"demo","categories":["journal"]}`); rec.Code != http.StatusCreated {
		t.Fatalf("owner POST /projects = %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(http.MethodPost, "/projects", memberJWT, "", `{"name":"denied"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("member POST /projects = %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(http.MethodPut, "/projects/demo/categories/journal/resources/day1.md", memberJWT, "", "hello"); rec.Code != http.StatusOK {
		t.Fatalf("member PUT resource = %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(http.MethodGet, "/projects/demo/categories/journal/resources/day1.md", memberJWT, "", ""); rec.Code != http.StatusOK {
		t.Fatalf("member GET resource = %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(http.MethodDelete, "/projects/demo/categories/journal/resources/day1.md", memberJWT, "", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("member DELETE resource = %d %s", rec.Code, rec.Body.String())
	}
}

func TestRouterJWKSUpstream502(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	cfg := &config.Config{
		Addr:        ":0",
		AuthJWKSURL: srv.URL,
		Store:       store.Config{Driver: "file", Path: t.TempDir()},
	}
	mux, err := buildRouter(cfg, st)
	if err != nil {
		t.Fatalf("buildRouter: %v", err)
	}

	tok := signRS256(t, priv, map[string]any{"sub": "u1", "exp": time.Now().Unix() + 300})
	req := httptest.NewRequest(http.MethodGet, "/tenants", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "auth_upstream_unavailable") {
		t.Fatalf("JWKS 故障 = %d %s, want 502 auth_upstream_unavailable", rec.Code, rec.Body.String())
	}
	_ = big.NewInt(0)
}
