package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-provider/internal/store"
)

func newMux(t *testing.T) (*http.ServeMux, store.Store) {
	t.Helper()
	mux, st, _ := newTestEnv(t, "")
	return mux, st
}

func serve(t *testing.T, mux *http.ServeMux, method, target, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	var headers map[string]string
	if body != "" {
		headers = map[string]string{"Content-Type": "application/json"}
	}
	return serveWith(t, mux, method, target, token, headers, body)
}

func decodeEntries(t *testing.T, rec *httptest.ResponseRecorder) []Entry {
	t.Helper()
	var entries []Entry
	if err := json.Unmarshal(rec.Body.Bytes(), &entries); err != nil {
		t.Fatalf("响应不是 Entry 数组: %v / %s", err, rec.Body.String())
	}
	return entries
}

func orderIDs(entries []Entry) []string {
	ids := make([]string, 0, len(entries))
	for _, e := range entries {
		ids = append(ids, e.ID)
	}
	return ids
}

// store 一条没有时读接口回退种子：三端各自投影出当前硬编码清单的形状。
func TestListFallsBackToSeed(t *testing.T) {
	mux, _ := newMux(t)

	rec := serve(t, mux, "GET", "/apps?surface=lite", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("lite 状态码 = %d, body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "public, max-age=60" {
		t.Errorf("Cache-Control = %q", got)
	}
	lite := decodeEntries(t, rec)
	if len(lite) != 10 {
		t.Fatalf("lite 条数 = %d, ids=%v", len(lite), orderIDs(lite))
	}
	if lite[0].ID != "auth" || lite[0].Name != "身份云 Lite" {
		t.Errorf("lite 首条 = %+v", lite[0])
	}

	studio := decodeEntries(t, serve(t, mux, "GET", "/apps?surface=studio", "", ""))
	if len(studio) != 1 || studio[0].ID != "auth" || studio[0].Name != "身份云 · 管理后台" {
		t.Fatalf("studio = %+v", studio)
	}

	site := decodeEntries(t, serve(t, mux, "GET", "/apps?surface=site", "", ""))
	if len(site) != 11 {
		t.Fatalf("site 条数 = %d, ids=%v", len(site), orderIDs(site))
	}
	if site[0].ID != "delib" || site[0].Name != "议事云" {
		t.Errorf("site 首条 = %+v", site[0])
	}
	for _, e := range site {
		if e.ID == "knowledge" {
			if e.Status != "planned" || e.URL != "" {
				t.Errorf("知识云 = %+v", e)
			}
		}
	}
}

// 同 order 按 id 升序兜底，读序稳定。
func TestListTieBreaksByProductID(t *testing.T) {
	mux, st := newMux(t)
	for _, id := range []string{"b", "a"} {
		body := `{"id":"` + id + `","name":"` + strings.ToUpper(id) + `","surfaces":{"lite":{"description":"d","status":"live","url":"https://x.example.com/","order":1}}}`
		if err := st.Put(collection, id, []byte(body)); err != nil {
			t.Fatalf("Put: %v", err)
		}
	}

	got := orderIDs(decodeEntries(t, serve(t, mux, "GET", "/apps?surface=lite", "", "")))
	want := []string{"a", "b"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("顺序 = %v, want %v", got, want)
	}
}

// surface 取值非法或缺失都回 404，不返回半份数据。
func TestListUnknownSurface(t *testing.T) {
	mux, _ := newMux(t)
	for _, target := range []string{"/apps?surface=bogus", "/apps"} {
		rec := serve(t, mux, "GET", target, "", "")
		assertErrorCode(t, rec, http.StatusNotFound, "not_found")
	}
}

// 产品读得到单条，读不到 404。
func TestGetApp(t *testing.T) {
	mux, _ := newMux(t)

	rec := serve(t, mux, "GET", "/apps/auth", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("状态码 = %d", rec.Code)
	}
	var prod App
	if err := json.Unmarshal(rec.Body.Bytes(), &prod); err != nil {
		t.Fatalf("不是产品记录: %v", err)
	}
	if prod.ID != "auth" || len(prod.Surfaces) != 2 {
		t.Fatalf("产品 = %+v", prod)
	}

	assertErrorCode(t, serve(t, mux, "GET", "/apps/nope", "", ""), http.StatusNotFound, "not_found")
}

// 产品写面：管理口令保护、校验规则、首次写入保留种子、单端更新与下架。
func TestAppsWriteEndpoints(t *testing.T) {
	mux, _ := newMux(t)

	// 无凭据回 401
	assertErrorCode(t, serve(t, mux, "PUT", "/apps/demo", "", `{"id":"demo","name":"Demo","surfaces":{}}`), http.StatusUnauthorized, "unauthorized")

	// 校验规则：id 不一致、非法 surface、live 非 https、planned 带 url、缺 order
	badBodies := []string{
		`{"id":"other","name":"Demo","surfaces":{"lite":{"description":"d","status":"live","url":"https://x.example.com/","order":1}}}`,
		`{"id":"demo","name":"Demo","surfaces":{"tv":{"description":"d","status":"live","url":"https://x.example.com/","order":1}}}`,
		`{"id":"demo","name":"Demo","surfaces":{"lite":{"description":"d","status":"live","url":"http://x.example.com/","order":1}}}`,
		`{"id":"demo","name":"Demo","surfaces":{"lite":{"description":"d","status":"planned","url":"https://x.example.com/","order":1}}}`,
		`{"id":"demo","name":"Demo","surfaces":{"lite":{"description":"d","status":"live","url":"https://x.example.com/"}}}`,
	}
	for _, body := range badBodies {
		assertErrorCode(t, serve(t, mux, "PUT", "/apps/demo", testAdminToken, body), http.StatusBadRequest, "invalid_request")
	}

	// 合法创建产品
	okBody := `{"id":"demo","name":"Demo","surfaces":{"lite":{"name":"Demo Lite","description":"示例","url":"https://demo.example.com/","status":"live","order":99}}}`
	putRec := serve(t, mux, "PUT", "/apps/demo", testAdminToken, okBody)
	if putRec.Code != http.StatusOK {
		t.Fatalf("PUT /apps/demo = %d, body=%s", putRec.Code, putRec.Body.String())
	}

	// 首次写入后原有种子产品仍在
	if rec := serve(t, mux, "GET", "/apps/auth", "", ""); rec.Code != http.StatusOK {
		t.Fatalf("首次写入后种子产品 auth 丢失: %d", rec.Code)
	}

	// 更新单端入口
	surfRec := serve(t, mux, "PUT", "/apps/demo/surfaces/site", testAdminToken,
		`{"description":"门户入口","status":"planned","order":99}`)
	if surfRec.Code != http.StatusOK {
		t.Fatalf("PUT surface = %d, body=%s", surfRec.Code, surfRec.Body.String())
	}
	var updated App
	_ = json.Unmarshal(surfRec.Body.Bytes(), &updated)
	if len(updated.Surfaces) != 2 {
		t.Fatalf("surfaces = %+v", updated.Surfaces)
	}

	// 下架单端入口
	delRec := serve(t, mux, "DELETE", "/apps/demo/surfaces/site", testAdminToken, "")
	if delRec.Code != http.StatusNoContent {
		t.Fatalf("DELETE surface = %d", delRec.Code)
	}
	getAfter := serve(t, mux, "GET", "/apps/demo", "", "")
	var afterProd App
	_ = json.Unmarshal(getAfter.Body.Bytes(), &afterProd)
	if _, exists := afterProd.Surfaces["site"]; exists {
		t.Errorf("下架后 site 入口仍存在: %+v", afterProd.Surfaces)
	}

	// 不存在产品更新单端回 404
	assertErrorCode(t, serve(t, mux, "PUT", "/apps/nope/surfaces/lite", testAdminToken,
		`{"description":"d","status":"planned","order":1}`), http.StatusNotFound, "not_found")

	// 非法 surface 更新/下架回 400
	assertErrorCode(t, serve(t, mux, "PUT", "/apps/demo/surfaces/tv", testAdminToken,
		`{"description":"d","status":"planned","order":1}`), http.StatusBadRequest, "invalid_request")
	assertErrorCode(t, serve(t, mux, "DELETE", "/apps/demo/surfaces/tv", testAdminToken, ""), http.StatusBadRequest, "invalid_request")
}

// 旧 /products 路径兼容到 v0.2.0：结果与 /apps 一致并回带弃用头；旧集合 products 仍可读。
func TestLegacyProductsAlias(t *testing.T) {
	mux, st := newMux(t)

	rec := serve(t, mux, "GET", "/products?surface=lite", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /products = %d, body=%s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Deprecation") != "true" {
		t.Errorf("Deprecation = %q", rec.Header().Get("Deprecation"))
	}
	if rec.Header().Get("X-Qtcloud-Deprecation") == "" {
		t.Errorf("缺少 X-Qtcloud-Deprecation 头")
	}
	if len(decodeEntries(t, rec)) != 10 {
		t.Errorf("旧路径条数 = %d", len(decodeEntries(t, rec)))
	}

	legacy := `{"id":"legacy-one","name":"Legacy","surfaces":{"lite":{"description":"d","status":"live","url":"https://legacy.example.com/","order":1}}}`
	if err := st.Put(legacyCollection, "legacy-one", []byte(legacy)); err != nil {
		t.Fatalf("Put legacy: %v", err)
	}
	if rec := serve(t, mux, "GET", "/apps/legacy-one", "", ""); rec.Code != http.StatusOK {
		t.Fatalf("旧集合记录读不到: %d %s", rec.Code, rec.Body.String())
	}
}

// CORS：白名单来源回写头，名单外不回写；预检按同样规则放行或拒绝。
func TestCORS(t *testing.T) {
	mux, _ := newMux(t)

	req := httptest.NewRequest("GET", "/apps?surface=lite", nil)
	req.Header.Set("Origin", "https://lite.cloud.quanttide.com")
	good := httptest.NewRecorder()
	mux.ServeHTTP(good, req)
	if got := good.Header().Get("Access-Control-Allow-Origin"); got != "https://lite.cloud.quanttide.com" {
		t.Errorf("白名单来源 ACAO = %q", got)
	}
	if got := good.Header().Get("Vary"); !strings.Contains(got, "Origin") {
		t.Errorf("Vary = %q", got)
	}

	evil := httptest.NewRequest("GET", "/apps?surface=lite", nil)
	evil.Header.Set("Origin", "https://evil.example.com")
	bad := httptest.NewRecorder()
	mux.ServeHTTP(bad, evil)
	if got := bad.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("名单外来源不该回 ACAO，得到 %q", got)
	}

	pre := httptest.NewRequest("OPTIONS", "/apps", nil)
	pre.Header.Set("Origin", "https://cloud.quanttide.com")
	pre.Header.Set("Access-Control-Request-Method", "PUT")
	preRec := httptest.NewRecorder()
	mux.ServeHTTP(preRec, pre)
	if preRec.Code != http.StatusNoContent {
		t.Errorf("预检状态码 = %d", preRec.Code)
	}
	if got := preRec.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(got, "Authorization") {
		t.Errorf("Allow-Headers = %q", got)
	}

	evilPre := httptest.NewRequest("OPTIONS", "/apps", nil)
	evilPre.Header.Set("Origin", "https://evil.example.com")
	evilRec := httptest.NewRecorder()
	mux.ServeHTTP(evilRec, evilPre)
	assertErrorCode(t, evilRec, http.StatusForbidden, "forbidden")
}
