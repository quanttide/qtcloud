package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-provider/internal/store"
)

const testToken = "test-token"

func newMux(t *testing.T) (*http.ServeMux, store.Store) {
	t.Helper()
	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	mux := http.NewServeMux()
	NewProducts(st, testToken).Register(mux)
	return mux, st
}

// serve 直接打 mux，不开网络；token 为空时不带 Authorization 头。
func serve(t *testing.T, mux *http.ServeMux, method, target, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	var rdr io.Reader
	if body != "" {
		rdr = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, target, rdr)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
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

	rec := serve(t, mux, "GET", "/products?surface=lite", "", "")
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

	studio := decodeEntries(t, serve(t, mux, "GET", "/products?surface=studio", "", ""))
	if len(studio) != 1 || studio[0].ID != "auth" || studio[0].Name != "身份云 · 管理后台" {
		t.Fatalf("studio = %+v", studio)
	}

	site := decodeEntries(t, serve(t, mux, "GET", "/products?surface=site", "", ""))
	if len(site) != 11 {
		t.Fatalf("site 条数 = %d, ids=%v", len(site), orderIDs(site))
	}
	// site 的 name省略时回退产品名
	if site[0].ID != "delib" || site[0].Name != "议事云" {
		t.Errorf("site 首条 = %+v", site[0])
	}
	// 规划中的条目没有 url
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

	got := orderIDs(decodeEntries(t, serve(t, mux, "GET", "/products?surface=lite", "", "")))
	want := []string{"a", "b"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("顺序 = %v, want %v", got, want)
	}
}

// surface 取值非法或缺失都回 404，不返回半份数据。
func TestListUnknownSurface(t *testing.T) {
	mux, _ := newMux(t)
	for _, target := range []string{"/products?surface=bogus", "/products"} {
		if rec := serve(t, mux, "GET", target, "", ""); rec.Code != http.StatusNotFound {
			t.Errorf("%s 状态码 = %d", target, rec.Code)
		}
	}
}

// 产品读得到单条，读不到 404。
func TestGetProduct(t *testing.T) {
	mux, _ := newMux(t)

	rec := serve(t, mux, "GET", "/products/auth", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("状态码 = %d", rec.Code)
	}
	var prod Product
	if err := json.Unmarshal(rec.Body.Bytes(), &prod); err != nil {
		t.Fatalf("不是产品记录: %v", err)
	}
	if prod.ID != "auth" || len(prod.Surfaces) != 2 {
		t.Fatalf("产品 = %+v", prod)
	}

	if rec := serve(t, mux, "GET", "/products/nope", "", ""); rec.Code != http.StatusNotFound {
		t.Errorf("不存在的状态码 = %d", rec.Code)
	}
}

// 写接口没口令一律 401，且不落库。
func TestPutRequiresToken(t *testing.T) {
	mux, st := newMux(t)
	body := `{"id":"x","name":"X","surfaces":{"lite":{"description":"d","status":"live","url":"https://x.example.com/","order":1}}}`

	for _, token := range []string{"", "wrong"} {
		rec := serve(t, mux, "PUT", "/products/x", token, body)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("token=%q 状态码 = %d", token, rec.Code)
		}
	}
	raw, err := st.List(collection)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if string(raw) != "[]" {
		t.Fatalf("未授权的写不该落库，List = %s", raw)
	}
}

// 服务端没配 QTCLOUD_ADMIN_TOKEN 时写接口全部拒绝，宁可写不进去。
func TestWriteWithoutConfiguredToken(t *testing.T) {
	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	mux := http.NewServeMux()
	NewProducts(st, "").Register(mux)

	body := `{"id":"x","name":"X","surfaces":{"lite":{"description":"d","status":"live","url":"https://x.example.com/","order":1}}}`
	if rec := serve(t, mux, "PUT", "/products/x", testToken, body); rec.Code != http.StatusUnauthorized {
		t.Fatalf("未配口令时状态码 = %d", rec.Code)
	}
}

// 校验不通过回 400，且一条都不落库。
func TestPutRejectsInvalid(t *testing.T) {
	mux, st := newMux(t)
	valid := `{"description":"d","status":"live","url":"https://x.example.com/","order":1}`

	cases := map[string]string{
		"状态不在枚举内":      `{"id":"x","name":"X","surfaces":{"lite":{"description":"d","status":"soon","url":"https://x.example.com/","order":1}}}`,
		"live 缺 url":   `{"id":"x","name":"X","surfaces":{"lite":{"description":"d","status":"live","order":1}}}`,
		"url 不是 https": `{"id":"x","name":"X","surfaces":{"lite":{"description":"d","status":"live","url":"http://x.example.com/","order":1}}}`,
		"id 与路径不一致":    `{"id":"y","name":"Y","surfaces":{"lite":` + valid + `}}`,
		"缺 order":      `{"id":"x","name":"X","surfaces":{"lite":{"description":"d","status":"live","url":"https://x.example.com/"}}}`,
		"端不在三端内":       `{"id":"x","name":"X","surfaces":{"mobile":` + valid + `}}`,
		"缺 name":       `{"id":"x","surfaces":{"lite":` + valid + `}}`,
		"请求体不是 JSON":   `{not json`,
	}
	for name, body := range cases {
		rec := serve(t, mux, "PUT", "/products/x", testToken, body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: 状态码 = %d, body=%s", name, rec.Code, rec.Body.String())
		}
	}
	raw, err := st.List(collection)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if string(raw) != "[]" {
		t.Fatalf("校验失败不该落库，List = %s", raw)
	}
}

