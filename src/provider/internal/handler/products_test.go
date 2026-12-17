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

func newMux(t *testing.T) (*http.ServeMux, store.Store) {
	t.Helper()
	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	mux := http.NewServeMux()
	NewProducts(st).Register(mux)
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
