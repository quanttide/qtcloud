// Package workprovider 封装 qtcloud-work provider 的 HTTP 客户端。
//
// qtcloud-work provider 持有工作区（workspaces）及其类别（categories）与产物（artifacts）；
// qtcloud 应用层不直接访问对方桶，只经这组 API 读写。请求都带 X-Qtcloud-Work-Token。
package workprovider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var workspaceNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// ValidWorkspaceName 判断工作区名是否合法（与 qtcloud-work provider 的 slug 规则一致）。
func ValidWorkspaceName(name string) bool {
	return workspaceNamePattern.MatchString(name)
}

// Config 是客户端配置。
type Config struct {
	BaseURL        string
	Token          string
	RequestTimeout time.Duration
	HTTPClient     *http.Client
}

// Error 是 qtcloud-work provider 返回的非 2xx 错误。
type Error struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *Error) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("qtcloud-work provider: status %d: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("qtcloud-work provider: status %d", e.StatusCode)
}

// IsNotFound 判断错误是否为 404。
func IsNotFound(err error) bool {
	var wpErr *Error
	return errors.As(err, &wpErr) && wpErr.StatusCode == http.StatusNotFound
}

// IsConflict 判断错误是否为 409（含 ETag 冲突）。
func IsConflict(err error) bool {
	var wpErr *Error
	return errors.As(err, &wpErr) && wpErr.StatusCode == http.StatusConflict
}

// IsInvalid 判断错误是否为 400。
func IsInvalid(err error) bool {
	var wpErr *Error
	return errors.As(err, &wpErr) && wpErr.StatusCode == http.StatusBadRequest
}

// Client 是 qtcloud-work provider 的 HTTP 客户端。
type Client struct {
	baseURL string
	token   string
	timeout time.Duration
	http    *http.Client
}

// NewClient 构造客户端；BaseURL 为空时返回 nil（工作区能力未启用）。
func NewClient(cfg Config) *Client {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		return nil
	}
	timeout := cfg.RequestTimeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	return &Client{baseURL: baseURL, token: strings.TrimSpace(cfg.Token), timeout: timeout, http: httpClient}
}

// Workspace 是工作区对象。
type Workspace struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// Category 是工作区下的产物类别。
type Category struct {
	Name string `json:"name"`
}

// Artifact 是产物的元信息。
type Artifact struct {
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	ETag      string `json:"etag"`
	UpdatedAt string `json:"updated_at"`
}

// artifactTime 解析产物更新时间；解析失败返回零值。
func (a Artifact) Time() time.Time {
	t, err := time.Parse(time.RFC3339, a.UpdatedAt)
	if err != nil {
		return time.Time{}
	}
	return t
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, body []byte, headers map[string]string) ([]byte, http.Header, error) {
	if c == nil {
		return nil, nil, errors.New("workprovider: 未配置")
	}
	target := c.baseURL + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	reqCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, method, target, reader)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("X-Qtcloud-Work-Token", c.token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/octet-stream")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	raw, readErr := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if readErr != nil {
		return nil, resp.Header, readErr
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		wpErr := &Error{StatusCode: resp.StatusCode, Message: strings.TrimSpace(string(raw))}
		var envelope struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(raw, &envelope) == nil && envelope.Error.Code != "" {
			wpErr.Code = envelope.Error.Code
			wpErr.Message = envelope.Error.Message
		}
		return raw, resp.Header, wpErr
	}
	return raw, resp.Header, nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, payload any, out any) error {
	var body []byte
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = raw
	}
	raw, _, err := c.do(ctx, method, path, nil, body, nil)
	if err != nil {
		return err
	}
	if out != nil && len(raw) > 0 {
		return json.Unmarshal(raw, out)
	}
	return nil
}

func workspacePath(name string) string {
	return "/workspaces/" + url.PathEscape(name)
}

func artifactPath(workspace, category, artifact string) string {
	return fmt.Sprintf("/workspaces/%s/categories/%s/artifacts/%s",
		url.PathEscape(workspace), url.PathEscape(category), url.PathEscape(artifact))
}

// CreateWorkspace 创建工作区。
func (c *Client) CreateWorkspace(ctx context.Context, name, title, description string) (*Workspace, error) {
	body := map[string]string{"name": name, "title": title, "description": description}
	var ws Workspace
	if err := c.doJSON(ctx, http.MethodPost, "/workspaces", body, &ws); err != nil {
		return nil, err
	}
	return &ws, nil
}

// UpdateWorkspace 更新工作区标题或说明；nil 表示不改。
func (c *Client) UpdateWorkspace(ctx context.Context, name string, title, description *string) (*Workspace, error) {
	body := struct {
		Title       *string `json:"title,omitempty"`
		Description *string `json:"description,omitempty"`
	}{Title: title, Description: description}
	var ws Workspace
	if err := c.doJSON(ctx, http.MethodPatch, workspacePath(name), body, &ws); err != nil {
		return nil, err
	}
	return &ws, nil
}

