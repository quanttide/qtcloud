package handler

// 结构清单（桶根 metadata.json）的管理面。
//
// 清单是桶内结构的唯一正本：provider 按它解析写入路径、判定写入合法性、比对实际前缀。
// 端点：GET /metadata（读本体）、GET /metadata/check（清单 vs 桶内实际前缀）、
// PUT /metadata（换清单，写接口）、POST /metadata/apply（按清单补目录对象，只增不删）。

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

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
func NewMetadata(st store.Store, adminToken, bucket string) *MetadataHandler {
	return &MetadataHandler{st: st, adminToken: adminToken, bucket: bucket}
}

// Register 挂载四个端点。
func (h *MetadataHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /metadata", h.read)
	mux.HandleFunc("PUT /metadata", h.put)
	mux.HandleFunc("GET /metadata/check", h.check)
	mux.HandleFunc("POST /metadata/apply", h.apply)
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

// put 换一份清单：先校验，通过才落库（整份覆盖）。
func (h *MetadataHandler) put(w http.ResponseWriter, r *http.Request) {
	if !h.authorized(r) {
		writeUnauthorized(w, r)
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, r, http.StatusBadRequest, "读请求体失败")
		return
	}
	md, err := decodeMetadata(raw)
	if err != nil {
		writeError(w, r, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.validate(md); err != nil {
		writeError(w, r, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.st.PutObject(metadataKey, raw); err != nil {
		writeError(w, r, http.StatusInternalServerError, "写结构清单失败: "+err.Error())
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

// apply 按清单补齐缺失的目录对象：只增不删，幂等。
func (h *MetadataHandler) apply(w http.ResponseWriter, r *http.Request) {
	if !h.authorized(r) {
		writeUnauthorized(w, r)
		return
	}
	md, _, err := h.load()
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusPreconditionFailed, "metadata_missing: 桶里没有 metadata.json，先写清单再收敛")
			return
		}
		writeError(w, r, http.StatusInternalServerError, "读结构清单失败: "+err.Error())
		return
	}
	actual, err := h.actualPrefixes()
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "列桶内前缀失败: "+err.Error())
		return
	}
	expected := expectedPrefixes(md)
	applied := make([]string, 0, len(expected))
	unchanged := 0
	for _, prefix := range expected {
		if _, ok := actual[prefix]; ok {
			unchanged++
			continue
		}
		if err := h.st.PutObject(prefix, nil); err != nil {
			writeError(w, r, http.StatusInternalServerError, "补目录对象失败: "+err.Error())
			return
		}
		applied = append(applied, prefix)
	}
	unexpected := make([]string, 0)
	for prefix := range actual {
		if !containsString(expected, prefix) {
			unexpected = append(unexpected, prefix)
		}
	}
	sort.Strings(unexpected)
	writeJSON(w, r, http.StatusOK, ApplyResult{Applied: applied, Unchanged: unchanged, Unexpected: unexpected})
}

// CheckResult 是一致性比对的响应形状。
type CheckResult struct {
	OK         bool     `json:"ok"`
	Missing    []string `json:"missing"`
	Unexpected []string `json:"unexpected"`
	Checked    int      `json:"checked"`
}

// ApplyResult 是收敛的响应形状。
type ApplyResult struct {
	Applied    []string `json:"applied"`
	Unchanged  int      `json:"unchanged"`
	Unexpected []string `json:"unexpected"`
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

func (h *MetadataHandler) authorized(r *http.Request) bool {
	if h.adminToken == "" {
		return false
	}
	got := r.Header.Get("Authorization")
	want := "Bearer " + h.adminToken
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

// decodeMetadata 解析清单；格式错与校验错都归 400。
func decodeMetadata(raw []byte) (*Metadata, error) {
	var md Metadata
	if err := json.Unmarshal(raw, &md); err != nil {
		return nil, errors.New("清单不是合法 JSON")
	}
	return &md, nil
}

// validate 六条校验，任一不过都不落库。
func (h *MetadataHandler) validate(md *Metadata) error {
	if md.Schema != schemaVersion {
		return errors.New("schema 须为 " + schemaVersion)
	}
	if h.bucket != "" && md.Bucket != h.bucket {
		return errors.New("bucket 与当前桶不一致（当前桶 " + h.bucket + "）")
	}
	if md.Bucket == "" {
		return errors.New("bucket 必填")
	}
	// path_rule 可以只写目录层（段数 = levels 条数），也可以带末段的文件名（段数 = levels + 1）
	if n := segments(md.PathRule); n != len(md.Levels) && n != len(md.Levels)+1 {
		return errors.New("path_rule 的段数须等于 levels 条数或 levels 条数 + 1（末段为文件名）")
	}
	for i, lv := range md.Levels {
		if lv.Level != i+1 {
			return errors.New("levels 的 level 须是从 1 起的连续整数")
		}
		if strings.TrimSpace(lv.Unit) == "" {
			return errors.New("levels 的 unit 必填")
		}
	}
	if err := validateContents(md.Contents); err != nil {
		return err
	}
	for _, c := range md.Collections {
		if !validName(c.Name) {
			return errors.New("collections 的 name 只允许小写字母、数字与连字符: " + c.Name)
		}
		if !strings.HasPrefix(c.Keys, c.Name+"/") {
			return errors.New("collections 的 keys 须以 " + c.Name + "/ 开头: " + c.Keys)
		}
	}
	return nil
}

// validateContents 逐层校验 contents 里的名字（租户 → 项目 → 类别）。
func validateContents(contents map[string]any) error {
	for tenant, projectsRaw := range contents {
		if !validName(tenant) {
			return errors.New("contents 里的名字只允许小写字母、数字与连字符: " + tenant)
		}
		projects, ok := projectsRaw.(map[string]any)
		if !ok {
			continue
		}
		for project, categoriesRaw := range projects {
			if !validName(project) {
				return errors.New("contents 里的名字只允许小写字母、数字与连字符: " + project)
			}
			categories, ok := categoriesRaw.(map[string]any)
			if !ok {
				continue
			}
			for category := range categories {
				if !validName(category) {
					return errors.New("contents 里的名字只允许小写字母、数字与连字符: " + category)
				}
			}
		}
	}
	return nil
}

// validName 判定一个名字是否只含小写字母、数字与连字符。
func validName(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= '0' && r <= '9':
		case r == '-':
		default:
			return false
		}
	}
	return true
}

// segments 数 path_rule 里用 / 分开的段数。
func segments(rule string) int {
	parts := strings.Split(strings.Trim(rule, "/"), "/")
	n := 0
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			n++
		}
	}
	return n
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

// stampNow 返回秒级 ISO 8601 时间戳，供写接口回执用。
func stampNow() string { return time.Now().Format(time.RFC3339) }
