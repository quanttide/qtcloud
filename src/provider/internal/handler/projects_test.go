package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// 凭据与租户的三态：无口令 401、缺口令有租户头但缺租户头 400、齐了才 200。
func TestProjectsGuard(t *testing.T) {
	mux, st := newContentMux(t)
	seedContent(t, st)

	if rec := serveWith(t, mux, http.MethodGet, "/projects", "", tenantHeaders("quanttide-founder"), ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("无口令 = %d, want 401", rec.Code)
	}
	if rec := serveWith(t, mux, http.MethodGet, "/projects", testToken, nil, ""); rec.Code != http.StatusBadRequest {
		t.Errorf("缺租户头 = %d, want 400", rec.Code)
	}
	if rec := serveWith(t, mux, http.MethodGet, "/projects", testToken, tenantHeaders("Bad_Tenant"), ""); rec.Code != http.StatusBadRequest {
		t.Errorf("租户名非法 = %d, want 400", rec.Code)
	}

	rec := serveWith(t, mux, http.MethodGet, "/projects", testToken, tenantHeaders("quanttide-founder"), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("齐了 = %d, want 200 (body=%.160s)", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("X-Qtcloud-Auth-Mode"); got != "token-preview" {
		t.Errorf("X-Qtcloud-Auth-Mode = %q, want token-preview", got)
	}
	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "no-store") {
		t.Errorf("Cache-Control = %q, want private, no-store", cc)
	}
	var out struct {
		Tenant   string   `json:"tenant"`
		Projects []string `json:"projects"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("响应不是预期形状: %v / %s", err, rec.Body.String())
	}
	if out.Tenant != "quanttide-founder" {
		t.Errorf("tenant = %q", out.Tenant)
	}
	if strings.Join(out.Projects, ",") != "hermes,pi" {
		t.Errorf("projects = %v, want [hermes pi]", out.Projects)
	}
}

// 项目与类别详情：不带 withCounts 不数，带才算。
func TestProjectDetailCounts(t *testing.T) {
	mux, st := newContentMux(t)
	seedContent(t, st)
	h := tenantHeaders("quanttide-founder")

	rec := serveWith(t, mux, http.MethodGet, "/projects/hermes", testToken, h, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /projects/hermes = %d", rec.Code)
	}
	var proj Project
	if err := json.Unmarshal(rec.Body.Bytes(), &proj); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(proj.Categories) != 1 || proj.Categories[0].Name != "journal" {
		t.Fatalf("categories = %+v, want 一个 journal", proj.Categories)
	}
	if proj.Categories[0].Resources != nil {
		t.Errorf("不带 withCounts 不该给 resources: %v", *proj.Categories[0].Resources)
	}

	rec = serveWith(t, mux, http.MethodGet, "/projects/hermes?withCounts=1", testToken, h, "")
	if err := json.Unmarshal(rec.Body.Bytes(), &proj); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !proj.Counted {
		t.Errorf("counted 应为 true")
	}
	if proj.Categories[0].Resources == nil || *proj.Categories[0].Resources != 2 {
		t.Errorf("journal 资源数 = %v, want 2", proj.Categories[0].Resources)
	}
	if proj.Categories[0].UpdatedAt == "" {
		t.Errorf("带 withCounts 应有 updatedAt")
	}

	if rec := serveWith(t, mux, http.MethodGet, "/projects/nope", testToken, h, ""); rec.Code != http.StatusNotFound {
		t.Errorf("不存在的项目 = %d, want 404", rec.Code)
	}

	rec = serveWith(t, mux, http.MethodGet, "/projects/hermes/categories/journal?withCounts=1", testToken, h, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("类别详情 = %d", rec.Code)
	}
	var cat struct {
		Name      string `json:"name"`
		Resources *int   `json:"resources"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &cat); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if cat.Name != "journal" || cat.Resources == nil || *cat.Resources != 2 {
		t.Errorf("类别详情 = %+v", cat)
	}
	if rec := serveWith(t, mux, http.MethodGet, "/projects/hermes/categories/ghost", testToken, h, ""); rec.Code != http.StatusNotFound {
		t.Errorf("不存在的类别 = %d, want 404", rec.Code)
	}
}

// 资源列表：倒序游标翻页不重不漏，prefix 过滤生效，目录占位不算资源。
func TestResourcesListPaging(t *testing.T) {
	mux, st := newContentMux(t)
	seedContent(t, st)
	h := tenantHeaders("quanttide-founder")
	target := "/projects/hermes/categories/journal/resources"

	rec := serveWith(t, mux, http.MethodGet, target, testToken, h, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("列表 = %d (body=%.160s)", rec.Code, rec.Body.String())
	}
	var page struct {
		Resources  []Resource `json:"resources"`
		NextCursor string     `json:"nextCursor"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(page.Resources) != 2 {
		t.Fatalf("资源数 = %d, want 2", len(page.Resources))
	}
	if page.NextCursor != "" {
		t.Errorf("两页装得下不该有 nextCursor: %q", page.NextCursor)
	}
	// 元信息齐全，正文不内联
	for _, r := range page.Resources {
		if r.Name == "" || r.Size == 0 || r.UpdatedAt == "" {
			t.Errorf("资源元信息不齐: %+v", r)
		}
		if r.Content != nil {
			t.Errorf("列表不该内联正文: %s", r.Name)
		}
	}

	// limit=1 → 拿 nextCursor 取下一页，两页不重不漏
	rec = serveWith(t, mux, http.MethodGet, target+"?limit=1", testToken, h, "")
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(page.Resources) != 1 || page.NextCursor == "" {
		t.Fatalf("第一页 = %+v", page)
	}
	first := page.Resources[0].Name
	rec = serveWith(t, mux, http.MethodGet, target+"?limit=1&cursor="+page.NextCursor, testToken, h, "")
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(page.Resources) != 1 || page.Resources[0].Name == first {
		t.Errorf("第二页 = %+v（第一页 %s）", page.Resources, first)
	}

	// prefix 过滤
	rec = serveWith(t, mux, http.MethodGet, target+"?prefix=2026-12-17", testToken, h, "")
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(page.Resources) != 1 || page.Resources[0].Name != "2026-12-17.md" {
		t.Errorf("prefix 过滤 = %+v", page.Resources)
	}

	if rec := serveWith(t, mux, http.MethodGet, target+"?limit=0", testToken, h, ""); rec.Code != http.StatusBadRequest {
		t.Errorf("limit=0 = %d, want 400", rec.Code)
	}
	if rec := serveWith(t, mux, http.MethodGet, target+"?cursor=@@@", testToken, h, ""); rec.Code != http.StatusBadRequest {
		t.Errorf("坏游标 = %d, want 400", rec.Code)
	}
}

// 单条资源：缺省 JSON（含正文），?raw=1 或 Accept: text/markdown 回原文。
func TestGetResource(t *testing.T) {
	mux, st := newContentMux(t)
	seedContent(t, st)
	h := tenantHeaders("quanttide-founder")
	target := "/projects/hermes/categories/journal/resources/2026-12-17.md"

	rec := serveWith(t, mux, http.MethodGet, target, testToken, h, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET 资源 = %d (body=%.160s)", rec.Code, rec.Body.String())
	}
	var res Resource
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if res.Name != "2026-12-17.md" || res.Content == nil || !strings.Contains(*res.Content, "# 日志") {
		t.Errorf("资源 = %+v", res)
	}

	rec = serveWith(t, mux, http.MethodGet, target+"?raw=1", testToken, h, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("raw = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/markdown") {
		t.Errorf("raw Content-Type = %q", ct)
	}
	if rec.Body.String() != "# 日志\n" {
		t.Errorf("raw 正文 = %q", rec.Body.String())
	}

	rec = serveWith(t, mux, http.MethodGet, target, testToken,
		map[string]string{"X-Qtcloud-Tenant": "quanttide-founder", "Accept": "text/markdown"}, "")
	if rec.Body.String() != "# 日志\n" {
		t.Errorf("Accept: text/markdown 没走原样返回: %q", rec.Body.String())
	}

	if rec := serveWith(t, mux, http.MethodGet,
		"/projects/hermes/categories/journal/resources/ghost.md", testToken, h, ""); rec.Code != http.StatusNotFound {
		t.Errorf("不存在的资源 = %d, want 404", rec.Code)
	}
}
