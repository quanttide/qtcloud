package main

import (
	"log"
	"net/http"

	"github.com/quanttide/qtcloud-provider/internal/auth"
	"github.com/quanttide/qtcloud-provider/internal/config"
	"github.com/quanttide/qtcloud-provider/internal/gitea"
	"github.com/quanttide/qtcloud-provider/internal/handler"
	"github.com/quanttide/qtcloud-provider/internal/pi"
	"github.com/quanttide/qtcloud-provider/internal/store"
)

func main() {
	cfg := config.Load()

	st, err := store.New(cfg.Store)
	if err != nil {
		log.Fatalf("store: %v", err)
	}
	defer st.Close()

	mux, err := buildRouter(cfg, st)
	if err != nil {
		log.Fatalf("router: %v", err)
	}
	log.Printf("qtcloud-provider starting on %s (store driver=%s path=%s)",
		cfg.Addr, cfg.Store.Driver, cfg.Store.Path)
	if err := http.ListenAndServe(cfg.Addr, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// buildRouter 组装路由：健康检查、产品入口读写、结构清单 v2.0、租户/项目/类别/资源与项目级 agent 凭据。
func buildRouter(cfg *config.Config, st store.Store) (*http.ServeMux, error) {
	verifier, err := auth.NewVerifier(auth.JWTConfig{
		PublicKeyPath: cfg.AuthPublicKeyPath,
		PublicKeyPEM:  cfg.AuthPublicKey,
		JWKSURL:       cfg.AuthJWKSURL,
		Issuer:        cfg.AuthIssuer,
		Audience:      cfg.AuthAudience,
	})
	if err != nil {
		return nil, err
	}

	tenants := auth.NewTenants(st)
	tokens := auth.NewTokens(st)
	audit := auth.NewAuditLogger(st)
	authenticator := handler.NewAuth(cfg.AdminToken, verifier, tenants, tokens)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","driver":"` + cfg.Store.Driver + `"}` + "\n"))
	})

	piClient := pi.NewClient(pi.Config{
		BaseURL:        cfg.PiBaseURL,
		TrafficToken:   cfg.PiTrafficToken,
		CreateTimeout:  cfg.PiCreateTimeout,
		RequestTimeout: cfg.PiRequestTimeout,
	})
	giteaClient := gitea.NewClient(gitea.Config{
		BaseURL: cfg.GiteaBaseURL,
		Token:   cfg.GiteaToken,
	})

	handler.NewProducts(st, authenticator).Register(mux)
	handler.NewMetadata(st, cfg.BucketName(), authenticator, audit).Register(mux)
	handler.NewProjects(st, authenticator, audit).Register(mux)
	handler.NewAgents(st, authenticator, audit, piClient).Register(mux)
	handler.NewChat(st, authenticator, audit, piClient).Register(mux)
	handler.NewGitea(authenticator, giteaClient).Register(mux)

	return mux, nil
}
