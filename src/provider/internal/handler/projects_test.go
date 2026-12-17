package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-provider/internal/auth"
)

func seedManifest(t *testing.T, mux *http.ServeMux) {
	t.Helper()
	if rec := serveWith(t, mux, http.MethodPut, "/metadata", testAdminToken, nil, validManifest); rec.Code != http.StatusOK {
		t.Fatalf("PUT /metadata = %d, body=%s", rec.Code, rec.Body.String())
	}
}

func TestProjectsCategoriesResourcesFullFlow(t *testing.T) {
	mux, st, _ := newTestEnv(t, "qtcloud-provider")
	seedManifest(t, mux)

	// 管理口令缺 X-Qtcloud-Tenant 回 400 tenant_required
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/projects", testAdminToken, nil, ""), http.StatusBadRequest, "tenant_required")

	adminHeaders := map[string]string{"X-Qtcloud-Tenant": "example-tenant"}

	// 创建项目（title 缺省回退 name）
	createRec := serveWith(t, mux, http.MethodPost, "/projects", testAdminToken, adminHeaders,
		`{"name":"demo","description":"示例项目","categories":["journal"]}`)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("POST /projects = %d, body=%s", createRec.Code, createRec.Body.String())
	}
	var created Project
	_ = json.Unmarshal(createRec.Body.Bytes(), &created)
	if created.Name != "demo" || created.Title != "demo" || len(created.Categories) != 1 {
		t.Fatalf("created = %+v", created)
	}

	// 重名回 409 conflict；非法名回 400 invalid_request；未知类别回 400 category_unknown
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/projects", testAdminToken, adminHeaders, `{"name":"demo"}`), http.StatusConflict, "conflict")
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/projects", testAdminToken, adminHeaders, `{"name":"Bad_Name"}`), http.StatusBadRequest, "invalid_request")
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/projects", testAdminToken, adminHeaders, `{"name":"other","categories":["nope"]}`), http.StatusBadRequest, "category_unknown")

	// PATCH 修改项目；尝试改 name 回 400 invalid_request
	assertErrorCode(t, serveWith(t, mux, http.MethodPatch, "/projects/demo", testAdminToken, adminHeaders, `{"name":"renamed"}`), http.StatusBadRequest, "invalid_request")
	patchRec := serveWith(t, mux, http.MethodPatch, "/projects/demo", testAdminToken, adminHeaders, `{"title":"Demo 项目","description":"更新说明"}`)
	if patchRec.Code != http.StatusOK {
		t.Fatalf("PATCH /projects/demo = %d, body=%s", patchRec.Code, patchRec.Body.String())
	}

	// 类别启停：启用未知类别回 400 category_unknown；启用 profile 成功且幂等
	assertErrorCode(t, serveWith(t, mux, http.MethodPut, "/projects/demo/categories/nope", testAdminToken, adminHeaders, ""), http.StatusBadRequest, "category_unknown")
	for i := 0; i < 2; i++ {
		rec := serveWith(t, mux, http.MethodPut, "/projects/demo/categories/profile", testAdminToken, adminHeaders, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("PUT category = %d, body=%s", rec.Code, rec.Body.String())
		}
		var cat Category
		_ = json.Unmarshal(rec.Body.Bytes(), &cat)
		if cat.Name != "profile" || cat.Title != "画像" {
			t.Errorf("category = %+v", cat)
		}
	}

	// 未启用类别写资源回 404
	assertErrorCode(t, serveWith(t, mux, http.MethodPut, "/projects/demo/categories/roadmap/resources/a.md", testAdminToken, adminHeaders, "hi"), http.StatusNotFound, "not_found")

	// 写入资源 + If-Match 乐观锁
	put1 := serveWith(t, mux, http.MethodPut, "/projects/demo/categories/journal/resources/2026-12-17.md", testAdminToken, adminHeaders, "# Day 1\n")
	if put1.Code != http.StatusOK {
		t.Fatalf("PUT resource = %d, body=%s", put1.Code, put1.Body.String())
	}
	if cc := put1.Header().Get("Cache-Control"); cc != "private, no-store" {
		t.Errorf("Cache-Control = %q, want private, no-store", cc)
	}
	var res1 Resource
	_ = json.Unmarshal(put1.Body.Bytes(), &res1)
	if res1.ETag == "" || res1.Size != 8 {
		t.Fatalf("res1 = %+v", res1)
	}

	// 错误 If-Match 回 409 etag_mismatch
	assertErrorCode(t, serveWith(t, mux, http.MethodPut, "/projects/demo/categories/journal/resources/2026-12-17.md", testAdminToken,
		map[string]string{"X-Qtcloud-Tenant": "example-tenant", "If-Match": "00000000000000000000000000000000"}, "# Day 2\n"), http.StatusConflict, "etag_mismatch")

	// 正确 If-Match 更新成功
	put2 := serveWith(t, mux, http.MethodPut, "/projects/demo/categories/journal/resources/2026-12-17.md", testAdminToken,
		map[string]string{"X-Qtcloud-Tenant": "example-tenant", "If-Match": res1.ETag}, "# Day 1 updated\n")
	if put2.Code != http.StatusOK {
		t.Fatalf("PUT with If-Match = %d, body=%s", put2.Code, put2.Body.String())
	}

	// 再写一条用于分页测试
	if rec := serveWith(t, mux, http.MethodPut, "/projects/demo/categories/journal/resources/2026-12-18.md", testAdminToken, adminHeaders, "# Day 2\n"); rec.Code != http.StatusOK {
		t.Fatalf("PUT second resource = %d", rec.Code)
	}

	// GET 资源 JSON 形态与 raw=1 / Accept: text/markdown
	getJSON := serveWith(t, mux, http.MethodGet, "/projects/demo/categories/journal/resources/2026-12-17.md", testAdminToken, adminHeaders, "")
	if getJSON.Code != http.StatusOK {
		t.Fatalf("GET resource JSON = %d", getJSON.Code)
	}
	var gotRes Resource
	_ = json.Unmarshal(getJSON.Body.Bytes(), &gotRes)
	if gotRes.Content != "# Day 1 updated\n" || gotRes.ContentType != "text/markdown; charset=utf-8" {
		t.Errorf("gotRes = %+v", gotRes)
	}

	getRaw := serveWith(t, mux, http.MethodGet, "/projects/demo/categories/journal/resources/2026-12-17.md?raw=1", testAdminToken, adminHeaders, "")
	if getRaw.Code != http.StatusOK || getRaw.Body.String() != "# Day 1 updated\n" {
		t.Fatalf("GET raw=1 = %d %q", getRaw.Code, getRaw.Body.String())
	}
	getAccept := serveWith(t, mux, http.MethodGet, "/projects/demo/categories/journal/resources/2026-12-17.md", testAdminToken,
		map[string]string{"X-Qtcloud-Tenant": "example-tenant", "Accept": "text/markdown"}, "")
	if getAccept.Code != http.StatusOK || getAccept.Body.String() != "# Day 1 updated\n" {
		t.Fatalf("GET Accept markdown = %d %q", getAccept.Code, getAccept.Body.String())
	}

	// 超过 1 MiB 时 JSON 形态回 413，raw=1 回 200
	bigBody := strings.Repeat("a", maxResourceJSONBytes+1)
	if rec := serveWith(t, mux, http.MethodPut, "/projects/demo/categories/journal/resources/big.md", testAdminToken, adminHeaders, bigBody); rec.Code != http.StatusOK {
		t.Fatalf("PUT big = %d", rec.Code)
	}
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/projects/demo/categories/journal/resources/big.md", testAdminToken, adminHeaders, ""), http.StatusRequestEntityTooLarge, "payload_too_large")
	if rec := serveWith(t, mux, http.MethodGet, "/projects/demo/categories/journal/resources/big.md?raw=1", testAdminToken, adminHeaders, ""); rec.Code != http.StatusOK || len(rec.Body.Bytes()) != len(bigBody) {
		t.Fatalf("GET big raw=1 = %d len=%d", rec.Code, len(rec.Body.Bytes()))
	}
	_ = serveWith(t, mux, http.MethodDelete, "/projects/demo/categories/journal/resources/big.md", testAdminToken, adminHeaders, "")

	// 分页与 prefix 过滤
	page1 := serveWith(t, mux, http.MethodGet, "/projects/demo/categories/journal/resources?limit=1", testAdminToken, adminHeaders, "")
	var p1 struct {
		Resources  []Resource `json:"resources"`
		NextCursor string     `json:"nextCursor"`
	}
	_ = json.Unmarshal(page1.Body.Bytes(), &p1)
	if len(p1.Resources) != 1 || p1.Resources[0].Name != "2026-12-17.md" || p1.NextCursor == "" {
		t.Fatalf("page1 = %+v", p1)
	}
	page2 := serveWith(t, mux, http.MethodGet, "/projects/demo/categories/journal/resources?limit=1&cursor="+p1.NextCursor, testAdminToken, adminHeaders, "")
	var p2 struct {
		Resources  []Resource `json:"resources"`
		NextCursor string     `json:"nextCursor"`
	}
	_ = json.Unmarshal(page2.Body.Bytes(), &p2)
	if len(p2.Resources) != 1 || p2.Resources[0].Name != "2026-12-18.md" || p2.NextCursor != "" {
		t.Fatalf("page2 = %+v", p2)
	}

	// withCounts=1 返回 resources 与 updatedAt；未设置时不返回
	projNoCount := serveWith(t, mux, http.MethodGet, "/projects/demo", testAdminToken, adminHeaders, "")
	if strings.Contains(projNoCount.Body.String(), `"resources"`) || strings.Contains(projNoCount.Body.String(), `"updatedAt"`) {
		t.Errorf("未带 withCounts=1 不应返回 resources/updatedAt: %s", projNoCount.Body.String())
	}
	projCount := serveWith(t, mux, http.MethodGet, "/projects/demo?withCounts=1", testAdminToken, adminHeaders, "")
	var pc Project
	_ = json.Unmarshal(projCount.Body.Bytes(), &pc)
	if pc.Resources == nil || *pc.Resources != 2 || pc.UpdatedAt == "" || pc.Counted == nil || !*pc.Counted {
		t.Errorf("withCounts=1 项目统计异常: %+v", pc)
	}

	// 停用非空类别回 409 conflict；删空资源后停用成功
	assertErrorCode(t, serveWith(t, mux, http.MethodDelete, "/projects/demo/categories/journal", testAdminToken, adminHeaders, ""), http.StatusConflict, "conflict")
	// 删除资源幂等 204
	if rec := serveWith(t, mux, http.MethodDelete, "/projects/demo/categories/journal/resources/2026-12-17.md", testAdminToken, adminHeaders, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE resource = %d", rec.Code)
	}
	if rec := serveWith(t, mux, http.MethodDelete, "/projects/demo/categories/journal/resources/2026-12-17.md", testAdminToken, adminHeaders, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("重复 DELETE resource = %d", rec.Code)
	}
	_ = serveWith(t, mux, http.MethodDelete, "/projects/demo/categories/journal/resources/2026-12-18.md", testAdminToken, adminHeaders, "")
	if rec := serveWith(t, mux, http.MethodDelete, "/projects/demo/categories/journal", testAdminToken, adminHeaders, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE empty category = %d", rec.Code)
	}

	// 非空项目删除：不带 force=1 回 409 conflict，带 force=1 回 204
	_ = serveWith(t, mux, http.MethodPut, "/projects/demo/categories/profile/resources/p.md", testAdminToken, adminHeaders, "p")
	assertErrorCode(t, serveWith(t, mux, http.MethodDelete, "/projects/demo", testAdminToken, adminHeaders, ""), http.StatusConflict, "conflict")
	if rec := serveWith(t, mux, http.MethodDelete, "/projects/demo?force=1", testAdminToken, adminHeaders, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE force=1 = %d", rec.Code)
	}

	// 验证审计对象已落桶
	listing, err := st.ListObjects("audit/", "")
	if err != nil {
		t.Fatalf("ListObjects audit: %v", err)
	}
	auditCount := 0
	for _, obj := range listing.Objects {
		if strings.HasSuffix(obj.Key, ".json") {
			auditCount++
		}
	}
	if auditCount == 0 {
		t.Error("管理口令写操作应落 audit/ 对象")
	}
}

