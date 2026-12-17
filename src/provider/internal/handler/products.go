// Package handler 提供 HTTP 处理器。
//
// 产品入口清单只有读：入口记录由人写进桶（`products/<产品id>.json`）。
// 上一版用共享管理员口令（QTCLOUD_ADMIN_TOKEN）开的写接口已删——
// 靠一个环境变量就能改清单和桶内结构，这条路不成立；写权限等身份云凭据与项目令牌。
package handler

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"sort"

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

// allowedOrigins 是读接口的 CORS 白名单：门户与两端客户端，其余来源不回写头，由浏览器拒绝。
var allowedOrigins = []string{
	"https://cloud.quanttide.com",
	"https://lite.cloud.quanttide.com",
	"https://studio.cloud.quanttide.com",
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

// Products 是产品入口清单的读处理器。
type Products struct {
	st store.Store
}

// NewProducts 构造处理器。
func NewProducts(st store.Store) *Products {
	return &Products{st: st}
}

// Register 挂载路由：只有读与 CORS 预检（写 product 记录没有接口，见包注）。
func (p *Products) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /products", p.list)
	mux.HandleFunc("GET /products/{product}", p.get)
	mux.HandleFunc("OPTIONS /products", p.preflight)
	mux.HandleFunc("OPTIONS /products/{product}", p.preflight)
	mux.HandleFunc("OPTIONS /products/{product}/surfaces/{surface}", p.preflight)
}

// list 回某端的扁平清单，按 (order, id) 升序，形状即客户端要渲染的数组。
func (p *Products) list(w http.ResponseWriter, r *http.Request) {
	surface := r.URL.Query().Get("surface")
	if !validSurface(surface) {
		writeError(w, r, http.StatusNotFound, "surface 取值须为 lite、studio 或 site")
		return
	}
	products, err := p.loadAll()
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, err.Error())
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
			writeError(w, r, http.StatusNotFound, "产品不存在")
			return
		}
		writeError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=60")
	writeRaw(w, r, http.StatusOK, raw)
}

// preflight 回写 CORS 预检头。写接口带 Authorization，浏览器预检会走到这里。
func (p *Products) preflight(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin != "" && !originAllowed(origin) {
		writeError(w, r, http.StatusForbidden, "origin 不在白名单")
		return
	}
	allowOrigin(w, r)
	w.Header().Set("Access-Control-Allow-Methods", "GET, PUT, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
	w.Header().Set("Access-Control-Max-Age", "600")
	w.WriteHeader(http.StatusNoContent)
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

// allowOrigin 白名单内的 Origin 才回写 CORS 头。
func allowOrigin(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin != "" && originAllowed(origin) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Add("Vary", "Origin")
	}
}

func originAllowed(origin string) bool {
	for _, o := range allowedOrigins {
		if o == origin {
			return true
		}
	}
	return false
}

func writeJSON(w http.ResponseWriter, r *http.Request, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	allowOrigin(w, r)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeRaw(w http.ResponseWriter, r *http.Request, status int, raw []byte) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	allowOrigin(w, r)
	w.WriteHeader(status)
	_, _ = w.Write(raw)
}

func writeError(w http.ResponseWriter, r *http.Request, status int, msg string) {
	writeJSON(w, r, status, map[string]string{"error": msg})
}
