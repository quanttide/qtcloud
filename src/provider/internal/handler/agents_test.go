package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-provider/internal/auth"
	"github.com/quanttide/qtcloud-provider/internal/pi"
	"github.com/quanttide/qtcloud-provider/internal/store"
)

func newAgentsTestEnv(t *testing.T, piServer *httptest.Server) (*http.ServeMux, store.Store) {
	t.Helper()
	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	tenants := auth.NewTenants(st)
	tokens := auth.NewTokens(st)
	audit := auth.NewAuditLogger(st)
	authenticator := NewAuth(testAdminToken, nil, tenants, tokens)

	var piClient *pi.Client
	if piServer != nil {
		piClient = pi.NewClient(pi.Config{BaseURL: piServer.URL, RequestTimeout: 5 * time.Second})
	}
	mux := http.NewServeMux()
	NewMetadata(st, "qtcloud-provider", authenticator, audit).Register(mux)
	NewProjects(st, authenticator, audit).Register(mux)
	NewAgents(st, authenticator, audit, piClient).Register(mux)
	return mux, st
}

func TestAgentEndpointsProxyPi(t *testing.T) {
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
			id := "sbx-1"
			if nextID > 1 {
				id = "sbx-2"
			}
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
	defer piServer.Close()

	mux, _ := newAgentsTestEnv(t, piServer)
	seedManifest(t, mux)
	h := map[string]string{"X-Qtcloud-Tenant": "example-tenant"}
	if rec := serveWith(t, mux, http.MethodPost, "/projects", testAdminToken, h, `{"name":"demo","categories":["journal"]}`); rec.Code != http.StatusCreated {
		t.Fatalf("seed project = %d, body=%s", rec.Code, rec.Body.String())
	}

	// 未配置/未授权场景由另一测试覆盖；这里走完整业务闭环。
	createRec := serveWith(t, mux, http.MethodPost, "/projects/demo/agents", testAdminToken, h, "")
	if createRec.Code != http.StatusCreated {
		t.Fatalf("POST agents = %d, body=%s", createRec.Code, createRec.Body.String())
	}
	var created struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(createRec.Body.Bytes(), &created)
	if created.ID != "sbx-1" {
		t.Fatalf("created = %+v", created)
	}

	// 越项目访问回 403；未登录回 401
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/projects/demo/agents", "", h, ""), http.StatusUnauthorized, "unauthorized")
	if rec := serveWith(t, mux, http.MethodPost, "/projects/other/agents", testAdminToken, h, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("missing project = %d", rec.Code)
	}

	// SSE 消息透传
	msgRec := serveWith(t, mux, http.MethodPost, "/projects/demo/agents/"+created.ID+"/messages", testAdminToken, h, `{"message":"你好"}`)
	if msgRec.Code != http.StatusOK || !strings.Contains(msgRec.Body.String(), "event: token") {
		t.Fatalf("POST messages = %d %q", msgRec.Code, msgRec.Body.String())
	}
	if ct := msgRec.Header().Get("Content-Type"); !strings.Contains(ct, "text/event-stream") {
		t.Fatalf("Content-Type = %q", ct)
	}
	if len(messages) != 1 || messages[0] != "你好" {
		t.Fatalf("messages = %#v", messages)
	}
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/projects/demo/agents/"+created.ID+"/messages", testAdminToken, h, `{"message":""}`), http.StatusBadRequest, "invalid_request")

	// 项目有资源后自动注入项目资料上下文；资源未变化时不重复注入
	putResource := serveWith(t, mux, http.MethodPut, "/projects/demo/categories/journal/resources/note.md", testAdminToken, h, "# 入口\n\n这是项目入口文档。")
	if putResource.Code != http.StatusOK {
		t.Fatalf("PUT resource = %d %s", putResource.Code, putResource.Body.String())
	}
	ctxRec := serveWith(t, mux, http.MethodPost, "/projects/demo/agents/"+created.ID+"/messages", testAdminToken, h, `{"message":"资源里有什么"}`)
	if ctxRec.Code != http.StatusOK {
		t.Fatalf("POST messages with context = %d %q", ctxRec.Code, ctxRec.Body.String())
	}
	if len(messages) != 2 || !strings.Contains(messages[1], "projects/demo/categories/journal/resources/note.md") || !strings.Contains(messages[1], "资源里有什么") || strings.Contains(messages[1], "这是项目入口文档") {
		t.Fatalf("injected messages = %#v", messages)
	}
	repeatRec := serveWith(t, mux, http.MethodPost, "/projects/demo/agents/"+created.ID+"/messages", testAdminToken, h, `{"message":"再问一次"}`)
	if repeatRec.Code != http.StatusOK {
		t.Fatalf("POST messages repeat = %d %q", repeatRec.Code, repeatRec.Body.String())
	}
	if len(messages) != 3 || messages[2] != "再问一次" {
		t.Fatalf("messages after repeat = %#v", messages)
	}
	if rec := serveWith(t, mux, http.MethodPut, "/projects/demo/categories/journal/resources/note.md", testAdminToken, h, "更新后的内容"); rec.Code != http.StatusOK {
		t.Fatalf("PUT resource update = %d %s", rec.Code, rec.Body.String())
	}
	updatedRec := serveWith(t, mux, http.MethodPost, "/projects/demo/agents/"+created.ID+"/messages", testAdminToken, h, `{"message":"现在呢"}`)
	if updatedRec.Code != http.StatusOK {
		t.Fatalf("POST messages updated = %d %q", updatedRec.Code, updatedRec.Body.String())
	}
	if len(messages) != 4 || !strings.Contains(messages[3], "projects/demo/categories/journal/resources/note.md") {
		t.Fatalf("messages after update = %#v", messages)
	}
	if got := agents["sbx-1"]["projects/demo/categories/journal/resources/note.md"]; got != "更新后的内容" {
		t.Fatalf("workspace note.md after update = %q", got)
	}

	// 文件写入/读取/删除
	putFile := serveWith(t, mux, http.MethodPut, "/projects/demo/agents/"+created.ID+"/files?path=docs/notes.md", testAdminToken, h, "hello pi")
	if putFile.Code != http.StatusNoContent {
		t.Fatalf("PUT file = %d %s", putFile.Code, putFile.Body.String())
	}
	getFile := serveWith(t, mux, http.MethodGet, "/projects/demo/agents/"+created.ID+"/files?path=docs/notes.md", testAdminToken, h, "")
	if getFile.Code != http.StatusOK || getFile.Body.String() != "hello pi" {
		t.Fatalf("GET file = %d %q", getFile.Code, getFile.Body.String())
	}
	if rec := serveWith(t, mux, http.MethodDelete, "/projects/demo/agents/"+created.ID+"/files?path=docs/notes.md", testAdminToken, h, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE file = %d", rec.Code)
	}

	// 删除 Agent 后再访问回 404
	if rec := serveWith(t, mux, http.MethodDelete, "/projects/demo/agents/"+created.ID, testAdminToken, h, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE agent = %d %s", rec.Code, rec.Body.String())
	}
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/projects/demo/agents/"+created.ID+"/messages", testAdminToken, h, `{"message":"hi"}`), http.StatusNotFound, "not_found")

	// 租户级 Agent：不绑定项目，按租户鉴权
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/agents", "", h, ""), http.StatusUnauthorized, "unauthorized")
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/agents", testAdminToken, nil, ""), http.StatusBadRequest, "tenant_required")
	tenantRec := serveWith(t, mux, http.MethodPost, "/agents", testAdminToken, h, "")
	if tenantRec.Code != http.StatusCreated {
		t.Fatalf("POST /agents = %d, body=%s", tenantRec.Code, tenantRec.Body.String())
	}
	var tenantCreated struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(tenantRec.Body.Bytes(), &tenantCreated)
	if tenantCreated.ID == "" {
		t.Fatalf("tenant agent id empty: %s", tenantRec.Body.String())
	}

	// 项目级 agent 凭据不能访问租户级 Agent
	tokenRec := serveWith(t, mux, http.MethodPost, "/projects/demo/tokens", testAdminToken, h, "")
	if tokenRec.Code != http.StatusCreated {
		t.Fatalf("POST tokens = %d, body=%s", tokenRec.Code, tokenRec.Body.String())
	}
	var issued struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(tokenRec.Body.Bytes(), &issued)
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/agents", issued.Token, h, ""), http.StatusForbidden, "forbidden")

	tenantMsg := serveWith(t, mux, http.MethodPost, "/agents/"+tenantCreated.ID+"/messages", testAdminToken, h, `{"message":"办公"}`)
	if tenantMsg.Code != http.StatusOK || !strings.Contains(tenantMsg.Body.String(), "event: token") {
		t.Fatalf("POST /agents/{id}/messages = %d %q", tenantMsg.Code, tenantMsg.Body.String())
	}
	if len(messages) != 5 || messages[4] != "办公" {
		t.Fatalf("tenant plain message = %#v", messages)
	}
	tenantCtxMsg := serveWith(t, mux, http.MethodPost, "/agents/"+tenantCreated.ID+"/messages", testAdminToken, h, `{"message":"看看项目","project":"demo"}`)
	if tenantCtxMsg.Code != http.StatusOK {
		t.Fatalf("POST /agents/{id}/messages with project = %d %q", tenantCtxMsg.Code, tenantCtxMsg.Body.String())
	}
	if len(messages) != 6 || !strings.Contains(messages[5], "note.md") || !strings.Contains(messages[5], "看看项目") {
		t.Fatalf("tenant context message = %#v", messages)
	}
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/agents/"+tenantCreated.ID+"/messages", testAdminToken, h, `{"message":"看看缺失项目","project":"missing"}`), http.StatusNotFound, "not_found")
	if rec := serveWith(t, mux, http.MethodPut, "/agents/"+tenantCreated.ID+"/files?path=notes/a.md", testAdminToken, h, "office"); rec.Code != http.StatusNoContent {
		t.Fatalf("PUT tenant file = %d %s", rec.Code, rec.Body.String())
	}
	if rec := serveWith(t, mux, http.MethodGet, "/agents/"+tenantCreated.ID+"/files?path=notes/a.md", testAdminToken, h, ""); rec.Code != http.StatusOK || rec.Body.String() != "office" {
		t.Fatalf("GET tenant file = %d %q", rec.Code, rec.Body.String())
	}
	if rec := serveWith(t, mux, http.MethodDelete, "/agents/"+tenantCreated.ID, testAdminToken, h, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE tenant agent = %d %s", rec.Code, rec.Body.String())
	}
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/agents/"+tenantCreated.ID+"/messages", testAdminToken, h, `{"message":"hi"}`), http.StatusNotFound, "not_found")
}