func TestWithCountsCap(t *testing.T) {
	mux, _, _ := newTestEnv(t, "qtcloud-provider")
	seedManifest(t, mux)

	orig := maxCountLimit
	maxCountLimit = 2
	t.Cleanup(func() { maxCountLimit = orig })

	h := map[string]string{"X-Qtcloud-Tenant": "example-tenant"}
	_ = serveWith(t, mux, http.MethodPost, "/projects", testAdminToken, h, `{"name":"demo","categories":["journal"]}`)
	for _, name := range []string{"a.md", "b.md", "c.md"} {
		_ = serveWith(t, mux, http.MethodPut, "/projects/demo/categories/journal/resources/"+name, testAdminToken, h, "x")
	}

	rec := serveWith(t, mux, http.MethodGet, "/projects/demo/categories/journal?withCounts=1", testAdminToken, h, "")
	var cat Category
	_ = json.Unmarshal(rec.Body.Bytes(), &cat)
	if cat.Counted == nil || *cat.Counted || cat.Resources == nil || *cat.Resources != 2 {
		t.Errorf("超上限应返回 counted=false 且 resources=2: %+v", cat)
	}
}

func TestAgentTokenEndpointsAndScoping(t *testing.T) {
	mux, _, _ := newTestEnv(t, "qtcloud-provider")
	seedManifest(t, mux)

	h := map[string]string{"X-Qtcloud-Tenant": "example-tenant"}
	_ = serveWith(t, mux, http.MethodPost, "/projects", testAdminToken, h, `{"name":"demo","categories":["journal"]}`)
	_ = serveWith(t, mux, http.MethodPost, "/projects", testAdminToken, h, `{"name":"other","categories":["journal"]}`)

	// 签发 agent 凭据
	createTok := serveWith(t, mux, http.MethodPost, "/projects/demo/tokens", testAdminToken, h, `{"name":"bot"}`)
	if createTok.Code != http.StatusCreated {
		t.Fatalf("POST tokens = %d, body=%s", createTok.Code, createTok.Body.String())
	}
	var tokResp auth.TokenCreateResponse
	_ = json.Unmarshal(createTok.Body.Bytes(), &tokResp)
	if !strings.HasPrefix(tokResp.Token, auth.AgentTokenPrefix) {
		t.Fatalf("token = %q", tokResp.Token)
	}

	// 列表脱敏（不含明文 token 与 tokenHash）
	listTok := serveWith(t, mux, http.MethodGet, "/projects/demo/tokens", testAdminToken, h, "")
	if listTok.Code != http.StatusOK || strings.Contains(listTok.Body.String(), tokResp.Token) || strings.Contains(listTok.Body.String(), "tokenHash") {
		t.Fatalf("GET tokens 应脱敏: %d %s", listTok.Code, listTok.Body.String())
	}

	// agent 凭据可读写绑定项目资源
	if rec := serveWith(t, mux, http.MethodPut, "/projects/demo/categories/journal/resources/a.md", tokResp.Token, nil, "agent log"); rec.Code != http.StatusOK {
		t.Fatalf("agent PUT own project = %d, body=%s", rec.Code, rec.Body.String())
	}
	if rec := serveWith(t, mux, http.MethodGet, "/projects/demo/categories/journal/resources/a.md", tokResp.Token, nil, ""); rec.Code != http.StatusOK {
		t.Fatalf("agent GET own project = %d", rec.Code)
	}

	// agent 越项目、列项目、碰管理面/结构/产品写一律 403
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/projects/other", tokResp.Token, nil, ""), http.StatusForbidden, "forbidden")
	assertErrorCode(t, serveWith(t, mux, http.MethodPut, "/projects/other/categories/journal/resources/a.md", tokResp.Token, nil, "x"), http.StatusForbidden, "forbidden")
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/projects", tokResp.Token, nil, ""), http.StatusForbidden, "forbidden")
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/metadata", tokResp.Token, nil, ""), http.StatusForbidden, "forbidden")
	assertErrorCode(t, serveWith(t, mux, http.MethodPut, "/products/auth", tokResp.Token, nil, "{}"), http.StatusForbidden, "forbidden")

	// 吊销后回 401
	if rec := serveWith(t, mux, http.MethodDelete, "/projects/demo/tokens/"+tokResp.ID, testAdminToken, h, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE token = %d", rec.Code)
	}
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/projects/demo", tokResp.Token, nil, ""), http.StatusUnauthorized, "unauthorized")
}

