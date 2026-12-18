package handler

// 租户、项目、类别、资源与项目级 agent 凭据的 HTTP 处理器（云 API 第 5–8 节）。

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-provider/internal/auth"
	"github.com/quanttide/qtcloud-provider/internal/store"
	"github.com/quanttide/qtcloud-provider/internal/workprovider"
)

const (
	// maxResourceJSONBytes 是 JSON 形态内联正文的上限（1 MiB）。
	maxResourceJSONBytes = 1 << 20
	// maxResourceUploadBytes 是单次写入资源的请求体上限（16 MiB）。
	maxResourceUploadBytes = 16 << 20
	// defaultResourceLimit 是列出资源时的默认单页条数。
	defaultResourceLimit = 100
	// maxResourceLimit 是列出资源时的单页条数上限。
	maxResourceLimit = 1000
)

// maxCountLimit 是 ?withCounts=1 的计数上限；超过时返回 counted: false。
var maxCountLimit = 10000

// projectsDeprecation 是项目能力过渡期的弃用提示。
const projectsDeprecation = "项目能力在 v0.2.0 下线，内容迁往 qtcloud-work workspace"

// ProjectRecord 是落桶的项目元数据（projects/<租户>/<项目>.json）。
type ProjectRecord struct {
	Name        string   `json:"name"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Categories  []string `json:"categories"`
	CreatedAt   string   `json:"createdAt"`
}

// Project 是接口返回的项目对象。
type Project struct {
	Name        string   `json:"name"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Categories  []string `json:"categories"`
	CreatedAt   string   `json:"createdAt"`
	Resources   *int     `json:"resources,omitempty"`
	UpdatedAt   string   `json:"updatedAt,omitempty"`
	Counted     *bool    `json:"counted,omitempty"`
}

