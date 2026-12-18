package handler

// 项目级 Pi Agent 端点：创建、对话（SSE）、删除，以及 Agent 工作区文件读写。

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-provider/internal/auth"
	"github.com/quanttide/qtcloud-provider/internal/pi"
	"github.com/quanttide/qtcloud-provider/internal/store"
	"github.com/quanttide/qtcloud-provider/internal/workcontext"
)

const (
	// maxAgentMessageBytes 是发送给 Agent 的单条消息请求体上限（1 MiB）。
	maxAgentMessageBytes = 1 << 20
	// maxAgentFileBytes 是写入 Agent 工作区的单个文件上限（16 MiB）。
	maxAgentFileBytes = 16 << 20
)

var agentIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

// agentRecord 是落桶的 Agent 归属记录；qtcloud-pi 的 Agent 记录仅存在服务进程内存，
// provider 需要独立保存租户、项目与创建者，才能在多实例 FC 上做越权校验。
type agentRecord struct {
	ID             string `json:"id"`
	Tenant         string `json:"tenant"`
	Project        string `json:"project,omitempty"`
	CreatedBy      string `json:"createdBy,omitempty"`
	CreatedAt      string `json:"createdAt"`
	ContextProject string `json:"contextProject,omitempty"`
	ContextDigest  string `json:"contextDigest,omitempty"`
	// Workspace* 记录最近一次同步到 qtcloud-pi 工作区的项目与资源摘要。
	WorkspaceProject string   `json:"workspaceProject,omitempty"`
	WorkspaceDigest  string   `json:"workspaceDigest,omitempty"`
	WorkspaceFiles   []string `json:"workspaceFiles,omitempty"`
}

// AgentsHandler 处理项目级 Pi Agent 端点。
type AgentsHandler struct {
	st       store.Store
	auth     *Auth
	audit    *auth.AuditLogger
	pi       *pi.Client
	contexts contextSource
	now      func() time.Time
}

// NewAgents 构造 Agent 处理器；piClient 为 nil 时表示未配置 qtcloud-pi。
func NewAgents(st store.Store, authenticator *Auth, audit *auth.AuditLogger, piClient *pi.Client) *AgentsHandler {
	return &AgentsHandler{
		st:       st,
		auth:     authenticator,
		audit:    audit,
		pi:       piClient,
		contexts: &storeContextSource{st: st},
		now:      time.Now,
	}
}

// Register 挂载项目级与租户级 Agent 及文件路由。
func (h *AgentsHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /agents", h.createTenantAgent)
	mux.HandleFunc("OPTIONS /agents", preflight)

	mux.HandleFunc("POST /agents/{agentId}/messages", h.tenantAgentMessages)
	mux.HandleFunc("OPTIONS /agents/{agentId}/messages", preflight)

	mux.HandleFunc("DELETE /agents/{agentId}", h.deleteTenantAgent)
	mux.HandleFunc("OPTIONS /agents/{agentId}", preflight)

	mux.HandleFunc("PUT /agents/{agentId}/files", h.putTenantAgentFile)
	mux.HandleFunc("GET /agents/{agentId}/files", h.getTenantAgentFile)
	mux.HandleFunc("DELETE /agents/{agentId}/files", h.deleteTenantAgentFile)
	mux.HandleFunc("OPTIONS /agents/{agentId}/files", preflight)

	mux.HandleFunc("GET /agents/{agentId}/workspace/changes", h.tenantWorkspaceChanges)
	mux.HandleFunc("POST /agents/{agentId}/workspace/apply", h.tenantWorkspaceApply)
	mux.HandleFunc("OPTIONS /agents/{agentId}/workspace/changes", preflight)
	mux.HandleFunc("OPTIONS /agents/{agentId}/workspace/apply", preflight)

	mux.HandleFunc("POST /projects/{project}/agents", h.createAgent)
	mux.HandleFunc("OPTIONS /projects/{project}/agents", preflight)

	mux.HandleFunc("POST /projects/{project}/agents/{agentId}/messages", h.agentMessages)
	mux.HandleFunc("OPTIONS /projects/{project}/agents/{agentId}/messages", preflight)

	mux.HandleFunc("DELETE /projects/{project}/agents/{agentId}", h.deleteAgent)
	mux.HandleFunc("OPTIONS /projects/{project}/agents/{agentId}", preflight)

	mux.HandleFunc("PUT /projects/{project}/agents/{agentId}/files", h.putAgentFile)
	mux.HandleFunc("GET /projects/{project}/agents/{agentId}/files", h.getAgentFile)
	mux.HandleFunc("DELETE /projects/{project}/agents/{agentId}/files", h.deleteAgentFile)
	mux.HandleFunc("OPTIONS /projects/{project}/agents/{agentId}/files", preflight)

	mux.HandleFunc("GET /projects/{project}/agents/{agentId}/workspace/changes", h.projectWorkspaceChanges)
	mux.HandleFunc("POST /projects/{project}/agents/{agentId}/workspace/apply", h.projectWorkspaceApply)
	mux.HandleFunc("OPTIONS /projects/{project}/agents/{agentId}/workspace/changes", preflight)
	mux.HandleFunc("OPTIONS /projects/{project}/agents/{agentId}/workspace/apply", preflight)
}

