package handler

// 租户内容的读面：项目 → 类别 → 资源，与桶内路径 `<租户>/<项目>/<类别>/<资源>` 一一对应。
//
// 本轮（0.1.0-alpha.3）只开读：凭据临时认管理员口令（身份接线之前），
// 响应头带 `X-Qtcloud-Auth-Mode: token-preview` 标明这是过渡形态；缺凭据一律 401。
// 租户不在路径里，由请求头 `X-Qtcloud-Tenant` 指定——身份接通后它会由凭据推出来。

import (
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-provider/internal/store"
)

// 资源正文内联上限：超过它的正文不走 JSON，只能 ?raw=1 或 Accept: text/markdown。
const inlineContentLimit = 1 << 20

// 计数上限：超过就不数了，回 counted: false——不为一个数字把请求拖死。
const countLimit = 10000

// 列表分页默认与上限。
const (
	defaultLimit = 100
	maxLimit     = 1000
)

// ProjectsHandler 是 projects 读面的处理器。
type ProjectsHandler struct {
	st         store.Store
	adminToken string
}

// NewProjects 构造处理器。
func NewProjects(st store.Store, adminToken string) *ProjectsHandler {
	return &ProjectsHandler{st: st, adminToken: adminToken}
}

// Register 挂载 projects 组的读端点。
func (h *ProjectsHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /projects", h.listProjects)
	mux.HandleFunc("GET /projects/{project}", h.getProject)
	mux.HandleFunc("GET /projects/{project}/categories", h.listCategories)
	mux.HandleFunc("GET /projects/{project}/categories/{category}", h.getCategory)
	mux.HandleFunc("GET /projects/{project}/categories/{category}/resources", h.listResources)
	mux.HandleFunc("GET /projects/{project}/categories/{category}/resources/{resource}", h.getResource)
	for _, path := range []string{
		"/projects", "/projects/{project}", "/projects/{project}/categories",
		"/projects/{project}/categories/{category}",
		"/projects/{project}/categories/{category}/resources",
		"/projects/{project}/categories/{category}/resources/{resource}",
	} {
		mux.HandleFunc("OPTIONS "+path, h.preflight)
	}
}

// Project 是项目详情：类别清单，计数按需。
type Project struct {
	Tenant     string     `json:"tenant"`
	Name       string     `json:"name"`
	Categories []Category `json:"categories"`
	Counted    bool       `json:"counted"`
}