// Category 是接口返回的项目内类别对象。
type Category struct {
	Name      string `json:"name"`
	Title     string `json:"title"`
	Resources *int   `json:"resources,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
	Counted   *bool  `json:"counted,omitempty"`
}

// Resource 是资源元信息（单条 JSON 形态额外带 contentType 与 content）。
type Resource struct {
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	ETag        string `json:"etag"`
	UpdatedAt   string `json:"updatedAt"`
	ContentType string `json:"contentType,omitempty"`
	Content     string `json:"content,omitempty"`
}

type projectEntry struct {
	Tenant string
	ProjectRecord
}

// ProjectsHandler 处理租户、项目、类别、资源与项目级 agent 凭据端点。
// 项目内容（资源正文）由 qtcloud-work provider 的工作区 API 持有，本处理器经 work 客户端访问。
type ProjectsHandler struct {
	st    store.Store
	auth  *Auth
	audit *auth.AuditLogger
	work  *workprovider.Client
	now   func() time.Time
}

// NewProjects 构造处理器；workClient 为 nil 时资源内容相关端点不可用。
func NewProjects(st store.Store, authenticator *Auth, audit *auth.AuditLogger, workClient *workprovider.Client) *ProjectsHandler {
	return &ProjectsHandler{
		st:    st,
		auth:  authenticator,
		audit: audit,
		work:  workClient,
		now:   time.Now,
	}
}

func writeWorkContentFailure(w http.ResponseWriter, r *http.Request, err error, notFoundMsg string) {
	var wpErr *workprovider.Error
	switch {
	case errors.Is(err, errWorkNotConfigured):
		writeError(w, r, http.StatusServiceUnavailable, "service_unavailable", "未配置 qtcloud-work 服务")
	case workprovider.IsNotFound(err):
		writeError(w, r, http.StatusNotFound, "not_found", notFoundMsg)
	case errors.As(err, &wpErr):
		writeError(w, r, http.StatusBadGateway, "upstream_unavailable", "qtcloud-work 服务不可用")
	default:
		writeError(w, r, http.StatusInternalServerError, "internal_error", "qtcloud-work 调用失败: "+err.Error())
	}
}

// Register 挂载租户、项目、类别、资源与项目级 agent 凭据路由。
func (h *ProjectsHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /tenants", h.listTenants)
	mux.HandleFunc("OPTIONS /tenants", preflight)

	mux.HandleFunc("GET /projects", deprecated(h.listProjects, projectsDeprecation))
	mux.HandleFunc("POST /projects", deprecated(h.createProject, projectsDeprecation))
	mux.HandleFunc("OPTIONS /projects", preflight)

	mux.HandleFunc("GET /projects/{project}", deprecated(h.getProject, projectsDeprecation))
	mux.HandleFunc("PATCH /projects/{project}", deprecated(h.patchProject, projectsDeprecation))
	mux.HandleFunc("DELETE /projects/{project}", deprecated(h.deleteProject, projectsDeprecation))
	mux.HandleFunc("OPTIONS /projects/{project}", preflight)

	mux.HandleFunc("GET /projects/{project}/categories", deprecated(h.listCategories, projectsDeprecation))
	mux.HandleFunc("GET /projects/{project}/categories/available", deprecated(h.listAvailableCategories, projectsDeprecation))
	mux.HandleFunc("OPTIONS /projects/{project}/categories", preflight)

	mux.HandleFunc("GET /projects/{project}/categories/{category}", deprecated(h.getCategory, projectsDeprecation))
	mux.HandleFunc("PUT /projects/{project}/categories/{category}", deprecated(h.enableCategory, projectsDeprecation))
	mux.HandleFunc("DELETE /projects/{project}/categories/{category}", deprecated(h.disableCategory, projectsDeprecation))
	mux.HandleFunc("OPTIONS /projects/{project}/categories/{category}", preflight)

	mux.HandleFunc("GET /projects/{project}/categories/{category}/resources", deprecated(h.listResources, projectsDeprecation))
	mux.HandleFunc("OPTIONS /projects/{project}/categories/{category}/resources", preflight)

	mux.HandleFunc("GET /projects/{project}/categories/{category}/resources/{resource}", deprecated(h.getResource, projectsDeprecation))
	mux.HandleFunc("PUT /projects/{project}/categories/{category}/resources/{resource}", deprecated(h.putResource, projectsDeprecation))
	mux.HandleFunc("DELETE /projects/{project}/categories/{category}/resources/{resource}", deprecated(h.deleteResource, projectsDeprecation))
	mux.HandleFunc("OPTIONS /projects/{project}/categories/{category}/resources/{resource}", preflight)

	mux.HandleFunc("POST /projects/{project}/tokens", deprecated(h.createProjectToken, projectsDeprecation))
	mux.HandleFunc("GET /projects/{project}/tokens", deprecated(h.listProjectTokens, projectsDeprecation))
	mux.HandleFunc("DELETE /projects/{project}/tokens/{tokenId}", deprecated(h.deleteProjectToken, projectsDeprecation))
	mux.HandleFunc("OPTIONS /projects/{project}/tokens", preflight)
	mux.HandleFunc("OPTIONS /projects/{project}/tokens/{tokenId}", preflight)
}

// --- 5. 租户 ---

func (h *ProjectsHandler) listTenants(w http.ResponseWriter, r *http.Request) {
	p, status, code, msg := h.auth.AuthenticateAny(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	var (
		list []auth.TenantInfo
		err  error
	)
	switch p.Kind {
	case "admin_token":
		list, err = h.auth.Tenants.ListAll()
	case "agent":
		list = []auth.TenantInfo{{Name: p.Tenant, Role: "agent"}}
	default:
		list, err = h.auth.Tenants.ListForSub(p.Sub)
	}
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读取租户列表失败: "+err.Error())
		return
	}
	writeJSON(w, r, http.StatusOK, map[string]any{"tenants": list})
}

// --- 6. 项目 ---

func (h *ProjectsHandler) listProjects(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	p, status, code, msg := h.auth.AuthenticateTenant(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	if p.IsAgent() {
		writeError(w, r, http.StatusForbidden, "forbidden", "agent 凭据无权列出项目")
		return
	}
	withCounts := r.URL.Query().Get("withCounts") == "1"

	records, err := loadTenantProjectRecords(h.st, p.Tenant)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读取项目列表失败: "+err.Error())
		return
	}
	projects := make([]Project, 0, len(records))
	for _, rec := range records {
		proj := toProjectDTO(rec.ProjectRecord)
		if withCounts {
			resCount, updatedAt, counted, err := h.countProjectResources(r.Context(), p.Tenant, rec.Name, rec.Categories)
			if err != nil {
				writeError(w, r, http.StatusInternalServerError, "internal_error", "统计项目资源失败: "+err.Error())
				return
			}
			proj.Resources = &resCount
			proj.UpdatedAt = updatedAt
			proj.Counted = &counted
		}
		projects = append(projects, proj)
	}
	writeJSON(w, r, http.StatusOK, map[string]any{
		"tenant":   p.Tenant,
		"projects": projects,
	})
}

func (h *ProjectsHandler) createProject(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	p, status, code, msg := h.auth.AuthenticateTenant(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	if !p.IsAdmin() {
		writeError(w, r, http.StatusForbidden, "forbidden", "仅 admin、owner 或管理口令可创建项目")
		return
	}
	md, err := loadMetadata(h.st)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusPreconditionFailed, "metadata_missing", "桶里没有 metadata.json")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读结构清单失败: "+err.Error())
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "读取请求体失败")
		return
	}
	var req struct {
		Name        string   `json:"name"`
		Title       string   `json:"title"`
		Description string   `json:"description"`
		Categories  []string `json:"categories"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}
	if !validName(req.Name) {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "name must match ^[a-z0-9][a-z0-9-]*$")
		return
	}
	cats, err := validateCategoriesAgainstMetadata(req.Categories, md)
	if err != nil {
		writeError(w, r, http.StatusBadRequest, "category_unknown", err.Error())
		return
	}

	key := projectMetaKey(p.Tenant, req.Name)
	if _, err := h.st.StatObject(key); err == nil {
		writeError(w, r, http.StatusConflict, "conflict", "项目已存在")
		return
	} else if !errors.Is(err, store.ErrNotFound) {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "检查项目存在性失败: "+err.Error())
		return
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = req.Name
	}
	rec := ProjectRecord{
		Name:        req.Name,
		Title:       title,
		Description: req.Description,
		Categories:  cats,
		CreatedAt:   h.now().Format(time.RFC3339),
	}

	// 工作区（workspace）以项目名命名，由 qtcloud-work provider 持有。
	workspaceCreated := false
	if h.work != nil {
		if _, err := h.work.CreateWorkspace(r.Context(), rec.Name, rec.Title, rec.Description); err != nil {
			if workprovider.IsConflict(err) {
				writeError(w, r, http.StatusConflict, "conflict", "工作区已存在")
				return
			}
			writeWorkContentFailure(w, r, err, "")
			return
		}
		workspaceCreated = true
	}

	// 建租户、项目与初始类别目录对象
	if err := h.st.PutObject(p.Tenant+"/", nil); err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "创建租户目录失败: "+err.Error())
		return
	}
	if err := h.st.PutObject(fmt.Sprintf("%s/%s/", p.Tenant, rec.Name), nil); err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "创建项目目录失败: "+err.Error())
		return
	}
	for _, cat := range cats {
		if err := h.st.PutObject(fmt.Sprintf("%s/%s/%s/", p.Tenant, rec.Name, cat), nil); err != nil {
			writeError(w, r, http.StatusInternalServerError, "internal_error", "创建类别目录失败: "+err.Error())
			return
		}
	}
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "序列化项目失败")
		return
	}
	if err := h.st.PutObject(key, raw); err != nil {
		if workspaceCreated {
			_ = h.work.DeleteWorkspace(r.Context(), rec.Name)
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", "保存项目失败: "+err.Error())
		return
	}

	h.audit.Record(r.Context(), auth.AuditEntry{
		Actor:   p.Actor(),
		Action:  "project.create",
		Tenant:  p.Tenant,
		Project: rec.Name,
		Status:  http.StatusCreated,
	})
	writeJSON(w, r, http.StatusCreated, toProjectDTO(rec))
}

