package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-provider/internal/auth"
	"github.com/quanttide/qtcloud-provider/internal/store"
	"github.com/quanttide/qtcloud-provider/internal/workprovider"
)

const testAdminToken = "test-admin-secret"

func newTestEnv(t *testing.T, bucket string) (*http.ServeMux, store.Store, *auth.Tokens) {
	t.Helper()
	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	tenants := auth.NewTenants(st)
	tokens := auth.NewTokens(st)
	audit := auth.NewAuditLogger(st)
	authenticator := NewAuth(testAdminToken, nil, nil, tenants, tokens)

	workServer, _ := newFakeWork(t)
	workClient := workprovider.NewClient(workprovider.Config{BaseURL: workServer.URL, Token: testWorkToken})

	mux := http.NewServeMux()
	NewMetadata(st, bucket, authenticator, audit).Register(mux)
	NewProjects(st, authenticator, audit, workClient).Register(mux)
	NewApps(st, authenticator).Register(mux)
	return mux, st, tokens
}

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

func assertErrorCode(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantCode string) {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, wantStatus, rec.Body.String())
	}
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("错误响应不是统一错误体: %v / %s", err, rec.Body.String())
	}
	if body.Error.Code != wantCode {
		t.Errorf("error.code = %q, want %q (msg=%q)", body.Error.Code, wantCode, body.Error.Message)
	}
}

const validManifest = `{
  "schema": "qtcloud.tenancy/1",
  "bucket": "qtcloud-provider",
  "path_rule": "<租户>/<项目>/<类别>",
  "levels": [
    {"level": 1, "unit": "租户", "meaning": "隔离单位"},
    {"level": 2, "unit": "项目", "meaning": "租户内的项目"},
    {"level": 3, "unit": "类别", "meaning": "内容类别"}
  ],
  "categories": [
    {"name": "journal", "title": "日志", "description": "按日的工作记录"},
    {"name": "profile", "title": "画像", "description": "人物或项目画像"},
    {"name": "roadmap", "title": "路线", "description": "规划与路线图"}
  ],
  "collections": [
    {"name": "products", "keys": "products/<id>.json", "tenant": null, "kind": "catalog"},
    {"name": "projects", "keys": "projects/<租户>/<项目>.json", "tenant": null},
    {"name": "tenants", "keys": "tenants/<租户>.json", "tenant": null},
    {"name": "audit", "keys": "audit/<YYYY-MM-DD>/<ulid>.json", "tenant": null}
  ]
}`

func TestMetadataAuthAndRead(t *testing.T) {
	mux, _, _ := newTestEnv(t, "qtcloud-provider")

	// 无凭据回 401 unauthorized
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/metadata", "", nil, ""), http.StatusUnauthorized, "unauthorized")
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/metadata/check", "", nil, ""), http.StatusUnauthorized, "unauthorized")
	assertErrorCode(t, serveWith(t, mux, http.MethodPut, "/metadata", "", nil, validManifest), http.StatusUnauthorized, "unauthorized")
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/metadata/apply", "", nil, ""), http.StatusUnauthorized, "unauthorized")

	// 错误口令回 401 unauthorized
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/metadata", "wrong", nil, ""), http.StatusUnauthorized, "unauthorized")

	// 缺清单时 GET /metadata 与 /metadata/check 回 404，POST /metadata/apply 回 412 metadata_missing
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/metadata", testAdminToken, nil, ""), http.StatusNotFound, "not_found")
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/metadata/check", testAdminToken, nil, ""), http.StatusNotFound, "not_found")
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/metadata/apply", testAdminToken, nil, ""), http.StatusPreconditionFailed, "metadata_missing")

	// PUT /metadata 写入成功并保留 Collection 扩展字段
	putRec := serveWith(t, mux, http.MethodPut, "/metadata", testAdminToken, nil, validManifest)
	if putRec.Code != http.StatusOK {
		t.Fatalf("PUT /metadata = %d, body=%s", putRec.Code, putRec.Body.String())
	}
	getRec := serveWith(t, mux, http.MethodGet, "/metadata", testAdminToken, nil, "")
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET /metadata = %d", getRec.Code)
	}
	if !strings.Contains(getRec.Body.String(), `"kind": "catalog"`) {
		t.Errorf("Collection 扩展字段未透传: %s", getRec.Body.String())
	}
}