func TestAgentsUnavailableWithoutPiConfig(t *testing.T) {
	mux, _ := newAgentsTestEnv(t, nil)
	seedManifest(t, mux)
	h := map[string]string{"X-Qtcloud-Tenant": "example-tenant"}
	_ = serveWith(t, mux, http.MethodPost, "/projects", testAdminToken, h, `{"name":"demo","categories":["journal"]}`)
	rec := serveWith(t, mux, http.MethodPost, "/projects/demo/agents", testAdminToken, h, "")
	assertErrorCode(t, rec, http.StatusServiceUnavailable, "service_unavailable")

	// 路径校验
	if validWorkspacePath("../escape") || validWorkspacePath("/abs") || validWorkspacePath("a//b") {
		t.Error("validWorkspacePath 应拒绝越界与空段")
	}

}

func TestAgentWorkspaceChangesAndApply(t *testing.T) {
	var (
		mu     sync.Mutex
		agents = map[string]map[string]string{}
	)
	piServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		path := r.URL.Path
		switch {
		case path == "/agents" && r.Method == http.MethodPost:
			agents["sbx-ws"] = map[string]string{}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "sbx-ws"})
		case strings.HasSuffix(path, "/messages") && r.Method == http.MethodPost:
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
		default:
			http.NotFound(w, r)
		}
	}))
	defer piServer.Close()

	mux, _ := newAgentsTestEnv(t, piServer)
	seedManifest(t, mux)
	h := map[string]string{"X-Qtcloud-Tenant": "example-tenant"}
	if rec := serveWith(t, mux, http.MethodPost, "/projects", testAdminToken, h, `{"name":"demo","categories":["journal"]}`); rec.Code != http.StatusCreated {
		t.Fatalf("seed project = %d, body=%s", rec.Code, rec.Body.String())
	}
	for name, content := range map[string]string{"note.md": "# 入口\n\n原文", "old.md": "旧资源"} {
		if rec := serveWith(t, mux, http.MethodPut, "/projects/demo/categories/journal/resources/"+name, testAdminToken, h, content); rec.Code != http.StatusOK {
			t.Fatalf("PUT resource %s = %d %s", name, rec.Code, rec.Body.String())
		}
	}
	createRec := serveWith(t, mux, http.MethodPost, "/agents", testAdminToken, h, "")
	if createRec.Code != http.StatusCreated {
		t.Fatalf("POST /agents = %d, body=%s", createRec.Code, createRec.Body.String())
	}
	var created struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(createRec.Body.Bytes(), &created)
	agentID := created.ID
	if agentID != "sbx-ws" {
		t.Fatalf("created = %+v", created)
	}

	// 发送带项目的消息后，项目资源被同步到 Agent 工作区
	msgRec := serveWith(t, mux, http.MethodPost, "/agents/"+agentID+"/messages", testAdminToken, h, `{"message":"整理项目资料","project":"demo"}`)
	if msgRec.Code != http.StatusOK {
		t.Fatalf("POST message = %d %q", msgRec.Code, msgRec.Body.String())
	}
	if got := agents[agentID]["projects/demo/categories/journal/resources/note.md"]; got != "# 入口\n\n原文" {
		t.Fatalf("seeded note.md = %q", got)
	}
	if got := agents[agentID]["projects/demo/categories/journal/resources/old.md"]; got != "旧资源" {
		t.Fatalf("seeded old.md = %q", got)
	}

	// 模拟 Agent 在工作区修改、新增与删除资源文件
	if rec := serveWith(t, mux, http.MethodPut, "/agents/"+agentID+"/files?path=projects/demo/categories/journal/resources/note.md", testAdminToken, h, "改过的内容"); rec.Code != http.StatusNoContent {
		t.Fatalf("PUT workspace note = %d %s", rec.Code, rec.Body.String())
	}
	if rec := serveWith(t, mux, http.MethodPut, "/agents/"+agentID+"/files?path=projects/demo/categories/journal/resources/new.md", testAdminToken, h, "新增内容"); rec.Code != http.StatusNoContent {
		t.Fatalf("PUT workspace new = %d %s", rec.Code, rec.Body.String())
	}
	if rec := serveWith(t, mux, http.MethodDelete, "/agents/"+agentID+"/files?path=projects/demo/categories/journal/resources/old.md", testAdminToken, h, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE workspace old = %d %s", rec.Code, rec.Body.String())
	}

	changesRec := serveWith(t, mux, http.MethodGet, "/agents/"+agentID+"/workspace/changes?project=demo", testAdminToken, h, "")
	if changesRec.Code != http.StatusOK {
		t.Fatalf("GET changes = %d %s", changesRec.Code, changesRec.Body.String())
	}
	var changesResp struct {
		Project string            `json:"project"`
		Changes []WorkspaceChange `json:"changes"`
	}
	if err := json.Unmarshal(changesRec.Body.Bytes(), &changesResp); err != nil {
		t.Fatalf("decode changes: %v", err)
	}
	if changesResp.Project != "demo" || len(changesResp.Changes) != 3 {
		t.Fatalf("changes = %+v", changesResp)
	}
	actions := map[string]string{}
	for _, change := range changesResp.Changes {
		actions[change.Resource] = change.Action
	}
	if actions["note.md"] != "update" || actions["new.md"] != "create" || actions["old.md"] != "delete" {
		t.Fatalf("actions = %#v", actions)
	}

	applyRec := serveWith(t, mux, http.MethodPost, "/agents/"+agentID+"/workspace/apply", testAdminToken, h, `{"project":"demo"}`)
	if applyRec.Code != http.StatusOK {
		t.Fatalf("POST apply = %d %s", applyRec.Code, applyRec.Body.String())
	}
	if rec := serveWith(t, mux, http.MethodGet, "/projects/demo/categories/journal/resources/note.md?raw=1", testAdminToken, h, ""); rec.Code != http.StatusOK || rec.Body.String() != "改过的内容" {
		t.Fatalf("note.md after apply = %d %q", rec.Code, rec.Body.String())
	}
	if rec := serveWith(t, mux, http.MethodGet, "/projects/demo/categories/journal/resources/new.md?raw=1", testAdminToken, h, ""); rec.Code != http.StatusOK || rec.Body.String() != "新增内容" {
		t.Fatalf("new.md after apply = %d %q", rec.Code, rec.Body.String())
	}
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/projects/demo/categories/journal/resources/old.md?raw=1", testAdminToken, h, ""), http.StatusNotFound, "not_found")

	afterRec := serveWith(t, mux, http.MethodGet, "/agents/"+agentID+"/workspace/changes?project=demo", testAdminToken, h, "")
	if afterRec.Code != http.StatusOK {
		t.Fatalf("GET changes after apply = %d %s", afterRec.Code, afterRec.Body.String())
	}
	var afterResp struct {
		Changes []WorkspaceChange `json:"changes"`
	}
	_ = json.Unmarshal(afterRec.Body.Bytes(), &afterResp)
	if len(afterResp.Changes) != 0 {
		t.Fatalf("changes after apply = %+v", afterResp.Changes)
	}
}
