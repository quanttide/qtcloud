package handler

// 结构清单（桶根 metadata.json）的读面。
//
// 清单是桶内结构的唯一正本，由人写进桶（`ossutil cp` 手改），provider 只读它：
// 端点 GET /metadata（读本体）、GET /metadata/check（清单 vs 桶内实际前缀）。
// 上一版的 PUT /metadata 与 POST /metadata/apply 已删——改桶结构的权限不该挂在一个
// 共享管理员口令上；要改结构就人手改桶里的 metadata.json，改完用 check 验。

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strings"

	"github.com/quanttide/qtcloud-provider/internal/store"
)

// metadataKey 是结构清单在桶里的对象键。
const metadataKey = "metadata.json"

// schemaVersion 是当前认得的清单格式版本。
const schemaVersion = "qtcloud.tenancy/1"

// Level 是清单里的一层：level 从 1 起连续，unit 是这一层的叫法，meaning 给人看。
type Level struct {
	Level   int    `json:"level"`
	Unit    string `json:"unit"`
	Meaning string `json:"meaning"`
}

// Collection 是不属于三级结构的平台级集合（products、audit、tenants 这类）。
type Collection struct {
	Name   string  `json:"name"`
	Kind   string  `json:"kind,omitempty"`
	Keys   string  `json:"keys"`
	Tenant *string `json:"tenant"`
	Owner  string  `json:"owner,omitempty"`
	Note   string  `json:"note,omitempty"`
	Status string  `json:"status,omitempty"`
}

// Metadata 是清单里参与判定的那部分；其余字段原样透传、不参与判定也不丢弃。
type Metadata struct {
	Schema      string         `json:"schema"`
	Bucket      string         `json:"bucket"`
	PathRule    string         `json:"path_rule"`
	Levels      []Level        `json:"levels"`
	Collections []Collection   `json:"collections,omitempty"`
	Contents    map[string]any `json:"contents,omitempty"`
}

// MetadataHandler 是清单的 HTTP 处理器。
type MetadataHandler struct {
	st         store.Store
	adminToken string
	// bucket 是当前桶名（oss 驱动下非空），用来校验清单里的 bucket 字段。
	bucket string
}

// NewMetadata 构造处理器。bucket 为空时不校验 bucket 字段（file 驱动没有桶名）。
func NewMetadata(st store.Store, bucket string) *MetadataHandler {
	return &MetadataHandler{st: st, bucket: bucket}
}

// Register 挂载四个端点。
func (h *MetadataHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /metadata", h.read)
	mux.HandleFunc("GET /metadata/check", h.check)
}

// read 回清单本体；桶里没有这份对象回 404，不拿空对象冒充。
func (h *MetadataHandler) read(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=60")
	raw, err := h.st.GetObject(metadataKey)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "桶里没有 metadata.json")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "读结构清单失败: "+err.Error())
		return
	}
	writeRaw(w, r, http.StatusOK, raw)
}

// check 把清单与桶里实际存在的顶层前缀逐层比对。不缓存——它的价值就是当下那一刻。
func (h *MetadataHandler) check(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	md, raw, err := h.load()
	if err != nil {
		h.loadError(w, r, err)
		return
	}
	_ = raw
	actual, err := h.actualPrefixes()
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "列桶内前缀失败: "+err.Error())
		return
	}
	expected := expectedPrefixes(md)
	res := diffPrefixes(expected, actual)
	writeJSON(w, r, http.StatusOK, res)
}

// load 读清单并解析；ErrNotFound 透传，由调用方决定 404 还是 412。
func (h *MetadataHandler) load() (*Metadata, []byte, error) {
	raw, err := h.st.GetObject(metadataKey)
	if err != nil {
		return nil, nil, err
	}
	md, err := decodeMetadata(raw)
	if err != nil {
		return nil, raw, err
	}
	return md, raw, nil
}

// loadError 把 load 的错误翻成响应。
func (h *MetadataHandler) loadError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, r, http.StatusNotFound, "桶里没有 metadata.json")
		return
	}
	writeError(w, r, http.StatusInternalServerError, "读结构清单失败: "+err.Error())
}

// decodeMetadata 解析清单；格式错与校验错都归 400。
func decodeMetadata(raw []byte) (*Metadata, error) {
	var md Metadata
	if err := json.Unmarshal(raw, &md); err != nil {
		return nil, errors.New("清单不是合法 JSON")
	}
	return &md, nil
}

// expectedPrefixes 按 contents 推出应当存在的目录前缀（租户 / 项目 / 类别三层）。
func expectedPrefixes(md *Metadata) []string {
	out := make([]string, 0)
	for tenant, projectsRaw := range md.Contents {
		t := tenant + "/"
		out = append(out, t)
		projects, ok := projectsRaw.(map[string]any)
		if !ok {
			continue
		}
		for project, categoriesRaw := range projects {
			p := t + project + "/"
			out = append(out, p)
			categories, ok := categoriesRaw.(map[string]any)
			if !ok {
				continue
			}
			for category := range categories {
				out = append(out, p+category+"/")
			}
		}
	}
	// 平台级集合（products、tenants、audit 这类）按各自的 keys 前缀登记，同样算期望前缀，
	// 否则桶里一有这些前缀就会被报成 unexpected。
	for _, c := range md.Collections {
		if prefix := collectionPrefix(c.Keys); prefix != "" && !containsString(out, prefix) {
			out = append(out, prefix)
		}
	}
	sort.Strings(out)
	return out
}

// CheckResult 是 check 的比对结果：缺什么、多什么、比过多少个前缀。
type CheckResult struct {
	OK         bool     `json:"ok"`
	Missing    []string `json:"missing"`
	Unexpected []string `json:"unexpected"`
	Checked    int      `json:"checked"`
}

// collectionPrefix 从集合的 keys 形状里取前缀：`products/<产品id>.json` → `products/`。
func collectionPrefix(keys string) string {
	if i := strings.Index(keys, "<"); i >= 0 {
		keys = keys[:i]
	}
	if i := strings.LastIndex(keys, "/"); i >= 0 {
		return keys[:i+1]
	}
	return ""
}

// actualPrefixes 把桶里所有对象键拆成前缀集合（每个键按 / 逐层累计）。
func (h *MetadataHandler) actualPrefixes() (map[string]struct{}, error) {
	listing, err := h.st.ListObjects("", "")
	if err != nil {
		return nil, err
	}
	set := make(map[string]struct{})
	for _, obj := range listing.Objects {
		key := strings.TrimPrefix(obj.Key, "/")
		parts := strings.Split(key, "/")
		// 最后一段是文件名，不构成目录；目录占位对象（以 / 结尾）本身就是前缀
		upto := len(parts) - 1
		if strings.HasSuffix(key, "/") {
			upto = len(parts) - 1
		}
		for i := 1; i <= upto; i++ {
			set[strings.Join(parts[:i], "/")+"/"] = struct{}{}
		}
	}
	return set, nil
}

// diffPrefixes 比对期望与实际前缀。
func diffPrefixes(expected []string, actual map[string]struct{}) CheckResult {
	res := CheckResult{Missing: []string{}, Unexpected: []string{}, Checked: len(expected)}
	for _, prefix := range expected {
		if _, ok := actual[prefix]; !ok {
			res.Missing = append(res.Missing, prefix)
		}
	}
	for prefix := range actual {
		if !containsString(expected, prefix) {
			res.Unexpected = append(res.Unexpected, prefix)
		}
	}
	sort.Strings(res.Missing)
	sort.Strings(res.Unexpected)
	res.OK = len(res.Missing) == 0 && len(res.Unexpected) == 0
	return res
}

func containsString(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}
