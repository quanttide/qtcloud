package handler

// 结构清单（桶根 metadata.json）v2.0 管理面。
//
// 清单是桶内结构的唯一正本（期望状态），由管理口令读写与收敛：
//   - GET  /metadata        读清单本体
//   - GET  /metadata/check  清单 vs 桶内实际前缀比对
//   - PUT  /metadata        更新清单（7 条校验）
//   - POST /metadata/apply  按清单补齐缺失目录对象（只增不删、幂等）

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"

	"github.com/quanttide/qtcloud-provider/internal/auth"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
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

// CategoryVocabulary 是结构清单里的全局类别词条。
type CategoryVocabulary struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Collection 是不属于三级结构的平台级集合（apps、projects、tenants、audit 这类），
// 保留 kind / owner / note / status 等可选扩展字段透传。
type Collection struct {
	Name   string  `json:"name"`
	Kind   string  `json:"kind,omitempty"`
	Keys   string  `json:"keys"`
	Tenant *string `json:"tenant"`
	Owner  string  `json:"owner,omitempty"`
	Note   string  `json:"note,omitempty"`
	Status string  `json:"status,omitempty"`
}

// Metadata 是 v2.0 结构清单对象。
type Metadata struct {
	Schema      string               `json:"schema"`
	Bucket      string               `json:"bucket"`
	PathRule    string               `json:"path_rule"`
	Levels      []Level              `json:"levels"`
	Categories  []CategoryVocabulary `json:"categories"`
	Collections []Collection         `json:"collections,omitempty"`
}

// MetadataHandler 是清单的 HTTP 处理器。
type MetadataHandler struct {
	st     storage.Storage
	bucket string
	auth   *Auth
	audit  *auth.AuditLogger
}

// NewMetadata 构造处理器。bucket 为空时不校验 bucket 字段（file 驱动没有桶名）。
func NewMetadata(st storage.Storage, bucket string, authenticator *Auth, audit *auth.AuditLogger) *MetadataHandler {
	return &MetadataHandler{st: st, bucket: bucket, auth: authenticator, audit: audit}
}

// Register 挂载四个清单端点。
func (h *MetadataHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /metadata", h.read)
	mux.HandleFunc("GET /metadata/check", h.check)
	mux.HandleFunc("PUT /metadata", h.update)
	mux.HandleFunc("POST /metadata/apply", h.apply)
}

// read 回清单本体；桶里没有这份对象回 404，不拿空对象冒充。
func (h *MetadataHandler) read(w http.ResponseWriter, r *http.Request) {
	if _, status, code, msg := h.auth.AuthenticateAdmin(r); status != 0 {
		httpx.WriteError(w, httpx.Nested, status, code, msg)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	raw, err := h.st.GetObject(metadataKey)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			httpx.WriteError(w, httpx.Nested, http.StatusNotFound, "not_found", "桶里没有 metadata.json")
			return
		}
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", "读结构清单失败: "+err.Error())
		return
	}
	httpx.WriteRaw(w, http.StatusOK, "application/json; charset=utf-8", raw)
}

// check 把清单与桶里实际存在的前缀逐层比对。不缓存——它的价值就是当下那一刻。
func (h *MetadataHandler) check(w http.ResponseWriter, r *http.Request) {
	if _, status, code, msg := h.auth.AuthenticateAdmin(r); status != 0 {
		httpx.WriteError(w, httpx.Nested, status, code, msg)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	md, err := h.load()
	if err != nil {
		h.loadError(w, r, err)
		return
	}
	expected, actual, err := h.compare(md)
	if err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", "比对桶内前缀失败: "+err.Error())
		return
	}
	res := diffPrefixes(expected, actual)
	httpx.WriteJSON(w, http.StatusOK, res)
}

// update 校验并写入完整 Metadata 对象（7 条校验，任一不过 400 且不落库）。
func (h *MetadataHandler) update(w http.ResponseWriter, r *http.Request) {
	p, status, code, msg := h.auth.AuthenticateAdmin(r)
	if status != 0 {
		httpx.WriteError(w, httpx.Nested, status, code, msg)
		return
	}
	w.Header().Set("Cache-Control", "no-store")

	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", "读取请求体失败")
		return
	}
	var md Metadata
	if err := json.Unmarshal(body, &md); err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", "请求体不是合法 Metadata JSON")
		return
	}
	if err := h.validate(&md); err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	normalized, err := json.MarshalIndent(md, "", "  ")
	if err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", "序列化清单失败")
		return
	}
	if err := h.st.PutObject(metadataKey, normalized); err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", "写入结构清单失败: "+err.Error())
		return
	}
	h.audit.Record(r.Context(), auth.AuditEntry{
		Actor:  p.Actor(),
		Action: "metadata.put",
		Status: http.StatusOK,
	})
	httpx.WriteJSON(w, http.StatusOK, md)
}