func TestMetadataValidationSevenRules(t *testing.T) {
	mux, _, _ := newTestEnv(t, "qtcloud-provider")

	// 先建一个项目并启用 journal，用于验证第 7 条
	if rec := serveWith(t, mux, http.MethodPut, "/metadata", testAdminToken, nil, validManifest); rec.Code != http.StatusOK {
		t.Fatalf("初始 PUT /metadata = %d", rec.Code)
	}
	if rec := serveWith(t, mux, http.MethodPost, "/projects", testAdminToken,
		map[string]string{"X-Qtcloud-Tenant": "example-tenant"},
		`{"name":"demo","categories":["journal"]}`); rec.Code != http.StatusCreated {
		t.Fatalf("POST /projects = %d, body=%s", rec.Code, rec.Body.String())
	}

	cases := []struct {
		name string
		body string
	}{
		{"1. schema 错", strings.Replace(validManifest, "qtcloud.tenancy/1", "qtcloud.tenancy/2", 1)},
		{"2. bucket 不匹配", strings.Replace(validManifest, "qtcloud-provider", "other-bucket", 1)},
		{"3. path_rule 段数不匹配", strings.Replace(validManifest, "<租户>/<项目>/<类别>", "<租户>/<项目>", 1)},
		{"4. levels 不连续", strings.Replace(validManifest, `"level": 2`, `"level": 4`, 1)},
		{"5. 名称含非法字符", strings.Replace(validManifest, `"name": "journal"`, `"name": "Bad_Name"`, 1)},
		{"6. categories 重名", strings.Replace(validManifest, `"name": "profile"`, `"name": "journal"`, 1)},
		{"7. 移除已启用类别", strings.Replace(validManifest, `{"name": "journal", "title": "日志", "description": "按日的工作记录"},`, "", 1)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := serveWith(t, mux, http.MethodPut, "/metadata", testAdminToken, nil, tc.body)
			assertErrorCode(t, rec, http.StatusBadRequest, "invalid_request")
		})
	}
}

func TestMetadataCheckAndApply(t *testing.T) {
	mux, st, _ := newTestEnv(t, "qtcloud-provider")

	if rec := serveWith(t, mux, http.MethodPut, "/metadata", testAdminToken, nil, validManifest); rec.Code != http.StatusOK {
		t.Fatalf("PUT /metadata = %d", rec.Code)
	}
	if rec := serveWith(t, mux, http.MethodPost, "/projects", testAdminToken,
		map[string]string{"X-Qtcloud-Tenant": "example-tenant"},
		`{"name":"demo","categories":["journal"]}`); rec.Code != http.StatusCreated {
		t.Fatalf("POST /projects = %d", rec.Code)
	}

	// 删掉 journal 目录对象，制造 missing
	if err := st.DeleteObject("example-tenant/demo/journal/"); err != nil {
		t.Fatalf("DeleteObject: %v", err)
	}
	// 造一个清单外漂移目录
	if err := st.PutObject("example-tenant/demo/old-journal/x.md", []byte("x")); err != nil {
		t.Fatalf("PutObject: %v", err)
	}

	checkRec := serveWith(t, mux, http.MethodGet, "/metadata/check", testAdminToken, nil, "")
	if checkRec.Code != http.StatusOK {
		t.Fatalf("check = %d", checkRec.Code)
	}
	if cc := checkRec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", cc)
	}
	var checkRes CheckResult
	if err := json.Unmarshal(checkRec.Body.Bytes(), &checkRes); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if checkRes.OK {
		t.Errorf("存在缺失与漂移时 ok 应为 false: %+v", checkRes)
	}
	if strings.Join(checkRes.Missing, ",") != "example-tenant/demo/journal/,products/,tenants/" {
		t.Errorf("missing = %v", checkRes.Missing)
	}
	if strings.Join(checkRes.Unexpected, ",") != "example-tenant/demo/old-journal/" {
		t.Errorf("unexpected = %v", checkRes.Unexpected)
	}

	// POST /metadata/apply 只增不删，幂等
	applyRec := serveWith(t, mux, http.MethodPost, "/metadata/apply", testAdminToken, nil, "")
	if applyRec.Code != http.StatusOK {
		t.Fatalf("apply = %d, body=%s", applyRec.Code, applyRec.Body.String())
	}
	var applyRes ApplyResult
	if err := json.Unmarshal(applyRec.Body.Bytes(), &applyRes); err != nil {
		t.Fatalf("unmarshal apply: %v", err)
	}
	if strings.Join(applyRes.Applied, ",") != "example-tenant/demo/journal/,products/,tenants/" {
		t.Errorf("applied = %v", applyRes.Applied)
	}
	if applyRes.Unchanged != 4 {
		t.Errorf("unchanged = %d, want 4", applyRes.Unchanged)
	}
	if strings.Join(applyRes.Unexpected, ",") != "example-tenant/demo/old-journal/" {
		t.Errorf("unexpected = %v", applyRes.Unexpected)
	}

	// 再次 apply 幂等：applied 为空
	applyRec2 := serveWith(t, mux, http.MethodPost, "/metadata/apply", testAdminToken, nil, "")
	var applyRes2 ApplyResult
	_ = json.Unmarshal(applyRec2.Body.Bytes(), &applyRes2)
	if len(applyRes2.Applied) != 0 || applyRes2.Unchanged != 7 {
		t.Errorf("二次 apply 应幂等: %+v", applyRes2)
	}
}
