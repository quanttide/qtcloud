package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-provider/internal/auth"
	"github.com/quanttide/qtcloud-provider/internal/workprovider"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

func newChatEnv(t *testing.T, withWork bool) (http.Handler, storage.Storage, *fakeWork) {
	t.Helper()
	st, err := storage.New(storage.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	tenants := auth.NewTenants(st)
	audit := auth.NewAuditLogger(st)
	authenticator := NewAuth(testAdminToken, nil, nil, tenants)

	var (
		workClient *workprovider.Client
		fw         *fakeWork
	)
	if withWork {
		workServer, fake := newFakeWork(t)
		fw = fake
		workClient = workprovider.NewClient(workprovider.Config{BaseURL: workServer.URL, Token: testWorkToken})
	}
	mux := http.NewServeMux()
	NewTenants(authenticator).Register(mux)
	NewChat(st, authenticator, audit, workClient).Register(mux)
	return CORS.Middleware(mux), st, fw
}

func TestChatConversationLifecycle(t *testing.T) {
	mux, _, fw := newChatEnv(t, true)
	h := map[string]string{"X-Qtcloud-Tenant": "example-tenant"}

	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/chat", "", h, ""), http.StatusUnauthorized, "unauthorized")
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/chat", testAdminToken, nil, ""), http.StatusBadRequest, "tenant_required")

	createRec := serveWith(t, mux, http.MethodPost, "/chat", testAdminToken, h, `{"title":"整理资料"}`)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("POST /chat = %d, body=%s", createRec.Code, createRec.Body.String())
	}
	if strings.Contains(createRec.Body.String(), "agentId") || strings.Contains(createRec.Body.String(), "sbx-") {
		t.Fatalf("POST /chat 暴露了内部 Agent 标识: %s", createRec.Body.String())
	}
	var created Conversation
	_ = json.Unmarshal(createRec.Body.Bytes(), &created)
	if created.ID == "" || created.Title != "整理资料" {
		t.Fatalf("created = %+v", created)
	}

	listRec := serveWith(t, mux, http.MethodGet, "/chat", testAdminToken, h, "")
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /chat = %d %s", listRec.Code, listRec.Body.String())
	}
	var listed struct {
		Conversations []Conversation `json:"conversations"`
	}
	_ = json.Unmarshal(listRec.Body.Bytes(), &listed)
	if len(listed.Conversations) != 1 || listed.Conversations[0].ID != created.ID {
		t.Fatalf("GET /chat = %+v", listed)
	}
	if rec := serveWith(t, mux, http.MethodGet, "/chat/"+created.ID, testAdminToken, h, ""); rec.Code != http.StatusOK {
		t.Fatalf("GET /chat/{id} = %d %s", rec.Code, rec.Body.String())
	}

	msgRec := serveWith(t, mux, http.MethodPost, "/chat/"+created.ID+"/messages", testAdminToken, h, `{"message":"你好"}`)
	if msgRec.Code != http.StatusOK || !strings.Contains(msgRec.Body.String(), "event: token") {
		t.Fatalf("POST messages = %d %q", msgRec.Code, msgRec.Body.String())
	}
	fw.mu.Lock()
	if len(fw.messages) != 1 {
		fw.mu.Unlock()
		t.Fatalf("work messages = %#v", fw.messages)
	}
	sent := fw.messages[0]
	fw.mu.Unlock()
	if sent.Session != created.ID || sent.Message != "你好" || sent.Workspace != "" {
		t.Fatalf("work message = %+v", sent)
	}
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/chat/"+created.ID+"/messages", testAdminToken, h, `{"message":""}`), http.StatusBadRequest, "invalid_request")

	// 项目概念已下线：请求体里的 project 字段被忽略，按普通消息转发
	if rec := serveWith(t, mux, http.MethodPost, "/chat/"+created.ID+"/messages", testAdminToken, h, `{"message":"看看项目","project":"missing"}`); rec.Code != http.StatusOK {
		t.Fatalf("POST messages with legacy project field = %d %q", rec.Code, rec.Body.String())
	}

	historyRec := serveWith(t, mux, http.MethodGet, "/chat/"+created.ID+"/messages", testAdminToken, h, "")
	if historyRec.Code != http.StatusOK {
		t.Fatalf("GET messages = %d %s", historyRec.Code, historyRec.Body.String())
	}
	var history struct {
		Messages []ChatMessage `json:"messages"`
	}
	_ = json.Unmarshal(historyRec.Body.Bytes(), &history)
	if len(history.Messages) != 4 || history.Messages[0].Role != "user" || history.Messages[0].Content != "你好" || history.Messages[1].Role != "assistant" || history.Messages[1].Content != "ok" {
		t.Fatalf("history = %+v", history.Messages)
	}

	if rec := serveWith(t, mux, http.MethodDelete, "/chat/"+created.ID, testAdminToken, h, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE /chat/{id} = %d %s", rec.Code, rec.Body.String())
	}
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/chat/"+created.ID, testAdminToken, h, ""), http.StatusNotFound, "not_found")
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/chat/"+created.ID+"/messages", testAdminToken, h, ""), http.StatusNotFound, "not_found")
	fw.mu.Lock()
	deleted := append([]string(nil), fw.deleted...)
	fw.mu.Unlock()
	if len(deleted) != 1 || deleted[0] != created.ID {
		t.Fatalf("DELETE /chat/{id} 未释放上游会话: %v", deleted)
	}
}