// apply 为每个已启用类别的项目与登记集合补齐缺失的目录对象。只增不删，幂等。
func (h *MetadataHandler) apply(w http.ResponseWriter, r *http.Request) {
	p, status, code, msg := h.auth.AuthenticateAdmin(r)
	if status != 0 {
		httpx.WriteError(w, httpx.Nested, status, code, msg)
		return
	}
	w.Header().Set("Cache-Control", "no-store")

	md, err := h.load()
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			httpx.WriteError(w, httpx.Nested, http.StatusPreconditionFailed, "metadata_missing", "桶里没有 metadata.json")
			return
		}
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", "读结构清单失败: "+err.Error())
		return
	}

	expected, actual, err := h.compare(md)
	if err != nil {
		httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", "比对桶内前缀失败: "+err.Error())
		return
	}

	applied := make([]string, 0)
	unchanged := 0
	for _, prefix := range expected {
		if _, ok := actual[prefix]; ok {
			unchanged++
			continue
		}
		if err := h.st.PutObject(prefix, nil); err != nil {
			httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", "补齐目录对象失败: "+err.Error())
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

	h.audit.Record(r.Context(), auth.AuditEntry{
		Actor:  p.Actor(),
		Action: "metadata.apply",
		Status: http.StatusOK,
	})
	httpx.WriteJSON(w, http.StatusOK, ApplyResult{
		Applied:    applied,
		Unchanged:  unchanged,
		Unexpected: unexpected,
	})
}

// validate 执行云 API 第 9.3 节的 7 条清单校验规则。
func (h *MetadataHandler) validate(md *Metadata) error {
	if md.Schema != schemaVersion {
		return fmt.Errorf("schema 必须为 %s", schemaVersion)
	}
	if h.bucket != "" {
		if md.Bucket != h.bucket {
			return fmt.Errorf("bucket 必须与当前桶一致（%s）", h.bucket)
		}
	} else if strings.TrimSpace(md.Bucket) == "" {
		return errors.New("bucket 不能为空")
	}

	if len(md.Levels) == 0 {
		return errors.New("levels 不能为空")
	}
	segments := strings.Split(md.PathRule, "/")
	if len(segments) != len(md.Levels) {
		return fmt.Errorf("path_rule 段数（%d）必须等于 levels 条数（%d）", len(segments), len(md.Levels))
	}
	for _, seg := range segments {
		if strings.TrimSpace(seg) == "" {
			return errors.New("path_rule 不能包含空段")
		}
	}
	for i, lv := range md.Levels {
		if lv.Level != i+1 {
			return fmt.Errorf("levels[%d].level 必须为 %d", i, i+1)
		}
		if strings.TrimSpace(lv.Unit) == "" {
			return fmt.Errorf("levels[%d].unit 不能为空", i)
		}
	}

	vocab := make(map[string]struct{}, len(md.Categories))
	for i, cat := range md.Categories {
		if !validName(cat.Name) {
			return fmt.Errorf("categories[%d].name 不合法: %q", i, cat.Name)
		}
		if strings.TrimSpace(cat.Title) == "" {
			return fmt.Errorf("categories[%d].title 不能为空", i)
		}
		if _, dup := vocab[cat.Name]; dup {
			return fmt.Errorf("categories[%d].name 重复: %q", i, cat.Name)
		}
		vocab[cat.Name] = struct{}{}
	}

	for i, col := range md.Collections {
		if !validName(col.Name) {
			return fmt.Errorf("collections[%d].name 不合法: %q", i, col.Name)
		}
	}

	// 第 7 条：更新后的词表必须包含所有历史项目已启用的类别
	projects, err := loadLegacyProjectRecords(h.st)
	if err != nil {
		return fmt.Errorf("读取现有项目失败: %w", err)
	}
	for _, proj := range projects {
		for _, cat := range proj.Categories {
			if _, ok := vocab[cat]; !ok {
				return fmt.Errorf("类别 %q 仍被项目 %s/%s 启用，不能从词表移除", cat, proj.Tenant, proj.Name)
			}
		}
	}
	return nil
}

func (h *MetadataHandler) load() (*Metadata, error) {
	raw, err := h.st.GetObject(metadataKey)
	if err != nil {
		return nil, err
	}
	var md Metadata
	if err := json.Unmarshal(raw, &md); err != nil {
		return nil, errors.New("清单不是合法 JSON")
	}
	return &md, nil
}

func (h *MetadataHandler) loadError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, storage.ErrNotFound) {
		httpx.WriteError(w, httpx.Nested, http.StatusNotFound, "not_found", "桶里没有 metadata.json")
		return
	}
	httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", "读结构清单失败: "+err.Error())
}

