// Package auth 提供身份云本地 RS256 JWT 验签、租户归属解析、项目级 agent 凭据与审计落对象。
package auth

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/jwks"
)

var (
	// ErrUnauthorized 表示凭据缺失、格式错误、签名无效或声明不合法。
	ErrUnauthorized = errors.New("auth: unauthorized")
	// ErrTokenExpired 表示 JWT 或 agent 凭据已过期。
	ErrTokenExpired = errors.New("auth: token expired")
	// ErrForbidden 表示凭据有效但无对应租户或操作权限。
	ErrForbidden = errors.New("auth: forbidden")
	// ErrTenantRequired 表示凭据对应多个租户且未携带 X-Qtcloud-Tenant。
	ErrTenantRequired = errors.New("auth: tenant required")
	// ErrUpstreamUnavailable 表示 JWKS 上游身份服务不可用。
	ErrUpstreamUnavailable = errors.New("auth: upstream unavailable")
)

// JWTConfig 是本地 RS256 JWT 验签配置。
type JWTConfig struct {
	PublicKeyPath string
	PublicKeyPEM  string
	JWKSURL       string
	Issuer        string
	Audience      string
	HTTPClient    *http.Client
}

// Claims 是校验通过后提取的 JWT 声明。
type Claims struct {
	Sub string
	Iss string
	Aud []string
	Exp int64
	Nbf int64
}

// jwksCacheTTL 保持 provider 原有语义：JWKS 拉取后长期缓存，仅在未知 kid 时刷新。
const jwksCacheTTL = 100 * 365 * 24 * time.Hour

// Verifier 在进程内校验 qtcloud-auth 签发的 RS256 JWT，不调用 /userinfo。
type Verifier struct {
	cfg        JWTConfig
	staticKeys map[string]*rsa.PublicKey
	defaultKey *rsa.PublicKey
	jwks       *jwks.CachedProvider
}

// NewVerifier 构造 JWT 校验器；静态公钥配置错误时立即报错。
func NewVerifier(cfg JWTConfig) (*Verifier, error) {
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 10 * time.Second}
	}
	v := &Verifier{
		cfg:        cfg,
		staticKeys: make(map[string]*rsa.PublicKey),
	}

	source := cfg.PublicKeyPEM
	if cfg.PublicKeyPath != "" {
		source = cfg.PublicKeyPath
	}
	if strings.TrimSpace(source) != "" {
		keys, err := jwks.LoadRSAPublicKeys(source)
		if err != nil {
			return nil, fmt.Errorf("auth: parse public key: %w", err)
		}
		for i, key := range keys {
			if key.Public == nil {
				continue
			}
			v.staticKeys[fmt.Sprintf("static-%d", i)] = key.Public
			if v.defaultKey == nil {
				v.defaultKey = key.Public
			}
		}
	}
	if strings.TrimSpace(cfg.JWKSURL) != "" {
		v.jwks = jwks.NewCachedProviderWithOptions(jwks.CachedProviderOptions{
			URL:                 cfg.JWKSURL,
			TTL:                 jwksCacheTTL,
			Client:              cfg.HTTPClient,
			RefreshOnUnknownKey: true,
			// 保持原有遇未知 kid 立即重试的语义；限流由 toolkit 默认值给其他使用方。
			MinRefreshInterval: time.Nanosecond,
		})
	}
	return v, nil
}

// Verify 校验 RS256 JWT 的签名、有效期与可选 iss/aud，返回声明。
func (v *Verifier) Verify(token string) (*Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, ErrUnauthorized
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, ErrUnauthorized
	}
	var header struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return nil, ErrUnauthorized
	}
	if header.Alg != "RS256" {
		return nil, ErrUnauthorized
	}

	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, ErrUnauthorized
	}

	pub, err := v.resolveKey(header.Kid)
	if err != nil {
		return nil, err
	}

	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(pub, crypto.SHA256, digest[:], sig); err != nil {
		return nil, ErrUnauthorized
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrUnauthorized
	}
	var rawClaims struct {
		Sub string          `json:"sub"`
		Iss string          `json:"iss"`
		Aud json.RawMessage `json:"aud"`
		Exp *int64          `json:"exp"`
		Nbf *int64          `json:"nbf"`
	}
	if err := json.Unmarshal(payloadBytes, &rawClaims); err != nil {
		return nil, ErrUnauthorized
	}
	if strings.TrimSpace(rawClaims.Sub) == "" {
		return nil, ErrUnauthorized
	}
	if rawClaims.Exp == nil {
		return nil, ErrUnauthorized
	}

	now := time.Now().Unix()
	if now >= *rawClaims.Exp {
		return nil, ErrTokenExpired
	}
	if rawClaims.Nbf != nil && now < *rawClaims.Nbf {
		return nil, ErrUnauthorized
	}
	if v.cfg.Issuer != "" && rawClaims.Iss != v.cfg.Issuer {
		return nil, ErrUnauthorized
	}

	aud, err := parseAudience(rawClaims.Aud)
	if err != nil {
		return nil, ErrUnauthorized
	}
	if v.cfg.Audience != "" && !containsString(aud, v.cfg.Audience) {
		return nil, ErrUnauthorized
	}

	claims := &Claims{
		Sub: rawClaims.Sub,
		Iss: rawClaims.Iss,
		Aud: aud,
		Exp: *rawClaims.Exp,
	}
	if rawClaims.Nbf != nil {
		claims.Nbf = *rawClaims.Nbf
	}
	return claims, nil
}

func (v *Verifier) resolveKey(kid string) (*rsa.PublicKey, error) {
	if kid != "" {
		if k, ok := v.staticKeys[kid]; ok {
			return k, nil
		}
		if v.jwks == nil {
			return nil, ErrUnauthorized
		}
		keys, err := v.jwks.KeysForKid(context.Background(), kid)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrUpstreamUnavailable, err)
		}
		for _, k := range keys {
			if k.KeyID == kid && k.Public != nil {
				return k.Public, nil
			}
		}
		return nil, ErrUnauthorized
	}

	if v.defaultKey != nil {
		return v.defaultKey, nil
	}
	if v.jwks == nil {
		return nil, ErrUnauthorized
	}
	keys, err := v.jwks.Keys(context.Background())
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUpstreamUnavailable, err)
	}
	if len(keys) == 1 && keys[0].Public != nil {
		return keys[0].Public, nil
	}
	return nil, ErrUnauthorized
}

func parseAudience(raw json.RawMessage) ([]string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var single string
	if err := json.Unmarshal(raw, &single); err == nil {
		if single == "" {
			return nil, nil
		}
		return []string{single}, nil
	}
	var list []string
	if err := json.Unmarshal(raw, &list); err == nil {
		return list, nil
	}
	return nil, ErrUnauthorized
}

func containsString(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}
