// Package handler 提供 HTTP 处理器。
//
// 应用入口清单读接口公开无鉴权（含 CORS 与 Cache-Control: public, max-age=60），
// 写接口（PUT /apps/{app}、PUT/DELETE /apps/{app}/surfaces/{surface}）
// 由管理口令保护。
package handler

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

// 种子数据：当前三处硬编码清单合并后的应用记录。
//
//go:embed seed/apps.json
var seedRaw []byte

const (
	// collection 是应用记录在持久层的集合名。
	collection = "apps"
)

// validSurface 判定端是否在三端内。
func validSurface(s string) bool {
	return s == "lite" || s == "studio" || s == "site"
}

// Surface 是应用在某一端的入口。
type Surface struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description"`
	URL         string `json:"url,omitempty"`
	Status      string `json:"status"`
	// Order 用指针是为了区分“没给”与“给了 0”：缺省排最后。
	Order *int `json:"order"`
}

// App 是一条应用记录，键为 ID。
type App struct {
	ID        string             `json:"id"`
	Name      string             `json:"name"`
	Surfaces  map[string]Surface `json:"surfaces"`
	UpdatedAt string             `json:"updatedAt,omitempty"`
}

// Entry 是读接口投影给客户端的形状，与三端内置兜底数组一致。
type Entry struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	URL         string `json:"url,omitempty"`
	Status      string `json:"status"`
}

// Apps 是应用入口清单的读写处理器。
type Apps struct {
	st   storage.Storage
	auth *Auth
}

// NewApps 构造处理器。
func NewApps(st storage.Storage, authenticator *Auth) *Apps {
	return &Apps{st: st, auth: authenticator}
}

// Register 挂载应用入口读写与 CORS 预检路由。
func (p *Apps) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /apps", p.list)
	mux.HandleFunc("GET /apps/{app}", p.get)
	mux.HandleFunc("PUT /apps/{app}", p.put)
	mux.HandleFunc("PUT /apps/{app}/surfaces/{surface}", p.putSurface)
	mux.HandleFunc("DELETE /apps/{app}/surfaces/{surface}", p.deleteSurface)

}

// list 回某端的扁平清单，按 (order, id) 升序，形状即客户端要渲染的数组。
func (p *Apps) list(w http.ResponseWriter, r *http.Request) {
	surface := r.URL.Query().Get("surface")
	if !validSurface(surface) {
		httpx.WriteError(w, httpx.Nested, http.StatusNotFound, "not_found", "surface 取值须为 lite、studio 或 site")
		return
	}
	apps, err := p.loadAll()
	if err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	type row struct {
		entry Entry
		order int
	}
	rows := make([]row, 0, len(apps))
	for _, app := range apps {
		s, ok := app.Surfaces[surface]
		if !ok {
			continue
		}
		name := s.Name
		if name == "" {
			name = app.Name
		}
		rows = append(rows, row{
			entry: Entry{
				ID:          app.ID,
				Name:        name,
				Description: s.Description,
				URL:         s.URL,
				Status:      s.Status,
			},
			order: orderOf(s),
		})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].order != rows[j].order {
			return rows[i].order < rows[j].order
		}
		return rows[i].entry.ID < rows[j].entry.ID
	})
	entries := make([]Entry, 0, len(rows))
	for _, rw := range rows {
		entries = append(entries, rw.entry)
	}

	w.Header().Set("Cache-Control", "public, max-age=60")
	httpx.WriteJSON(w, http.StatusOK, entries)
}

// get 回单个应用记录，上架后核对与排障用。
func (p *Apps) get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("app")
	raw, err := p.loadOne(id)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			httpx.WriteError(w, httpx.Nested, http.StatusNotFound, "not_found", "应用不存在")
			return
		}
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=60")
	httpx.WriteRaw(w, http.StatusOK, "application/json; charset=utf-8", raw)
}

