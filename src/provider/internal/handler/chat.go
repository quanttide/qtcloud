package handler

// 对话端点：provider 维护会话与消息历史，实际推理和工作交给 qtcloud-pi 的 Agent。

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/quanttide/qtcloud-provider/internal/auth"
	"github.com/quanttide/qtcloud-provider/internal/pi"
	"github.com/quanttide/qtcloud-provider/internal/store"
	"github.com/quanttide/qtcloud-provider/internal/workprovider"
)

const (
	maxConversationTitleRunes = 200
	maxDerivedTitleRunes      = 40
)

// conversationRecord 是落桶的对话记录，保存 provider 侧会话标识与 qtcloud-pi Agent 的映射。
type conversationRecord struct {
	ID        string `json:"id"`
	Tenant    string `json:"tenant"`
	AgentID   string `json:"agentId"`
	Title     string `json:"title,omitempty"`
	CreatedBy string `json:"createdBy,omitempty"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
	agentState
}

// Conversation 是接口返回的对话对象。
type Conversation struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// ChatMessage 是对话中的一条消息。
type ChatMessage struct {
	ID        string `json:"id"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	Project   string `json:"project,omitempty"`
	Workspace string `json:"workspace,omitempty"`
	CreatedAt string `json:"createdAt"`
}

// ChatHandler 处理 /chat 对话端点。
type ChatHandler struct {
	*agentSupport
	auth *Auth
	work *workprovider.Client
}

// NewChat 构造对话处理器；piClient 为 nil 时对话能力未启用，workClient 为 nil 时工作区上下文未启用。
func NewChat(st store.Store, authenticator *Auth, audit *auth.AuditLogger, piClient *pi.Client, workClient *workprovider.Client) *ChatHandler {
	return &ChatHandler{
		agentSupport: newAgentSupport(st, audit, piClient, workClient),
		auth:         authenticator,
		work:         workClient,
	}
}

// Register 挂载对话、消息与工作区路由。
func (h *ChatHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /chat", h.listConversations)
	mux.HandleFunc("POST /chat", h.createConversation)
	mux.HandleFunc("OPTIONS /chat", preflight)

	mux.HandleFunc("GET /chat/{conversationId}", h.getConversation)
	mux.HandleFunc("DELETE /chat/{conversationId}", h.deleteConversation)
	mux.HandleFunc("OPTIONS /chat/{conversationId}", preflight)

	mux.HandleFunc("GET /chat/{conversationId}/messages", h.listMessages)
	mux.HandleFunc("POST /chat/{conversationId}/messages", h.sendMessage)
	mux.HandleFunc("OPTIONS /chat/{conversationId}/messages", preflight)

	mux.HandleFunc("GET /chat/{conversationId}/workspace/changes", h.getWorkspaceChanges)
	mux.HandleFunc("POST /chat/{conversationId}/workspace/apply", h.applyWorkspaceChanges)
	mux.HandleFunc("OPTIONS /chat/{conversationId}/workspace/changes", preflight)
	mux.HandleFunc("OPTIONS /chat/{conversationId}/workspace/apply", preflight)
}

func (h *ChatHandler) authorizeCaller(w http.ResponseWriter, r *http.Request) (*auth.Principal, bool) {
	p, status, code, msg := h.auth.AuthenticateTenant(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return nil, false
	}
	if p.IsAgent() {
		writeError(w, r, http.StatusForbidden, "forbidden", "项目级 agent 凭据无权访问对话接口")
		return nil, false
	}
	return p, true
}

func conversationKey(tenant, conversationID string) string {
	return fmt.Sprintf("chat/%s/%s.json", tenant, conversationID)
}

func conversationMessagesPrefix(tenant, conversationID string) string {
	return fmt.Sprintf("chat/%s/%s/messages/", tenant, conversationID)
}

func messageKey(tenant, conversationID, messageID string) string {
	return fmt.Sprintf("chat/%s/%s/messages/%s.json", tenant, conversationID, messageID)
}

func conversationView(rec conversationRecord) Conversation {
	return Conversation{
		ID:        rec.ID,
		Title:     rec.Title,
		CreatedAt: rec.CreatedAt,
		UpdatedAt: rec.UpdatedAt,
	}
}

