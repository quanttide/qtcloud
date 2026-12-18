package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-provider/internal/gitea"
)

func TestGiteaHealthEndpoint(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "token machine-pat" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/version":
			_, _ = w.Write([]byte(`{"version":"28.5.0"}`))
		case "/api/v1/user":
			_, _ = w.Write([]byte(`{"login":"qtcloud"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer upstream.Close()

	authenticator := NewAuth("admin-secret", nil, nil, nil)
	client := gitea.NewClient(gitea.Config{BaseURL: upstream.URL, Token: "machine-pat"})
	mux := http.NewServeMux()
	NewGitea(authenticator, client).Register(mux)

	do := func(token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/gitea/health", nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	if rec := do(""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("无凭据 = %d %s", rec.Code, rec.Body.String())
	}
	if rec := do("admin-secret"); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), `"version":"28.5.0"`) ||
		!strings.Contains(rec.Body.String(), `"user":"qtcloud"`) {
		t.Fatalf("Gitea health = %d %s", rec.Code, rec.Body.String())
	}
}

func TestGiteaHealthNotConfigured(t *testing.T) {
	authenticator := NewAuth("admin-secret", nil, nil, nil)
	mux := http.NewServeMux()
	NewGitea(authenticator, nil).Register(mux)

	req := httptest.NewRequest(http.MethodGet, "/gitea/health", nil)
	req.Header.Set("Authorization", "Bearer admin-secret")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "service_unavailable") {
		t.Fatalf("未配置 = %d %s", rec.Code, rec.Body.String())
	}
}