// 首次写入先把种子落库：只上架一个产品，其余产品不能凭空消失。
func TestPutSeedsBeforeFirstWrite(t *testing.T) {
	mux, st := newMux(t)
	body := `{"id":"newcloud","name":"新云","surfaces":{"lite":{"description":"新云的手机端","url":"https://lite.new.cloud.quanttide.com/","status":"live","order":11}}}`

	rec := serve(t, mux, "PUT", "/products/newcloud", testToken, body)
	if rec.Code != http.StatusOK {
		t.Fatalf("状态码 = %d, body=%s", rec.Code, rec.Body.String())
	}
	var saved Product
	if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil {
		t.Fatalf("响应不是产品记录: %v", err)
	}
	if saved.UpdatedAt == "" {
		t.Error("写入后应回带 updatedAt")
	}

	lite := orderIDs(decodeEntries(t, serve(t, mux, "GET", "/products?surface=lite", "", "")))
	if len(lite) != 11 || lite[10] != "newcloud" {
		t.Fatalf("lite = %v", lite)
	}
	site := decodeEntries(t, serve(t, mux, "GET", "/products?surface=site", "", ""))
	if len(site) != 11 {
		t.Fatalf("site 条数 = %d，种子该还在", len(site))
	}

	raw, err := st.List(collection)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	var stored []Product
	if err := json.Unmarshal(raw, &stored); err != nil {
		t.Fatalf("store记录解析失败: %v", err)
	}
	if len(stored) != 18 {
		t.Fatalf("store 里产品数 = %d, want 18（17 条种子 + 1 条新上架）", len(stored))
	}
}

// 单端上架：产品已存在时只加一个端，其余端不动。
func TestPutSingleSurface(t *testing.T) {
	mux, _ := newMux(t)
	body := `{"description":"课程后台","url":"https://studio.course.cloud.quanttide.com/","status":"live","order":2}`

	rec := serve(t, mux, "PUT", "/products/course/surfaces/studio", testToken, body)
	if rec.Code != http.StatusOK {
		t.Fatalf("状态码 = %d, body=%s", rec.Code, rec.Body.String())
	}
	var prod Product
	if err := json.Unmarshal(rec.Body.Bytes(), &prod); err != nil {
		t.Fatalf("响应不是产品记录: %v", err)
	}
	if _, ok := prod.Surfaces["lite"]; !ok {
		t.Errorf("原有的 lite 端不能丢: %+v", prod.Surfaces)
	}
	if s, ok := prod.Surfaces["studio"]; !ok || s.URL != "https://studio.course.cloud.quanttide.com/" {
		t.Errorf("studio 端 = %+v", s)
	}

	studio := orderIDs(decodeEntries(t, serve(t, mux, "GET", "/products?surface=studio", "", "")))
	if strings.Join(studio, ",") != "auth,course" {
		t.Fatalf("studio = %v", studio)
	}
}

// 单端上架要求产品已存在，不凭空造半条记录。
func TestPutSingleSurfaceUnknownProduct(t *testing.T) {
	mux, _ := newMux(t)
	body := `{"description":"d","status":"planned","order":1}`
	if rec := serve(t, mux, "PUT", "/products/nope/surfaces/lite", testToken, body); rec.Code != http.StatusNotFound {
		t.Fatalf("状态码 = %d", rec.Code)
	}
}

// CORS：白名单来源回写头，名单外不回写；预检按同样规则放行或拒绝。
func TestCORS(t *testing.T) {
	mux, _ := newMux(t)

	rec := serve(t, mux, "GET", "/products?surface=lite", "", "")
	req := httptest.NewRequest("GET", "/products?surface=lite", nil)
	req.Header.Set("Origin", "https://lite.cloud.quanttide.com")
	good := httptest.NewRecorder()
	mux.ServeHTTP(good, req)
	if got := good.Header().Get("Access-Control-Allow-Origin"); got != "https://lite.cloud.quanttide.com" {
		t.Errorf("白名单来源 ACAO = %q", got)
	}
	if got := good.Header().Get("Vary"); !strings.Contains(got, "Origin") {
		t.Errorf("Vary = %q", got)
	}

	evil := httptest.NewRequest("GET", "/products?surface=lite", nil)
	evil.Header.Set("Origin", "https://evil.example.com")
	bad := httptest.NewRecorder()
	mux.ServeHTTP(bad, evil)
	if got := bad.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("名单外来源不该回 ACAO，得到 %q", got)
	}
	_ = rec

	pre := httptest.NewRequest("OPTIONS", "/products", nil)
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

	evilPre := httptest.NewRequest("OPTIONS", "/products", nil)
	evilPre.Header.Set("Origin", "https://evil.example.com")
	evilRec := httptest.NewRecorder()
	mux.ServeHTTP(evilRec, evilPre)
	if evilRec.Code != http.StatusForbidden {
		t.Errorf("名单外预检状态码 = %d", evilRec.Code)
	}
}