func (h *ChatHandler) loadConversation(p *auth.Principal, conversationID string) (*conversationRecord, int, string, string) {
	if !agentIDPattern.MatchString(conversationID) {
		return nil, http.StatusBadRequest, "invalid_request", "conversationId 不合法"
	}
	raw, err := h.st.GetObject(conversationKey(p.Tenant, conversationID))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, http.StatusNotFound, "not_found", "对话不存在"
		}
		return nil, http.StatusInternalServerError, "internal_error", "读取对话失败: " + err.Error()
	}
	var rec conversationRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		return nil, http.StatusInternalServerError, "internal_error", "解析对话失败"
	}
	if rec.Tenant != p.Tenant || rec.ID != conversationID {
		return nil, http.StatusNotFound, "not_found", "对话不存在"
	}
	return &rec, 0, "", ""
}

func (h *ChatHandler) saveConversation(rec conversationRecord) error {
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	return h.st.PutObject(conversationKey(rec.Tenant, rec.ID), raw)
}

func (h *ChatHandler) saveMessage(tenant, conversationID string, msg ChatMessage) error {
	raw, err := json.MarshalIndent(msg, "", "  ")
	if err != nil {
		return err
	}
	return h.st.PutObject(messageKey(tenant, conversationID, msg.ID), raw)
}

func (h *ChatHandler) recreateAgent(r *http.Request, rec *conversationRecord) error {
	agentID, err := h.pi.CreateAgent(r.Context())
	if err != nil {
		return err
	}
	rec.AgentID = agentID
	rec.agentState = agentState{}
	if err := h.saveConversation(*rec); err != nil {
		_ = h.pi.DeleteAgent(r.Context(), agentID)
		return err
	}
	return nil
}

func (h *ChatHandler) writeUpstreamFailure(w http.ResponseWriter, r *http.Request, err error) {
	var piErr *pi.Error
	var wpErr *workprovider.Error
	switch {
	case errors.Is(err, errWorkNotConfigured):
		writeError(w, r, http.StatusServiceUnavailable, "service_unavailable", "未配置 qtcloud-work 服务")
	case errors.As(err, &piErr):
		writeError(w, r, http.StatusBadGateway, "upstream_unavailable", "qtcloud-pi 调用失败: "+err.Error())
	case errors.As(err, &wpErr):
		writeError(w, r, http.StatusBadGateway, "upstream_unavailable", "qtcloud-work 服务不可用")
	default:
		writeError(w, r, http.StatusInternalServerError, "internal_error", "准备对话上下文失败: "+err.Error())
	}
}

func truncateRunes(s string, limit int) string {
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}
	return string(runes[:limit]) + "…"
}

func deriveConversationTitle(message string) string {
	text := strings.Join(strings.Fields(message), " ")
	if text == "" {
		return ""
	}
	return truncateRunes(text, maxDerivedTitleRunes)
}

func (h *ChatHandler) createConversation(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.piReady(w, r) {
		return
	}
	p, ok := h.authorizeCaller(w, r)
	if !ok {
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxAgentMessageBytes+1))
	if err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "读取请求体失败")
		return
	}
	if len(body) > maxAgentMessageBytes {
		writeError(w, r, http.StatusRequestEntityTooLarge, "payload_too_large", "请求体超过 1 MiB")
		return
	}
	var req struct {
		Title string `json:"title"`
	}
	if len(strings.TrimSpace(string(body))) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			writeError(w, r, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
			return
		}
	}
	title := strings.TrimSpace(req.Title)
	if utf8.RuneCountInString(title) > maxConversationTitleRunes {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "title 超过 200 个字符")
		return
	}
	agentID, err := h.pi.CreateAgent(r.Context())
	if err != nil {
		writeError(w, r, http.StatusBadGateway, "upstream_unavailable", "创建对话失败: "+err.Error())
		return
	}
	now := h.now()
	rec := conversationRecord{
		ID:        auth.NewULID(now),
		Tenant:    p.Tenant,
		AgentID:   agentID,
		Title:     title,
		CreatedBy: p.Actor().Sub,
		CreatedAt: now.Format(time.RFC3339),
		UpdatedAt: now.Format(time.RFC3339),
	}
	if err := h.saveConversation(rec); err != nil {
		_ = h.pi.DeleteAgent(r.Context(), agentID)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "保存对话失败: "+err.Error())
		return
	}
	h.audit.Record(r.Context(), auth.AuditEntry{
		Actor:  p.Actor(),
		Action: "chat.create",
		Tenant: p.Tenant,
		Status: http.StatusCreated,
	})
	writeJSON(w, r, http.StatusCreated, conversationView(rec))
}

