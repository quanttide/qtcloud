package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-provider/internal/auth"
	"github.com/quanttide/qtcloud-provider/internal/pi"
	"github.com/quanttide/qtcloud-provider/internal/store"
)

// TestPATAuthOnChat 验证 PAT（qtpat_*）经身份云 /userinfo 认人后可访问租户级接口。
func TestPATAuthOnChat(t *testing.T) {
	authSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/userinfo" {
			http.NotFound(w, r)
			return
		}
		switch r.Header.Get("Authorization") {
		case "Bearer qtpat_good":
			_, _ = w.Write([]byte(`{"sub":"u1","username":"alice"}`))
		case "Bearer qtpat_expired":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"token_expired"}`))
		default:
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid_token"}`))
		}
	}))
	defer authSrv.Close()

	piServer, _, _, _, _ := newChatTestEnv(t)
	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.PutObject("tenants/demo.json", []byte(`{"members":[{"sub":"u1","role":"admin"}]}`)); err != nil {
		t.Fatalf("seed tenant: %v", err)
	}

	tenants := auth.NewTenants(st)
	tokens := auth.NewTokens(st)
	audit := auth.NewAuditLogger(st)
	authenticator := NewAuth(testAdminToken, nil, auth.NewPATVerifier(authSrv.URL, nil), tenants, tokens)
	mux := http.NewServeMux()
	piClient := pi.NewClient(pi.Config{BaseURL: piServer.URL, RequestTimeout: 5 * time.Second})
	NewChat(st, authenticator, audit, piClient, nil).Register(mux)

	h := map[string]string{"X-Qtcloud-Tenant": "demo"}
	if rec := serveWith(t, mux, http.MethodPost, "/chat", "qtpat_good", h, ""); rec.Code != http.StatusCreated {
		t.Fatalf("PAT 创建对话 = %d, body=%s", rec.Code, rec.Body.String())
	}
	if rec := serveWith(t, mux, http.MethodGet, "/chat", "qtpat_good", nil, ""); rec.Code != http.StatusOK {
		t.Fatalf("PAT 不带租户头（单租户自动解析）= %d, body=%s", rec.Code, rec.Body.String())
	}
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/chat", "qtpat_bad", h, ""), http.StatusUnauthorized, "unauthorized")
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/chat", "qtpat_expired", h, ""), http.StatusUnauthorized, "token_expired")
	assertErrorCode(t, serveWith(t, mux, http.MethodPost, "/chat", "qtpat_good", map[string]string{"X-Qtcloud-Tenant": "other"}, ""), http.StatusForbidden, "forbidden")
}
