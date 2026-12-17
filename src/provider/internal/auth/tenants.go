package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/quanttide/qtcloud-provider/internal/store"
)

// TenantMember 是租户归属表（tenants/<租户>.json）中的一条成员记录。
type TenantMember struct {
	Sub  string `json:"sub"`
	Role string `json:"role"`
}

// TenantRecord 是桶内 tenants/<租户>.json 的对象结构。
type TenantRecord struct {
	Members []TenantMember `json:"members"`
}

// TenantInfo 是 GET /tenants 返回的租户与角色条目。
type TenantInfo struct {
	Name string `json:"name"`
	Role string `json:"role"`
}

// Principal 是鉴权通过后解析出的调用方身份。
type Principal struct {
	Kind    string // "admin_token" | "user" | "agent"
	Sub     string // JWT sub（Kind == "user"）
	Tenant  string // 已解析租户（租户级接口）
	Project string // 绑定项目（Kind == "agent"）
	Role    string // "admin_token" | "admin" | "owner" | "member" | "agent"
	TokenID string // agent 凭据 ID（Kind == "agent"）
}

// IsAdmin 判断是否具备租户管理权限（admin / owner / 管理口令）。
func (p *Principal) IsAdmin() bool {
	if p == nil {
		return false
	}
	return p.Kind == "admin_token" || p.Role == "admin" || p.Role == "owner"
}

// IsAdminToken 判断是否为平台级管理口令。
func (p *Principal) IsAdminToken() bool {
	return p != nil && p.Kind == "admin_token"
}

// IsAgent 判断是否为项目级 agent 凭据。
func (p *Principal) IsAgent() bool {
	return p != nil && p.Kind == "agent"
}

// Actor 转成审计主体。
func (p *Principal) Actor() Actor {
	if p == nil {
		return Actor{Kind: "anonymous"}
	}
	return Actor{
		Kind:    p.Kind,
		Sub:     p.Sub,
		TokenID: p.TokenID,
	}
}

// Tenants 负责读取桶内 tenants/<租户>.json 并解析租户归属。
type Tenants struct {
	st store.Store
}

// NewTenants 构造租户归属读取器。
func NewTenants(st store.Store) *Tenants {
	return &Tenants{st: st}
}

// ListForSub 返回指定用户 sub 所属的全部租户与角色，按租户名升序。
func (t *Tenants) ListForSub(sub string) ([]TenantInfo, error) {
	listing, err := t.st.ListObjects("tenants/", "")
	if err != nil {
		return nil, err
	}
	out := make([]TenantInfo, 0)
	for _, obj := range listing.Objects {
		if !strings.HasSuffix(obj.Key, ".json") {
			continue
		}
		name := strings.TrimSuffix(strings.TrimPrefix(obj.Key, "tenants/"), ".json")
		if name == "" || strings.Contains(name, "/") {
			continue
		}
		raw, err := t.st.GetObject(obj.Key)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				continue
			}
			return nil, err
		}
		var rec TenantRecord
		if err := json.Unmarshal(raw, &rec); err != nil {
			return nil, fmt.Errorf("auth: parse %s: %w", obj.Key, err)
		}
		for _, m := range rec.Members {
			if m.Sub == sub && validRole(m.Role) {
				out = append(out, TenantInfo{Name: name, Role: m.Role})
				break
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// ListAll 返回桶内已登记的全部租户（供管理口令查询），按租户名升序。
func (t *Tenants) ListAll() ([]TenantInfo, error) {
	listing, err := t.st.ListObjects("tenants/", "")
	if err != nil {
		return nil, err
	}
	out := make([]TenantInfo, 0)
	for _, obj := range listing.Objects {
		if !strings.HasSuffix(obj.Key, ".json") {
			continue
		}
		name := strings.TrimSuffix(strings.TrimPrefix(obj.Key, "tenants/"), ".json")
		if name == "" || strings.Contains(name, "/") {
			continue
		}
		out = append(out, TenantInfo{Name: name, Role: "admin"})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// ResolveUserTenant 按 X-Qtcloud-Tenant 三态解析用户目标租户与角色。
func (t *Tenants) ResolveUserTenant(sub, headerTenant string) (string, string, error) {
	list, err := t.ListForSub(sub)
	if err != nil {
		return "", "", err
	}
	if headerTenant != "" {
		for _, item := range list {
			if item.Name == headerTenant {
				return item.Name, item.Role, nil
			}
		}
		return "", "", ErrForbidden
	}
	switch len(list) {
	case 0:
		return "", "", ErrForbidden
	case 1:
		return list[0].Name, list[0].Role, nil
	default:
		return "", "", ErrTenantRequired
	}
}

func validRole(role string) bool {
	return role == "admin" || role == "owner" || role == "member"
}

// WriteJSON 输出 JSON 响应。
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError 输出统一错误体 {"error":{"code","message"}}。
func WriteError(w http.ResponseWriter, status int, code, msg string) {
	WriteJSON(w, status, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": msg,
		},
	})
}