func (h *AgentsHandler) piReady(w http.ResponseWriter, r *http.Request) bool {
	if h.pi == nil {
		writeError(w, r, http.StatusServiceUnavailable, "service_unavailable", "未配置 qtcloud-pi 服务")
		return false
	}
	return true
}

func (h *AgentsHandler) authorizeTenantAgent(w http.ResponseWriter, r *http.Request) (*auth.Principal, bool) {
	p, status, code, msg := h.auth.AuthenticateTenant(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return nil, false
	}
	if p.IsAgent() {
		writeError(w, r, http.StatusForbidden, "forbidden", "项目级 agent 凭据无权访问租户级 Agent")
		return nil, false
	}
	return p, true
}

func (h *AgentsHandler) authorizeProject(w http.ResponseWriter, r *http.Request) (*auth.Principal, string, bool) {
	p, status, code, msg := h.auth.AuthenticateTenant(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return nil, "", false
	}
	projectName := r.PathValue("project")
	if p.IsAgent() && p.Project != projectName {
		writeError(w, r, http.StatusForbidden, "forbidden", "agent 凭据无权访问该项目")
		return nil, "", false
	}
	if _, err := loadProjectRecord(h.st, p.Tenant, projectName); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "not_found", "项目不存在")
			return nil, "", false
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读取项目失败: "+err.Error())
		return nil, "", false
	}
	return p, projectName, true
}

func agentMetaKey(tenant, project, agentID string) string {
	if project == "" {
		return fmt.Sprintf("agents/%s/_/%s.json", tenant, agentID)
	}
	return fmt.Sprintf("agents/%s/%s/%s.json", tenant, project, agentID)
}

func (h *AgentsHandler) saveAgentRecord(rec agentRecord) error {
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	return h.st.PutObject(agentMetaKey(rec.Tenant, rec.Project, rec.ID), raw)
}

func (h *AgentsHandler) loadAgentRecord(p *auth.Principal, projectName, agentID string) (*agentRecord, bool, int, string, string) {
	if !agentIDPattern.MatchString(agentID) {
		return nil, false, http.StatusBadRequest, "invalid_request", "agentId 不合法"
	}
	raw, err := h.st.GetObject(agentMetaKey(p.Tenant, projectName, agentID))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, false, http.StatusNotFound, "not_found", "Agent 不存在或已过期"
		}
		return nil, false, http.StatusInternalServerError, "internal_error", "读取 Agent 归属失败: " + err.Error()
	}
	var rec agentRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		return nil, false, http.StatusInternalServerError, "internal_error", "解析 Agent 归属失败"
	}
	if rec.Tenant != p.Tenant || rec.Project != projectName {
		return nil, false, http.StatusNotFound, "not_found", "Agent 不存在或已过期"
	}
	return &rec, true, 0, "", ""
}