// Category 是类别详情。
type Category struct {
	Name      string `json:"name"`
	Resources *int   `json:"resources,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

// Resource 是资源的元信息（列表里逐条给），正文只在单条 GET 里内联。
type Resource struct {
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	ETag      string `json:"etag,omitempty"`
	UpdatedAt string `json:"updatedAt"`
	Content   *string `json:"content,omitempty"`
}

// listProjects 列当前租户的项目。
func (h *ProjectsHandler) listProjects(w http.ResponseWriter, r *http.Request) {
	tenant, ok := h.guard(w, r)
	if !ok {
		return
	}
	listing, err := h.st.ListObjects(tenant+"/", "/")
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "列项目失败: "+err.Error())
		return
	}
	names := make([]string, 0, len(listing.Prefixes))
	for _, p := range listing.Prefixes {
		names = append(names, trimPrefix(p, tenant+"/"))
	}
	writeJSON(w, r, http.StatusOK, map[string]any{"tenant": tenant, "projects": names})
}

// getProject 回项目详情。
func (h *ProjectsHandler) getProject(w http.ResponseWriter, r *http.Request) {
	tenant, ok := h.guard(w, r)
	if !ok {
		return
	}
	project := r.PathValue("project")
	categories, counted, found, err := h.categories(tenant, project, wantCounts(r))
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "读项目失败: "+err.Error())
		return
	}
	if !found {
		writeError(w, r, http.StatusNotFound, "项目不存在: "+project)
		return
	}
	writeJSON(w, r, http.StatusOK, Project{Tenant: tenant, Name: project, Categories: categories, Counted: counted})
}

// listCategories 列项目下的类别。
func (h *ProjectsHandler) listCategories(w http.ResponseWriter, r *http.Request) {
	tenant, ok := h.guard(w, r)
	if !ok {
		return
	}
	project := r.PathValue("project")
	categories, counted, found, err := h.categories(tenant, project, wantCounts(r))
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "列类别失败: "+err.Error())
		return
	}
	if !found {
		writeError(w, r, http.StatusNotFound, "项目不存在: "+project)
		return
	}
	writeJSON(w, r, http.StatusOK, map[string]any{
		"tenant": tenant, "project": project, "categories": categories, "counted": counted,
	})
}

// getCategory 回类别详情。
func (h *ProjectsHandler) getCategory(w http.ResponseWriter, r *http.Request) {
	tenant, ok := h.guard(w, r)
	if !ok {
		return
	}
	project, category := r.PathValue("project"), r.PathValue("category")
	categories, counted, found, err := h.categories(tenant, project, wantCounts(r))
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "读类别失败: "+err.Error())
		return
	}
	if !found {
		writeError(w, r, http.StatusNotFound, "项目不存在: "+project)
		return
	}
	for _, c := range categories {
		if c.Name == category {
			writeJSON(w, r, http.StatusOK, map[string]any{
				"tenant": tenant, "project": project, "name": c.Name,
				"resources": c.Resources, "updatedAt": c.UpdatedAt, "counted": counted,
			})
			return
		}
	}
	writeError(w, r, http.StatusNotFound, "类别不存在: "+category)
}

// listResources 列类别下的资源，支持 prefix / limit / cursor。
func (h *ProjectsHandler) listResources(w http.ResponseWriter, r *http.Request) {
	tenant, ok := h.guard(w, r)
	if !ok {
		return
	}
	project, category := r.PathValue("project"), r.PathValue("category")
	base := resourcePrefix(tenant, project, category)

	listing, err := h.st.ListObjects(base, "")
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "列资源失败: "+err.Error())
		return
	}
	if !hasCategory(tenant, project, category, h.st) && len(listing.Objects) == 0 {
		writeError(w, r, http.StatusNotFound, "类别不存在: "+category)
		return
	}

	prefix := r.URL.Query().Get("prefix")
	limit := defaultLimit
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, convErr := strconv.Atoi(raw)
		if convErr != nil || n <= 0 {
			writeError(w, r, http.StatusBadRequest, "limit 须为正整数")
			return
		}
		limit = n
		if limit > maxLimit {
			limit = maxLimit
		}
	}
	after := ""
	if raw := r.URL.Query().Get("cursor"); raw != "" {
		decoded, decErr := base64.RawURLEncoding.DecodeString(raw)
		if decErr != nil {
			writeError(w, r, http.StatusBadRequest, "cursor 无法解析")
			return
		}
		after = string(decoded)
	}

	resources := make([]Resource, 0, limit)
	next := ""
	for _, obj := range listing.Objects {
		if strings.HasSuffix(obj.Key, "/") {
			continue // 目录占位对象不是资源
		}
		name := trimPrefix(obj.Key, base)
		if name == "" || strings.Contains(name, "/") {
			continue // 资源只取这一层，更深的不算
		}
		if prefix != "" && !strings.HasPrefix(name, prefix) {
			continue
		}
		if after != "" && name <= after {
			continue
		}
		if len(resources) == limit {
			next = base64.RawURLEncoding.EncodeToString([]byte(resources[len(resources)-1].Name))
			break
		}
		resources = append(resources, Resource{
			Name:      name,
			Size:      obj.Size,
			ETag:      obj.ETag,
			UpdatedAt: stamp(obj.UpdatedAt),
		})
	}
	resp := map[string]any{"tenant": tenant, "project": project, "category": category, "resources": resources}
	if next != "" {
		resp["nextCursor"] = next
	}
	writeJSON(w, r, http.StatusOK, resp)
}

// getResource 取一个资源：元信息 + 正文（>1 MiB 不内联，只能走 raw）。
func (h *ProjectsHandler) getResource(w http.ResponseWriter, r *http.Request) {
	tenant, ok := h.guard(w, r)
	if !ok {
		return
	}
	project, category, name := r.PathValue("project"), r.PathValue("category"), r.PathValue("resource")
	key := resourcePrefix(tenant, project, category) + name

	raw, err := h.st.GetObject(key)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "资源不存在: "+name)
			return
		}
		writeError(w, r, http.StatusInternalServerError, "读资源失败: "+err.Error())
		return
	}

	listing, listErr := h.st.ListObjects(key, "")
	var meta store.Object
	if listErr == nil {
		for _, obj := range listing.Objects {
			if obj.Key == key {
				meta = obj
				break
			}
		}
	}

	if wantRaw(r) {
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.Header().Set("Cache-Control", "private, no-store")
		allowOrigin(w, r)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(raw)
		return
	}

	res := Resource{Name: name, Size: int64(len(raw)), ETag: meta.ETag, UpdatedAt: stamp(meta.UpdatedAt)}
	if int64(len(raw)) <= inlineContentLimit {
		text := string(raw)
		res.Content = &text
	}
	writeJSON(w, r, http.StatusOK, res)
}

// categories 列一个项目下的类别；found=false 表示项目不存在。
func (h *ProjectsHandler) categories(tenant, project string, withCounts bool) ([]Category, bool, bool, error) {
	listing, err := h.st.ListObjects(tenant+"/"+project+"/", "/")
	if err != nil {
		return nil, false, false, err
	}
	if len(listing.Prefixes) == 0 && len(listing.Objects) == 0 {
		return nil, false, false, nil
	}
	out := make([]Category, 0, len(listing.Prefixes))
	counted := true
	for _, prefix := range listing.Prefixes {
		c := Category{Name: trimPrefix(prefix, tenant+"/"+project+"/")}
		if withCounts {
			n, latest, truncated, countErr := h.count(prefix)
			if countErr != nil {
				return nil, false, false, countErr
			}
			if truncated {
				counted = false
			} else {
				value := n
				c.Resources = &value
				if !latest.IsZero() {
					c.UpdatedAt = stamp(latest)
				}
			}
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, counted, true, nil
}

// count 数一个前缀下的资源数与最近修改时间；超过上限就停手并报 truncated。
func (h *ProjectsHandler) count(prefix string) (int, time.Time, bool, error) {
	listing, err := h.st.ListObjects(prefix, "")
	if err != nil {
		return 0, time.Time{}, false, err
	}
	n := 0
	var latest time.Time
	for _, obj := range listing.Objects {
		if strings.HasSuffix(obj.Key, "/") {
			continue
		}
		if strings.Contains(trimPrefix(obj.Key, prefix), "/") {
			continue
		}
		n++
		if n > countLimit {
			return 0, time.Time{}, true, nil
		}
		if obj.UpdatedAt.After(latest) {
			latest = obj.UpdatedAt
		}
	}
	return n, latest, false, nil
}

// guard 做鉴权与租户解析：通过则返回租户名并写好响应头。
func (h *ProjectsHandler) guard(w http.ResponseWriter, r *http.Request) (string, bool) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.authorized(r) {
		writeUnauthorized(w, r)
		return "", false
	}
	// 身份接线之前：读面临时认管理员口令，响应头标明这是过渡形态
	w.Header().Set("X-Qtcloud-Auth-Mode", "token-preview")
	tenant := strings.TrimSpace(r.Header.Get("X-Qtcloud-Tenant"))
	if tenant == "" {
		writeError(w, r, http.StatusBadRequest, "tenant_required: 缺 X-Qtcloud-Tenant")
		return "", false
	}
	if !validName(tenant) {
		writeError(w, r, http.StatusBadRequest, "X-Qtcloud-Tenant 只允许小写字母、数字与连字符")
		return "", false
	}
	return tenant, true
}

func (h *ProjectsHandler) authorized(r *http.Request) bool {
	if h.adminToken == "" {
		return false
	}
	got := r.Header.Get("Authorization")
	want := "Bearer " + h.adminToken
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

func (h *ProjectsHandler) preflight(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin != "" && !originAllowed(origin) {
		writeError(w, r, http.StatusForbidden, "origin 不在白名单")
		return
	}
	allowOrigin(w, r)
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Qtcloud-Tenant")
	w.Header().Set("Access-Control-Max-Age", "600")
	w.WriteHeader(http.StatusNoContent)
}

// resourcePrefix 拼一个类别的资源前缀。
func resourcePrefix(tenant, project, category string) string {
	return tenant + "/" + project + "/" + category + "/"
}

// hasCategory 判定类别前缀在桶里是否存在（有子前缀或有对象都算）。
func hasCategory(tenant, project, category string, st store.Store) bool {
	listing, err := st.ListObjects(resourcePrefix(tenant, project, category), "/")
	if err != nil {
		return false
	}
	return len(listing.Objects) > 0 || len(listing.Prefixes) > 0
}

// wantCounts 判定请求是否要计数。
func wantCounts(r *http.Request) bool {
	v := strings.ToLower(r.URL.Query().Get("withCounts"))
	return v == "1" || v == "true" || v == "yes"
}

// wantRaw 判定是否要原样回正文。
func wantRaw(r *http.Request) bool {
	v := strings.ToLower(r.URL.Query().Get("raw"))
	if v == "1" || v == "true" || v == "yes" {
		return true
	}
	return strings.Contains(strings.ToLower(r.Header.Get("Accept")), "text/markdown")
}

// trimPrefix 去掉前缀；顺带把尾部的 / 收干净。
func trimPrefix(key, prefix string) string {
	return strings.TrimSuffix(strings.TrimPrefix(key, prefix), "/")
}

// stamp 把时间写成秒级 RFC3339；零值回空串。
func stamp(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}