// put 创建或更新完整应用记录（管理口令保护）。
func (p *Apps) put(w http.ResponseWriter, r *http.Request) {
	_, status, code, msg := p.auth.AuthenticateAdmin(r)
	if status != 0 {
		httpx.WriteError(w, httpx.Nested, status, code, msg)
		return
	}
	w.Header().Set("Cache-Control", "no-store")

	pathID := r.PathValue("app")
	if pathID == "" || strings.Contains(pathID, "/") {
		httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", "应用 id 不合法")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", "读取请求体失败")
		return
	}
	var app App
	if err := json.Unmarshal(body, &app); err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", "请求体不是合法 App JSON")
		return
	}
	if err := validateApp(pathID, &app); err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	if err := p.ensureSeeded(); err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	encoded, err := json.MarshalIndent(app, "", "  ")
	if err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", "序列化应用失败")
		return
	}
	if err := p.st.Put(collection, app.ID, encoded); err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", "保存应用失败: "+err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, app)
}

// putSurface 更新单个应用的单端入口（管理口令保护）。
func (p *Apps) putSurface(w http.ResponseWriter, r *http.Request) {
	_, status, code, msg := p.auth.AuthenticateAdmin(r)
	if status != 0 {
		httpx.WriteError(w, httpx.Nested, status, code, msg)
		return
	}
	w.Header().Set("Cache-Control", "no-store")

	appID := r.PathValue("app")
	surfaceName := r.PathValue("surface")
	if !validSurface(surfaceName) {
		httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", "surface 取值须为 lite、studio 或 site")
		return
	}
	app, err := p.loadApp(appID)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			httpx.WriteError(w, httpx.Nested, http.StatusNotFound, "not_found", "应用不存在")
			return
		}
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", "读取请求体失败")
		return
	}
	var entry Surface
	if err := json.Unmarshal(body, &entry); err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", "请求体不是合法 SurfaceEntry JSON")
		return
	}
	if err := validateSurfaceEntry(surfaceName, entry); err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	if err := p.ensureSeeded(); err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if app.Surfaces == nil {
		app.Surfaces = make(map[string]Surface)
	}
	app.Surfaces[surfaceName] = entry
	encoded, err := json.MarshalIndent(app, "", "  ")
	if err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", "序列化应用失败")
		return
	}
	if err := p.st.Put(collection, app.ID, encoded); err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", "保存应用失败: "+err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, app)
}

// deleteSurface 下架单个应用的单端入口（管理口令保护）。
func (p *Apps) deleteSurface(w http.ResponseWriter, r *http.Request) {
	_, status, code, msg := p.auth.AuthenticateAdmin(r)
	if status != 0 {
		httpx.WriteError(w, httpx.Nested, status, code, msg)
		return
	}
	w.Header().Set("Cache-Control", "no-store")

	appID := r.PathValue("app")
	surfaceName := r.PathValue("surface")
	if !validSurface(surfaceName) {
		httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", "surface 取值须为 lite、studio 或 site")
		return
	}
	app, err := p.loadApp(appID)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			httpx.WriteError(w, httpx.Nested, http.StatusNotFound, "not_found", "应用不存在")
			return
		}
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	if err := p.ensureSeeded(); err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	delete(app.Surfaces, surfaceName)
	encoded, err := json.MarshalIndent(app, "", "  ")
	if err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", "序列化应用失败")
		return
	}
	if err := p.st.Put(collection, app.ID, encoded); err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", "保存应用失败: "+err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func validateApp(pathID string, app *App) error {
	if app.ID == "" || strings.Contains(app.ID, "/") {
		return errors.New("id 必填且不能含 /")
	}
	if app.ID != pathID {
		return errors.New("id 必须与路径一致")
	}
	if strings.TrimSpace(app.Name) == "" {
		return errors.New("name 不能为空")
	}
	if len(app.Surfaces) == 0 {
		return errors.New("surfaces 不能为空")
	}
	for surfaceName, entry := range app.Surfaces {
		if !validSurface(surfaceName) {
			return fmt.Errorf("surfaces 键 %q 不合法，仅允许 lite、studio、site", surfaceName)
		}
		if err := validateSurfaceEntry(surfaceName, entry); err != nil {
			return err
		}
	}
	return nil
}