func (h *AgentsHandler) removeAgentRecord(p *auth.Principal, projectName, agentID string) {
	_ = h.st.DeleteObject(agentMetaKey(p.Tenant, projectName, agentID))
}

func (h *AgentsHandler) mapPiError(w http.ResponseWriter, r *http.Request, p *auth.Principal, projectName, agentID string, err error) {
	if pi.IsNotFound(err) {
		h.removeAgentRecord(p, projectName, agentID)
		writeError(w, r, http.StatusNotFound, "not_found", "Agent 不存在或已过期")
		return
	}
	writeError(w, r, http.StatusBadGateway, "upstream_unavailable", "qtcloud-pi 调用失败: "+err.Error())
}

func (h *AgentsHandler) createAgent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.piReady(w, r) {
		return
	}
	p, projectName, ok := h.authorizeProject(w, r)
	if !ok {
		return
	}
	h.createAgentFor(w, r, p, projectName)
}

func (h *AgentsHandler) createTenantAgent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.piReady(w, r) {
		return
	}
	p, ok := h.authorizeTenantAgent(w, r)
	if !ok {
		return
	}
	h.createAgentFor(w, r, p, "")
}

func (h *AgentsHandler) createAgentFor(w http.ResponseWriter, r *http.Request, p *auth.Principal, projectName string) {
	agentID, err := h.pi.CreateAgent(r.Context())
	if err != nil {
		writeError(w, r, http.StatusBadGateway, "upstream_unavailable", "创建 Agent 失败: "+err.Error())
		return
	}
	rec := agentRecord{
		ID:        agentID,
		Tenant:    p.Tenant,
		Project:   projectName,
		CreatedBy: p.Actor().Sub,
		CreatedAt: h.now().Format(time.RFC3339),
	}
	if err := h.saveAgentRecord(rec); err != nil {
		_ = h.pi.DeleteAgent(r.Context(), agentID)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "保存 Agent 归属失败: "+err.Error())
		return
	}
	h.audit.Record(r.Context(), auth.AuditEntry{
		Actor:   p.Actor(),
		Action:  "agent.create",
		Tenant:  p.Tenant,
		Project: projectName,
		Status:  http.StatusCreated,
	})
	writeJSON(w, r, http.StatusCreated, map[string]string{"id": agentID})
}

func (h *AgentsHandler) agentMessages(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.piReady(w, r) {
		return
	}
	p, projectName, ok := h.authorizeProject(w, r)
	if !ok {
		return
	}
	h.agentMessagesFor(w, r, p, projectName)
}

func (h *AgentsHandler) tenantAgentMessages(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.piReady(w, r) {
		return
	}
	p, ok := h.authorizeTenantAgent(w, r)
	if !ok {
		return
	}
	h.agentMessagesFor(w, r, p, "")
}