func (h *ProjectsHandler) getProject(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	p, status, code, msg := h.auth.AuthenticateTenant(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	projectName := r.PathValue("project")
	if p.IsAgent() && p.Project != projectName {
		writeError(w, r, http.StatusForbidden, "forbidden", "agent 凭据无权访问该项目")
		return
	}
	rec, err := loadProjectRecord(h.st, p.Tenant, projectName)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "not_found", "项目不存在")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读取项目失败: "+err.Error())
		return
	}
	proj := toProjectDTO(*rec)
	if r.URL.Query().Get("withCounts") == "1" {
		resCount, updatedAt, counted, err := h.countProjectResources(r.Context(), p.Tenant, rec.Name, rec.Categories)
		if err != nil {
			writeError(w, r, http.StatusInternalServerError, "internal_error", "统计项目资源失败: "+err.Error())
			return
		}
		proj.Resources = &resCount
		proj.UpdatedAt = updatedAt
		proj.Counted = &counted
	}
	writeJSON(w, r, http.StatusOK, proj)
}

func (h *ProjectsHandler) patchProject(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	p, status, code, msg := h.auth.AuthenticateTenant(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	if !p.IsAdmin() {
		writeError(w, r, http.StatusForbidden, "forbidden", "仅 admin、owner 或管理口令可修改项目")
		return
	}
	projectName := r.PathValue("project")
	rec, err := loadProjectRecord(h.st, p.Tenant, projectName)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "not_found", "项目不存在")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读取项目失败: "+err.Error())
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "读取请求体失败")
		return
	}
	var req struct {
		Name        *string   `json:"name"`
		Title       *string   `json:"title"`
		Description *string   `json:"description"`
		Categories  *[]string `json:"categories"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}
	if req.Name != nil && *req.Name != projectName {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "name 不能修改")
		return
	}
	if req.Title != nil {
		if strings.TrimSpace(*req.Title) == "" {
			writeError(w, r, http.StatusBadRequest, "invalid_request", "title 不能为空")
			return
		}
		rec.Title = strings.TrimSpace(*req.Title)
	}
	if req.Description != nil {
		rec.Description = *req.Description
	}
	if req.Categories != nil {
		md, err := loadMetadata(h.st)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeError(w, r, http.StatusPreconditionFailed, "metadata_missing", "桶里没有 metadata.json")
				return
			}
			writeError(w, r, http.StatusInternalServerError, "internal_error", "读结构清单失败: "+err.Error())
			return
		}
		newCats, err := validateCategoriesAgainstMetadata(*req.Categories, md)
		if err != nil {
			writeError(w, r, http.StatusBadRequest, "category_unknown", err.Error())
			return
		}
		// 检查被移除的类别是否仍有资源
		newSet := make(map[string]struct{}, len(newCats))
		for _, c := range newCats {
			newSet[c] = struct{}{}
		}
		for _, oldCat := range rec.Categories {
			if _, keep := newSet[oldCat]; keep {
				continue
			}
			nonEmpty, err := h.categoryHasResources(r.Context(), p.Tenant, projectName, oldCat)
			if err != nil {
				writeError(w, r, http.StatusInternalServerError, "internal_error", "检查类别资源失败: "+err.Error())
				return
			}
			if nonEmpty {
				writeError(w, r, http.StatusConflict, "conflict", fmt.Sprintf("类别 %q 下仍有资源，不能移除", oldCat))
				return
			}
			_ = h.st.DeleteObject(fmt.Sprintf("%s/%s/%s/", p.Tenant, projectName, oldCat))
		}
		for _, c := range newCats {
			if err := h.st.PutObject(fmt.Sprintf("%s/%s/%s/", p.Tenant, projectName, c), nil); err != nil {
				writeError(w, r, http.StatusInternalServerError, "internal_error", "创建类别目录失败: "+err.Error())
				return
			}
		}
		rec.Categories = newCats
	}

	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "序列化项目失败")
		return
	}
	if err := h.st.PutObject(projectMetaKey(p.Tenant, projectName), raw); err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "保存项目失败: "+err.Error())
		return
	}
	if h.work != nil {
		title := rec.Title
		desc := rec.Description
		if _, err := h.work.UpdateWorkspace(r.Context(), projectName, &title, &desc); err != nil {
			if workprovider.IsNotFound(err) {
				if _, cerr := h.work.CreateWorkspace(r.Context(), rec.Name, rec.Title, rec.Description); cerr != nil {
					writeWorkContentFailure(w, r, cerr, "")
					return
				}
			} else {
				writeWorkContentFailure(w, r, err, "")
				return
			}
		}
	}
	h.audit.Record(r.Context(), auth.AuditEntry{
		Actor:   p.Actor(),
		Action:  "project.update",
		Tenant:  p.Tenant,
		Project: projectName,
		Status:  http.StatusOK,
	})
	writeJSON(w, r, http.StatusOK, toProjectDTO(*rec))
}

func (h *ProjectsHandler) deleteProject(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	p, status, code, msg := h.auth.AuthenticateTenant(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	if !p.IsAdmin() {
		writeError(w, r, http.StatusForbidden, "forbidden", "仅 admin、owner 或管理口令可删除项目")
		return
	}
	projectName := r.PathValue("project")
	rec, err := loadProjectRecord(h.st, p.Tenant, projectName)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "not_found", "项目不存在")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读取项目失败: "+err.Error())
		return
	}

	force := r.URL.Query().Get("force") == "1"
	if !force {
		nonEmpty, err := h.projectHasResources(r.Context(), p.Tenant, projectName, rec.Categories)
		if err != nil {
			writeError(w, r, http.StatusInternalServerError, "internal_error", "检查项目资源失败: "+err.Error())
			return
		}
		if nonEmpty {
			writeError(w, r, http.StatusConflict, "conflict", "项目非空，请携带 force=1 强制删除")
			return
		}
	}

	if h.work != nil {
		if err := h.work.DeleteWorkspace(r.Context(), projectName); err != nil && !workprovider.IsNotFound(err) {
			writeWorkContentFailure(w, r, err, "")
			return
		}
	}
	if err := h.st.DeletePrefix(fmt.Sprintf("%s/%s/", p.Tenant, projectName)); err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "删除项目内容失败: "+err.Error())
		return
	}
	_ = h.st.DeleteObject(auth.TokensKey(p.Tenant, projectName))
	if err := h.st.DeleteObject(projectMetaKey(p.Tenant, projectName)); err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "删除项目记录失败: "+err.Error())
		return
	}

	h.audit.Record(r.Context(), auth.AuditEntry{
		Actor:   p.Actor(),
		Action:  "project.delete",
		Tenant:  p.Tenant,
		Project: projectName,
		Status:  http.StatusNoContent,
	})
	w.WriteHeader(http.StatusNoContent)
}

// --- 7. 类别 ---

func (h *ProjectsHandler) listCategories(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	p, status, code, msg := h.auth.AuthenticateTenant(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	projectName := r.PathValue("project")
	if p.IsAgent() && p.Project != projectName {
		writeError(w, r, http.StatusForbidden, "forbidden", "agent 凭据无权访问该项目")
		return
	}
	rec, err := loadProjectRecord(h.st, p.Tenant, projectName)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "not_found", "项目不存在")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读取项目失败: "+err.Error())
		return
	}
	vocab := h.categoryTitleMap()
	withCounts := r.URL.Query().Get("withCounts") == "1"

	cats := make([]Category, 0, len(rec.Categories))
	for _, name := range rec.Categories {
		cat := Category{Name: name, Title: titleOrName(vocab, name)}
		if withCounts {
			resCount, updatedAt, counted, err := h.countCategoryResources(r.Context(), p.Tenant, projectName, name)
			if err != nil {
				writeError(w, r, http.StatusInternalServerError, "internal_error", "统计类别资源失败: "+err.Error())
				return
			}
			cat.Resources = &resCount
			cat.UpdatedAt = updatedAt
			cat.Counted = &counted
		}
		cats = append(cats, cat)
	}
	writeJSON(w, r, http.StatusOK, map[string]any{
		"project":    projectName,
		"categories": cats,
	})
}

func (h *ProjectsHandler) listAvailableCategories(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	p, status, code, msg := h.auth.AuthenticateTenant(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	projectName := r.PathValue("project")
	if p.IsAgent() && p.Project != projectName {
		writeError(w, r, http.StatusForbidden, "forbidden", "agent 凭据无权访问该项目")
		return
	}
	if _, err := loadProjectRecord(h.st, p.Tenant, projectName); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "not_found", "项目不存在")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读取项目失败: "+err.Error())
		return
	}
	md, err := loadMetadata(h.st)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusPreconditionFailed, "metadata_missing", "桶里没有 metadata.json")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读结构清单失败: "+err.Error())
		return
	}
	writeJSON(w, r, http.StatusOK, map[string]any{
		"project":    projectName,
		"categories": md.Categories,
	})
}

func (h *ProjectsHandler) getCategory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	p, status, code, msg := h.auth.AuthenticateTenant(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	projectName := r.PathValue("project")
	categoryName := r.PathValue("category")
	if p.IsAgent() && p.Project != projectName {
		writeError(w, r, http.StatusForbidden, "forbidden", "agent 凭据无权访问该项目")
		return
	}
	rec, err := loadProjectRecord(h.st, p.Tenant, projectName)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "not_found", "项目不存在")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读取项目失败: "+err.Error())
		return
	}
	if !containsString(rec.Categories, categoryName) {
		writeError(w, r, http.StatusNotFound, "not_found", "该项目未启用该类别")
		return
	}
	cat := Category{Name: categoryName, Title: titleOrName(h.categoryTitleMap(), categoryName)}
	if r.URL.Query().Get("withCounts") == "1" {
		resCount, updatedAt, counted, err := h.countCategoryResources(r.Context(), p.Tenant, projectName, categoryName)
		if err != nil {
			writeError(w, r, http.StatusInternalServerError, "internal_error", "统计类别资源失败: "+err.Error())
			return
		}
		cat.Resources = &resCount
		cat.UpdatedAt = updatedAt
		cat.Counted = &counted
	}
	writeJSON(w, r, http.StatusOK, cat)
}

func (h *ProjectsHandler) enableCategory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	p, status, code, msg := h.auth.AuthenticateTenant(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	if !p.IsAdmin() {
		writeError(w, r, http.StatusForbidden, "forbidden", "仅 admin、owner 或管理口令可启用类别")
		return
	}
	projectName := r.PathValue("project")
	categoryName := r.PathValue("category")
	rec, err := loadProjectRecord(h.st, p.Tenant, projectName)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "not_found", "项目不存在")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读取项目失败: "+err.Error())
		return
	}
	md, err := loadMetadata(h.st)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusPreconditionFailed, "metadata_missing", "桶里没有 metadata.json")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读结构清单失败: "+err.Error())
		return
	}
	title, ok := lookupCategoryTitle(md, categoryName)
	if !ok {
		writeError(w, r, http.StatusBadRequest, "category_unknown", fmt.Sprintf("类别 %q 不在结构清单词表内", categoryName))
		return
	}

	if err := h.st.PutObject(fmt.Sprintf("%s/%s/%s/", p.Tenant, projectName, categoryName), nil); err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "创建类别目录失败: "+err.Error())
		return
	}
	if !containsString(rec.Categories, categoryName) {
		rec.Categories = append(rec.Categories, categoryName)
		raw, err := json.MarshalIndent(rec, "", "  ")
		if err != nil {
			writeError(w, r, http.StatusInternalServerError, "internal_error", "序列化项目失败")
			return
		}
		if err := h.st.PutObject(projectMetaKey(p.Tenant, projectName), raw); err != nil {
			writeError(w, r, http.StatusInternalServerError, "internal_error", "保存项目失败: "+err.Error())
			return
		}
	}

	h.audit.Record(r.Context(), auth.AuditEntry{
		Actor:    p.Actor(),
		Action:   "category.enable",
		Tenant:   p.Tenant,
		Project:  projectName,
		Category: categoryName,
		Status:   http.StatusOK,
	})
	writeJSON(w, r, http.StatusOK, Category{Name: categoryName, Title: title})
}

func (h *ProjectsHandler) disableCategory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	p, status, code, msg := h.auth.AuthenticateTenant(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	if !p.IsAdmin() {
		writeError(w, r, http.StatusForbidden, "forbidden", "仅 admin、owner 或管理口令可停用类别")
		return
	}
	projectName := r.PathValue("project")
	categoryName := r.PathValue("category")
	rec, err := loadProjectRecord(h.st, p.Tenant, projectName)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "not_found", "项目不存在")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读取项目失败: "+err.Error())
		return
	}
	if !containsString(rec.Categories, categoryName) {
		writeError(w, r, http.StatusNotFound, "not_found", "该项目未启用该类别")
		return
	}
	nonEmpty, err := h.categoryHasResources(r.Context(), p.Tenant, projectName, categoryName)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "检查类别资源失败: "+err.Error())
		return
	}
	if nonEmpty {
		writeError(w, r, http.StatusConflict, "conflict", "类别下仍有资源，请先删除资源")
		return
	}

	nextCats := make([]string, 0, len(rec.Categories))
	for _, c := range rec.Categories {
		if c != categoryName {
			nextCats = append(nextCats, c)
		}
	}
	rec.Categories = nextCats
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "序列化项目失败")
		return
	}
	if err := h.st.PutObject(projectMetaKey(p.Tenant, projectName), raw); err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "保存项目失败: "+err.Error())
		return
	}
	_ = h.st.DeleteObject(fmt.Sprintf("%s/%s/%s/", p.Tenant, projectName, categoryName))

	h.audit.Record(r.Context(), auth.AuditEntry{
		Actor:    p.Actor(),
		Action:   "category.disable",
		Tenant:   p.Tenant,
		Project:  projectName,
		Category: categoryName,
		Status:   http.StatusNoContent,
	})
	w.WriteHeader(http.StatusNoContent)
}

// --- 8. 资源 ---

func (h *ProjectsHandler) listResources(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	p, status, code, msg := h.auth.AuthenticateTenant(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	projectName := r.PathValue("project")
	categoryName := r.PathValue("category")
	if p.IsAgent() && p.Project != projectName {
		writeError(w, r, http.StatusForbidden, "forbidden", "agent 凭据无权访问该项目")
		return
	}
	if err := h.requireEnabledCategory(p.Tenant, projectName, categoryName); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "not_found", "项目或类别不存在")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	prefix := r.URL.Query().Get("prefix")
	limit := defaultResourceLimit
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		n, err := strconv.Atoi(rawLimit)
		if err != nil || n <= 0 {
			writeError(w, r, http.StatusBadRequest, "invalid_request", "limit 必须为正整数")
			return
		}
		if n > maxResourceLimit {
			n = maxResourceLimit
		}
		limit = n
	}
	var afterKey string
	if rawCursor := r.URL.Query().Get("cursor"); rawCursor != "" {
		decoded, err := decodeCursor(rawCursor)
		if err != nil {
			writeError(w, r, http.StatusBadRequest, "invalid_request", "cursor 不合法")
			return
		}
		afterKey = decoded
	}

	if h.work == nil {
		writeError(w, r, http.StatusServiceUnavailable, "service_unavailable", "未配置 qtcloud-work 服务")
		return
	}
	basePrefix := fmt.Sprintf("%s/%s/%s/", p.Tenant, projectName, categoryName)
	artifacts, err := h.work.ListArtifacts(r.Context(), projectName, categoryName)
	if err != nil {
		writeWorkContentFailure(w, r, err, "项目或类别不存在")
		return
	}
	matched := make([]Resource, 0)
	for _, art := range artifacts {
		key := basePrefix + art.Name
		if afterKey != "" && key <= afterKey {
			continue
		}
		if prefix != "" && !strings.HasPrefix(art.Name, prefix) {
			continue
		}
		matched = append(matched, Resource{
			Name:      art.Name,
			Size:      art.Size,
			ETag:      art.ETag,
			UpdatedAt: art.UpdatedAt,
		})
	}

	nextCursor := ""
	if len(matched) > limit {
		matched = matched[:limit]
		lastKey := basePrefix + matched[len(matched)-1].Name
		nextCursor = encodeCursor(lastKey)
	}

	resp := map[string]any{
		"project":   projectName,
		"category":  categoryName,
		"resources": matched,
	}
	if nextCursor != "" {
		resp["nextCursor"] = nextCursor
	}
	writeJSON(w, r, http.StatusOK, resp)
}

func (h *ProjectsHandler) getResource(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	p, status, code, msg := h.auth.AuthenticateTenant(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	projectName := r.PathValue("project")
	categoryName := r.PathValue("category")
	resourceName := r.PathValue("resource")
	if p.IsAgent() && p.Project != projectName {
		writeError(w, r, http.StatusForbidden, "forbidden", "agent 凭据无权访问该项目")
		return
	}
	if !validResourceName(resourceName) {
		writeError(w, r, http.StatusNotFound, "not_found", "资源不存在")
		return
	}
	if err := h.requireEnabledCategory(p.Tenant, projectName, categoryName); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "not_found", "项目或类别不存在")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	if h.work == nil {
		writeError(w, r, http.StatusServiceUnavailable, "service_unavailable", "未配置 qtcloud-work 服务")
		return
	}
	data, meta, err := h.work.GetArtifact(r.Context(), projectName, categoryName, resourceName)
	if err != nil {
		writeWorkContentFailure(w, r, err, "资源不存在")
		return
	}

	rawParam := r.URL.Query().Get("raw")
	rawMode := rawParam == "1" || (rawParam != "0" && strings.Contains(r.Header.Get("Accept"), "text/markdown"))
	if rawMode {
		writeRaw(w, r, http.StatusOK, "text/markdown; charset=utf-8", data)
		return
	}
	if len(data) > maxResourceJSONBytes {
		writeError(w, r, http.StatusRequestEntityTooLarge, "payload_too_large", "正文超过 1 MiB，请使用 raw=1 获取原文")
		return
	}

	writeJSON(w, r, http.StatusOK, Resource{
		Name:        resourceName,
		Size:        meta.Size,
		ETag:        meta.ETag,
		UpdatedAt:   meta.UpdatedAt,
		ContentType: inferContentType(resourceName),
		Content:     string(data),
	})
}

func (h *ProjectsHandler) putResource(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	p, status, code, msg := h.auth.AuthenticateTenant(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	projectName := r.PathValue("project")
	categoryName := r.PathValue("category")
	resourceName := r.PathValue("resource")
	if p.IsAgent() && p.Project != projectName {
		writeError(w, r, http.StatusForbidden, "forbidden", "agent 凭据无权写入该项目")
		return
	}
	if !validResourceName(resourceName) {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "资源名不合法")
		return
	}
	if err := h.requireEnabledCategory(p.Tenant, projectName, categoryName); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "not_found", "项目或类别未启用")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, maxResourceUploadBytes+1))
	if err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "读取请求体失败")
		return
	}
	if len(body) > maxResourceUploadBytes {
		writeError(w, r, http.StatusRequestEntityTooLarge, "payload_too_large", "资源正文超过 16 MiB 上限")
		return
	}

	if h.work == nil {
		writeError(w, r, http.StatusServiceUnavailable, "service_unavailable", "未配置 qtcloud-work 服务")
		return
	}
	ifMatch := strings.TrimSpace(r.Header.Get("If-Match"))
	obj, err := h.work.PutArtifact(r.Context(), projectName, categoryName, resourceName, body, ifMatch)
	if err != nil {
		if workprovider.IsConflict(err) {
			writeError(w, r, http.StatusConflict, "etag_mismatch", "If-Match 与当前对象 ETag 不符")
			return
		}
		writeWorkContentFailure(w, r, err, "项目或类别未启用")
		return
	}

	h.audit.Record(r.Context(), auth.AuditEntry{
		Actor:    p.Actor(),
		Action:   "resource.put",
		Tenant:   p.Tenant,
		Project:  projectName,
		Category: categoryName,
		Resource: resourceName,
		Status:   http.StatusOK,
	})
	writeJSON(w, r, http.StatusOK, Resource{
		Name:      resourceName,
		Size:      obj.Size,
		ETag:      obj.ETag,
		UpdatedAt: obj.UpdatedAt,
	})
}

func (h *ProjectsHandler) deleteResource(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	p, status, code, msg := h.auth.AuthenticateTenant(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	projectName := r.PathValue("project")
	categoryName := r.PathValue("category")
	resourceName := r.PathValue("resource")
	if p.IsAgent() && p.Project != projectName {
		writeError(w, r, http.StatusForbidden, "forbidden", "agent 凭据无权删除该项目资源")
		return
	}
	if !validResourceName(resourceName) {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "资源名不合法")
		return
	}
	if err := h.requireEnabledCategory(p.Tenant, projectName, categoryName); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "not_found", "项目或类别不存在")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	if h.work == nil {
		writeError(w, r, http.StatusServiceUnavailable, "service_unavailable", "未配置 qtcloud-work 服务")
		return
	}
	if err := h.work.DeleteArtifact(r.Context(), projectName, categoryName, resourceName); err != nil {
		writeWorkContentFailure(w, r, err, "项目或类别不存在")
		return
	}

	h.audit.Record(r.Context(), auth.AuditEntry{
		Actor:    p.Actor(),
		Action:   "resource.delete",
		Tenant:   p.Tenant,
		Project:  projectName,
		Category: categoryName,
		Resource: resourceName,
		Status:   http.StatusNoContent,
	})
	w.WriteHeader(http.StatusNoContent)
}

// --- 项目级 agent 凭据管理 ---

func (h *ProjectsHandler) createProjectToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	p, status, code, msg := h.auth.AuthenticateTenant(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	if !p.IsAdmin() {
		writeError(w, r, http.StatusForbidden, "forbidden", "仅 admin、owner 或管理口令可签发项目凭据")
		return
	}
	projectName := r.PathValue("project")
	if _, err := loadProjectRecord(h.st, p.Tenant, projectName); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "not_found", "项目不存在")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读取项目失败: "+err.Error())
		return
	}

	var req auth.TokenCreateRequest
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "读取请求体失败")
		return
	}
	if len(strings.TrimSpace(string(body))) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			writeError(w, r, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
			return
		}
	}

	created, err := h.auth.Tokens.Generate(p.Tenant, projectName, req)
	if err != nil {
		if errors.Is(err, auth.ErrUnauthorized) {
			writeError(w, r, http.StatusBadRequest, "invalid_request", err.Error())
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", "签发项目凭据失败: "+err.Error())
		return
	}

	h.audit.Record(r.Context(), auth.AuditEntry{
		Actor:   p.Actor(),
		Action:  "token.create",
		Tenant:  p.Tenant,
		Project: projectName,
		Status:  http.StatusCreated,
	})
	writeJSON(w, r, http.StatusCreated, created)
}

func (h *ProjectsHandler) listProjectTokens(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	p, status, code, msg := h.auth.AuthenticateTenant(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	if !p.IsAdmin() {
		writeError(w, r, http.StatusForbidden, "forbidden", "仅 admin、owner 或管理口令可查看项目凭据")
		return
	}
	projectName := r.PathValue("project")
	if _, err := loadProjectRecord(h.st, p.Tenant, projectName); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "not_found", "项目不存在")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读取项目失败: "+err.Error())
		return
	}
	views, err := h.auth.Tokens.List(p.Tenant, projectName)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读取项目凭据失败: "+err.Error())
		return
	}
	writeJSON(w, r, http.StatusOK, map[string]any{
		"project": projectName,
		"tokens":  views,
	})
}

func (h *ProjectsHandler) deleteProjectToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	p, status, code, msg := h.auth.AuthenticateTenant(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	if !p.IsAdmin() {
		writeError(w, r, http.StatusForbidden, "forbidden", "仅 admin、owner 或管理口令可吊销项目凭据")
		return
	}
	projectName := r.PathValue("project")
	tokenID := r.PathValue("tokenId")
	if _, err := loadProjectRecord(h.st, p.Tenant, projectName); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "not_found", "项目不存在")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", "读取项目失败: "+err.Error())
		return
	}
	if err := h.auth.Tokens.Revoke(p.Tenant, projectName, tokenID); err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "吊销项目凭据失败: "+err.Error())
		return
	}
	h.audit.Record(r.Context(), auth.AuditEntry{
		Actor:   p.Actor(),
		Action:  "token.revoke",
		Tenant:  p.Tenant,
		Project: projectName,
		Status:  http.StatusNoContent,
	})
	w.WriteHeader(http.StatusNoContent)
}

// --- 内部辅助 ---

func projectMetaKey(tenant, project string) string {
	return fmt.Sprintf("projects/%s/%s.json", tenant, project)
}

func loadProjectRecord(st store.Store, tenant, project string) (*ProjectRecord, error) {
	raw, err := st.GetObject(projectMetaKey(tenant, project))
	if err != nil {
		return nil, err
	}
	var rec ProjectRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		return nil, fmt.Errorf("解析项目记录失败: %w", err)
	}
	if rec.Categories == nil {
		rec.Categories = []string{}
	}
	return &rec, nil
}

func loadTenantProjectRecords(st store.Store, tenant string) ([]projectEntry, error) {
	prefix := fmt.Sprintf("projects/%s/", tenant)
	listing, err := st.ListObjects(prefix, "")
	if err != nil {
		return nil, err
	}
	out := make([]projectEntry, 0)
	for _, obj := range listing.Objects {
		if !strings.HasSuffix(obj.Key, ".json") || strings.HasSuffix(obj.Key, ".tokens.json") {
			continue
		}
		name := strings.TrimSuffix(strings.TrimPrefix(obj.Key, prefix), ".json")
		if name == "" || strings.Contains(name, "/") {
			continue
		}
		raw, err := st.GetObject(obj.Key)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				continue
			}
			return nil, err
		}
		var rec ProjectRecord
		if err := json.Unmarshal(raw, &rec); err != nil {
			return nil, fmt.Errorf("解析项目 %s 失败: %w", obj.Key, err)
		}
		if rec.Categories == nil {
			rec.Categories = []string{}
		}
		out = append(out, projectEntry{Tenant: tenant, ProjectRecord: rec})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func loadAllProjectRecords(st store.Store) ([]projectEntry, error) {
	listing, err := st.ListObjects("projects/", "")
	if err != nil {
		return nil, err
	}
	out := make([]projectEntry, 0)
	for _, obj := range listing.Objects {
		if !strings.HasSuffix(obj.Key, ".json") || strings.HasSuffix(obj.Key, ".tokens.json") {
			continue
		}
		rel := strings.TrimSuffix(strings.TrimPrefix(obj.Key, "projects/"), ".json")
		parts := strings.Split(rel, "/")
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			continue
		}
		raw, err := st.GetObject(obj.Key)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				continue
			}
			return nil, err
		}
		var rec ProjectRecord
		if err := json.Unmarshal(raw, &rec); err != nil {
			return nil, fmt.Errorf("解析项目 %s 失败: %w", obj.Key, err)
		}
		if rec.Categories == nil {
			rec.Categories = []string{}
		}
		out = append(out, projectEntry{Tenant: parts[0], ProjectRecord: rec})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Tenant != out[j].Tenant {
			return out[i].Tenant < out[j].Tenant
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

func loadMetadata(st store.Store) (*Metadata, error) {
	raw, err := st.GetObject(metadataKey)
	if err != nil {
		return nil, err
	}
	var md Metadata
	if err := json.Unmarshal(raw, &md); err != nil {
		return nil, errors.New("清单不是合法 JSON")
	}
	return &md, nil
}

func validateCategoriesAgainstMetadata(cats []string, md *Metadata) ([]string, error) {
	vocab := make(map[string]struct{}, len(md.Categories))
	for _, c := range md.Categories {
		vocab[c.Name] = struct{}{}
	}
	seen := make(map[string]struct{}, len(cats))
	out := make([]string, 0, len(cats))
	for _, c := range cats {
		if _, ok := vocab[c]; !ok {
			return nil, fmt.Errorf("类别 %q 不在结构清单词表内", c)
		}
		if _, dup := seen[c]; dup {
			continue
		}
		seen[c] = struct{}{}
		out = append(out, c)
	}
	return out, nil
}

func lookupCategoryTitle(md *Metadata, name string) (string, bool) {
	for _, c := range md.Categories {
		if c.Name == name {
			return c.Title, true
		}
	}
	return "", false
}

func (h *ProjectsHandler) categoryTitleMap() map[string]string {
	md, err := loadMetadata(h.st)
	if err != nil {
		return nil
	}
	m := make(map[string]string, len(md.Categories))
	for _, c := range md.Categories {
		m[c.Name] = c.Title
	}
	return m
}

func titleOrName(m map[string]string, name string) string {
	if t, ok := m[name]; ok && t != "" {
		return t
	}
	return name
}

func (h *ProjectsHandler) requireEnabledCategory(tenant, project, category string) error {
	rec, err := loadProjectRecord(h.st, tenant, project)
	if err != nil {
		return err
	}
	if !containsString(rec.Categories, category) {
		return store.ErrNotFound
	}
	return nil
}

func (h *ProjectsHandler) categoryHasResources(ctx context.Context, tenant, project, category string) (bool, error) {
	if h.work == nil {
		return false, errWorkNotConfigured
	}
	artifacts, err := h.work.ListArtifacts(ctx, project, category)
	if err != nil {
		if workprovider.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	return len(artifacts) > 0, nil
}

func (h *ProjectsHandler) projectHasResources(ctx context.Context, tenant, project string, categories []string) (bool, error) {
	for _, category := range categories {
		nonEmpty, err := h.categoryHasResources(ctx, tenant, project, category)
		if err != nil {
			return false, err
		}
		if nonEmpty {
			return true, nil
		}
	}
	return false, nil
}

func (h *ProjectsHandler) countCategoryResources(ctx context.Context, tenant, project, category string) (int, string, bool, error) {
	if h.work == nil {
		return 0, "", false, errWorkNotConfigured
	}
	artifacts, err := h.work.ListArtifacts(ctx, project, category)
	if err != nil {
		if workprovider.IsNotFound(err) {
			return 0, "", true, nil
		}
		return 0, "", false, err
	}
	count := len(artifacts)
	var latest time.Time
	for _, artifact := range artifacts {
		if t := artifact.Time(); t.After(latest) {
			latest = t
		}
	}
	if count >= maxCountLimit {
		return maxCountLimit, formatTime(latest), false, nil
	}
	return count, formatTime(latest), true, nil
}

func (h *ProjectsHandler) countProjectResources(ctx context.Context, tenant, project string, categories []string) (int, string, bool, error) {
	total := 0
	counted := true
	var latest time.Time
	for _, cat := range categories {
		c, updatedAt, ok, err := h.countCategoryResources(ctx, tenant, project, cat)
		if err != nil {
			return 0, "", false, err
		}
		total += c
		if !ok {
			counted = false
		}
		if updatedAt != "" {
			if t, err := time.Parse(time.RFC3339, updatedAt); err == nil && t.After(latest) {
				latest = t
			}
		}
		if total >= maxCountLimit {
			total = maxCountLimit
			counted = false
			break
		}
	}
	return total, formatTime(latest), counted, nil
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}

func toProjectDTO(rec ProjectRecord) Project {
	cats := rec.Categories
	if cats == nil {
		cats = []string{}
	}
	return Project{
		Name:        rec.Name,
		Title:       rec.Title,
		Description: rec.Description,
		Categories:  cats,
		CreatedAt:   rec.CreatedAt,
	}
}

func inferContentType(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.HasSuffix(lower, ".md"), strings.HasSuffix(lower, ".markdown"):
		return "text/markdown; charset=utf-8"
	case strings.HasSuffix(lower, ".json"):
		return "application/json; charset=utf-8"
	case strings.HasSuffix(lower, ".txt"):
		return "text/plain; charset=utf-8"
	default:
		return "text/markdown; charset=utf-8"
	}
}

func encodeCursor(key string) string {
	raw, _ := json.Marshal(map[string]string{"key": key})
	return base64.RawURLEncoding.EncodeToString(raw)
}

func decodeCursor(cursor string) (string, error) {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return "", err
	}
	var payload struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil || payload.Key == "" {
		return "", errors.New("invalid cursor")
	}
	return payload.Key, nil
}
