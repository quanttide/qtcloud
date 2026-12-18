// Package pi 封装 qtcloud-pi 适配服务的 HTTP 客户端。
package pi

import (
	"bytes"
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

// Config 是 qtcloud-pi 客户端配置。
type Config struct {
	BaseURL        string
	TrafficToken   string
	CreateTimeout  time.Duration
	RequestTimeout time.Duration
	HTTPClient     *http.Client
}

// Error 是 qtcloud-pi 返回的非 2xx 错误。
type Error struct {
	StatusCode int
	Message    string
}

func (e *Error) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("qtcloud-pi: status %d: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("qtcloud-pi: status %d", e.StatusCode)
}

// IsNotFound 判断错误是否为 qtcloud-pi 的 404。
func IsNotFound(err error) bool {
	var piErr *Error
	return errors.As(err, &piErr) && piErr.StatusCode == http.StatusNotFound
}

// Client 是 qtcloud-pi 的轻量 HTTP 客户端。
type Client struct {
	baseURL        string
	trafficToken   string
	createTimeout  time.Duration
	requestTimeout time.Duration
	httpClient     *http.Client
}

// NewClient 构造客户端；BaseURL 为空时返回 nil。
func NewClient(cfg Config) *Client {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		return nil
	}
	createTimeout := cfg.CreateTimeout
	if createTimeout <= 0 {
		createTimeout = 120 * time.Second
	}
	requestTimeout := cfg.RequestTimeout
	if requestTimeout <= 0 {
		requestTimeout = 30 * time.Second
	}
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	return &Client{
		baseURL:        baseURL,
		trafficToken:   cfg.TrafficToken,
		createTimeout:  createTimeout,
		requestTimeout: requestTimeout,
		httpClient:     httpClient,
	}
}

func (c *Client) newRequest(ctx context.Context, method, path string, body any) (*http.Request, error) {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.trafficToken != "" {
		req.Header.Set("e2b-traffic-access-token", c.trafficToken)
	}
	return req, nil
}

// cancelOnClose 在响应体关闭时取消请求上下文：上下文要在响应体读完后才能取消，
// 否则调用方还没解码响应体就被取消，大响应会报 context canceled。
type cancelOnClose struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (b *cancelOnClose) Close() error {
	err := b.ReadCloser.Close()
	b.cancel()
	return err
}

func (c *Client) do(ctx context.Context, method, path string, body any, timeout time.Duration) (*http.Response, error) {
	req, err := c.newRequest(ctx, method, path, body)
	if err != nil {
		return nil, err
	}
	var cancel context.CancelFunc
	if timeout > 0 {
		ctx, cancel = context.WithTimeout(ctx, timeout)
		req = req.WithContext(ctx)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		if cancel != nil {
			cancel()
		}
		return nil, err
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if cancel != nil {
			resp.Body = &cancelOnClose{ReadCloser: resp.Body, cancel: cancel}
		}
		return resp, nil
	}
	failure := responseError(resp)
	if cancel != nil {
		cancel()
	}
	return nil, failure
}

func responseError(resp *http.Response) error {
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	return &Error{
		StatusCode: resp.StatusCode,
		Message:    strings.TrimSpace(string(raw)),
	}
}

// Health 检查 qtcloud-pi 服务是否存活。
func (c *Client) Health(ctx context.Context) error {
	resp, err := c.do(ctx, http.MethodGet, "/health", nil, c.requestTimeout)
	if err != nil {
		return err
	}
	io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	resp.Body.Close()
	return nil
}

// CreateAgent 创建一个 Agent，返回 qtcloud-pi 分配的不透明标识。
func (c *Client) CreateAgent(ctx context.Context) (string, error) {
	resp, err := c.do(ctx, http.MethodPost, "/agents", nil, c.createTimeout)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var out struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("qtcloud-pi: decode create response: %w", err)
	}
	if strings.TrimSpace(out.ID) == "" {
		return "", errors.New("qtcloud-pi: empty agent id")
	}
	return out.ID, nil
}

// Chat 发送一条消息，返回尚未读取的 SSE 响应；调用方负责关闭响应体。
func (c *Client) Chat(ctx context.Context, agentID, message string) (*http.Response, error) {
	path := "/agents/" + url.PathEscape(agentID) + "/messages"
	req, err := c.newRequest(ctx, http.MethodPost, path, map[string]string{"message": message})
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, responseError(resp)
	}
	return resp, nil
}

// DeleteAgent 释放 Agent 运行环境；404 视为已删除。
func (c *Client) DeleteAgent(ctx context.Context, agentID string) error {
	path := "/agents/" + url.PathEscape(agentID)
	resp, err := c.do(ctx, http.MethodDelete, path, nil, c.requestTimeout)
	if err != nil {
		if IsNotFound(err) {
			return nil
		}
		return err
	}
	resp.Body.Close()
	return nil
}

type filePayload struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// PutFile 把文件写入 Agent 沙箱工作区。
func (c *Client) PutFile(ctx context.Context, agentID, filePath, content string) error {
	path := "/agents/" + url.PathEscape(agentID) + "/files"
	resp, err := c.do(ctx, http.MethodPut, path, filePayload{Path: filePath, Content: content}, c.requestTimeout)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

// GetFile 从 Agent 沙箱工作区读取文件内容。
func (c *Client) GetFile(ctx context.Context, agentID, filePath string) (string, error) {
	path := "/agents/" + url.PathEscape(agentID) + "/files?path=" + url.QueryEscape(filePath)
	resp, err := c.do(ctx, http.MethodGet, path, nil, c.requestTimeout)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var out filePayload
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("qtcloud-pi: decode file response: %w", err)
	}
	return out.Content, nil
}

// ListFiles 列出 Agent 沙箱工作区内指定前缀下的文件，返回相对工作区的路径。
func (c *Client) ListFiles(ctx context.Context, agentID, prefix string) ([]string, error) {
	path := "/agents/" + url.PathEscape(agentID) + "/files/list"
	if prefix != "" {
		path += "?prefix=" + url.QueryEscape(prefix)
	}
	resp, err := c.do(ctx, http.MethodGet, path, nil, c.requestTimeout)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var out struct {
		Files []string `json:"files"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("qtcloud-pi: decode file list response: %w", err)
	}
	if out.Files == nil {
		out.Files = []string{}
	}
	return out.Files, nil
}

// DeleteFile 删除 Agent 沙箱工作区中的文件；文件不存在时 qtcloud-pi 也返回 2xx。
func (c *Client) DeleteFile(ctx context.Context, agentID, filePath string) error {
	path := "/agents/" + url.PathEscape(agentID) + "/files?path=" + url.QueryEscape(filePath)
	resp, err := c.do(ctx, http.MethodDelete, path, nil, c.requestTimeout)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}
