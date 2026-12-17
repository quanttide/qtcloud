// Package handler 提供 HTTP 处理器。
//
// 产品入口清单读接口公开无鉴权（含 CORS 与 Cache-Control: public, max-age=60），
// 写接口（PUT /products/{product}、PUT/DELETE /products/{product}/surfaces/{surface}）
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

	"github.com/quanttide/qtcloud-provider/internal/store"
)

// 种子数据：当前三处硬编码清单合并后的产品记录。
//
//go:embed seed/products.json
var seedRaw []byte

// collection 是产品记录在持久层的集合名。
const collection = "products"

// validSurface 判定端是否在三端内。
func validSurface(s string) bool {
	return s == "lite" || s == "studio" || s == "site"
}

// Surface 是产品在某一端的入口。
type Surface struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description"`
	URL         string `json:"url,omitempty"`
	Status      string `json:"status"`
	// Order 用指针是为了区分“没给”与“给了 0”：缺省排最后。
	Order *int `json:"order"`
}

// Product 是一条产品记录，键为 ID。
type Product struct {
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

// Products 是产品入口清单的读写处理器。
type Products struct {
	st   store.Store
	auth *Auth
}

// NewProducts 构造处理器。
func NewProducts(st store.Store, authenticator *Auth) *Products {
	return &Products{st: st, auth: authenticator}
}

// Register 挂载产品入口读写与 CORS 预检路由。
func (p *Products) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /products", p.list)
	mux.HandleFunc("GET /products/{product}", p.get)
	mux.HandleFunc("PUT /products/{product}", p.put)
	mux.HandleFunc("PUT /products/{product}/surfaces/{surface}", p.putSurface)
	mux.HandleFunc("DELETE /products/{product}/surfaces/{surface}", p.deleteSurface)
	mux.HandleFunc("OPTIONS /products", preflight)
	mux.HandleFunc("OPTIONS /products/{product}", preflight)
	mux.HandleFunc("OPTIONS /products/{product}/surfaces/{surface}", preflight)
}

// list 回某端的扁平清单，按 (order, id) 升序，形状即客户端要渲染的数组。
func (p *Products) list(w http.ResponseWriter, r *http.Request) {
	surface := r.URL.Query().Get("surface")
	if !validSurface(surface) {
		writeError(w, r, http.StatusNotFound, "not_found", "surface 取值须为 lite、studio 或 site")
		return
	}
	products, err := p.loadAll()
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	type row struct {
		entry Entry
		order int
	}
	rows := make([]row, 0, len(products))
	for _, prod := range products {
		s, ok := prod.Surfaces[surface]
		if !ok {
			continue
		}
		name := s.Name
		if name == "" {
			name = prod.Name
		}
		rows = append(rows, row{
			entry: Entry{
				ID:          prod.ID,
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
	writeJSON(w, r, http.StatusOK, entries)
}

// get 回单个产品记录，上架后核对与排障用。
func (p *Products) get(w http.ResponseWriter, r *http.Request) {
	raw, err := p.loadOne(r.PathValue("product"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "not_found", "产品不存在")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=60")
	writeRaw(w, r, http.StatusOK, "application/json; charset=utf-8", raw)
}

// put 创建或更新完整产品记录（管理口令保护）。
func (p *Products) put(w http.ResponseWriter, r *http.Request) {
	_, status, code, msg := p.auth.AuthenticateAdmin(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	w.Header().Set("Cache-Control", "no-store")

	pathID := r.PathValue("product")
	if pathID == "" || strings.Contains(pathID, "/") {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "产品 id 不合法")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "读取请求体失败")
		return
	}
	var prod Product
	if err := json.Unmarshal(body, &prod); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "请求体不是合法 Product JSON")
		return
	}
	if err := validateProduct(pathID, &prod); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	if err := p.ensureSeeded(); err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	encoded, err := json.MarshalIndent(prod, "", "  ")
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "序列化产品失败")
		return
	}
	if err := p.st.Put(collection, prod.ID, encoded); err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "保存产品失败: "+err.Error())
		return
	}
	writeJSON(w, r, http.StatusOK, prod)
}

