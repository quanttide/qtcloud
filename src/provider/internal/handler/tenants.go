package handler

// 租户列表端点（云 API 第 5 节）：按凭据返回可用租户与角色。

import (
	"net/http"

	"github.com/quanttide/qtcloud-provider/internal/auth"
)

// TenantsHandler 处理 /tenants 端点。
type TenantsHandler struct {
	auth *Auth
}

// NewTenants 构造租户处理器。
func NewTenants(authenticator *Auth) *TenantsHandler {
	return &TenantsHandler{auth: authenticator}
}

// Register 挂载租户路由。
func (h *TenantsHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /tenants", h.list)
	mux.HandleFunc("OPTIONS /tenants", preflight)
}

func (h *TenantsHandler) list(w http.ResponseWriter, r *http.Request) {
	p, status, code, msg := h.auth.AuthenticateAny(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	var (
		list []auth.TenantInfo
		err  error
	)
	if p.Kind == "admin_token" {
		list, err = h.auth.Tenants.ListAll()
	} else {
		list, err = h.auth.Tenants.ListForSub(p.Sub)
	}
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读取租户列表失败: "+err.Error())
		return
	}
	writeJSON(w, r, http.StatusOK, map[string]any{"tenants": list})
}
