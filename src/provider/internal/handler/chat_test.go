package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
)

func newChatTestEnv(t *testing.T) (*httptest.Server, map[string]map[string]string, *[]string, *int, *sync.Mutex) {
	t.Helper()
	var (
		mu       sync.Mutex
		agents   = map[string]map[string]string{}
		messages []string
		nextID   = 1
	)
	piServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		path := r.URL.Path
		switch {
		case path == "/health":
			_, _ = w.Write([]byte(`{"status":"ok"}`))
		case path == "/agents" && r.Method == http.MethodPost:
			id := fmt.Sprintf("sbx-%d", nextID)
			nextID++
			agents[id] = map[string]string{}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": id})
		case strings.HasSuffix(path, "/messages") && r.Method == http.MethodPost:
			id := strings.TrimSuffix(strings.TrimPrefix(path, "/agents/"), "/messages")
			if _, ok := agents[id]; !ok {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			var body struct {
				Message string `json:"message"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			messages = append(messages, body.Message)
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("event: token\ndata: {\"text\":\"ok\"}\n\nevent: done\ndata: {}\n\n"))
		case strings.HasSuffix(path, "/files/list") && r.Method == http.MethodGet:
			id := strings.TrimSuffix(strings.TrimPrefix(path, "/agents/"), "/files/list")
			files, ok := agents[id]
			if !ok {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			prefix := r.URL.Query().Get("prefix")
			names := make([]string, 0, len(files))
			for name := range files {
				if prefix == "" || strings.HasPrefix(name, prefix) {
					names = append(names, name)
				}
			}
			sort.Strings(names)
			_ = json.NewEncoder(w).Encode(map[string]any{"files": names})
		case strings.HasSuffix(path, "/files"):
			id := strings.TrimSuffix(strings.TrimPrefix(path, "/agents/"), "/files")
			files, ok := agents[id]
			if !ok {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			filePath := r.URL.Query().Get("path")
			switch r.Method {
			case http.MethodPut:
				var body struct {
					Path    string `json:"path"`
					Content string `json:"content"`
				}
				_ = json.NewDecoder(r.Body).Decode(&body)
				files[body.Path] = body.Content
				w.WriteHeader(http.StatusNoContent)
			case http.MethodGet:
				content, ok := files[filePath]
				if !ok {
					http.Error(w, "not found", http.StatusNotFound)
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]string{"path": filePath, "content": content})
			case http.MethodDelete:
				delete(files, filePath)
				w.WriteHeader(http.StatusNoContent)
			}
		case strings.HasPrefix(path, "/agents/") && r.Method == http.MethodDelete:
			id := strings.TrimPrefix(path, "/agents/")
			if _, ok := agents[id]; !ok {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			delete(agents, id)
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(piServer.Close)
	return piServer, agents, &messages, &nextID, &mu
}

func TestChatConversationLifecycle(t *testing.T) {
	piServer, agents, messages, _, mu := newChatTestEnv(t)
	mux, _ := newAgentsTestEnv(t, piServer)
	seedManifest(t, mux)
	h := map[string]string{"X-Qtcloud-Tenant": "example-tenant"}
	if rec := serveWith(t, mux, http.MethodPost, "/projects", testAdminToken, h, `{"name":"demo","categories":["journal"]}`); rec.Code != http.StatusCreated {
		t.Fatalf("seed project = %d, body=%s", rec.Code, rec.Body.String())
	}
	if rec := serveWith(t, mux, http.MethodPut, "/projects/demo/categories/journal/resources/note.md", testAdminToken, h, "# 入口\n\n原文"); rec.Code != http.StatusOK {
		t.Fatalf("PUT resource = %d %s", rec.Code, rec.Body.String())
	}

	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/chat", "", h, ""), http.StatusUnauthorized, "unauthorized")
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/chat", testAdminToken, nil, ""), http.StatusBadRequest, "tenant_required")

	tokenRec := serveWith(t, mux, http.MethodPost, "/projects/demo/tokens", testAdminToken, h, "")
	if tokenRec.Code != http.StatusCreated {
		t.Fatalf("POST tokens = %d, body=%s", tokenRec.Code, tokenRec.Body.String())
	}
	var issued struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(tokenRec.Body.Bytes(), &issued)
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/chat", issued.Token, h, ""), http.StatusForbidden, "forbidden")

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
	if len(*messages) != 1 || (*messages)[0] != "你好" {
		t.Fatalf("messages = %#v", *messages)
	}
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/chat/"+created.ID+"/messages", testAdminToken, h, `{"message":""}`), http.StatusBadRequest, "invalid_request")
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/chat/"+created.ID+"/messages", testAdminToken, h, `{"message":"看看缺失项目","project":"missing"}`), http.StatusNotFound, "not_found")

	historyRec := serveWith(t, mux, http.MethodGet, "/chat/"+created.ID+"/messages", testAdminToken, h, "")
	if historyRec.Code != http.StatusOK {
		t.Fatalf("GET messages = %d %s", historyRec.Code, historyRec.Body.String())
	}
	var history struct {
		Messages []ChatMessage `json:"messages"`
	}
	_ = json.Unmarshal(historyRec.Body.Bytes(), &history)
	if len(history.Messages) != 2 || history.Messages[0].Role != "user" || history.Messages[0].Content != "你好" || history.Messages[1].Role != "assistant" || history.Messages[1].Content != "ok" {
		t.Fatalf("history = %+v", history.Messages)
	}

	ctxRec := serveWith(t, mux, http.MethodPost, "/chat/"+created.ID+"/messages", testAdminToken, h, `{"message":"看看项目","project":"demo"}`)
	if ctxRec.Code != http.StatusOK {
		t.Fatalf("POST messages with project = %d %q", ctxRec.Code, ctxRec.Body.String())
	}
	if len(*messages) != 2 || !strings.Contains((*messages)[1], "projects/demo/categories/journal/resources/note.md") || !strings.Contains((*messages)[1], "看看项目") || strings.Contains((*messages)[1], "原文") {
		t.Fatalf("injected messages = %#v", *messages)
	}

	mu.Lock()
	agentFiles := agents["sbx-1"]
	if got := agentFiles["projects/demo/categories/journal/resources/note.md"]; got != "# 入口\n\n原文" {
		mu.Unlock()
		t.Fatalf("seeded note.md = %q", got)
	}
	agentFiles["projects/demo/categories/journal/resources/note.md"] = "改过的内容"
	agentFiles["projects/demo/categories/journal/resources/new.md"] = "新增内容"
	mu.Unlock()

	changesRec := serveWith(t, mux, http.MethodGet, "/chat/"+created.ID+"/workspace/changes?project=demo", testAdminToken, h, "")
	if changesRec.Code != http.StatusOK {
		t.Fatalf("GET changes = %d %s", changesRec.Code, changesRec.Body.String())
	}
	var changesResp struct {
		Project string            `json:"project"`
		Changes []WorkspaceChange `json:"changes"`
	}
	_ = json.Unmarshal(changesRec.Body.Bytes(), &changesResp)
	if changesResp.Project != "demo" || len(changesResp.Changes) != 2 {
		t.Fatalf("changes = %+v", changesResp)
	}
	actions := map[string]string{}
	for _, change := range changesResp.Changes {
		actions[change.Resource] = change.Action
	}
	if actions["note.md"] != "update" || actions["new.md"] != "create" {
		t.Fatalf("actions = %#v", actions)
	}

	applyRec := serveWith(t, mux, http.MethodPost, "/chat/"+created.ID+"/workspace/apply", testAdminToken, h, `{"project":"demo"}`)
	if applyRec.Code != http.StatusOK {
		t.Fatalf("POST apply = %d %s", applyRec.Code, applyRec.Body.String())
	}
	if rec := serveWith(t, mux, http.MethodGet, "/projects/demo/categories/journal/resources/note.md?raw=1", testAdminToken, h, ""); rec.Code != http.StatusOK || rec.Body.String() != "改过的内容" {
		t.Fatalf("note.md after apply = %d %q", rec.Code, rec.Body.String())
	}
	if rec := serveWith(t, mux, http.MethodGet, "/projects/demo/categories/journal/resources/new.md?raw=1", testAdminToken, h, ""); rec.Code != http.StatusOK || rec.Body.String() != "新增内容" {
		t.Fatalf("new.md after apply = %d %q", rec.Code, rec.Body.String())
	}

	if rec := serveWith(t, mux, http.MethodDelete, "/chat/"+created.ID, testAdminToken, h, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE /chat/{id} = %d %s", rec.Code, rec.Body.String())
	}
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/chat/"+created.ID, testAdminToken, h, ""), http.StatusNotFound, "not_found")
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/chat/"+created.ID+"/messages", testAdminToken, h, ""), http.StatusNotFound, "not_found")
	if _, ok := agents["sbx-1"]; ok {
		t.Fatal("DELETE /chat/{id} 未释放上游 Agent")
	}
}

func TestChatRecreatesExpiredAgent(t *testing.T) {
	piServer, agents, messages, _, mu := newChatTestEnv(t)
	mux, _ := newAgentsTestEnv(t, piServer)
	seedManifest(t, mux)
	h := map[string]string{"X-Qtcloud-Tenant": "example-tenant"}

	createRec := serveWith(t, mux, http.MethodPost, "/chat", testAdminToken, h, "")
	if createRec.Code != http.StatusCreated {
		t.Fatalf("POST /chat = %d, body=%s", createRec.Code, createRec.Body.String())
	}
	var created Conversation
	_ = json.Unmarshal(createRec.Body.Bytes(), &created)

	mu.Lock()
	delete(agents, "sbx-1")
	mu.Unlock()

	msgRec := serveWith(t, mux, http.MethodPost, "/chat/"+created.ID+"/messages", testAdminToken, h, `{"message":"重试"}`)
	if msgRec.Code != http.StatusOK || !strings.Contains(msgRec.Body.String(), "event: token") {
		t.Fatalf("POST messages after expiry = %d %q", msgRec.Code, msgRec.Body.String())
	}
	if len(*messages) != 1 || (*messages)[0] != "重试" {
		t.Fatalf("messages after recreate = %#v", *messages)
	}
	mu.Lock()
	_, ok := agents["sbx-2"]
	mu.Unlock()
	if !ok {
		t.Fatal("对话 Agent 过期后未重建")
	}
}

func TestChatUnavailableWithoutPiConfig(t *testing.T) {
	mux, _ := newAgentsTestEnv(t, nil)
	seedManifest(t, mux)
	h := map[string]string{"X-Qtcloud-Tenant": "example-tenant"}
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/chat", testAdminToken, h, ""), http.StatusServiceUnavailable, "service_unavailable")
}

func TestChatWorkspaceOperation(t *testing.T) {
	piServer, agents, messages, _, mu := newChatTestEnv(t)
	workServer, fake := newFakeWork(t)
	fake.seedWorkspace("daily", "日常整理", "每天的工作区")
	fake.seedArtifact("daily", "journal", "report.md", "# 报告\n\n原文")
	fake.seedArtifact("daily", "journal", "log.md", "日志")

	mux, _ := newAgentsTestEnvWithWork(t, piServer, workServer.URL)
	seedManifest(t, mux)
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
	if len(*messages) != 1 {
		t.Fatalf("messages = %#v", *messages)
	}
	got := (*messages)[0]
	for _, want := range []string{"[工作区资料]", "日常整理", "daily", "workspaces/daily/categories/journal/artifacts/report.md", "总结一下"} {
		if !strings.Contains(got, want) {
			t.Errorf("注入消息缺少 %q: %s", want, got)
		}
	}
	if strings.Contains(got, "# 报告") {
		t.Fatalf("注入消息不应包含产物正文: %s", got)
	}

	// 产物已同步到 Agent 沙箱
	mu.Lock()
	if v := agents["sbx-1"]["workspaces/daily/categories/journal/artifacts/report.md"]; v != "# 报告\n\n原文" {
		mu.Unlock()
		t.Fatalf("同步到沙箱的 report.md = %q", v)
	}
	agents["sbx-1"]["workspaces/daily/categories/journal/artifacts/report.md"] = "改过的内容"
	agents["sbx-1"]["workspaces/daily/categories/journal/artifacts/new.md"] = "新增内容"
	mu.Unlock()

	historyRec := serveWith(t, mux, http.MethodGet, "/chat/"+created.ID+"/messages", testAdminToken, h, "")
	var history struct {
		Messages []ChatMessage `json:"messages"`
	}
	_ = json.Unmarshal(historyRec.Body.Bytes(), &history)
	if len(history.Messages) == 0 || history.Messages[0].Workspace != "daily" {
		t.Fatalf("history = %+v", history.Messages)
	}

	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/chat/"+created.ID+"/workspace/changes", testAdminToken, h, ""), http.StatusBadRequest, "invalid_request")
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/chat/"+created.ID+"/workspace/changes?workspace=daily&project=demo", testAdminToken, h, ""), http.StatusBadRequest, "invalid_request")

	changesRec := serveWith(t, mux, http.MethodGet, "/chat/"+created.ID+"/workspace/changes?workspace=daily", testAdminToken, h, "")
	if changesRec.Code != http.StatusOK {
		t.Fatalf("GET workspace changes = %d %s", changesRec.Code, changesRec.Body.String())
	}
	if changesRec.Header().Get("Deprecation") != "" {
		t.Fatalf("workspace 变更不应带弃用头")
	}
	var changesResp struct {
		Workspace string            `json:"workspace"`
		Changes   []WorkspaceChange `json:"changes"`
	}
	_ = json.Unmarshal(changesRec.Body.Bytes(), &changesResp)
	if changesResp.Workspace != "daily" || len(changesResp.Changes) != 2 {
		t.Fatalf("changes = %+v", changesResp)
	}
	actions := map[string]string{}
	for _, change := range changesResp.Changes {
		actions[change.Resource] = change.Action
	}
	if actions["report.md"] != "update" || actions["new.md"] != "create" {
		t.Fatalf("actions = %#v", actions)
	}

	applyRec := serveWith(t, mux, http.MethodPost, "/chat/"+created.ID+"/workspace/apply", testAdminToken, h, `{"workspace":"daily"}`)
	if applyRec.Code != http.StatusOK {
		t.Fatalf("POST workspace apply = %d %s", applyRec.Code, applyRec.Body.String())
	}
	if !strings.Contains(applyRec.Body.String(), `"applied":2`) {
		t.Fatalf("apply 响应 = %s", applyRec.Body.String())
	}
	for name, want := range map[string]string{"report.md": "改过的内容", "new.md": "新增内容"} {
		req, _ := http.NewRequest(http.MethodGet, workServer.URL+"/workspaces/daily/categories/journal/artifacts/"+name, nil)
		req.Header.Set("X-Qtcloud-Work-Token", testWorkToken)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("读取 work 产物 %s: %v", name, err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if string(body) != want {
			t.Fatalf("work 产物 %s = %q, want %q", name, string(body), want)
		}
	}

	// 写回后无剩余变更
	afterRec := serveWith(t, mux, http.MethodGet, "/chat/"+created.ID+"/workspace/changes?workspace=daily", testAdminToken, h, "")
	var afterResp struct {
		Changes []WorkspaceChange `json:"changes"`
	}
	_ = json.Unmarshal(afterRec.Body.Bytes(), &afterResp)
	if len(afterResp.Changes) != 0 {
		t.Fatalf("apply 后仍有变更 = %+v", afterResp.Changes)
	}

	// 未配置 qtcloud-work 时带 workspace 回 503
	plainMux, _ := newAgentsTestEnvNoWork(t, piServer)
	seedManifest(t, plainMux)
	plainCreate := serveWith(t, plainMux, http.MethodPost, "/chat", testAdminToken, h, "")
	var plainConv Conversation
	_ = json.Unmarshal(plainCreate.Body.Bytes(), &plainConv)
	assertErrorCode(t, serveWith(t, plainMux, http.MethodPost, "/chat/"+plainConv.ID+"/messages", testAdminToken, h, `{"message":"x","workspace":"daily"}`), http.StatusServiceUnavailable, "service_unavailable")
}
