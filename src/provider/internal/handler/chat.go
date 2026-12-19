package handler

// 对话端点：provider 维护会话与消息历史，工作区上下文与 qtcloud-pi 调用委托 qtcloud-work provider。

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/quanttide/qtcloud-provider/internal/auth"
	"github.com/quanttide/qtcloud-provider/internal/workprovider"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/upstream"
)

const (
	// maxAgentMessageBytes 是发送给会话的单条消息请求体上限（1 MiB）。
	maxAgentMessageBytes      = 1 << 20
	maxConversationTitleRunes = 200
	maxDerivedTitleRunes      = 40
)

// conversationRecord 是落桶的对话记录，保存 provider 侧会话标识与标题。
type conversationRecord struct {
	ID        string `json:"id"`
	Tenant    string `json:"tenant"`
	Title     string `json:"title,omitempty"`
	CreatedBy string `json:"createdBy,omitempty"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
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
	Workspace string `json:"workspace,omitempty"`
	CreatedAt string `json:"createdAt"`
}

// ChatHandler 处理 /chat 对话端点。
type ChatHandler struct {
	st    storage.Storage
	auth  *Auth
	audit *auth.AuditLogger
	work  *workprovider.Client
	now   func() time.Time
}

// NewChat 构造对话处理器；workClient 为 nil 时对话能力未启用。
func NewChat(st storage.Storage, authenticator *Auth, audit *auth.AuditLogger, workClient *workprovider.Client) *ChatHandler {
	return &ChatHandler{
		st:    st,
		auth:  authenticator,
		audit: audit,
		work:  workClient,
		now:   time.Now,
	}
}

// Register 挂载对话、消息与工作区路由。
func (h *ChatHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /chat", h.listConversations)
	mux.HandleFunc("POST /chat", h.createConversation)

	mux.HandleFunc("GET /chat/{conversationId}", h.getConversation)
	mux.HandleFunc("DELETE /chat/{conversationId}", h.deleteConversation)

	mux.HandleFunc("GET /chat/{conversationId}/messages", h.listMessages)
	mux.HandleFunc("POST /chat/{conversationId}/messages", h.sendMessage)

	mux.HandleFunc("GET /chat/{conversationId}/workspace/changes", h.getWorkspaceChanges)
	mux.HandleFunc("POST /chat/{conversationId}/workspace/apply", h.applyWorkspaceChanges)
}

func (h *ChatHandler) workReady(w http.ResponseWriter, r *http.Request) bool {
	if h.work == nil {
		httpx.WriteError(w, httpx.Nested, http.StatusServiceUnavailable, "service_unavailable", "未配置 qtcloud-work 服务")
		return false
	}
	return true
}

func (h *ChatHandler) authorizeCaller(w http.ResponseWriter, r *http.Request) (*auth.Principal, bool) {
	p, status, code, msg := h.auth.AuthenticateTenant(r)
	if status != 0 {
		httpx.WriteError(w, httpx.Nested, status, code, msg)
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
		if errors.Is(err, storage.ErrNotFound) {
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

func (h *ChatHandler) writeWorkFailure(w http.ResponseWriter, r *http.Request, err error) {
	if h.work == nil {
		httpx.WriteError(w, httpx.Nested, http.StatusServiceUnavailable, "service_unavailable", "未配置 qtcloud-work 服务")
		return
	}
	var apiErr *upstream.APIError
	if errors.As(err, &apiErr) {
		if apiErr.StatusCode == http.StatusNotFound {
			msg := "对话或工作区不存在"
			if apiErr.Message != "" {
				msg = apiErr.Message
			}
			httpx.WriteError(w, httpx.Nested, http.StatusNotFound, "not_found", msg)
			return
		}
		httpx.WriteError(w, httpx.Nested, http.StatusBadGateway, "upstream_unavailable", "qtcloud-work 服务不可用")
		return
	}
	httpx.WriteError(w, httpx.Nested, http.StatusBadGateway, "upstream_unavailable", "qtcloud-work 调用失败: "+err.Error())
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
	if !h.workReady(w, r) {
		return
	}
	p, ok := h.authorizeCaller(w, r)
	if !ok {
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxAgentMessageBytes+1))
	if err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", "读取请求体失败")
		return
	}
	if len(body) > maxAgentMessageBytes {
		httpx.WriteError(w, httpx.Nested, http.StatusRequestEntityTooLarge, "payload_too_large", "请求体超过 1 MiB")
		return
	}
	var req struct {
		Title string `json:"title"`
	}
	if len(strings.TrimSpace(string(body))) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
			return
		}
	}
	title := strings.TrimSpace(req.Title)
	if utf8.RuneCountInString(title) > maxConversationTitleRunes {
		httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", "title 超过 200 个字符")
		return
	}
	now := h.now()
	rec := conversationRecord{
		ID:        auth.NewULID(now),
		Tenant:    p.Tenant,
		Title:     title,
		CreatedBy: p.Actor().Sub,
		CreatedAt: now.Format(time.RFC3339),
		UpdatedAt: now.Format(time.RFC3339),
	}
	if err := h.saveConversation(rec); err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", "保存对话失败: "+err.Error())
		return
	}
	h.audit.Record(r.Context(), auth.AuditEntry{
		Actor:  p.Actor(),
		Action: "chat.create",
		Tenant: p.Tenant,
		Status: http.StatusCreated,
	})
	httpx.WriteJSON(w, http.StatusCreated, conversationView(rec))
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
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", "读取对话列表失败: "+err.Error())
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
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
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
		httpx.WriteError(w, httpx.Nested, status, code, msg)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, conversationView(*rec))
}

func (h *ChatHandler) deleteConversation(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.workReady(w, r) {
		return
	}
	p, ok := h.authorizeCaller(w, r)
	if !ok {
		return
	}
	conversationID := r.PathValue("conversationId")
	rec, status, code, msg := h.loadConversation(p, conversationID)
	if status != 0 {
		httpx.WriteError(w, httpx.Nested, status, code, msg)
		return
	}
	_ = rec
	if err := h.work.DeleteSession(r.Context(), conversationID); err != nil {
		h.writeWorkFailure(w, r, err)
		return
	}
	if err := h.st.DeletePrefix(conversationMessagesPrefix(p.Tenant, conversationID)); err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", "删除对话消息失败: "+err.Error())
		return
	}
	if err := h.st.DeleteObject(conversationKey(p.Tenant, conversationID)); err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", "删除对话失败: "+err.Error())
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
		httpx.WriteError(w, httpx.Nested, status, code, msg)
		return
	}
	prefix := conversationMessagesPrefix(p.Tenant, conversationID)
	listing, err := h.st.ListObjects(prefix, "")
	if err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", "读取对话消息失败: "+err.Error())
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
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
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
	if !h.workReady(w, r) {
		return
	}
	p, ok := h.authorizeCaller(w, r)
	if !ok {
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxAgentMessageBytes+1))
	if err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", "读取请求体失败")
		return
	}
	if len(body) > maxAgentMessageBytes {
		httpx.WriteError(w, httpx.Nested, http.StatusRequestEntityTooLarge, "payload_too_large", "消息超过 1 MiB")
		return
	}
	var req struct {
		Message   string `json:"message"`
		Workspace string `json:"workspace"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}
	if strings.TrimSpace(req.Message) == "" {
		httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", "message 不能为空")
		return
	}
	workspace := strings.TrimSpace(req.Workspace)
	if workspace != "" && !workprovider.ValidWorkspaceName(workspace) {
		httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", "workspace 须为工作区名称")
		return
	}
	conversationID := r.PathValue("conversationId")
	rec, status, code, msg := h.loadConversation(p, conversationID)
	if status != 0 {
		httpx.WriteError(w, httpx.Nested, status, code, msg)
		return
	}

	stream, err := h.work.SendMessage(r.Context(), conversationID, workspace, req.Message)
	if err != nil {
		h.writeWorkFailure(w, r, err)
		return
	}
	now := h.now()
	userMessage := ChatMessage{
		ID:        auth.NewULID(now),
		Role:      "user",
		Content:   req.Message,
		Workspace: workspace,
		CreatedAt: now.Format(time.RFC3339),
	}
	if err := h.saveMessage(p.Tenant, conversationID, userMessage); err != nil {
		stream.Body.Close()
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", "保存消息失败: "+err.Error())
		return
	}
	if rec.Title == "" {
		rec.Title = deriveConversationTitle(req.Message)
	}
	rec.UpdatedAt = now.Format(time.RFC3339)
	if err := h.saveConversation(*rec); err != nil {
		stream.Body.Close()
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", "保存对话失败: "+err.Error())
		return
	}
	defer stream.Body.Close()

	contentType := stream.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "text/event-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)
	collector := &sseCollector{}
	buf := make([]byte, 32*1024)
	for {
		n, readErr := stream.Body.Read(buf)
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
	if !h.workReady(w, r) {
		return
	}
	p, ok := h.authorizeCaller(w, r)
	if !ok {
		return
	}
	workspace := strings.TrimSpace(r.URL.Query().Get("workspace"))
	if !workprovider.ValidWorkspaceName(workspace) {
		httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", "workspace 须为工作区名称")
		return
	}
	conversationID := r.PathValue("conversationId")
	if _, status, code, msg := h.loadConversation(p, conversationID); status != 0 {
		httpx.WriteError(w, httpx.Nested, status, code, msg)
		return
	}
	changes, err := h.work.WorkspaceChanges(r.Context(), conversationID, workspace)
	if err != nil {
		h.writeWorkFailure(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"workspace": workspace,
		"changes":   changes,
	})
}