func (h *ChatHandler) listConversations(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	p, ok := h.authorizeCaller(w, r)
	if !ok {
		return
	}
	prefix := fmt.Sprintf("chat/%s/", p.Tenant)
	listing, err := h.st.ListObjects(prefix, "/")
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读取对话列表失败: "+err.Error())
		return
	}
	conversations := make([]Conversation, 0, len(listing.Objects))
	for _, obj := range listing.Objects {
		rest := strings.TrimPrefix(obj.Key, prefix)
		if rest == "" || strings.Contains(rest, "/") || !strings.HasSuffix(rest, ".json") {
			continue
		}
		raw, err := h.st.GetObject(obj.Key)
		if err != nil {
			continue
		}
		var rec conversationRecord
		if err := json.Unmarshal(raw, &rec); err != nil {
			continue
		}
		if rec.Tenant != p.Tenant {
			continue
		}
		conversations = append(conversations, conversationView(rec))
	}
	sort.Slice(conversations, func(i, j int) bool {
		if conversations[i].UpdatedAt == conversations[j].UpdatedAt {
			return conversations[i].ID > conversations[j].ID
		}
		return conversations[i].UpdatedAt > conversations[j].UpdatedAt
	})
	writeJSON(w, r, http.StatusOK, map[string]any{
		"conversations": conversations,
	})
}

func (h *ChatHandler) getConversation(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	p, ok := h.authorizeCaller(w, r)
	if !ok {
		return
	}
	rec, status, code, msg := h.loadConversation(p, r.PathValue("conversationId"))
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	writeJSON(w, r, http.StatusOK, conversationView(*rec))
}

func (h *ChatHandler) deleteConversation(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.piReady(w, r) {
		return
	}
	p, ok := h.authorizeCaller(w, r)
	if !ok {
		return
	}
	conversationID := r.PathValue("conversationId")
	rec, status, code, msg := h.loadConversation(p, conversationID)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	if err := h.pi.DeleteAgent(r.Context(), rec.AgentID); err != nil {
		h.writeUpstreamFailure(w, r, err)
		return
	}
	if err := h.st.DeletePrefix(conversationMessagesPrefix(p.Tenant, conversationID)); err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "删除对话消息失败: "+err.Error())
		return
	}
	if err := h.st.DeleteObject(conversationKey(p.Tenant, conversationID)); err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "删除对话失败: "+err.Error())
		return
	}
	h.audit.Record(r.Context(), auth.AuditEntry{
		Actor:  p.Actor(),
		Action: "chat.delete",
		Tenant: p.Tenant,
		Status: http.StatusNoContent,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (h *ChatHandler) listMessages(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	p, ok := h.authorizeCaller(w, r)
	if !ok {
		return
	}
	conversationID := r.PathValue("conversationId")
	if _, status, code, msg := h.loadConversation(p, conversationID); status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	prefix := conversationMessagesPrefix(p.Tenant, conversationID)
	listing, err := h.st.ListObjects(prefix, "")
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读取对话消息失败: "+err.Error())
		return
	}
	messages := make([]ChatMessage, 0, len(listing.Objects))
	keys := make([]string, 0, len(listing.Objects))
	for _, obj := range listing.Objects {
		if strings.HasSuffix(obj.Key, ".json") {
			keys = append(keys, obj.Key)
		}
	}
	sort.Strings(keys)
	for _, key := range keys {
		raw, err := h.st.GetObject(key)
		if err != nil {
			continue
		}
		var msg ChatMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}
		messages = append(messages, msg)
	}
	writeJSON(w, r, http.StatusOK, map[string]any{
		"messages": messages,
	})
}

type sseCollector struct {
	buf     string
	content strings.Builder
}

func (c *sseCollector) feed(chunk []byte) {
	c.buf += string(chunk)
	for {
		idx := strings.Index(c.buf, "\n\n")
		if idx < 0 {
			return
		}
		block := c.buf[:idx]
		c.buf = c.buf[idx+2:]
		c.handle(block)
	}
}

func (c *sseCollector) flush() {
	if strings.TrimSpace(c.buf) != "" {
		c.handle(c.buf)
	}
	c.buf = ""
}

func (c *sseCollector) handle(block string) {
	event := "message"
	dataLines := make([]string, 0, 1)
	for _, line := range strings.Split(block, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		if strings.HasPrefix(line, "event:") {
			event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		} else if strings.HasPrefix(line, "data:") {
			dataLines = append(dataLines, strings.TrimLeft(strings.TrimPrefix(line, "data:"), " "))
		}
	}
	if len(dataLines) == 0 || event != "token" {
		return
	}
	raw := strings.Join(dataLines, "\n")
	var parsed any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		c.content.WriteString(raw)
		return
	}
	c.content.WriteString(sseText(parsed))
}

