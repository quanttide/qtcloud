package auth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPATVerifierVerify(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/userinfo" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer qtpat_good" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"token_revoked","error_description":"令牌已撤销"}`))
			return
		}
		_, _ = w.Write([]byte(`{"sub":"user-1","username":"alice"}`))
	}))
	defer srv.Close()

	v := NewPATVerifier(srv.URL+"/", nil)
	if v == nil {
		t.Fatal("NewPATVerifier 返回 nil")
	}
	claims, err := v.Verify(t.Context(), "qtpat_good")
	if err != nil {
		t.Fatalf("Verify good: %v", err)
	}
	if claims.Sub != "user-1" {
		t.Errorf("Sub = %q, want user-1", claims.Sub)
	}
	if _, err := v.Verify(t.Context(), "qtpat_revoked"); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("Verify revoked = %v, want ErrUnauthorized", err)
	}
}

func TestPATVerifierErrors(t *testing.T) {
	expired := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"token_expired","error_description":"令牌已过期"}`))
	}))
	defer expired.Close()
	if _, err := NewPATVerifier(expired.URL, nil).Verify(t.Context(), "qtpat_x"); !errors.Is(err, ErrTokenExpired) {
		t.Errorf("expired = %v, want ErrTokenExpired", err)
	}

	missingSub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"username":"alice"}`))
	}))
	defer missingSub.Close()
	if _, err := NewPATVerifier(missingSub.URL, nil).Verify(t.Context(), "qtpat_x"); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("missing sub = %v, want ErrUnauthorized", err)
	}

	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer broken.Close()
	if _, err := NewPATVerifier(broken.URL, nil).Verify(t.Context(), "qtpat_x"); !errors.Is(err, ErrUpstreamUnavailable) {
		t.Errorf("upstream 500 = %v, want ErrUpstreamUnavailable", err)
	}

	if v := NewPATVerifier("  ", nil); v != nil {
		t.Errorf("空基址应返回 nil")
	}
}