// putSurface 更新单个产品的单端入口（管理口令保护）。
func (p *Products) putSurface(w http.ResponseWriter, r *http.Request) {
	_, status, code, msg := p.auth.AuthenticateAdmin(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	w.Header().Set("Cache-Control", "no-store")

	productID := r.PathValue("product")
	surfaceName := r.PathValue("surface")
	if !validSurface(surfaceName) {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "surface 取值须为 lite、studio 或 site")
		return
	}
	prod, err := p.loadProduct(productID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "not_found", "产品不存在")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "读取请求体失败")
		return
	}
	var entry Surface
	if err := json.Unmarshal(body, &entry); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "请求体不是合法 SurfaceEntry JSON")
		return
	}
	if err := validateSurfaceEntry(surfaceName, entry); err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	if err := p.ensureSeeded(); err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if prod.Surfaces == nil {
		prod.Surfaces = make(map[string]Surface)
	}
	prod.Surfaces[surfaceName] = entry
	encoded, err := json.MarshalIndent(prod, "", "  ")
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "序列化产品失败")
		return
	}
	if err := p.st.Put(collection, prod.ID, encoded); err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "保存产品失败: "+err.Error())
		return
	}
	writeJSON(w, r, http.StatusOK, prod)
}

// deleteSurface 下架单个产品的单端入口（管理口令保护）。
func (p *Products) deleteSurface(w http.ResponseWriter, r *http.Request) {
	_, status, code, msg := p.auth.AuthenticateAdmin(r)
	if status != 0 {
		writeError(w, r, status, code, msg)
		return
	}
	w.Header().Set("Cache-Control", "no-store")

	productID := r.PathValue("product")
	surfaceName := r.PathValue("surface")
	if !validSurface(surfaceName) {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "surface 取值须为 lite、studio 或 site")
		return
	}
	prod, err := p.loadProduct(productID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "not_found", "产品不存在")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	if err := p.ensureSeeded(); err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	delete(prod.Surfaces, surfaceName)
	encoded, err := json.MarshalIndent(prod, "", "  ")
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "序列化产品失败")
		return
	}
	if err := p.st.Put(collection, prod.ID, encoded); err != nil {
		writeError(w, r, http.StatusInternalServerError, "internal_error", "保存产品失败: "+err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func validateProduct(pathID string, prod *Product) error {
	if prod.ID == "" || strings.Contains(prod.ID, "/") {
		return errors.New("id 必填且不能含 /")
	}
	if prod.ID != pathID {
		return errors.New("id 必须与路径一致")
	}
	if strings.TrimSpace(prod.Name) == "" {
		return errors.New("name 不能为空")
	}
	if len(prod.Surfaces) == 0 {
		return errors.New("surfaces 不能为空")
	}
	for surfaceName, entry := range prod.Surfaces {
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

// ensureSeeded 在 store 尚无任何产品记录时先把内嵌种子落库，避免首次写入顶掉其余种子产品。
func (p *Products) ensureSeeded() error {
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

func (p *Products) loadProduct(id string) (*Product, error) {
	raw, err := p.loadOne(id)
	if err != nil {
		return nil, err
	}
	var prod Product
	if err := json.Unmarshal(raw, &prod); err != nil {
		return nil, fmt.Errorf("解析产品记录: %w", err)
	}
	return &prod, nil
}

// loadAll 读全部产品：store 有记录就以 store 为准，一条没有才回退种子；
// store 报错一律上报，不拿种子冒充读到的数据。
func (p *Products) loadAll() ([]Product, error) {
	raw, err := p.st.List(collection)
	if err != nil {
		return nil, err
	}
	if isEmptyList(raw) {
		return seedProducts()
	}
	var products []Product
	if err := json.Unmarshal(raw, &products); err != nil {
		return nil, fmt.Errorf("解析产品清单: %w", err)
	}
	return products, nil
}

// loadOne 读一条产品：store 没有才回退种子，种子也没有才是真不存在。
func (p *Products) loadOne(id string) ([]byte, error) {
	raw, err := p.st.Get(collection, id)
	if err == nil {
		return raw, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}
	records, err := seedRecords()
	if err != nil {
		return nil, err
	}
	if rec, ok := records[id]; ok {
		return rec, nil
	}
	return nil, store.ErrNotFound
}

// seedRecords 读种子记录，形如 {"records":{id:产品}}，与 file 驱动落盘格式一致，
// 可直接拷进 data/products.json 当初始数据。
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

// seedProducts 把种子记录解析成产品；展示顺序由读接口按 order 排，这里不排。
func seedProducts() ([]Product, error) {
	records, err := seedRecords()
	if err != nil {
		return nil, err
	}
	products := make([]Product, 0, len(records))
	for _, raw := range records {
		var prod Product
		if err := json.Unmarshal(raw, &prod); err != nil {
			return nil, fmt.Errorf("解析种子产品: %w", err)
		}
		products = append(products, prod)
	}
	return products, nil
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
