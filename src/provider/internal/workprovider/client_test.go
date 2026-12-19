package workprovider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

type staticToken string

func (s staticToken) Token(context.Context) (string, error) { return string(s), nil }

func TestClientUsesServiceTokenByDefault(t *testing.T) {
	var gotAuth, gotLegacy string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotLegacy = r.Header.Get("X-Qtcloud-Work-Token")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"changes":[]}`))
	}))
	defer srv.Close()

	client := NewClient(Config{BaseURL: srv.URL, Token: "legacy-token", TokenSource: staticToken("svc-jwt")})
	if _, err := client.WorkspaceChanges(context.Background(), "s1", "pi"); err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer svc-jwt" {
		t.Fatalf("Authorization = %q，期望 Bearer svc-jwt", gotAuth)
	}
	if gotLegacy != "" {
		t.Fatalf("配置服务账号后不应再发旧令牌头，得到 %q", gotLegacy)
	}
}

func TestClientFallsBackToLegacyToken(t *testing.T) {
	var gotAuth, gotLegacy string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotLegacy = r.Header.Get("X-Qtcloud-Work-Token")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"changes":[]}`))
	}))
	defer srv.Close()

	client := NewClient(Config{BaseURL: srv.URL, Token: "legacy-token"})
	if _, err := client.WorkspaceChanges(context.Background(), "s1", "pi"); err != nil {
		t.Fatal(err)
	}
	if gotAuth != "" {
		t.Fatalf("未配置服务账号时不应发 Authorization，得到 %q", gotAuth)
	}
	if gotLegacy != "legacy-token" {
		t.Fatalf("X-Qtcloud-Work-Token = %q，期望 legacy-token", gotLegacy)
	}
}
