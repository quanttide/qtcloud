package handler

// 测试用的 qtcloud-work provider 假实现：按 assistant 会话接口（sessions → messages /
// workspace changes / apply）在内存里记录调用，供 handler 测试注入 workprovider.Client。

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/quanttide/qtcloud-provider/internal/workprovider"
)

const testWorkToken = "test-work-token"

type fakeWorkMessage struct {
	Session   string
	Workspace string
	Message   string
}

type fakeWork struct {
	mu       sync.Mutex
	messages []fakeWorkMessage
	deleted  []string
	changes  map[string][]workprovider.WorkspaceChange
	applied  [][2]string
}

func newFakeWork(t *testing.T) (*httptest.Server, *fakeWork) {
	t.Helper()
	fw := &fakeWork{changes: map[string][]workprovider.WorkspaceChange{}}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /assistant/sessions/{sessionId}/messages", fw.sendMessage)
	mux.HandleFunc("DELETE /assistant/sessions/{sessionId}", fw.deleteSession)
	mux.HandleFunc("GET /assistant/sessions/{sessionId}/workspace/changes", fw.workspaceChanges)
	mux.HandleFunc("POST /assistant/sessions/{sessionId}/workspace/apply", fw.applyWorkspaceChanges)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Qtcloud-Work-Token") != testWorkToken {
			writeFakeWorkError(w, http.StatusForbidden, "forbidden", "工作区接口令牌无效")
			return
		}
		mux.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	return server, fw
}

func writeFakeWorkJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeFakeWorkError(w http.ResponseWriter, status int, code, msg string) {
	writeFakeWorkJSON(w, status, map[string]any{
		"error": map[string]string{"code": code, "message": msg},
	})
}

func (fw *fakeWork) sendMessage(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Message   string `json:"message"`
		Workspace string `json:"workspace"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeFakeWorkError(w, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}
	workspace := strings.TrimSpace(body.Workspace)
	if workspace == "missing" {
		writeFakeWorkError(w, http.StatusNotFound, "not_found", "工作区不存在")
		return
	}
	fw.mu.Lock()
	fw.messages = append(fw.messages, fakeWorkMessage{
		Session:   r.PathValue("sessionId"),
		Workspace: workspace,
		Message:   body.Message,
	})
	fw.mu.Unlock()
	w.Header().Set("Content-Type", "text/event-stream")
	_, _ = w.Write([]byte("event: token\ndata: {\"text\":\"ok\"}\n\nevent: done\ndata: {}\n\n"))
}

func (fw *fakeWork) deleteSession(w http.ResponseWriter, r *http.Request) {
	fw.mu.Lock()
	fw.deleted = append(fw.deleted, r.PathValue("sessionId"))
	fw.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func (fw *fakeWork) workspaceChanges(w http.ResponseWriter, r *http.Request) {
	workspace := strings.TrimSpace(r.URL.Query().Get("workspace"))
	if workspace == "missing" {
		writeFakeWorkError(w, http.StatusNotFound, "not_found", "工作区不存在")
		return
	}
	fw.mu.Lock()
	changes := append([]workprovider.WorkspaceChange(nil), fw.changes[workspace]...)
	fw.mu.Unlock()
	if changes == nil {
		changes = []workprovider.WorkspaceChange{}
	}
	writeFakeWorkJSON(w, http.StatusOK, map[string]any{
		"workspace": workspace,
		"changes":   changes,
	})
}

func (fw *fakeWork) applyWorkspaceChanges(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Workspace string `json:"workspace"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	workspace := strings.TrimSpace(body.Workspace)
	if workspace == "missing" {
		writeFakeWorkError(w, http.StatusNotFound, "not_found", "工作区不存在")
		return
	}
	fw.mu.Lock()
	fw.applied = append(fw.applied, [2]string{r.PathValue("sessionId"), workspace})
	changes := append([]workprovider.WorkspaceChange(nil), fw.changes[workspace]...)
	fw.mu.Unlock()
	if changes == nil {
		changes = []workprovider.WorkspaceChange{}
	}
	writeFakeWorkJSON(w, http.StatusOK, map[string]any{
		"workspace": workspace,
		"applied":   len(changes),
		"changes":   changes,
	})
}