func (h *AgentsHandler) agentMessagesFor(w http.ResponseWriter, r *http.Request, p *auth.Principal, projectName string) {
	agentID := r.PathValue("agentId")
	rec, ok, status, code, msg := h.loadAgentRecord(p, projectName, agentID)
	if !ok {
		writeError(w, r, status, code, msg)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, maxAgentMessageBytes+1))
	if err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "读取请求体失败")
		return
	}
	if len(body) > maxAgentMessageBytes {
		writeError(w, r, http.StatusRequestEntityTooLarge, "payload_too_large", "消息超过 1 MiB")
		return
	}
	var req struct {
		Message string `json:"message"`
		Project string `json:"project"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}
	if strings.TrimSpace(req.Message) == "" {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "message 不能为空")
		return
	}

	contextProject := strings.TrimSpace(req.Project)
	if projectName != "" {
		if contextProject != "" && contextProject != projectName {
			writeError(w, r, http.StatusBadRequest, "invalid_request", "project 与路径不一致")
			return
		}
		contextProject = projectName
	}

	message := req.Message
	injected := false
	if contextProject != "" {
		snapshot, snapshotErr := h.contexts.Snapshot(r.Context(), p.Tenant, contextProject)
		if snapshotErr != nil {
			if errors.Is(snapshotErr, store.ErrNotFound) {
				writeError(w, r, http.StatusNotFound, "not_found", "项目不存在")
				return
			}
			writeError(w, r, http.StatusInternalServerError, "internal_error", "读取项目资料失败: "+snapshotErr.Error())
			return
		}
		if len(snapshot.SyncResources()) > 0 {
			if err := h.syncWorkspace(r.Context(), agentID, rec, contextProject, snapshot); err != nil {
				h.mapPiError(w, r, p, projectName, agentID, err)
				return
			}
		}
		if len(snapshot.Resources) > 0 || len(snapshot.Omitted) > 0 {
			digest := snapshot.Digest()
			if rec.ContextProject != contextProject || rec.ContextDigest != digest {
				message = workcontext.Compose(snapshot, req.Message)
				injected = true
				rec.ContextProject = contextProject
				rec.ContextDigest = digest
			}
		}
	}

	upstream, err := h.pi.Chat(r.Context(), agentID, message)
	if err != nil {
		h.mapPiError(w, r, p, projectName, agentID, err)
		return
	}
	if injected {
		_ = h.saveAgentRecord(*rec)
	}
	defer upstream.Body.Close()

	contentType := upstream.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "text/event-stream"
	}
	allowOrigin(w, r)
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)
	buf := make([]byte, 32*1024)
	for {
		n, readErr := upstream.Body.Read(buf)
		if n > 0 {
			if _, writeErr := w.Write(buf[:n]); writeErr != nil {
				break
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
		if readErr != nil {
			break
		}
	}
	h.audit.Record(r.Context(), auth.AuditEntry{
		Actor:   p.Actor(),
		Action:  "agent.message",
		Tenant:  p.Tenant,
		Project: projectName,
		Status:  http.StatusOK,
	})
}

func (h *AgentsHandler) deleteAgent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.piReady(w, r) {
		return
	}
	p, projectName, ok := h.authorizeProject(w, r)
	if !ok {
		return
	}
	h.deleteAgentFor(w, r, p, projectName)
}

func (h *AgentsHandler) deleteTenantAgent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.piReady(w, r) {
		return
	}
	p, ok := h.authorizeTenantAgent(w, r)
	if !ok {
		return
	}
	h.deleteAgentFor(w, r, p, "")
}

func (h *AgentsHandler) deleteAgentFor(w http.ResponseWriter, r *http.Request, p *auth.Principal, projectName string) {
	agentID := r.PathValue("agentId")
	if _, ok, status, code, msg := h.loadAgentRecord(p, projectName, agentID); !ok {
		writeError(w, r, status, code, msg)
		return
	}
	if err := h.pi.DeleteAgent(r.Context(), agentID); err != nil {
		h.mapPiError(w, r, p, projectName, agentID, err)
		return
	}
	h.removeAgentRecord(p, projectName, agentID)
	h.audit.Record(r.Context(), auth.AuditEntry{
		Actor:   p.Actor(),
		Action:  "agent.delete",
		Tenant:  p.Tenant,
		Project: projectName,
		Status:  http.StatusNoContent,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (h *AgentsHandler) putAgentFile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.piReady(w, r) {
		return
	}
	p, projectName, ok := h.authorizeProject(w, r)
	if !ok {
		return
	}
	h.putAgentFileFor(w, r, p, projectName)
}

func (h *AgentsHandler) putTenantAgentFile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.piReady(w, r) {
		return
	}
	p, ok := h.authorizeTenantAgent(w, r)
	if !ok {
		return
	}
	h.putAgentFileFor(w, r, p, "")
}

func (h *AgentsHandler) putAgentFileFor(w http.ResponseWriter, r *http.Request, p *auth.Principal, projectName string) {
	agentID := r.PathValue("agentId")
	if _, ok, status, code, msg := h.loadAgentRecord(p, projectName, agentID); !ok {
		writeError(w, r, status, code, msg)
		return
	}
	filePath := r.URL.Query().Get("path")
	if !validWorkspacePath(filePath) {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "文件路径不合法")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxAgentFileBytes+1))
	if err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "读取文件失败")
		return
	}
	if len(body) > maxAgentFileBytes {
		writeError(w, r, http.StatusRequestEntityTooLarge, "payload_too_large", "文件超过 16 MiB")
		return
	}
	if err := h.pi.PutFile(r.Context(), agentID, filePath, string(body)); err != nil {
		h.mapPiError(w, r, p, projectName, agentID, err)
		return
	}
	h.audit.Record(r.Context(), auth.AuditEntry{
		Actor:   p.Actor(),
		Action:  "agent.file.write",
		Tenant:  p.Tenant,
		Project: projectName,
		Status:  http.StatusNoContent,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (h *AgentsHandler) getAgentFile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.piReady(w, r) {
		return
	}
	p, projectName, ok := h.authorizeProject(w, r)
	if !ok {
		return
	}
	h.getAgentFileFor(w, r, p, projectName)
}

func (h *AgentsHandler) getTenantAgentFile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.piReady(w, r) {
		return
	}
	p, ok := h.authorizeTenantAgent(w, r)
	if !ok {
		return
	}
	h.getAgentFileFor(w, r, p, "")
}

func (h *AgentsHandler) getAgentFileFor(w http.ResponseWriter, r *http.Request, p *auth.Principal, projectName string) {
	agentID := r.PathValue("agentId")
	if _, ok, status, code, msg := h.loadAgentRecord(p, projectName, agentID); !ok {
		writeError(w, r, status, code, msg)
		return
	}
	filePath := r.URL.Query().Get("path")
	if !validWorkspacePath(filePath) {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "文件路径不合法")
		return
	}
	content, err := h.pi.GetFile(r.Context(), agentID, filePath)
	if err != nil {
		h.mapPiError(w, r, p, projectName, agentID, err)
		return
	}
	contentType := mime.TypeByExtension(filepath.Ext(filePath))
	if contentType == "" {
		contentType = "text/plain; charset=utf-8"
	}
	writeRaw(w, r, http.StatusOK, contentType, []byte(content))
}

func (h *AgentsHandler) deleteAgentFile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.piReady(w, r) {
		return
	}
	p, projectName, ok := h.authorizeProject(w, r)
	if !ok {
		return
	}
	h.deleteAgentFileFor(w, r, p, projectName)
}

func (h *AgentsHandler) deleteTenantAgentFile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.piReady(w, r) {
		return
	}
	p, ok := h.authorizeTenantAgent(w, r)
	if !ok {
		return
	}
	h.deleteAgentFileFor(w, r, p, "")
}

func (h *AgentsHandler) deleteAgentFileFor(w http.ResponseWriter, r *http.Request, p *auth.Principal, projectName string) {
	agentID := r.PathValue("agentId")
	if _, ok, status, code, msg := h.loadAgentRecord(p, projectName, agentID); !ok {
		writeError(w, r, status, code, msg)
		return
	}
	filePath := r.URL.Query().Get("path")
	if !validWorkspacePath(filePath) {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "文件路径不合法")
		return
	}
	if err := h.pi.DeleteFile(r.Context(), agentID, filePath); err != nil {
		h.mapPiError(w, r, p, projectName, agentID, err)
		return
	}
	h.audit.Record(r.Context(), auth.AuditEntry{
		Actor:   p.Actor(),
		Action:  "agent.file.delete",
		Tenant:  p.Tenant,
		Project: projectName,
		Status:  http.StatusNoContent,
	})
	w.WriteHeader(http.StatusNoContent)
}

func validWorkspacePath(p string) bool {
	if p == "" || strings.HasPrefix(p, "/") || strings.Contains(p, "\\") || strings.ContainsRune(p, 0) || len(p) > 1024 {
		return false
	}
	for _, part := range strings.Split(p, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}
