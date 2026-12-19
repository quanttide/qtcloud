// Package workprovider 封装 qtcloud-work provider 的 HTTP 客户端。
//
// qtcloud-work provider 承接工作区上下文与 qtcloud-pi 调用；qtcloud 应用层不直接
// 访问对方桶，也不直连 qtcloud-pi，只经这组 assistant 会话接口访问。
// 传输骨架（令牌注入、请求与错误解析）用 core 的 upstream.Client；本包只保留
// DTO、路径与工作区名校验。
package workprovider

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/upstream"
)

var workspaceNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// ValidWorkspaceName 判断工作区名是否合法（与 qtcloud-work provider 的 slug 规则一致）。
func ValidWorkspaceName(name string) bool {
	return workspaceNamePattern.MatchString(name)
}

// TokenSource 提供下游云的服务 JWT（qtcloud-auth client_credentials）。
type TokenSource interface {
	Token(ctx context.Context) (string, error)
}

// Config 是客户端配置。
// TokenSource 优先；Token 是旧的静态共享密钥，仅作过渡，配置了 qtcloud-auth
// 服务账号后不再使用。
type Config struct {
	BaseURL        string
	Token          string
	TokenSource    TokenSource
	RequestTimeout time.Duration
	HTTPClient     *http.Client
}

// IsNotFound 判断错误是否为上游 404。
func IsNotFound(err error) bool {
	var apiErr *upstream.APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}

// WorkspaceChange 是 Agent 沙箱文件相对工作区产物的待确认变更。
type WorkspaceChange struct {
	Action   string `json:"action"`
	Category string `json:"category"`
	Resource string `json:"resource"`
	Path     string `json:"path"`
	Size     int    `json:"size,omitempty"`
}

// ApplyResult 是写回产物的结果。
type ApplyResult struct {
	Workspace string            `json:"workspace"`
	Applied   int               `json:"applied"`
	Changes   []WorkspaceChange `json:"changes"`
}

// Client 是 qtcloud-work provider 的 HTTP 客户端。
type Client struct {
	up      *upstream.Client
	timeout time.Duration
}

// NewClient 构造客户端；BaseURL 为空时返回 nil（对话能力未启用）。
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
	var tokenSource upstream.TokenSource
	if cfg.TokenSource != nil {
		tokenSource = upstream.TokenSource(cfg.TokenSource.Token)
	}
	return &Client{
		up: upstream.New(upstream.Config{
			BaseURL:     baseURL,
			Token:       strings.TrimSpace(cfg.Token),
			TokenHeader: "X-Qtcloud-Work-Token",
			TokenSource: tokenSource,
			HTTP:        httpClient,
		}),
		timeout: timeout,
	}
}

// doJSON 发起非流式请求，按配置的 RequestTimeout 加超时。
func (c *Client) doJSON(ctx context.Context, req upstream.Request, out any) error {
	if c == nil {
		return errors.New("workprovider: 未配置")
	}
	reqCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.up.DoJSON(reqCtx, req, out)
}

func sessionPath(sessionID string) string {
	return "/assistant/sessions/" + url.PathEscape(sessionID)
}

// SendMessage 发送一条会话消息，返回尚未读取的 SSE 响应；调用方负责关闭响应体。
func (c *Client) SendMessage(ctx context.Context, sessionID, workspace, message string) (*http.Response, error) {
	if c == nil {
		return nil, errors.New("workprovider: 未配置")
	}
	payload := map[string]string{"message": message}
	if strings.TrimSpace(workspace) != "" {
		payload["workspace"] = strings.TrimSpace(workspace)
	}
	return c.up.DoRaw(ctx, upstream.Request{
		Method: http.MethodPost,
		Path:   sessionPath(sessionID) + "/messages",
		Body:   payload,
		Header: http.Header{"Accept": {"text/event-stream"}},
	})
}

// DeleteSession 释放会话对应的 Agent 并删除会话状态；会话不存在视为成功。
func (c *Client) DeleteSession(ctx context.Context, sessionID string) error {
	err := c.doJSON(ctx, upstream.Request{
		Method: http.MethodDelete,
		Path:   sessionPath(sessionID),
	}, nil)
	if err != nil && IsNotFound(err) {
		return nil
	}
	return err
}

// WorkspaceChanges 列出会话沙箱与工作区产物的待确认变更。
func (c *Client) WorkspaceChanges(ctx context.Context, sessionID, workspace string) ([]WorkspaceChange, error) {
	var out struct {
		Changes []WorkspaceChange `json:"changes"`
	}
	err := c.doJSON(ctx, upstream.Request{
		Method: http.MethodGet,
		Path:   sessionPath(sessionID) + "/workspace/changes",
		Query:  url.Values{"workspace": {workspace}},
	}, &out)
	if err != nil {
		return nil, err
	}
	if out.Changes == nil {
		out.Changes = []WorkspaceChange{}
	}
	return out.Changes, nil
}

// ApplyWorkspaceChanges 把会话沙箱内的变更写回工作区产物。
func (c *Client) ApplyWorkspaceChanges(ctx context.Context, sessionID, workspace string) (*ApplyResult, error) {
	var out ApplyResult
	err := c.doJSON(ctx, upstream.Request{
		Method: http.MethodPost,
		Path:   sessionPath(sessionID) + "/workspace/apply",
		Body:   map[string]string{"workspace": workspace},
	}, &out)
	if err != nil {
		return nil, err
	}
	if out.Changes == nil {
		out.Changes = []WorkspaceChange{}
	}
	return &out, nil
}
