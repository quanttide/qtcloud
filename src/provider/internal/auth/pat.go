package auth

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

// PATPrefix 是身份云个人访问令牌（PAT）的明文前缀。
const PATPrefix = "qtpat_"

// PATVerifier 校验身份云签发的个人访问令牌（不透明长期令牌）。
// 令牌本身无法本地验签，只能带令牌问身份云 GET /userinfo 换来 sub；
// JWT 仍走本地验签，不经过这里。
type PATVerifier struct {
	userinfoURL string
	client      *http.Client
}

// NewPATVerifier 构造 PAT 校验器；baseURL 为空时返回 nil（不启用 PAT 鉴权）。
func NewPATVerifier(baseURL string, client *http.Client) *PATVerifier {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil
	}
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &PATVerifier{userinfoURL: baseURL + "/userinfo", client: client}
}

// Verify 用 PAT 调身份云 /userinfo，返回令牌持有者的 sub（以 Claims 形态与 JWT 对齐）。
func (v *PATVerifier) Verify(ctx context.Context, token string) (*Claims, error) {
	if v == nil {
		return nil, ErrUnauthorized
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.userinfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUpstreamUnavailable, err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	resp, err := v.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUpstreamUnavailable, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if resp.StatusCode == http.StatusUnauthorized {
		var body struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(raw, &body) == nil && body.Error == "token_expired" {
			return nil, ErrTokenExpired
		}
		return nil, ErrUnauthorized
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d", ErrUpstreamUnavailable, resp.StatusCode)
	}
	var user struct {
		Sub string `json:"sub"`
	}
	if err := json.Unmarshal(raw, &user); err != nil {
		return nil, errors.New("auth: parse userinfo response: " + err.Error())
	}
	if strings.TrimSpace(user.Sub) == "" {
		return nil, ErrUnauthorized
	}
	return &Claims{Sub: user.Sub}, nil
}
