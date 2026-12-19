// Package auth：服务间凭据（qtcloud-auth client_credentials）。
//
// 应用层调用下游领域云（qtcloud-work、qtcloud-agent、qtcloud-pay）时，不再使用
// 静态共享密钥，而是用 qtcloud-auth 登记的服务账号换取 15 分钟 RS256 服务 JWT：
// 每个下游云一个 audience 与 scope（如 qtcloud-work / work:provider），
// token 只能用于登记时指定的 audience，换来的 token 在本进程内缓存到过期前。
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// ErrServiceCredentialMissing 表示服务账号凭据未配置完整。
var ErrServiceCredentialMissing = errors.New("auth: service credential missing")

// ServiceCredential 是一个下游云的服务账号凭据。
type ServiceCredential struct {
	TokenURL     string // qtcloud-auth 的 POST /oauth/token
	ClientID     string
	ClientSecret string
	Audience     string // 下游云的 audience，如 qtcloud-work
	Scope        string // 下游云的服务 scope，如 work:provider
	HTTPClient   *http.Client
	// RefreshMargin 提前刷新的余量，默认 60 秒。
	RefreshMargin time.Duration
	Now           func() time.Time
}

// Configured 判断凭据是否齐全。
func (c ServiceCredential) Configured() bool {
	return strings.TrimSpace(c.TokenURL) != "" &&
		strings.TrimSpace(c.ClientID) != "" &&
		strings.TrimSpace(c.ClientSecret) != ""
}

// ServiceTokenSource 用 client_credentials 换取并缓存服务 JWT。
// Token 并发安全：缓存有效时不发请求，过期前按 RefreshMargin 刷新。
type ServiceTokenSource struct {
	cred   ServiceCredential
	http   *http.Client
	now    func() time.Time
	margin time.Duration

	mu        sync.Mutex
	token     string
	expires   time.Time // 真实到期时间
	refreshAt time.Time // 主动刷新时间（到期前 RefreshMargin）
}

// NewServiceTokenSource 构造令牌源；凭据不齐时返回 nil（下游调用未启用）。
func NewServiceTokenSource(cred ServiceCredential) *ServiceTokenSource {
	if !cred.Configured() {
		return nil
	}
	httpClient := cred.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	now := cred.Now
	if now == nil {
		now = time.Now
	}
	margin := cred.RefreshMargin
	if margin <= 0 {
		margin = 60 * time.Second
	}
	return &ServiceTokenSource{cred: cred, http: httpClient, now: now, margin: margin}
}

// Token 返回可用的服务 JWT（已去掉 Bearer 前缀）。
func (s *ServiceTokenSource) Token(ctx context.Context) (string, error) {
	if s == nil {
		return "", ErrServiceCredentialMissing
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.token != "" && s.now().Before(s.refreshAt) {
		return s.token, nil
	}
	token, expiry, refreshAt, err := s.fetch(ctx)
	if err != nil {
		// 旧 token 仍在有效期内时容忍一次刷新失败，避免把抖动放大成请求失败。
		if s.token != "" && s.now().Before(s.expires) {
			return s.token, nil
		}
		return "", err
	}
	s.token, s.expires, s.refreshAt = token, expiry, refreshAt
	return s.token, nil
}

// Authorization 返回 Authorization 头取值。
func (s *ServiceTokenSource) Authorization(ctx context.Context) (string, error) {
	token, err := s.Token(ctx)
	if err != nil {
		return "", err
	}
	return "Bearer " + token, nil
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	TokenType   string `json:"token_type"`
}

func (s *ServiceTokenSource) fetch(ctx context.Context) (string, time.Time, time.Time, error) {
	form := url.Values{
		"grant_type": {"client_credentials"},
	}
	if scope := strings.TrimSpace(s.cred.Scope); scope != "" {
		form.Set("scope", scope)
	}
	if audience := strings.TrimSpace(s.cred.Audience); audience != "" {
		form.Set("audience", audience)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSpace(s.cred.TokenURL), strings.NewReader(form.Encode()))
	if err != nil {
		return "", time.Time{}, time.Time{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.SetBasicAuth(strings.TrimSpace(s.cred.ClientID), strings.TrimSpace(s.cred.ClientSecret))

	resp, err := s.http.Do(req)
	if err != nil {
		return "", time.Time{}, time.Time{}, fmt.Errorf("auth: 换取服务令牌失败: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", time.Time{}, time.Time{}, fmt.Errorf("auth: 读取服务令牌响应失败: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", time.Time{}, time.Time{}, fmt.Errorf("auth: 换取服务令牌被拒绝（status %d: %s）", resp.StatusCode, errorText(raw))
	}
	var out tokenResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", time.Time{}, time.Time{}, fmt.Errorf("auth: 服务令牌响应无法解析: %w", err)
	}
	if strings.TrimSpace(out.AccessToken) == "" {
		return "", time.Time{}, time.Time{}, errors.New("auth: 服务令牌响应缺少 access_token")
	}
	ttl := time.Duration(out.ExpiresIn) * time.Second
	if ttl <= 0 {
		ttl = 15 * time.Minute
	}
	now := s.now()
	expiry := now.Add(ttl)
	// 提前刷新余量不能吃掉整个有效期（短 TTL 的服务端/测试场景）。
	margin := s.margin
	if margin >= ttl/2 {
		margin = ttl / 2
	}
	return out.AccessToken, expiry, expiry.Add(-margin), nil
}

// errorText 取响应里的 error / error_description，便于日志定位。
func errorText(raw []byte) string {
	var out struct {
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
	}
	if json.Unmarshal(raw, &out) == nil && out.Error != "" {
		if out.ErrorDescription != "" {
			return out.Error + ": " + out.ErrorDescription
		}
		return out.Error
	}
	text := strings.TrimSpace(string(raw))
	if len(text) > 256 {
		text = text[:256]
	}
	return text
}