func (c *sseCollector) text() string {
	return c.content.String()
}

func sseText(v any) string {
	switch value := v.(type) {
	case string:
		return value
	case map[string]any:
		for _, key := range []string{"text", "delta", "content"} {
			if s, ok := value[key].(string); ok {
				return s
			}
		}
	}
	return ""
}

func (h *ChatHandler) sendMessage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.piReady(w, r) {
		return
	}
	p, ok := h.authorizeCaller(w, r)
	if !ok {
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
		Message   string `json:"message"`
		Project   string `json:"project"`
		Workspace string `json:"workspace"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}
	if strings.TrimSpace(req.Message) == "" {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "message 不能为空")
		return
	}
	conversationID := r.PathValue("conversationId")
	rec, status, code, msg := h.loadConversation(p, conversationID)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	project := strings.TrimSpace(req.Project)
	workspaceRef := strings.TrimSpace(req.Workspace)
	messageText := req.Message
	if workspaceRef != "" {
		project = ""
		if h.work == nil {
			writeError(w, r, http.StatusServiceUnavailable, "service_unavailable", "未配置 qtcloud-work 服务")
			return
		}
		if !workprovider.ValidWorkspaceName(workspaceRef) {
			writeError(w, r, http.StatusBadRequest, "invalid_request", "workspace 须为工作区名称")
			return
		}
	}

	save := func() error { return h.saveConversation(*rec) }
	var upstream *http.Response
	for attempt := 0; ; attempt++ {
		var composed string
		var prepErr error
		if workspaceRef != "" {
			composed, _, prepErr = h.prepareWorkspaceContext(r.Context(), workspaceRef, rec.AgentID, &rec.agentState, save, messageText)
		} else {
			composed, _, prepErr = h.prepareMessageContext(r.Context(), p.Tenant, rec.AgentID, &rec.agentState, save, project, messageText)
		}
		if prepErr != nil {
			if errors.Is(prepErr, store.ErrNotFound) {
				message := "项目不存在"
				if workspaceRef != "" {
					message = "工作区不存在"
				}
				writeError(w, r, http.StatusNotFound, "not_found", message)
				return
			}
			if workspaceRef != "" && workprovider.IsNotFound(prepErr) {
				writeError(w, r, http.StatusNotFound, "not_found", "工作区不存在")
				return
			}
			if pi.IsNotFound(prepErr) && attempt == 0 {
				if err := h.recreateAgent(r, rec); err != nil {
					h.writeUpstreamFailure(w, r, err)
					return
				}
				continue
			}
			h.writeUpstreamFailure(w, r, prepErr)
			return
		}
		resp, chatErr := h.pi.Chat(r.Context(), rec.AgentID, composed)
		if chatErr != nil {
			if pi.IsNotFound(chatErr) && attempt == 0 {
				if err := h.recreateAgent(r, rec); err != nil {
					h.writeUpstreamFailure(w, r, err)
					return
				}
				continue
			}
			h.writeUpstreamFailure(w, r, chatErr)
			return
		}
		upstream = resp
		break
	}

	now := h.now()
	userMessage := ChatMessage{
		ID:        auth.NewULID(now),
		Role:      "user",
		Content:   req.Message,
		Project:   project,
		Workspace: workspaceRef,
		CreatedAt: now.Format(time.RFC3339),
	}
	if err := h.saveMessage(p.Tenant, conversationID, userMessage); err != nil {
		upstream.Body.Close()
		writeError(w, r, http.StatusInternalServerError, "internal_error", "保存消息失败: "+err.Error())
		return
	}
	if rec.Title == "" {
		rec.Title = deriveConversationTitle(req.Message)
	}
	rec.UpdatedAt = now.Format(time.RFC3339)
	if err := h.saveConversation(*rec); err != nil {
		upstream.Body.Close()
		writeError(w, r, http.StatusInternalServerError, "internal_error", "保存对话失败: "+err.Error())
		return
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
	collector := &sseCollector{}
	buf := make([]byte, 32*1024)
	for {
		n, readErr := upstream.Body.Read(buf)
		if n > 0 {
			collector.feed(buf[:n])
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
	collector.flush()
	if content := collector.text(); content != "" {
		now = h.now()
		assistant := ChatMessage{
			ID:        auth.NewULID(now),
			Role:      "assistant",
			Content:   content,
			CreatedAt: now.Format(time.RFC3339),
		}
		if err := h.saveMessage(p.Tenant, conversationID, assistant); err != nil {
			slog.WarnContext(r.Context(), "chat message save failed", "tenant", p.Tenant, "conversation", conversationID, "err", err)
		}
		rec.UpdatedAt = now.Format(time.RFC3339)
		if err := h.saveConversation(*rec); err != nil {
			slog.WarnContext(r.Context(), "chat conversation save failed", "tenant", p.Tenant, "conversation", conversationID, "err", err)
		}
	}
	h.audit.Record(r.Context(), auth.AuditEntry{
		Actor:  p.Actor(),
		Action: "chat.message",
		Tenant: p.Tenant,
		Status: http.StatusOK,
	})
}

func (h *ChatHandler) getWorkspaceChanges(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.piReady(w, r) {
		return
	}
	p, ok := h.authorizeCaller(w, r)
	if !ok {
		return
	}
	workspace, project := strings.TrimSpace(r.URL.Query().Get("workspace")), strings.TrimSpace(r.URL.Query().Get("project"))
	if workspace != "" && project != "" {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "workspace 与 project 不能同时指定")
		return
	}
	if workspace == "" && project == "" {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "workspace 或 project 不能为空")
		return
	}
	conversationID := r.PathValue("conversationId")
	rec, status, code, msg := h.loadConversation(p, conversationID)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	if workspace != "" {
		if !workprovider.ValidWorkspaceName(workspace) {
			writeError(w, r, http.StatusBadRequest, "invalid_request", "workspace 须为工作区名称")
			return
		}
		changes, err := h.workspaceArtifactChanges(r.Context(), rec.AgentID, &rec.agentState, workspace)
		if err != nil {
			writeWorkspaceTargetFailure(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusOK, map[string]any{
			"workspace": workspace,
			"changes":   changes,
		})
		return
	}
	markDeprecated(w, projectsDeprecation)
	changes, err := h.workspaceChanges(r.Context(), p.Tenant, rec.AgentID, &rec.agentState, project)
	if err != nil {
		writeWorkspaceFailure(w, r, err)
		return
	}
	writeJSON(w, r, http.StatusOK, map[string]any{
		"project": project,
		"changes": changes,
	})
}

func (h *ChatHandler) applyWorkspaceChanges(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.piReady(w, r) {
		return
	}
	p, ok := h.authorizeCaller(w, r)
	if !ok {
		return
	}
	workspace, project := readWorkspaceApplyTarget(r)
	if workspace != "" && project != "" {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "workspace 与 project 不能同时指定")
		return
	}
	if workspace == "" && project == "" {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "workspace 或 project 不能为空")
		return
	}
	conversationID := r.PathValue("conversationId")
	rec, status, code, msg := h.loadConversation(p, conversationID)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	if workspace != "" {
		if !workprovider.ValidWorkspaceName(workspace) {
			writeError(w, r, http.StatusBadRequest, "invalid_request", "workspace 须为工作区名称")
			return
		}
		changes, applied, err := h.applyWorkspaceArtifacts(r.Context(), p, rec.AgentID, &rec.agentState, func() error {
			return h.saveConversation(*rec)
		}, workspace)
		if err != nil {
			writeWorkspaceTargetFailure(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusOK, map[string]any{
			"workspace": workspace,
			"applied":   applied,
			"changes":   changes,
		})
		return
	}
	markDeprecated(w, projectsDeprecation)
	changes, applied, err := h.applyWorkspace(r.Context(), p, rec.AgentID, &rec.agentState, func() error {
		return h.saveConversation(*rec)
	}, project)
	if err != nil {
		writeWorkspaceFailure(w, r, err)
		return
	}
	writeJSON(w, r, http.StatusOK, map[string]any{
		"project": project,
		"applied": applied,
		"changes": changes,
	})
}

func readWorkspaceApplyTarget(r *http.Request) (workspace, project string) {
	var req struct {
		Workspace string `json:"workspace"`
		Project   string `json:"project"`
	}
	if r.Body != nil {
		body, _ := io.ReadAll(io.LimitReader(r.Body, maxAgentMessageBytes))
		if len(body) > 0 {
			_ = json.Unmarshal(body, &req)
		}
	}
	return strings.TrimSpace(req.Workspace), strings.TrimSpace(req.Project)
}

func writeWorkspaceTargetFailure(w http.ResponseWriter, r *http.Request, err error) {
	if workprovider.IsNotFound(err) {
		writeError(w, r, http.StatusNotFound, "not_found", "工作区不存在")
		return
	}
	writeWorkspaceFailure(w, r, err)
}