func validateSurfaceEntry(surfaceName string, entry Surface) error {
	if entry.Status != "live" && entry.Status != "planned" {
		return fmt.Errorf("surfaces.%s.status 只能为 live 或 planned", surfaceName)
	}
	if strings.TrimSpace(entry.Description) == "" {
		return fmt.Errorf("surfaces.%s.description 不能为空", surfaceName)
	}
	if entry.Status == "live" {
		if strings.TrimSpace(entry.URL) == "" {
			return fmt.Errorf("surfaces.%s.status 为 live 时 url 必填", surfaceName)
		}
		u, err := url.Parse(entry.URL)
		if err != nil || u.Scheme != "https" || u.Host == "" {
			return fmt.Errorf("surfaces.%s.url 必须为合法 https 地址", surfaceName)
		}
	} else if strings.TrimSpace(entry.URL) != "" {
		return fmt.Errorf("surfaces.%s.status 为 planned 时不能提供 url", surfaceName)
	}
	if entry.Order == nil || *entry.Order <= 0 {
		return fmt.Errorf("surfaces.%s.order 必须为正整数", surfaceName)
	}
	return nil
}

// ensureSeeded 在 store 尚无任何应用记录时先把内嵌种子落库，避免首次写入顶掉其余种子应用。
func (p *Apps) ensureSeeded() error {
	raw, err := p.st.List(collection)
	if err != nil {
		return err
	}
	if !isEmptyList(raw) {
		return nil
	}
	records, err := seedRecords()
	if err != nil {
		return err
	}
	for id, rec := range records {
		if err := p.st.Put(collection, id, rec); err != nil {
			return err
		}
	}
	return nil
}

func (p *Apps) loadApp(id string) (*App, error) {
	raw, err := p.loadOne(id)
	if err != nil {
		return nil, err
	}
	var app App
	if err := json.Unmarshal(raw, &app); err != nil {
		return nil, fmt.Errorf("解析应用记录: %w", err)
	}
	return &app, nil
}

// loadAll 读全部应用：apps 集合为准，空时回退种子；store 报错一律上报，不拿种子冒充读到的数据。
func (p *Apps) loadAll() ([]App, error) {
	apps, found, err := p.loadCollection(collection)
	if err != nil {
		return nil, err
	}
	if found {
		return apps, nil
	}
	return seedApps()
}

func (p *Apps) loadCollection(name string) ([]App, bool, error) {
	raw, err := p.st.List(name)
	if err != nil {
		return nil, false, err
	}
	if isEmptyList(raw) {
		return nil, false, nil
	}
	var apps []App
	if err := json.Unmarshal(raw, &apps); err != nil {
		return nil, false, fmt.Errorf("解析应用清单: %w", err)
	}
	return apps, true, nil
}

// loadOne 读一条应用：apps 集合 → 种子。
func (p *Apps) loadOne(id string) ([]byte, error) {
	raw, err := p.st.Get(collection, id)
	if err == nil {
		return raw, nil
	}
	if !errors.Is(err, storage.ErrNotFound) {
		return nil, err
	}
	records, err := seedRecords()
	if err != nil {
		return nil, err
	}
	if rec, ok := records[id]; ok {
		return rec, nil
	}
	return nil, storage.ErrNotFound
}

// seedRecords 读种子记录，形如 {"records":{id:应用}}，与 file 驱动落盘格式一致，
// 可直接拷进 data/apps.json 当初始数据。
func seedRecords() (map[string]json.RawMessage, error) {
	var wrap struct {
		Records map[string]json.RawMessage `json:"records"`
	}
	if err := json.Unmarshal(seedRaw, &wrap); err != nil {
		return nil, fmt.Errorf("解析种子数据: %w", err)
	}
	if wrap.Records == nil {
		return nil, errors.New("种子数据没有 records")
	}
	return wrap.Records, nil
}

// seedApps 把种子记录解析成应用；展示顺序由读接口按 order 排，这里不排。
func seedApps() ([]App, error) {
	records, err := seedRecords()
	if err != nil {
		return nil, err
	}
	apps := make([]App, 0, len(records))
	for _, raw := range records {
		var app App
		if err := json.Unmarshal(raw, &app); err != nil {
			return nil, fmt.Errorf("解析种子应用: %w", err)
		}
		apps = append(apps, app)
	}
	return apps, nil
}

// orderOf 取端内顺序；缺 order 的记录排最后（写入已校验，这里只为读兜底）。
func orderOf(s Surface) int {
	if s.Order == nil {
		return math.MaxInt
	}
	return *s.Order
}

// isEmptyList 判定集合是否一条记录都没有。List 空时回 "[]"。
func isEmptyList(raw []byte) bool {
	return len(raw) == 0 || string(raw) == "[]"
}
