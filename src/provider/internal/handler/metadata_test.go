package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-provider/internal/store"
)

// newContentMux 挂上结构清单与 projects 两个处理器，返回 mux 与底层 store（供造夹具）。
func newContentMux(t *testing.T) (*http.ServeMux, store.Store) {
	t.Helper()
	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	mux := http.NewServeMux()
	NewMetadata(st, testToken, "").Register(mux)
	NewProjects(st, testToken).Register(mux)
	return mux, st
}

// manifest 是一份最小合法的清单：一个租户、一个项目、一个类别。
const manifest = `{
  "schema": "qtcloud.tenancy/1",
  "bucket": "qtcloud-provider",
  "path_rule": "<租户>/<项目>/<类别>/<文件名>",
  "levels": [
    {"level": 1, "unit": "租户", "meaning": "一级目录"},
    {"level": 2, "unit": "项目", "meaning": "二级目录"},
    {"level": 3, "unit": "类别", "meaning": "三级目录"}
  ],
  "collections": [
    {"name": "products", "keys": "products/<产品id>.json", "tenant": null}
  ],
  "contents": {
    "quanttide-founder": {
      "hermes": {"journal": {"logs": "日志"}},
      "pi": {"journal": {}}
    },
    "quanttide-tech": {}
  }
}`

// seedContent 照 manifest 落出桶内结构（目录对象 + 两个日志对象）。
func seedContent(t *testing.T, st store.Store) {
	t.Helper()
	for _, key := range []string{
		"quanttide-founder/", "quanttide-founder/hermes/", "quanttide-founder/hermes/journal/",
		"quanttide-founder/pi/", "quanttide-founder/pi/journal/",
		"quanttide-tech/",
		"products/",
	} {
		if err := st.PutObject(key, nil); err != nil {
			t.Fatalf("PutObject %s: %v", key, err)
		}
	}
	if err := st.PutObject("metadata.json", []byte(manifest)); err != nil {
		t.Fatalf("PutObject metadata.json: %v", err)
	}
	if err := st.PutObject("quanttide-founder/hermes/journal/2026-12-17.md", []byte("# 日志\n")); err != nil {
		t.Fatalf("PutObject 日志: %v", err)
	}
	if err := st.PutObject("quanttide-founder/hermes/journal/2026-12-16.md", []byte("# 前一天\n")); err != nil {
		t.Fatalf("PutObject 日志: %v", err)
	}
}

// serveWith 打 mux，可带额外请求头（租户头）。
func serveWith(t *testing.T, mux *http.ServeMux, method, target, token string, headers map[string]string, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func tenantHeaders(tenant string) map[string]string {
	return map[string]string{"X-Qtcloud-Tenant": tenant}
}

// 桶里没有清单时 GET 回 404，就绪后回本体。
func TestMetadataRead(t *testing.T) {
	mux, st := newContentMux(t)

	rec := serveWith(t, mux, http.MethodGet, "/metadata", "", nil, "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("无清单 GET = %d, want 404", rec.Code)
	}

	seedContent(t, st)
	rec = serveWith(t, mux, http.MethodGet, "/metadata", "", nil, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /metadata = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "qtcloud.tenancy/1") {
		t.Errorf("响应不含 schema: %.120s", rec.Body.String())
	}
	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "max-age=60") {
		t.Errorf("Cache-Control = %q, want max-age=60", cc)
	}
}

// 写清单要口令；六条校验任一不过都回 400 且不落库。
func TestMetadataPutValidation(t *testing.T) {
	mux, _ := newContentMux(t)

	if rec := serveWith(t, mux, http.MethodPut, "/metadata", "", nil, manifest); rec.Code != http.StatusUnauthorized {
		t.Errorf("无口令 PUT = %d, want 401", rec.Code)
	}

	cases := map[string]string{
		"schema 不对":      strings.Replace(manifest, "qtcloud.tenancy/1", "qtcloud.tenancy/2", 1),
		"bucket 为空":      strings.Replace(manifest, `"bucket": "qtcloud-provider"`, `"bucket": ""`, 1),
		"段数与 levels 不等": strings.Replace(manifest, `"path_rule": "<租户>/<项目>/<类别>/<文件名>"`, `"path_rule": "<租户>/<项目>"`, 1),
		"level 不连续":      strings.Replace(manifest, `{"level": 2, "unit": "项目"`, `{"level": 3, "unit": "项目"`, 1),
		"contents 名字非法":  strings.Replace(manifest, `"quanttide-tech": {}`, `"Quanttide_Tech": {}`, 1),
		"collections keys": strings.Replace(manifest, `"keys": "products/<产品id>.json"`, `"keys": "catalog/<产品id>.json"`, 1),
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			rec := serveWith(t, mux, http.MethodPut, "/metadata", testToken, nil, body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("PUT = %d, want 400 (body=%.160s)", rec.Code, rec.Body.String())
			}
			if got := serveWith(t, mux, http.MethodGet, "/metadata", "", nil, ""); got.Code != http.StatusNotFound {
				t.Errorf("校验失败却落库了：GET = %d", got.Code)
			}
		})
	}

	rec := serveWith(t, mux, http.MethodPut, "/metadata", testToken, nil, manifest)
	if rec.Code != http.StatusOK {
		t.Fatalf("合法 PUT = %d, want 200 (body=%.160s)", rec.Code, rec.Body.String())
	}
	if got := serveWith(t, mux, http.MethodGet, "/metadata", "", nil, ""); got.Code != http.StatusOK {
		t.Errorf("写完 GET = %d, want 200", got.Code)
	}
}

