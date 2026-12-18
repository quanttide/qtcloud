// Package gitea 封装 Gitea API 的 HTTP 客户端。
package gitea

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Config 是 Gitea 客户端配置。
type Config struct {
	BaseURL        string
	Token          string
	RequestTimeout time.Duration
	HTTPClient     *http.Client
}

// Error 是 Gitea 返回的非 2xx 错误。
type Error struct {
	StatusCode int
	Message    string
}

func (e *Error) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("gitea: status %d: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("gitea: status %d", e.StatusCode)
}

// Client 是 Gitea API 的轻量 HTTP 客户端。
type Client struct {
	baseURL        string
	token          string
	requestTimeout time.Duration
	httpClient     *http.Client
}

// NewClient 构造客户端；BaseURL 或 Token 为空时返回 nil。
func NewClient(cfg Config) *Client {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	token := strings.TrimSpace(cfg.Token)
	if baseURL == "" || token == "" {
		return nil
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
		token:          token,
		requestTimeout: requestTimeout,
		httpClient:     httpClient,
	}
}

func (c *Client) do(ctx context.Context, path string, out any) error {
	ctx, cancel := context.WithTimeout(ctx, c.requestTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "token "+c.token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return &Error{StatusCode: resp.StatusCode, Message: strings.TrimSpace(string(raw))}
	}
	if out == nil {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out); err != nil {
		return fmt.Errorf("gitea: decode response: %w", err)
	}
	return nil
}

// Version 读取 Gitea 服务端版本。
func (c *Client) Version(ctx context.Context) (string, error) {
	var out struct {
		Version string `json:"version"`
	}
	if err := c.do(ctx, "/api/v1/version", &out); err != nil {
		return "", err
	}
	if strings.TrimSpace(out.Version) == "" {
		return "", errors.New("gitea: empty version")
	}
	return out.Version, nil
}

// User 是 Gitea 用户的基本信息。
type User struct {
	Login string `json:"login"`
	Email string `json:"email"`
}

// CurrentUser 读取当前令牌对应的用户。
func (c *Client) CurrentUser(ctx context.Context) (*User, error) {
	var out User
	if err := c.do(ctx, "/api/v1/user", &out); err != nil {
		return nil, err
	}
	if strings.TrimSpace(out.Login) == "" {
		return nil, errors.New("gitea: empty user login")
	}
	return &out, nil
}
