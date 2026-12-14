// Package handler 提供 HTTP 处理器。
package handler

import (
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"sort"
	"strings"
	"time"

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
	// Order 用指针是为了区分“没给”与“给了 0”：缺 order 是写入校验错误。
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
	st         store.Store
	adminToken string
}

// NewProducts 构造处理器。adminToken 为空时写接口一律 401。
func NewProducts(st store.Store, adminToken string) *Products {
	return &Products{st: st, adminToken: adminToken}
}

// Register 挂载路由：读按端投影，写按产品或单端。
func (p *Products) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /products", p.list)
	mux.HandleFunc("GET /products/{product}", p.get)
	mux.HandleFunc("PUT /products/{product}", p.put)
	mux.HandleFunc("PUT /products/{product}/surfaces/{surface}", p.putSurface)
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

// put 建或改产品，请求体是产品记录本体，可一次带齐要上的端。
func (p *Products) put(w http.ResponseWriter, r *http.Request) {
	if !p.authorized(r) {
		writeUnauthorized(w, r)
		return
	}
	id := r.PathValue("product")
	var prod Product
	if err := decodeBody(r, &prod); err != nil {
		writeError(w, r, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateProduct(id, prod); err != nil {
		writeError(w, r, http.StatusBadRequest, err.Error())
		return
	}
	if err := p.ensureSeeded(); err != nil {
		writeError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	prod.UpdatedAt = now()
	raw, err := json.Marshal(prod)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	if err := p.st.Put(collection, id, raw); err != nil {
		writeError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	writeRaw(w, r, http.StatusOK, raw)
}

// putSurface 上架或修改单端入口，产品已存在才改，不存在先建产品。
func (p *Products) putSurface(w http.ResponseWriter, r *http.Request) {
	if !p.authorized(r) {
		writeUnauthorized(w, r)
		return
	}
	id := r.PathValue("product")
	surface := r.PathValue("surface")
	if !validSurface(surface) {
		writeError(w, r, http.StatusNotFound, "surface 取值须为 lite、studio 或 site")
		return
	}
	var s Surface
	if err := decodeBody(r, &s); err != nil {
		writeError(w, r, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateSurface(s); err != nil {
		writeError(w, r, http.StatusBadRequest, err.Error())
		return
	}

	raw, err := p.loadOne(id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "产品不存在，先 PUT /products/{产品} 建产品")
			return
		}
		writeError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	var prod Product
	if err := json.Unmarshal(raw, &prod); err != nil {
		writeError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	if prod.Surfaces == nil {
		prod.Surfaces = make(map[string]Surface)
	}
	prod.Surfaces[surface] = s

	if err := p.ensureSeeded(); err != nil {
		writeError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	prod.UpdatedAt = now()
	out, err := json.Marshal(prod)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	if err := p.st.Put(collection, id, out); err != nil {
		writeError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	writeRaw(w, r, http.StatusOK, out)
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

// ensureSeeded 首次写入前把种子落进 store：否则只上架一个产品，读接口就从
// “种子全量”切成“store 里那一条”，其余产品凭空消失。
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

// authorized 校验写接口的 Bearer 口令；没配口令时一律不放行。
func (p *Products) authorized(r *http.Request) bool {
	if p.adminToken == "" {
		return false
	}
	got := r.Header.Get("Authorization")
	want := "Bearer " + p.adminToken
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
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

// validateProduct 校验整条产品记录，路径与 id 必须一致。
func validateProduct(pathID string, prod Product) error {
	if prod.ID == "" {
		return errors.New("缺 id")
	}
	if strings.Contains(prod.ID, "/") {
		return errors.New("id 不能含 /")
	}
	if prod.ID != pathID {
		return fmt.Errorf("id %q 与路径 %q 不一致", prod.ID, pathID)
	}
	if prod.Name == "" {
		return errors.New("缺 name")
	}
	for key, s := range prod.Surfaces {
		if !validSurface(key) {
			return fmt.Errorf("端 %q 不在 lite、studio、site 内", key)
		}
		if err := validateSurface(s); err != nil {
			return fmt.Errorf("端 %s: %w", key, err)
		}
	}
	return nil
}

// validateSurface 校验单端入口：状态在枚举内，live 必须给 https 地址，order 必填。
func validateSurface(s Surface) error {
	if s.Description == "" {
		return errors.New("缺 description")
	}
	switch s.Status {
	case "live":
		if s.URL == "" {
			return errors.New("live 缺 url")
		}
		if !strings.HasPrefix(s.URL, "https://") {
			return fmt.Errorf("url %q 须为 https", s.URL)
		}
	case "planned":
	default:
		return fmt.Errorf("status %q 不在 live、planned 内", s.Status)
	}
	if s.Order == nil {
		return errors.New("缺 order")
	}
	return nil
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

func now() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func decodeBody(r *http.Request, v any) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("读取请求体: %w", err)
	}
	if len(body) == 0 {
		return errors.New("请求体为空")
	}
	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("请求体不是合法 JSON: %w", err)
	}
	return nil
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

func writeUnauthorized(w http.ResponseWriter, r *http.Request) {
	writeError(w, r, http.StatusUnauthorized, "需要 Authorization: Bearer <QTCLOUD_ADMIN_TOKEN>")
}
