package auth

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-provider/internal/store"
)

func generateTestKey(t *testing.T) (*rsa.PrivateKey, string) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	der, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatalf("MarshalPKIXPublicKey: %v", err)
	}
	pubPEM := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
	return priv, pubPEM
}

func signJWT(t *testing.T, priv *rsa.PrivateKey, header, claims map[string]any) string {
	t.Helper()
	hb, err := json.Marshal(header)
	if err != nil {
		t.Fatalf("marshal header: %v", err)
	}
	cb, err := json.Marshal(claims)
	if err != nil {
		t.Fatalf("marshal claims: %v", err)
	}
	signingInput := base64.RawURLEncoding.EncodeToString(hb) + "." + base64.RawURLEncoding.EncodeToString(cb)
	digest := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatalf("SignPKCS1v15: %v", err)
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestJWTStaticPEMVerification(t *testing.T) {
	priv, pubPEM := generateTestKey(t)
	otherPriv, _ := generateTestKey(t)

	keyPath := filepath.Join(t.TempDir(), "pub.pem")
	if err := os.WriteFile(keyPath, []byte(pubPEM), 0600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	v, err := NewVerifier(JWTConfig{
		PublicKeyPath: keyPath,
		Issuer:        "https://auth.example.com",
		Audience:      "qtcloud",
	})
	if err != nil {
		t.Fatalf("NewVerifier: %v", err)
	}

	// base64(PEM) 形式（与身份云 JWT_PRIVATE_KEY 注入方式一致）也接受
	if _, err := NewVerifier(JWTConfig{PublicKeyPEM: base64.StdEncoding.EncodeToString([]byte(pubPEM))}); err != nil {
		t.Fatalf("NewVerifier base64 PEM: %v", err)
	}

	now := time.Now().Unix()
	valid := signJWT(t, priv,
		map[string]any{"alg": "RS256", "typ": "JWT"},
		map[string]any{
			"sub": "user-1",
			"iss": "https://auth.example.com",
			"aud": []string{"other", "qtcloud"},
			"exp": now + 300,
		},
	)
	claims, err := v.Verify(valid)
	if err != nil {
		t.Fatalf("Verify valid: %v", err)
	}
	if claims.Sub != "user-1" {
		t.Errorf("Sub = %q, want user-1", claims.Sub)
	}

	// 篡改签名
	tampered := valid[:len(valid)-4] + "AAAA"
	if _, err := v.Verify(tampered); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("篡改签名 = %v, want ErrUnauthorized", err)
	}

	// 错误密钥签发
	wrongKey := signJWT(t, otherPriv,
		map[string]any{"alg": "RS256"},
		map[string]any{"sub": "user-1", "exp": now + 300},
	)
	if _, err := v.Verify(wrongKey); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("错误密钥 = %v, want ErrUnauthorized", err)
	}

	// 过期 token
	expired := signJWT(t, priv,
		map[string]any{"alg": "RS256"},
		map[string]any{"sub": "user-1", "exp": now - 10},
	)
	if _, err := v.Verify(expired); !errors.Is(err, ErrTokenExpired) {
		t.Errorf("过期 token = %v, want ErrTokenExpired", err)
	}

	// 未生效 nbf
	future := signJWT(t, priv,
		map[string]any{"alg": "RS256"},
		map[string]any{"sub": "user-1", "nbf": now + 300, "exp": now + 600},
	)
	if _, err := v.Verify(future); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("nbf 未生效 = %v, want ErrUnauthorized", err)
	}

	// 错误 iss / aud
	badIss := signJWT(t, priv,
		map[string]any{"alg": "RS256"},
		map[string]any{"sub": "user-1", "iss": "https://evil.example.com", "aud": "qtcloud", "exp": now + 300},
	)
	if _, err := v.Verify(badIss); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("错误 iss = %v, want ErrUnauthorized", err)
	}
	badAud := signJWT(t, priv,
		map[string]any{"alg": "RS256"},
		map[string]any{"sub": "user-1", "iss": "https://auth.example.com", "aud": "wrong", "exp": now + 300},
	)
	if _, err := v.Verify(badAud); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("错误 aud = %v, want ErrUnauthorized", err)
	}

	// 非 RS256 算法（none / HS256）
	noneTok := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none"}`)) + "." +
		base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"user-1","exp":9999999999}`)) + ".sig"
	if _, err := v.Verify(noneTok); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("alg=none = %v, want ErrUnauthorized", err)
	}
}

func TestJWTJWKSCacheAndFailure(t *testing.T) {
	priv1, _ := generateTestKey(t)
	priv2, _ := generateTestKey(t)

	var calls atomic.Int32
	var failUpstream atomic.Bool
	var serveSecond atomic.Bool

	jwkOf := func(kid string, pub *rsa.PublicKey) map[string]any {
		return map[string]any{
			"kty": "RSA",
			"kid": kid,
			"n":   base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
			"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
		}
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		if failUpstream.Load() {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		keys := []map[string]any{jwkOf("k1", &priv1.PublicKey)}
		if serveSecond.Load() {
			keys = append(keys, jwkOf("k2", &priv2.PublicKey))
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": keys})
	}))
	defer srv.Close()

	v, err := NewVerifier(JWTConfig{JWKSURL: srv.URL})
	if err != nil {
		t.Fatalf("NewVerifier: %v", err)
	}

	now := time.Now().Unix()
	tok1 := signJWT(t, priv1, map[string]any{"alg": "RS256", "kid": "k1"}, map[string]any{"sub": "u1", "exp": now + 300})
	tok2 := signJWT(t, priv2, map[string]any{"alg": "RS256", "kid": "k2"}, map[string]any{"sub": "u2", "exp": now + 300})

	// 首次拉取 JWKS 并缓存 k1
	if _, err := v.Verify(tok1); err != nil {
		t.Fatalf("首次 JWKS 校验: %v", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("JWKS 请求次数 = %d, want 1", calls.Load())
	}

	// 再次校验 k1 命中缓存，不再请求上游
	if _, err := v.Verify(tok1); err != nil {
		t.Fatalf("缓存命中校验: %v", err)
	}
	if calls.Load() != 1 {
		t.Errorf("缓存命中后 JWKS 请求次数 = %d, want 1", calls.Load())
	}

	// 上游故障时，已缓存的 k1 仍可用，未知 kid 的 k2 回 ErrUpstreamUnavailable
	failUpstream.Store(true)
	if _, err := v.Verify(tok1); err != nil {
		t.Errorf("上游故障时已缓存密钥应可用: %v", err)
	}
	if _, err := v.Verify(tok2); !errors.Is(err, ErrUpstreamUnavailable) {
		t.Errorf("上游故障遇未知 kid = %v, want ErrUpstreamUnavailable", err)
	}

	// 上游恢复并发布 k2 后，自动刷新并验签通过
	failUpstream.Store(false)
	serveSecond.Store(true)
	claims2, err := v.Verify(tok2)
	if err != nil || claims2.Sub != "u2" {
		t.Fatalf("刷新后校验 k2: claims=%+v err=%v", claims2, err)
	}
}

func TestULIDMonotonic(t *testing.T) {
	ts := time.Date(2026, 12, 17, 15, 0, 0, 0, time.UTC)
	a := NewULID(ts)
	b := NewULID(ts)
	if len(a) != 26 || len(b) != 26 {
		t.Fatalf("ULID 长度异常: %q %q", a, b)
	}
	if !(a < b) {
		t.Errorf("同毫秒 ULID 应单调递增: %q >= %q", a, b)
	}
}

func TestAuditLoggerWritesObject(t *testing.T) {
	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	logger := NewAuditLogger(st)
	logger.Record(context.Background(), AuditEntry{
		Actor:    Actor{Kind: "agent", TokenID: "tok-1"},
		Action:   "resource.put",
		Tenant:   "example-tenant",
		Project:  "demo",
		Category: "journal",
		Resource: "2026-12-17.md",
		Status:   200,
	})

	listing, err := st.ListObjects("audit/", "")
	if err != nil {
		t.Fatalf("ListObjects: %v", err)
	}
	var jsonKeys []string
	for _, obj := range listing.Objects {
		if strings.HasSuffix(obj.Key, ".json") {
			jsonKeys = append(jsonKeys, obj.Key)
		}
	}
	if len(jsonKeys) != 1 {
		t.Fatalf("审计 JSON 对象数 = %d, want 1 (%v)", len(jsonKeys), jsonKeys)
	}
	raw, err := st.GetObject(jsonKeys[0])
	if err != nil {
		t.Fatalf("GetObject: %v", err)
	}
	var got AuditEntry
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if got.Action != "resource.put" || got.Actor.Kind != "agent" || got.ID == "" {
		t.Errorf("审计内容异常: %+v", got)
	}
}

func TestTenantsAndAgentTokens(t *testing.T) {
	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	_ = st.PutObject("tenants/alpha.json", []byte(`{"members":[{"sub":"u1","role":"owner"},{"sub":"u2","role":"member"}]}`))
	_ = st.PutObject("tenants/beta.json", []byte(`{"members":[{"sub":"u1","role":"admin"}]}`))

	tenants := NewTenants(st)

	// u2 单租户可省 X-Qtcloud-Tenant
	tenant, role, err := tenants.ResolveUserTenant("u2", "")
	if err != nil || tenant != "alpha" || role != "member" {
		t.Fatalf("单租户解析: tenant=%q role=%q err=%v", tenant, role, err)
	}
	// u1 多租户缺头回 ErrTenantRequired
	if _, _, err := tenants.ResolveUserTenant("u1", ""); !errors.Is(err, ErrTenantRequired) {
		t.Errorf("多租户缺头 = %v, want ErrTenantRequired", err)
	}
	// u1 指定租户成功
	tenant, role, err = tenants.ResolveUserTenant("u1", "beta")
	if err != nil || tenant != "beta" || role != "admin" {
		t.Fatalf("指定租户解析: tenant=%q role=%q err=%v", tenant, role, err)
	}
	// u2 越权访问 beta 回 ErrForbidden
	if _, _, err := tenants.ResolveUserTenant("u2", "beta"); !errors.Is(err, ErrForbidden) {
		t.Errorf("越权租户 = %v, want ErrForbidden", err)
	}

	// ListAll 与 Principal 辅助方法
	all, err := tenants.ListAll()
	if err != nil || len(all) != 2 || all[0].Name != "alpha" || all[1].Name != "beta" {
		t.Fatalf("ListAll = %+v, err=%v", all, err)
	}
	pAdmin := &Principal{Kind: "admin_token", Role: "admin_token"}
	pAgent := &Principal{Kind: "agent", Role: "agent", TokenID: "t1"}
	pMember := &Principal{Kind: "user", Role: "member", Sub: "u2"}
	if !pAdmin.IsAdmin() || !pAdmin.IsAdminToken() || pAdmin.IsAgent() {
		t.Errorf("pAdmin 判定异常")
	}
	if !pAgent.IsAgent() || pAgent.IsAdmin() || pAgent.Actor().TokenID != "t1" {
		t.Errorf("pAgent 判定异常")
	}
	if pMember.IsAdmin() || pMember.IsAdminToken() || pMember.Actor().Sub != "u2" {
		t.Errorf("pMember 判定异常")
	}

	// Agent 凭据签发、脱敏列举、校验与吊销
	tokens := NewTokens(st)
	created, err := tokens.Generate("alpha", "demo", TokenCreateRequest{Name: "hermes", ExpiresIn: 3600})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if !strings.HasPrefix(created.Token, AgentTokenPrefix) {
		t.Fatalf("token 前缀不对: %q", created.Token)
	}

	// 落桶文件不得出现明文 token
	storedRaw, err := st.GetObject(TokensKey("alpha", "demo"))
	if err != nil {
		t.Fatalf("GetObject tokens: %v", err)
	}
	if strings.Contains(string(storedRaw), created.Token) {
		t.Error("落桶凭据文件不应包含明文 token")
	}

	views, err := tokens.List("alpha", "demo")
	if err != nil || len(views) != 1 || views[0].ID != created.ID || views[0].Name != "hermes" {
		t.Fatalf("List = %+v, err=%v", views, err)
	}

	vt, vp, vid, err := tokens.Verify(created.Token)
	if err != nil || vt != "alpha" || vp != "demo" || vid != created.ID {
		t.Fatalf("Verify = (%q,%q,%q,%v)", vt, vp, vid, err)
	}

	// 吊销后失效
	if err := tokens.Revoke("alpha", "demo", created.ID); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if _, _, _, err := tokens.Verify(created.Token); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("吊销后 Verify = %v, want ErrUnauthorized", err)
	}
}