func TestAvailableCategoriesForTenantMembers(t *testing.T) {
	mux, _, _ := newTestEnv(t, "qtcloud-provider")
	seedManifest(t, mux)

	h := map[string]string{"X-Qtcloud-Tenant": "example-tenant"}
	_ = serveWith(t, mux, http.MethodPost, "/projects", testAdminToken, h, `{"name":"demo","categories":["journal"]}`)

	// 租户成员可读取全局类别词表（Studio 启用分类用）
	rec := serveWith(t, mux, http.MethodGet, "/projects/demo/categories/available", testAdminToken, h, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET categories/available = %d, body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"journal"`) || !strings.Contains(rec.Body.String(), `"profile"`) || !strings.Contains(rec.Body.String(), `"roadmap"`) {
		t.Errorf("available categories = %s", rec.Body.String())
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "private, no-store" {
		t.Errorf("Cache-Control = %q, want private, no-store", cc)
	}

	// 缺租户头回 400 tenant_required；项目不存在回 404 not_found
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/projects/demo/categories/available", testAdminToken, nil, ""), http.StatusBadRequest, "tenant_required")
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/projects/ghost/categories/available", testAdminToken, h, ""), http.StatusNotFound, "not_found")
}

func TestProjectsCategoriesTenantsEdgeCases(t *testing.T) {
	mux, st, _ := newTestEnv(t, "qtcloud-provider")
	seedManifest(t, mux)

	// 浏览器 H5 携带 Authorization 访问 /tenants 前会预检，必须回 204 与 CORS 头
	pre := serveWith(t, mux, http.MethodOptions, "/tenants", "", map[string]string{
		"Origin":                        "https://lite.cloud.quanttide.com",
		"Access-Control-Request-Method": "GET",
	}, "")
	if pre.Code != http.StatusNoContent || pre.Header().Get("Access-Control-Allow-Origin") != "https://lite.cloud.quanttide.com" {
		t.Fatalf("OPTIONS /tenants = %d %s origin=%q", pre.Code, pre.Body.String(), pre.Header().Get("Access-Control-Allow-Origin"))
	}

	// 写入租户归属表，验证管理口令与 agent 调 GET /tenants
	_ = st.PutObject("tenants/example-tenant.json", []byte(`{"members":[{"sub":"u1","role":"owner"}]}`))
	adminTenants := serveWith(t, mux, http.MethodGet, "/tenants", testAdminToken, nil, "")
	if adminTenants.Code != http.StatusOK || !strings.Contains(adminTenants.Body.String(), `"example-tenant"`) {
		t.Fatalf("管理口令 GET /tenants = %d %s", adminTenants.Code, adminTenants.Body.String())
	}

	h := map[string]string{"X-Qtcloud-Tenant": "example-tenant"}
	_ = serveWith(t, mux, http.MethodPost, "/projects", testAdminToken, h, `{"name":"demo","categories":["journal"]}`)

	// GET /projects 列表（含 withCounts=1）
	_ = serveWith(t, mux, http.MethodPut, "/projects/demo/categories/journal/resources/a.md", testAdminToken, h, "hello")
	listProj := serveWith(t, mux, http.MethodGet, "/projects?withCounts=1", testAdminToken, h, "")
	if listProj.Code != http.StatusOK || !strings.Contains(listProj.Body.String(), `"resources":1`) {
		t.Fatalf("GET /projects?withCounts=1 = %d %s", listProj.Code, listProj.Body.String())
	}

	// GET /projects/{project}/categories 列表（含 withCounts=1）
	listCats := serveWith(t, mux, http.MethodGet, "/projects/demo/categories?withCounts=1", testAdminToken, h, "")
	if listCats.Code != http.StatusOK || !strings.Contains(listCats.Body.String(), `"title":"日志"`) {
		t.Fatalf("GET categories = %d %s", listCats.Code, listCats.Body.String())
	}

	// PATCH 移除非空类别回 409；新增 profile 成功；移除空类别 profile 成功
	assertErrorCode(t, serveWith(t, mux, http.MethodPatch, "/projects/demo", testAdminToken, h, `{"categories":["profile"]}`), http.StatusConflict, "conflict")
	if rec := serveWith(t, mux, http.MethodPatch, "/projects/demo", testAdminToken, h, `{"categories":["journal","profile"]}`); rec.Code != http.StatusOK {
		t.Fatalf("PATCH add category = %d %s", rec.Code, rec.Body.String())
	}
	if rec := serveWith(t, mux, http.MethodPatch, "/projects/demo", testAdminToken, h, `{"categories":["journal"]}`); rec.Code != http.StatusOK {
		t.Fatalf("PATCH remove empty category = %d %s", rec.Code, rec.Body.String())
	}

	// 资源列表非法 limit / cursor 回 400
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/projects/demo/categories/journal/resources?limit=0", testAdminToken, h, ""), http.StatusBadRequest, "invalid_request")
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/projects/demo/categories/journal/resources?cursor=bad", testAdminToken, h, ""), http.StatusBadRequest, "invalid_request")

	// 资源名校验与不存在资源分支
	if validResourceName(".") || validResourceName("..") || validResourceName("a/b") || validResourceName("") {
		t.Error("validResourceName 应拒绝空串、.、.. 与含 / 的名称")
	}
	assertErrorCode(t, serveWith(t, mux, http.MethodPut, "/projects/demo/categories/journal/resources/missing.md", testAdminToken,
		map[string]string{"X-Qtcloud-Tenant": "example-tenant", "If-Match": "00000000000000000000000000000000"}, "x"), http.StatusConflict, "etag_mismatch")
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/projects/demo/categories/journal/resources/missing.md", testAdminToken, h, ""), http.StatusNotFound, "not_found")

	// 凭据管理错误分支：不存在项目 404、非法 expiresAt 400、agent 调 GET /tenants 与越权租户 403
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/projects/ghost/tokens", testAdminToken, h, ""), http.StatusNotFound, "not_found")
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/projects/ghost/tokens", testAdminToken, h, ""), http.StatusNotFound, "not_found")
	assertErrorCode(t, serveWith(t, mux, http.MethodDelete, "/projects/ghost/tokens/t1", testAdminToken, h, ""), http.StatusNotFound, "not_found")
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/projects/demo/tokens", testAdminToken, h, `{"expiresAt":"not-a-time"}`), http.StatusBadRequest, "invalid_request")

	tokRec := serveWith(t, mux, http.MethodPost, "/projects/demo/tokens", testAdminToken, h, `{"name":"bot"}`)
	var tok auth.TokenCreateResponse
	_ = json.Unmarshal(tokRec.Body.Bytes(), &tok)
	agentTenants := serveWith(t, mux, http.MethodGet, "/tenants", tok.Token, nil, "")
	if agentTenants.Code != http.StatusOK || !strings.Contains(agentTenants.Body.String(), `"agent"`) {
		t.Fatalf("agent GET /tenants = %d %s", agentTenants.Code, agentTenants.Body.String())
	}
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/projects/demo", tok.Token, map[string]string{"X-Qtcloud-Tenant": "other-tenant"}, ""), http.StatusForbidden, "forbidden")
	assertErrorCode(t, serveWith(t, mux, http.MethodGet, "/projects/demo/tokens", tok.Token, nil, ""), http.StatusForbidden, "forbidden")
	assertErrorCode(t, serveWith(t, mux, http.MethodDelete, "/projects/demo/tokens/"+tok.ID, tok.Token, nil, ""), http.StatusForbidden, "forbidden")
}