func (h *MetadataHandler) compare(md *Metadata) ([]string, map[string]struct{}, error) {
	projects, err := loadLegacyProjectRecords(h.st)
	if err != nil {
		return nil, nil, err
	}
	expected := expectedPrefixes(md, projects)
	actual, err := h.actualPrefixes(md, len(projects) > 0)
	if err != nil {
		return nil, nil, err
	}
	return expected, actual, nil
}

// expectedPrefixes 按已启用类别的历史项目与登记集合推出应当存在的目录前缀。
func expectedPrefixes(md *Metadata, projects []legacyProjectEntry) []string {
	set := make(map[string]struct{})
	for _, proj := range projects {
		t := proj.Tenant + "/"
		p := t + proj.Name + "/"
		set[t] = struct{}{}
		set[p] = struct{}{}
		for _, cat := range proj.Categories {
			set[p+cat+"/"] = struct{}{}
		}
	}
	for _, c := range md.Collections {
		if prefix := collectionPrefix(c.Keys); prefix != "" {
			set[prefix] = struct{}{}
		}
	}
	if len(projects) > 0 {
		set["projects/"] = struct{}{}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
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

// ApplyResult 是 apply 的收敛结果。
type ApplyResult struct {
	Applied    []string `json:"applied"`
	Unchanged  int      `json:"unchanged"`
	Unexpected []string `json:"unexpected"`
}

// collectionPrefix 从集合的 keys 形状里取前缀：`apps/<id>.json` → `apps/`。
func collectionPrefix(keys string) string {
	if i := strings.Index(keys, "<"); i >= 0 {
		keys = keys[:i]
	}
	if i := strings.LastIndex(keys, "/"); i >= 0 {
		return keys[:i+1]
	}
	return ""
}

// actualPrefixes 把桶里所有对象键拆成前缀集合；已登记集合前缀下的内部子前缀不计入漂移。
func (h *MetadataHandler) actualPrefixes(md *Metadata, hasProjects bool) (map[string]struct{}, error) {
	listing, err := h.st.ListObjects("", "")
	if err != nil {
		return nil, err
	}
	colPrefixes := make([]string, 0, len(md.Collections)+1)
	for _, c := range md.Collections {
		if p := collectionPrefix(c.Keys); p != "" {
			colPrefixes = append(colPrefixes, p)
		}
	}
	if hasProjects && !containsString(colPrefixes, "projects/") {
		colPrefixes = append(colPrefixes, "projects/")
	}

	set := make(map[string]struct{})
	for _, obj := range listing.Objects {
		key := strings.TrimPrefix(obj.Key, "/")
		if key == "" || !strings.Contains(key, "/") {
			continue
		}
		matchedCol := ""
		for _, cp := range colPrefixes {
			if strings.HasPrefix(key, cp) && len(cp) > len(matchedCol) {
				matchedCol = cp
			}
		}
		if matchedCol != "" {
			set[matchedCol] = struct{}{}
			continue
		}

		parts := strings.Split(key, "/")
		upto := len(parts) - 1
		for i := 1; i <= upto; i++ {
			set[strings.Join(parts[:i], "/")+"/"] = struct{}{}
		}
	}
	return set, nil
}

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

// legacyProjectEntry 是桶内历史项目记录（projects/<租户>/<项目>.json）的最小视图。
// 项目接口在 v0.2.0 已下线，结构清单仍按历史项目推导已启用的类别目录前缀。
type legacyProjectEntry struct {
	Tenant     string
	Name       string
	Categories []string
}

func loadLegacyProjectRecords(st storage.Storage) ([]legacyProjectEntry, error) {
	listing, err := st.ListObjects("projects/", "")
	if err != nil {
		return nil, err
	}
	out := make([]legacyProjectEntry, 0)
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
			if errors.Is(err, storage.ErrNotFound) {
				continue
			}
			return nil, err
		}
		var rec struct {
			Name       string   `json:"name"`
			Categories []string `json:"categories"`
		}
		if err := json.Unmarshal(raw, &rec); err != nil {
			return nil, fmt.Errorf("解析项目 %s 失败: %w", obj.Key, err)
		}
		name := rec.Name
		if name == "" {
			name = parts[1]
		}
		out = append(out, legacyProjectEntry{Tenant: parts[0], Name: name, Categories: rec.Categories})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Tenant == out[j].Tenant {
			return out[i].Name < out[j].Name
		}
		return out[i].Tenant < out[j].Tenant
	})
	return out, nil
}
