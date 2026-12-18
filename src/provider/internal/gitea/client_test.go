package gitea

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewClientRequiresBaseURLAndToken(t *testing.T) {
	if c := NewClient(Config{BaseURL: "https://gitea.example.com"}); c != nil {
		t.Fatal("缺少 token 时应返回 nil")
	}
	if c := NewClient(Config{Token: "pat"}); c != nil {
		t.Fatal("缺少 base url 时应返回 nil")
	}
}

func TestClientVersionAndCurrentUser(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "token machine-pat" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/version":
			_, _ = w.Write([]byte(`{"version":"28.5.0"}`))
		case "/api/v1/user":
			_, _ = w.Write([]byte(`{"login":"qtcloud","email":"qtcloud@example.com"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewClient(Config{BaseURL: srv.URL + "/", Token: "machine-pat"})
	if c == nil {
		t.Fatal("NewClient 返回 nil")
	}
	version, err := c.Version(context.Background())
	if err != nil {
		t.Fatalf("Version: %v", err)
	}
	if version != "28.5.0" {
		t.Fatalf("version = %q", version)
	}
	user, err := c.CurrentUser(context.Background())
	if err != nil {
		t.Fatalf("CurrentUser: %v", err)
	}
	if user.Login != "qtcloud" {
		t.Fatalf("login = %q", user.Login)
	}
}

func TestClientError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("invalid token"))
	}))
	defer srv.Close()

	c := NewClient(Config{BaseURL: srv.URL, Token: "bad"})
	_, err := c.Version(context.Background())
	if err == nil {
		t.Fatal("期望错误")
	}
	var giteaErr *Error
	if !errors.As(err, &giteaErr) || giteaErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("err = %v", err)
	}
}
