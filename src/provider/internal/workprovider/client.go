// Package workprovider 封装 qtcloud-work provider 的 HTTP 客户端。
//
// 对话请求可选带一个工作区引用（`workbench/workspace`），provider 通过它读取
// qtcloud-work provider 的工作区信息与子资源摘要，作为对话上下文；不拿业务数据
// 直接读对方桶，依赖方向保持应用层 → 领域层 API。
package workprovider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrInvalidRef 表示工作区引用不是 `workbench/workspace` 形式。
var ErrInvalidRef = errors.New("workprovider: 工作区引用须为 workbench/workspace")

// Config 是客户端配置。
type Config struct {
	BaseURL        string
	RequestTimeout time.Duration
	HTTPClient     *http.Client
}

// Error 是 qtcloud-work provider 返回的非 2xx 错误。
type Error struct {
	StatusCode int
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

// Client 是 qtcloud-work provider 的轻量 HTTP 客户端。
type Client struct {
	baseURL string
	timeout time.Duration
	http    *http.Client
}

// NewClient 构造客户端；BaseURL 为空时返回 nil（工作区上下文未启用）。
func NewClient(cfg Config) *Client {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		return nil
	}
	timeout := cfg.RequestTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	return &Client{baseURL: baseURL, timeout: timeout, http: httpClient}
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

// ParseRef 拆工作区引用 `workbench/workspace`；两段都非空。
func ParseRef(ref string) (workbench, workspace string, err error) {
	parts := strings.Split(strings.TrimSpace(ref), "/")
	if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		return "", "", ErrInvalidRef
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), nil
}

func (c *Client) getJSON(ctx context.Context, path string, out any) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return &Error{StatusCode: resp.StatusCode, Message: strings.TrimSpace(string(raw))}
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// GetWorkspace 读取一个工作区。
func (c *Client) GetWorkspace(ctx context.Context, workbench, workspace string) (*Workspace, error) {
	path := fmt.Sprintf("/workbenches/%s/workspaces/%s",
		url.PathEscape(workbench), url.PathEscape(workspace))
	var ws Workspace
	if err := c.getJSON(ctx, path, &ws); err != nil {
		return nil, err
	}
	return &ws, nil
}

// SubresourceNames 列出工作区某类对象（materials / workflows / worktasks / artifacts）的展示名。
func (c *Client) SubresourceNames(ctx context.Context, workbench, workspace, kind string) ([]string, error) {
	path := fmt.Sprintf("/workbenches/%s/workspaces/%s/%s?limit=100",
		url.PathEscape(workbench), url.PathEscape(workspace), kind)
	var body map[string]json.RawMessage
	if err := c.getJSON(ctx, path, &body); err != nil {
		return nil, err
	}
	raw, ok := body[kind]
	if !ok {
		return nil, nil
	}
	var items []map[string]any
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, nil
	}
	names := make([]string, 0, len(items))
	for _, item := range items {
		for _, key := range []string{"title", "name", "id"} {
			if v, ok := item[key].(string); ok && strings.TrimSpace(v) != "" {
				names = append(names, strings.TrimSpace(v))
				break
			}
		}
	}
	return names, nil
}

// Describe 按工作区引用读取工作区与子资源摘要，拼成对话上下文文本。
func (c *Client) Describe(ctx context.Context, ref string) (string, error) {
	workbench, workspace, err := ParseRef(ref)
	if err != nil {
		return "", err
	}
	ws, err := c.GetWorkspace(ctx, workbench, workspace)
	if err != nil {
		return "", err
	}
	lines := []string{
		"[工作区上下文]",
		fmt.Sprintf("工作区：%s（%s/%s）", displayTitle(ws.Title, ws.Name), workbench, workspace),
	}
	if strings.TrimSpace(ws.Description) != "" {
		lines = append(lines, "说明："+strings.TrimSpace(ws.Description))
	}
	for _, item := range []struct {
		kind  string
		label string
		unit  string
	}{
		{"materials", "材料", "项"},
		{"workflows", "工作流", "个"},
		{"worktasks", "工作任务", "个"},
		{"artifacts", "产物", "件"},
	} {
		names, err := c.SubresourceNames(ctx, workbench, workspace, item.kind)
		if err != nil {
			return "", err
		}
		if len(names) == 0 {
			continue
		}
		lines = append(lines, fmt.Sprintf("%s %d %s：%s", item.label, len(names), item.unit, strings.Join(names, "、")))
	}
	if len(lines) == 2 {
		lines = append(lines, "区内暂无材料、工作流、工作任务与产物。")
	}
	return strings.Join(lines, "\n"), nil
}

func displayTitle(title, fallback string) string {
	if strings.TrimSpace(title) != "" {
		return strings.TrimSpace(title)
	}
	return fallback
}