func (h *ChatHandler) applyWorkspaceChanges(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.workReady(w, r) {
		return
	}
	p, ok := h.authorizeCaller(w, r)
	if !ok {
		return
	}
	var req struct {
		Workspace string `json:"workspace"`
	}
	if r.Body != nil {
		body, _ := io.ReadAll(io.LimitReader(r.Body, maxAgentMessageBytes))
		if len(strings.TrimSpace(string(body))) > 0 {
			if err := json.Unmarshal(body, &req); err != nil {
				httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
				return
			}
		}
	}
	workspace := strings.TrimSpace(req.Workspace)
	if !workprovider.ValidWorkspaceName(workspace) {
		httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", "workspace 须为工作区名称")
		return
	}
	conversationID := r.PathValue("conversationId")
	if _, status, code, msg := h.loadConversation(p, conversationID); status != 0 {
		httpx.WriteError(w, httpx.Nested, status, code, msg)
		return
	}
	result, err := h.work.ApplyWorkspaceChanges(r.Context(), conversationID, workspace)
	if err != nil {
		h.writeWorkFailure(w, r, err)
		return
	}
	for _, change := range result.Changes {
		action := "artifact.put"
		statusCode := http.StatusOK
		if change.Action == "delete" {
			action = "artifact.delete"
			statusCode = http.StatusNoContent
		}
		h.audit.Record(r.Context(), auth.AuditEntry{
			Actor:     p.Actor(),
			Action:    action,
			Tenant:    p.Tenant,
			Workspace: workspace,
			Category:  change.Category,
			Resource:  change.Resource,
			Status:    statusCode,
		})
	}
	respWorkspace := result.Workspace
	if respWorkspace == "" {
		respWorkspace = workspace
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"workspace": respWorkspace,
		"applied":   result.Applied,
		"changes":   result.Changes,
	})
}

// agentIDPattern 校验对话标识（ULID）允许的字符集。
var agentIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)