// DeleteWorkspace 删除工作区及其内容。
func (c *Client) DeleteWorkspace(ctx context.Context, name string) error {
	_, _, err := c.do(ctx, http.MethodDelete, workspacePath(name), nil, nil, nil)
	return err
}

// GetWorkspace 读取一个工作区。
func (c *Client) GetWorkspace(ctx context.Context, name string) (*Workspace, error) {
	var ws Workspace
	if err := c.doJSON(ctx, http.MethodGet, workspacePath(name), nil, &ws); err != nil {
		return nil, err
	}
	return &ws, nil
}

// ListCategories 列出工作区内的类别。
func (c *Client) ListCategories(ctx context.Context, workspace string) ([]Category, error) {
	var out struct {
		Categories []Category `json:"categories"`
	}
	if err := c.doJSON(ctx, http.MethodGet, workspacePath(workspace)+"/categories", nil, &out); err != nil {
		return nil, err
	}
	return out.Categories, nil
}

// ListArtifacts 列出类别下的产物元信息。
func (c *Client) ListArtifacts(ctx context.Context, workspace, category string) ([]Artifact, error) {
	path := fmt.Sprintf("%s/categories/%s/artifacts", workspacePath(workspace), url.PathEscape(category))
	var out struct {
		Artifacts []Artifact `json:"artifacts"`
	}
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return out.Artifacts, nil
}

// GetArtifact 读取产物正文与元信息。
func (c *Client) GetArtifact(ctx context.Context, workspace, category, artifact string) ([]byte, *Artifact, error) {
	raw, header, err := c.do(ctx, http.MethodGet, artifactPath(workspace, category, artifact), nil, nil, nil)
	if err != nil {
		return nil, nil, err
	}
	meta := &Artifact{
		Name: artifact,
		Size: int64(len(raw)),
		ETag: normalizeETag(header.Get("ETag")),
	}
	if updated, err := http.ParseTime(header.Get("Last-Modified")); err == nil {
		meta.UpdatedAt = updated.UTC().Format(time.RFC3339)
	}
	return raw, meta, nil
}

// PutArtifact 写入产物正文；ifMatch 为空时不校验 ETag。
func (c *Client) PutArtifact(ctx context.Context, workspace, category, artifact string, data []byte, ifMatch string) (*Artifact, error) {
	headers := map[string]string{}
	if strings.TrimSpace(ifMatch) != "" {
		headers["If-Match"] = strings.TrimSpace(ifMatch)
	}
	raw, _, err := c.do(ctx, http.MethodPut, artifactPath(workspace, category, artifact), nil, data, headers)
	if err != nil {
		return nil, err
	}
	var meta Artifact
	if err := json.Unmarshal(raw, &meta); err != nil {
		return nil, err
	}
	return &meta, nil
}

// DeleteArtifact 删除产物；不存在视为成功。
func (c *Client) DeleteArtifact(ctx context.Context, workspace, category, artifact string) error {
	_, _, err := c.do(ctx, http.MethodDelete, artifactPath(workspace, category, artifact), nil, nil, nil)
	if err != nil && IsNotFound(err) {
		return nil
	}
	return err
}

func normalizeETag(etag string) string {
	return strings.ToUpper(strings.Trim(strings.TrimSpace(etag), `"`))
}

// Describe 按工作区名读取工作区与产物的摘要，拼成对话上下文文本。
func (c *Client) Describe(ctx context.Context, workspace string) (string, error) {
	if !ValidWorkspaceName(workspace) {
		return "", fmt.Errorf("workprovider: 工作区名不合法")
	}
	ws, err := c.GetWorkspace(ctx, workspace)
	if err != nil {
		return "", err
	}
	categories, err := c.ListCategories(ctx, workspace)
	if err != nil {
		return "", err
	}
	lines := []string{
		"[工作区上下文]",
		fmt.Sprintf("工作区：%s（%s）", displayTitle(ws.Title, ws.Name), ws.Name),
	}
	if strings.TrimSpace(ws.Description) != "" {
		lines = append(lines, "说明："+strings.TrimSpace(ws.Description))
	}
	count := 0
	for _, category := range categories {
		artifacts, err := c.ListArtifacts(ctx, workspace, category.Name)
		if err != nil {
			return "", err
		}
		if len(artifacts) == 0 {
			continue
		}
		names := make([]string, 0, len(artifacts))
		for _, artifact := range artifacts {
			names = append(names, artifact.Name)
			count++
		}
		lines = append(lines, fmt.Sprintf("类别 %s：%s", category.Name, strings.Join(names, "、")))
	}
	if count == 0 {
		lines = append(lines, "工作区内暂无类别与产物。")
	}
	return strings.Join(lines, "\n"), nil
}

func displayTitle(title, fallback string) string {
	if strings.TrimSpace(title) != "" {
		return strings.TrimSpace(title)
	}
	return fallback
}
