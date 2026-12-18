package handler

// Gitea 内网集成诊断端点：验证 provider 能通过 FC 内网触发器访问 Gitea API。

import (
	"context"
	"net/http"
	"time"

	"github.com/quanttide/qtcloud-provider/internal/gitea"
)

// GiteaHandler 处理 Gitea 集成诊断端点。
type GiteaHandler struct {
	auth    *Auth
	client  *gitea.Client
	timeout time.Duration
}

// NewGitea 构造 Gitea 集成处理器；client 为 nil 时表示未配置 Gitea。
func NewGitea(authenticator *Auth, client *gitea.Client) *GiteaHandler {
	return &GiteaHandler{auth: authenticator, client: client, timeout: 10 * time.Second}
}

// Register 挂载 Gitea 集成诊断路由。
func (h *GiteaHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /gitea/health", h.health)
	mux.HandleFunc("OPTIONS /gitea/health", preflight)
}

func (h *GiteaHandler) health(w http.ResponseWriter, r *http.Request) {
	if _, status, code, msg := h.auth.AuthenticateAdmin(r); status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	if h.client == nil {
		writeError(w, r, http.StatusServiceUnavailable, "service_unavailable", "未配置 QTCLOUD_GITEA_BASE_URL 或 QTCLOUD_GITEA_TOKEN，Gitea 集成未启用")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	version, err := h.client.Version(ctx)
	if err != nil {
		writeError(w, r, http.StatusBadGateway, "upstream_unavailable", "Gitea API 调用失败: "+err.Error())
		return
	}
	user, err := h.client.CurrentUser(ctx)
	if err != nil {
		writeError(w, r, http.StatusBadGateway, "upstream_unavailable", "Gitea API 调用失败: "+err.Error())
		return
	}
	writeJSON(w, r, http.StatusOK, map[string]any{
		"status":  "ok",
		"version": version,
		"user":    user.Login,
	})
}
