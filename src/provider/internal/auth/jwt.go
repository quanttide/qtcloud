// Package auth 提供身份云本地 RS256 JWT 验签、租户归属解析、项目级 agent 凭据与审计落对象。
package auth

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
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

// Verifier 在进程内校验 qtcloud-auth 签发的 RS256 JWT，不调用 /userinfo。
type Verifier struct {
	cfg         JWTConfig
	staticKeys  map[string]*rsa.PublicKey
	defaultKey  *rsa.PublicKey
	mu          sync.RWMutex
	jwksKeys    map[string]*rsa.PublicKey
	jwksDefault *rsa.PublicKey
}

// NewVerifier 构造 JWT 校验器；静态公钥配置错误时立即报错。
func NewVerifier(cfg JWTConfig) (*Verifier, error) {
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 10 * time.Second}
	}
	v := &Verifier{
		cfg:        cfg,
		staticKeys: make(map[string]*rsa.PublicKey),
		jwksKeys:   make(map[string]*rsa.PublicKey),
	}

	pemData := cfg.PublicKeyPEM
	if cfg.PublicKeyPath != "" {
		raw, err := os.ReadFile(cfg.PublicKeyPath)
		if err != nil {
			return nil, fmt.Errorf("auth: read public key %s: %w", cfg.PublicKeyPath, err)
		}
		pemData = string(raw)
	}
	if strings.TrimSpace(pemData) != "" {
		if !strings.Contains(pemData, "-----BEGIN") {
			if decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(pemData)); err == nil {
				pemData = string(decoded)
			}
		}
		keys, err := parsePublicKeysPEM(pemData)
		if err != nil {
			return nil, fmt.Errorf("auth: parse public key: %w", err)
		}
		for i, k := range keys {
			v.staticKeys[fmt.Sprintf("static-%d", i)] = k
			if v.defaultKey == nil {
				v.defaultKey = k
			}
		}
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
		v.mu.RLock()
		k, ok := v.jwksKeys[kid]
		v.mu.RUnlock()
		if ok {
			return k, nil
		}
		if v.cfg.JWKSURL == "" {
			return nil, ErrUnauthorized
		}
		if err := v.refreshJWKS(); err != nil {
			return nil, err
		}
		v.mu.RLock()
		k, ok = v.jwksKeys[kid]
		v.mu.RUnlock()
		if !ok {
			return nil, ErrUnauthorized
		}
		return k, nil
	}

	if v.defaultKey != nil {
		return v.defaultKey, nil
	}
	v.mu.RLock()
	k := v.jwksDefault
	v.mu.RUnlock()
	if k != nil {
		return k, nil
	}
	if v.cfg.JWKSURL == "" {
		return nil, ErrUnauthorized
	}
	if err := v.refreshJWKS(); err != nil {
		return nil, err
	}
	v.mu.RLock()
	k = v.jwksDefault
	v.mu.RUnlock()
	if k == nil {
		return nil, ErrUnauthorized
	}
	return k, nil
}

func (v *Verifier) refreshJWKS() error {
	req, err := http.NewRequest(http.MethodGet, v.cfg.JWKSURL, nil)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUpstreamUnavailable, err)
	}
	resp, err := v.cfg.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUpstreamUnavailable, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: status %d", ErrUpstreamUnavailable, resp.StatusCode)
	}

	var doc struct {
		Keys []struct {
			Kty string `json:"kty"`
			Kid string `json:"kid"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return fmt.Errorf("%w: decode jwks: %v", ErrUpstreamUnavailable, err)
	}

	parsed := make(map[string]*rsa.PublicKey)
	var single *rsa.PublicKey
	count := 0
	for _, jk := range doc.Keys {
		if jk.Kty != "RSA" || jk.N == "" || jk.E == "" {
			continue
		}
		pub, err := jwkToRSAPublicKey(jk.N, jk.E)
		if err != nil {
			continue
		}
		count++
		single = pub
		if jk.Kid != "" {
			parsed[jk.Kid] = pub
		}
	}

	v.mu.Lock()
	for kid, pub := range parsed {
		v.jwksKeys[kid] = pub
	}
	if count == 1 {
		v.jwksDefault = single
	}
	v.mu.Unlock()
	return nil
}

func jwkToRSAPublicKey(nStr, eStr string) (*rsa.PublicKey, error) {
	nBytes, err := base64.RawURLEncoding.DecodeString(nStr)
	if err != nil {
		return nil, err
	}
	eBytes, err := base64.RawURLEncoding.DecodeString(eStr)
	if err != nil {
		return nil, err
	}
	n := new(big.Int).SetBytes(nBytes)
	e := int(new(big.Int).SetBytes(eBytes).Int64())
	if n.Sign() <= 0 || e <= 1 {
		return nil, errors.New("invalid rsa jwk parameters")
	}
	return &rsa.PublicKey{N: n, E: e}, nil
}

func parsePublicKeysPEM(pemData string) ([]*rsa.PublicKey, error) {
	var keys []*rsa.PublicKey
	rest := []byte(pemData)
	for {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}
		if block.Type != "PUBLIC KEY" && block.Type != "RSA PUBLIC KEY" {
			continue
		}
		if pub, err := x509.ParsePKIXPublicKey(block.Bytes); err == nil {
			rsaPub, ok := pub.(*rsa.PublicKey)
			if !ok {
				return nil, errors.New("public key is not RSA")
			}
			keys = append(keys, rsaPub)
			continue
		}
		if rsaPub, err := x509.ParsePKCS1PublicKey(block.Bytes); err == nil {
			keys = append(keys, rsaPub)
			continue
		}
		return nil, errors.New("unsupported public key format")
	}
	if len(keys) == 0 {
		return nil, errors.New("no RSA public key found in PEM")
	}
	return keys, nil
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