func TestChatWorkspaceOperation(t *testing.T) {
	mux, st, fw := newChatEnv(t, true)
	h := map[string]string{"X-Qtcloud-Tenant": "example-tenant"}

	createRec := serveWith(t, mux, http.MethodPost, "/chat", testAdminToken, h, "")
	if createRec.Code != http.StatusCreated {
		t.Fatalf("POST /chat = %d, body=%s", createRec.Code, createRec.Body.String())
	}
	var created Conversation
	_ = json.Unmarshal(createRec.Body.Bytes(), &created)

	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/chat/"+created.ID+"/messages", testAdminToken, h, `{"message":"x","workspace":"bad/name"}`), http.StatusBadRequest, "invalid_request")
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/chat/"+created.ID+"/messages", testAdminToken, h, `{"message":"x","workspace":"missing"}`), http.StatusNotFound, "not_found")

	msgRec := serveWith(t, mux, http.MethodPost, "/chat/"+created.ID+"/messages", testAdminToken, h, `{"message":"总结一下","workspace":"daily"}`)
	if msgRec.Code != http.StatusOK || !strings.Contains(msgRec.Body.String(), "event: token") {
		t.Fatalf("POST messages workspace = %d %q", msgRec.Code, msgRec.Body.String())
	}
	fw.mu.Lock()
	if len(fw.messages) != 1 || fw.messages[0].Workspace != "daily" || fw.messages[0].Message != "总结一下" {
		fw.mu.Unlock()
		t.Fatalf("work messages = %#v", fw.messages)
	}
	fw.mu.Unlock()

	historyRec := serveWith(t, mux, http.MethodGet, "/chat/"+created.ID+"/messages", testAdminToken, h, "")
	var history struct {
		Messages []ChatMessage `json:"messages"`
	}
	_ = json.Unmarshal(historyRec.Body.Bytes(), &history)
	if len(history.Messages) == 0 || history.Messages[0].Workspace != "daily" {
		t.Fatalf("history = %+v", history.Messages)
	}

	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/chat/"+created.ID+"/workspace/changes", testAdminToken, h, ""), http.StatusBadRequest, "invalid_request")
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/chat/"+created.ID+"/workspace/changes?workspace=missing", testAdminToken, h, ""), http.StatusNotFound, "not_found")
	if rec := serveWith(t, mux, http.MethodGet, "/chat/"+created.ID+"/workspace/changes?workspace=daily&project=demo", testAdminToken, h, ""); rec.Code != http.StatusOK {
		t.Fatalf("GET changes 忽略旧 project 参数 = %d %s", rec.Code, rec.Body.String())
	}

	fw.mu.Lock()
	fw.changes["daily"] = []workprovider.WorkspaceChange{
		{Action: "update", Category: "journal", Resource: "report.md", Path: "workspaces/daily/categories/journal/artifacts/report.md", Size: 10},
		{Action: "create", Category: "journal", Resource: "new.md", Path: "workspaces/daily/categories/journal/artifacts/new.md", Size: 5},
		{Action: "delete", Category: "journal", Resource: "old.md", Path: "workspaces/daily/categories/journal/artifacts/old.md"},
	}
	fw.mu.Unlock()

	changesRec := serveWith(t, mux, http.MethodGet, "/chat/"+created.ID+"/workspace/changes?workspace=daily", testAdminToken, h, "")
	if changesRec.Code != http.StatusOK {
		t.Fatalf("GET workspace changes = %d %s", changesRec.Code, changesRec.Body.String())
	}
	if changesRec.Header().Get("Deprecation") != "" {
		t.Fatalf("workspace 变更不应带弃用头")
	}
	var changesResp struct {
		Workspace string                         `json:"workspace"`
		Changes   []workprovider.WorkspaceChange `json:"changes"`
	}
	_ = json.Unmarshal(changesRec.Body.Bytes(), &changesResp)
	if changesResp.Workspace != "daily" || len(changesResp.Changes) != 3 {
		t.Fatalf("changes = %+v", changesResp)
	}

	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/chat/"+created.ID+"/workspace/apply", testAdminToken, h, `{"workspace":""}`), http.StatusBadRequest, "invalid_request")
	applyRec := serveWith(t, mux, http.MethodPost, "/chat/"+created.ID+"/workspace/apply", testAdminToken, h, `{"workspace":"daily"}`)
	if applyRec.Code != http.StatusOK {
		t.Fatalf("POST workspace apply = %d %s", applyRec.Code, applyRec.Body.String())
	}
	if !strings.Contains(applyRec.Body.String(), `"applied":3`) {
		t.Fatalf("apply 响应 = %s", applyRec.Body.String())
	}
	fw.mu.Lock()
	if len(fw.applied) != 1 || fw.applied[0] != [2]string{created.ID, "daily"} {
		fw.mu.Unlock()
		t.Fatalf("apply calls = %#v", fw.applied)
	}
	fw.mu.Unlock()

	// 审计记录 artifact.put / artifact.delete（带 workspace 字段）
	listing, err := st.ListObjects("audit/", "")
	if err != nil {
		t.Fatalf("ListObjects audit: %v", err)
	}
	actions := map[string]int{}
	for _, obj := range listing.Objects {
		if !strings.HasSuffix(obj.Key, ".json") {
			continue
		}
		raw, err := st.GetObject(obj.Key)
		if err != nil {
			t.Fatalf("GetObject audit: %v", err)
		}
		var entry auth.AuditEntry
		if err := json.Unmarshal(raw, &entry); err != nil {
			t.Fatalf("parse audit: %v", err)
		}
		if entry.Action == "artifact.put" || entry.Action == "artifact.delete" {
			if entry.Workspace != "daily" {
				t.Errorf("审计 workspace = %q, want daily", entry.Workspace)
			}
			actions[entry.Action]++
		}
	}
	if actions["artifact.put"] != 2 || actions["artifact.delete"] != 1 {
		t.Fatalf("审计计数 = %#v", actions)
	}
}

func TestChatUnavailableWithoutWorkConfig(t *testing.T) {
	mux, _, _ := newChatEnv(t, false)
	h := map[string]string{"X-Qtcloud-Tenant": "example-tenant"}
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/chat", testAdminToken, h, ""), http.StatusServiceUnavailable, "service_unavailable")
}