// check：一致时 ok，多出来的前缀进 unexpected，清单里写了桶里没有的进 missing。
func TestMetadataCheck(t *testing.T) {
	mux, st := newContentMux(t)
	seedContent(t, st)

	rec := serveWith(t, mux, http.MethodGet, "/metadata/check", "", nil, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("check = %d, want 200", rec.Code)
	}
	var res CheckResult
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("响应不是 CheckResult: %v", err)
	}
	if !res.OK || len(res.Missing) != 0 || len(res.Unexpected) != 0 {
		t.Errorf("干净桶应一致，得到 %+v", res)
	}
	// 期望前缀 = contents 里的 6 个（2 租户 + 2 项目 + 2 类别）+ collections 登记的 products/
	if res.Checked != 7 {
		t.Errorf("checked = %d, want 7", res.Checked)
	}

	// 造一个清单外的前缀
	if err := st.PutObject("quanttide-founder/hermes/old-journal/x.md", []byte("x")); err != nil {
		t.Fatalf("PutObject: %v", err)
	}
	rec = serveWith(t, mux, http.MethodGet, "/metadata/check", "", nil, "")
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if res.OK {
		t.Errorf("有清单外前缀时 ok 应为 false")
	}
	joined := strings.Join(res.Unexpected, ",")
	if !strings.Contains(joined, "quanttide-founder/hermes/old-journal/") {
		t.Errorf("unexpected 里没有造出来的前缀: %v", res.Unexpected)
	}

	// 清单里多写一个项目，桶里没有 → missing
	extra := strings.Replace(manifest, `"pi": {"journal": {}}`, `"pi": {"journal": {}}, "ghost": {"journal": {}}`, 1)
	if rec := serveWith(t, mux, http.MethodPut, "/metadata", testToken, nil, extra); rec.Code != http.StatusOK {
		t.Fatalf("PUT 加幽灵项目 = %d", rec.Code)
	}
	rec = serveWith(t, mux, http.MethodGet, "/metadata/check", "", nil, "")
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !strings.Contains(strings.Join(res.Missing, ","), "quanttide-founder/ghost/") {
		t.Errorf("missing 里没有幽灵项目: %v", res.Missing)
	}
}

// apply：只增不删、幂等；没清单回 412；无口令 401。
func TestMetadataApply(t *testing.T) {
	mux, st := newContentMux(t)

	if rec := serveWith(t, mux, http.MethodPost, "/metadata/apply", testToken, nil, ""); rec.Code != http.StatusPreconditionFailed {
		t.Errorf("无清单 apply = %d, want 412", rec.Code)
	}
	if rec := serveWith(t, mux, http.MethodPut, "/metadata", testToken, nil, manifest); rec.Code != http.StatusOK {
		t.Fatalf("PUT manifest = %d", rec.Code)
	}
	if rec := serveWith(t, mux, http.MethodPost, "/metadata/apply", "", nil, ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("无口令 apply = %d, want 401", rec.Code)
	}

	rec := serveWith(t, mux, http.MethodPost, "/metadata/apply", testToken, nil, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("apply = %d, want 200 (body=%.160s)", rec.Code, rec.Body.String())
	}
	var res ApplyResult
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("响应不是 ApplyResult: %v", err)
	}
	if len(res.Applied) != 7 {
		t.Errorf("applied = %v, want 7 个前缀（6 个 contents + products/）", res.Applied)
	}
	// 幂等：再跑一次什么都不补
	rec = serveWith(t, mux, http.MethodPost, "/metadata/apply", testToken, nil, "")
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(res.Applied) != 0 || res.Unchanged != 7 {
		t.Errorf("第二次 apply applied=%v unchanged=%d, want 空/7", res.Applied, res.Unchanged)
	}
	// 多余前缀不被删
	if err := st.PutObject("quanttide-founder/rogue/x.md", []byte("x")); err != nil {
		t.Fatalf("PutObject: %v", err)
	}
	rec = serveWith(t, mux, http.MethodPost, "/metadata/apply", testToken, nil, "")
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !strings.Contains(strings.Join(res.Unexpected, ","), "quanttide-founder/rogue/") {
		t.Errorf("unexpected 没有多余前缀: %v", res.Unexpected)
	}
	if _, err := st.GetObject("quanttide-founder/rogue/x.md"); err != nil {
		t.Errorf("apply 删了清单外对象: %v", err)
	}
}
