// Package workprovider 封装 qtcloud-work provider 的 HTTP 客户端。
//
// qtcloud-work provider 承接工作区上下文与 qtcloud-pi 调用；qtcloud 应用层不直接
// 访问对方桶，也不直连 qtcloud-pi，只经这组 assistant 会话接口访问。请求都带
// X-Qtcloud-Work-Token。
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
	baseURL     string
	token       string
	tokenSource TokenSource
	timeout     time.Duration
	http        *http.Client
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
	return &Client{
		baseURL:     baseURL,
		token:       strings.TrimSpace(cfg.Token),
		tokenSource: cfg.TokenSource,
		timeout:     timeout,
		http:        httpClient,
	}
}

// applyAuth 按配置写入凭据头：有服务令牌源时用 Authorization: Bearer，
// 否则回退到旧的 X-Qtcloud-Work-Token。
func (c *Client) applyAuth(ctx context.Context, req *http.Request) error {
	if c.tokenSource != nil {
		token, err := c.tokenSource.Token(ctx)
		if err != nil {
			return err
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
			return nil
		}
	}
	if c.token != "" {
		req.Header.Set("X-Qtcloud-Work-Token", c.token)
	}
	return nil
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, body []byte) ([]byte, error) {
	if c == nil {
		return nil, errors.New("workprovider: 未配置")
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
		return nil, err
	}
	if err := c.applyAuth(reqCtx, req); err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, readErr := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if readErr != nil {
		return nil, readErr
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseError(resp.StatusCode, raw)
	}
	return raw, nil
}

func parseError(status int, raw []byte) *Error {
	wpErr := &Error{StatusCode: status, Message: strings.TrimSpace(string(raw))}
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
	if len(wpErr.Message) > 4096 {
		wpErr.Message = wpErr.Message[:4096]
	}
	return wpErr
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
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+sessionPath(sessionID)+"/messages", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	if err := c.applyAuth(ctx, req); err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<10))
		return nil, parseError(resp.StatusCode, body)
	}
	return resp, nil
}

// DeleteSession 释放会话对应的 Agent 并删除会话状态；会话不存在视为成功。
func (c *Client) DeleteSession(ctx context.Context, sessionID string) error {
	_, err := c.do(ctx, http.MethodDelete, sessionPath(sessionID), nil, nil)
	if err != nil && IsNotFound(err) {
		return nil
	}
	return err
}

// WorkspaceChanges 列出会话沙箱与工作区产物的待确认变更。
func (c *Client) WorkspaceChanges(ctx context.Context, sessionID, workspace string) ([]WorkspaceChange, error) {
	query := url.Values{"workspace": {workspace}}
	raw, err := c.do(ctx, http.MethodGet, sessionPath(sessionID)+"/workspace/changes", query, nil)
	if err != nil {
		return nil, err
	}
	var out struct {
		Changes []WorkspaceChange `json:"changes"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	if out.Changes == nil {
		out.Changes = []WorkspaceChange{}
	}
	return out.Changes, nil
}

// ApplyWorkspaceChanges 把会话沙箱内的变更写回工作区产物。
func (c *Client) ApplyWorkspaceChanges(ctx context.Context, sessionID, workspace string) (*ApplyResult, error) {
	body, err := json.Marshal(map[string]string{"workspace": workspace})
	if err != nil {
		return nil, err
	}
	raw, err := c.do(ctx, http.MethodPost, sessionPath(sessionID)+"/workspace/apply", nil, body)
	if err != nil {
		return nil, err
	}
	var out ApplyResult
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	if out.Changes == nil {
		out.Changes = []WorkspaceChange{}
	}
	return &out, nil
}
