package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestServiceTokenSourceRequiresCredential(t *testing.T) {
	var nilSource *ServiceTokenSource
	if _, err := nilSource.Token(context.Background()); !errors.Is(err, ErrServiceCredentialMissing) {
		t.Fatalf("nil 令牌源应报 ErrServiceCredentialMissing，得到 %v", err)
	}
	if NewServiceTokenSource(ServiceCredential{TokenURL: "https://example.com/oauth/token"}) != nil {
		t.Fatal("凭据不齐时应返回 nil，下游调用视为未启用")
	}
}

func TestServiceTokenSourceCachesAndSendsForm(t *testing.T) {
	var calls int32
	var gotBasicUser, gotGrant, gotScope, gotAudience string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		if user, _, ok := r.BasicAuth(); ok {
			gotBasicUser = user
		}
		_ = r.ParseForm()
		gotGrant = r.Form.Get("grant_type")
		gotScope = r.Form.Get("scope")
		gotAudience = r.Form.Get("audience")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"tok-1","token_type":"Bearer","expires_in":900}`))
	}))
	defer srv.Close()

	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	source := NewServiceTokenSource(ServiceCredential{
		TokenURL:     srv.URL,
		ClientID:     "qtcloud-provider",
		ClientSecret: "s3cret",
		Audience:     "qtcloud-work",
		Scope:        "work:provider",
		Now:          func() time.Time { return now },
	})
	if source == nil {
		t.Fatal("凭据齐全时应构造令牌源")
	}

	if token, err := source.Token(context.Background()); err != nil || token != "tok-1" {
		t.Fatalf("首次换取 token=%q err=%v", token, err)
	}
	if gotBasicUser != "qtcloud-provider" || gotGrant != "client_credentials" || gotScope != "work:provider" || gotAudience != "qtcloud-work" {
		t.Fatalf("请求参数不符：user=%q grant=%q scope=%q audience=%q", gotBasicUser, gotGrant, gotScope, gotAudience)
	}

	// 缓存期内不再请求。
	now = now.Add(5 * time.Minute)
	if _, err := source.Token(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("缓存期内不应重复换取，实际请求 %d 次", got)
	}

	// 进入刷新余量（15 分钟 TTL，默认余量 60 秒）后重新换取。
	now = now.Add(9*time.Minute + 30*time.Second)
	if _, err := source.Token(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Fatalf("到期前应刷新，实际请求 %d 次", got)
	}

	if header, err := source.Authorization(context.Background()); err != nil || header != "Bearer tok-1" {
		t.Fatalf("Authorization 头 = %q err=%v", header, err)
	}
}

func TestServiceTokenSourceRejectsErrorResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"invalid_client","error_description":"bad secret"}`))
	}))
	defer srv.Close()

	source := NewServiceTokenSource(ServiceCredential{
		TokenURL:     srv.URL,
		ClientID:     "c",
		ClientSecret: "s",
		Audience:     "qtcloud-work",
		Scope:        "work:provider",
	})
	if _, err := source.Token(context.Background()); err == nil {
		t.Fatal("非 2xx 应返回错误")
	}
}

func TestServiceTokenSourceKeepsStaleTokenOnRefreshFailure(t *testing.T) {
	var fail int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if atomic.LoadInt32(&fail) == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"tok-old","expires_in":900}`))
	}))
	defer srv.Close()

	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	source := NewServiceTokenSource(ServiceCredential{
		TokenURL:     srv.URL,
		ClientID:     "c",
		ClientSecret: "s",
		Audience:     "qtcloud-work",
		Scope:        "work:provider",
		Now:          func() time.Time { return now },
	})
	if _, err := source.Token(context.Background()); err != nil {
		t.Fatal(err)
	}

	atomic.StoreInt32(&fail, 1)
	now = now.Add(14*time.Minute + 30*time.Second) // 已过刷新点，尚未到期
	token, err := source.Token(context.Background())
	if err != nil {
		t.Fatalf("刷新失败但旧 token 未到期时应继续可用，得到 %v", err)
	}
	if token != "tok-old" {
		t.Fatalf("应返回旧 token，得到 %q", token)
	}
}
