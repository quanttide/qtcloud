package handler

// 测试用的 qtcloud-work provider 假实现：按新工作区 API（workspaces → categories → artifacts）
// 在内存里保存工作区与产物，供 handler 测试注入 workprovider.Client。

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

const testWorkToken = "test-work-token"

type fakeWork struct {
	mu         sync.Mutex
	workspaces map[string]fakeWorkspace
	artifacts  map[string]fakeArtifact
}

type fakeWorkspace struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type fakeArtifact struct {
	Content   []byte
	UpdatedAt time.Time
}

func newFakeWork(t *testing.T) (*httptest.Server, *fakeWork) {
	t.Helper()
	fw := &fakeWork{
		workspaces: map[string]fakeWorkspace{},
		artifacts:  map[string]fakeArtifact{},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /workspaces", fw.listWorkspaces)
	mux.HandleFunc("POST /workspaces", fw.createWorkspace)
	mux.HandleFunc("GET /workspaces/{workspace}", fw.getWorkspace)
	mux.HandleFunc("PATCH /workspaces/{workspace}", fw.patchWorkspace)
	mux.HandleFunc("DELETE /workspaces/{workspace}", fw.deleteWorkspace)
	mux.HandleFunc("GET /workspaces/{workspace}/categories", fw.listCategories)
	mux.HandleFunc("GET /workspaces/{workspace}/categories/{category}/artifacts", fw.listArtifacts)
	mux.HandleFunc("GET /workspaces/{workspace}/categories/{category}/artifacts/{artifact}", fw.getArtifact)
	mux.HandleFunc("PUT /workspaces/{workspace}/categories/{category}/artifacts/{artifact}", fw.putArtifact)
	mux.HandleFunc("DELETE /workspaces/{workspace}/categories/{category}/artifacts/{artifact}", fw.deleteArtifact)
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

func (fw *fakeWork) seedWorkspace(name, title, description string) {
	fw.mu.Lock()
	defer fw.mu.Unlock()
	now := time.Now().UTC().Format(time.RFC3339)
	fw.workspaces[name] = fakeWorkspace{
		ID:          "ws-" + name,
		Name:        name,
		Title:       title,
		Description: description,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func (fw *fakeWork) seedArtifact(workspace, category, artifact, content string) {
	fw.mu.Lock()
	defer fw.mu.Unlock()
	fw.artifacts[workspace+"/"+category+"/"+artifact] = fakeArtifact{
		Content:   []byte(content),
		UpdatedAt: time.Now().UTC(),
	}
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

func (fw *fakeWork) listWorkspaces(w http.ResponseWriter, _ *http.Request) {
	fw.mu.Lock()
	defer fw.mu.Unlock()
	names := make([]string, 0, len(fw.workspaces))
	for name := range fw.workspaces {
		names = append(names, name)
	}
	sort.Strings(names)
	list := make([]fakeWorkspace, 0, len(names))
	for _, name := range names {
		list = append(list, fw.workspaces[name])
	}
	writeFakeWorkJSON(w, http.StatusOK, map[string]any{"workspaces": list})
}

func (fw *fakeWork) createWorkspace(w http.ResponseWriter, r *http.Request) {
	var req fakeWorkspace
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeFakeWorkError(w, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}
	fw.mu.Lock()
	defer fw.mu.Unlock()
	if _, ok := fw.workspaces[req.Name]; ok {
		writeFakeWorkError(w, http.StatusConflict, "conflict", "工作区已存在")
		return
	}
	now := time.Now().UTC().Format(time.RFC3339)
	ws := fakeWorkspace{ID: "ws-" + req.Name, Name: req.Name, Title: req.Title, Description: req.Description, CreatedAt: now, UpdatedAt: now}
	fw.workspaces[req.Name] = ws
	writeFakeWorkJSON(w, http.StatusCreated, ws)
}

func (fw *fakeWork) getWorkspace(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("workspace")
	fw.mu.Lock()
	defer fw.mu.Unlock()
	ws, ok := fw.workspaces[name]
	if !ok {
		writeFakeWorkError(w, http.StatusNotFound, "not_found", "工作区不存在")
		return
	}
	writeFakeWorkJSON(w, http.StatusOK, ws)
}

func (fw *fakeWork) patchWorkspace(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("workspace")
	var req struct {
		Name        *string `json:"name"`
		Title       *string `json:"title"`
		Description *string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeFakeWorkError(w, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}
	fw.mu.Lock()
	defer fw.mu.Unlock()
	ws, ok := fw.workspaces[name]
	if !ok {
		writeFakeWorkError(w, http.StatusNotFound, "not_found", "工作区不存在")
		return
	}
	if req.Title != nil {
		ws.Title = *req.Title
	}
	if req.Description != nil {
		ws.Description = *req.Description
	}
	ws.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	fw.workspaces[name] = ws
	writeFakeWorkJSON(w, http.StatusOK, ws)
}

func (fw *fakeWork) deleteWorkspace(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("workspace")
	fw.mu.Lock()
	defer fw.mu.Unlock()
	if _, ok := fw.workspaces[name]; !ok {
		writeFakeWorkError(w, http.StatusNotFound, "not_found", "工作区不存在")
		return
	}
	delete(fw.workspaces, name)
	prefix := name + "/"
	for key := range fw.artifacts {
		if strings.HasPrefix(key, prefix) {
			delete(fw.artifacts, key)
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func (fw *fakeWork) listCategories(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("workspace")
	fw.mu.Lock()
	defer fw.mu.Unlock()
	if _, ok := fw.workspaces[name]; !ok {
		writeFakeWorkError(w, http.StatusNotFound, "not_found", "工作区不存在")
		return
	}
	prefix := name + "/"
	seen := map[string]bool{}
	for key := range fw.artifacts {
		if !strings.HasPrefix(key, prefix) {
			continue
		}
		rest := strings.TrimPrefix(key, prefix)
		parts := strings.Split(rest, "/")
		if len(parts) >= 2 && parts[0] != "" {
			seen[parts[0]] = true
		}
	}
	cats := make([]string, 0, len(seen))
	for cat := range seen {
		cats = append(cats, cat)
	}
	sort.Strings(cats)
	out := make([]map[string]string, 0, len(cats))
	for _, cat := range cats {
		out = append(out, map[string]string{"name": cat})
	}
	writeFakeWorkJSON(w, http.StatusOK, map[string]any{"categories": out})
}

func (fw *fakeWork) listArtifacts(w http.ResponseWriter, r *http.Request) {
	workspace := r.PathValue("workspace")
	category := r.PathValue("category")
	fw.mu.Lock()
	defer fw.mu.Unlock()
	if _, ok := fw.workspaces[workspace]; !ok {
		writeFakeWorkError(w, http.StatusNotFound, "not_found", "工作区不存在")
		return
	}
	prefix := workspace + "/" + category + "/"
	names := make([]string, 0)
	for key := range fw.artifacts {
		if strings.HasPrefix(key, prefix) {
			names = append(names, strings.TrimPrefix(key, prefix))
		}
	}
	sort.Strings(names)
	out := make([]map[string]any, 0, len(names))
	for _, name := range names {
		item := fw.artifacts[prefix+name]
		sum := md5.Sum(item.Content)
		out = append(out, map[string]any{
			"name":       name,
			"size":       len(item.Content),
			"etag":       strings.ToUpper(hex.EncodeToString(sum[:])),
			"updated_at": item.UpdatedAt.UTC().Format(time.RFC3339),
		})
	}
	writeFakeWorkJSON(w, http.StatusOK, map[string]any{"artifacts": out})
}

func (fw *fakeWork) getArtifact(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("workspace") + "/" + r.PathValue("category") + "/" + r.PathValue("artifact")
	fw.mu.Lock()
	item, ok := fw.artifacts[key]
	fw.mu.Unlock()
	if !ok {
		writeFakeWorkError(w, http.StatusNotFound, "not_found", "产物不存在")
		return
	}
	sum := md5.Sum(item.Content)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("ETag", `"`+strings.ToUpper(hex.EncodeToString(sum[:]))+`"`)
	w.Header().Set("Last-Modified", item.UpdatedAt.UTC().Format(http.TimeFormat))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(item.Content)
}

func (fw *fakeWork) putArtifact(w http.ResponseWriter, r *http.Request) {
	workspace := r.PathValue("workspace")
	category := r.PathValue("category")
	artifact := r.PathValue("artifact")
	key := workspace + "/" + category + "/" + artifact
	body, _ := io.ReadAll(r.Body)
	fw.mu.Lock()
	defer fw.mu.Unlock()
	if _, ok := fw.workspaces[workspace]; !ok {
		writeFakeWorkError(w, http.StatusNotFound, "not_found", "工作区不存在")
		return
	}
	if ifMatch := strings.TrimSpace(r.Header.Get("If-Match")); ifMatch != "" {
		current, ok := fw.artifacts[key]
		if !ok {
			writeFakeWorkError(w, http.StatusConflict, "etag_mismatch", "If-Match 与当前产物 ETag 不符")
			return
		}
		sum := md5.Sum(current.Content)
		if strings.ToUpper(strings.Trim(ifMatch, `"`)) != strings.ToUpper(hex.EncodeToString(sum[:])) {
			writeFakeWorkError(w, http.StatusConflict, "etag_mismatch", "If-Match 与当前产物 ETag 不符")
			return
		}
	}
	item := fakeArtifact{Content: body, UpdatedAt: time.Now().UTC()}
	fw.artifacts[key] = item
	sum := md5.Sum(body)
	writeFakeWorkJSON(w, http.StatusOK, map[string]any{
		"name":       artifact,
		"size":       len(body),
		"etag":       strings.ToUpper(hex.EncodeToString(sum[:])),
		"updated_at": item.UpdatedAt.Format(time.RFC3339),
	})
}

func (fw *fakeWork) deleteArtifact(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("workspace") + "/" + r.PathValue("category") + "/" + r.PathValue("artifact")
	fw.mu.Lock()
	delete(fw.artifacts, key)
	fw.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}
