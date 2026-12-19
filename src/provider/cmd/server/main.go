package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/quanttide/qtcloud-provider/internal/auth"
	"github.com/quanttide/qtcloud-provider/internal/config"
	"github.com/quanttide/qtcloud-provider/internal/handler"
	"github.com/quanttide/qtcloud-provider/internal/workprovider"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/server"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
	_ "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage/oss"
)

func main() {
	cfg := config.Load()

	st, err := storage.New(cfg.Storage)
	if err != nil {
		log.Fatalf("storage: %v", err)
	}
	defer st.Close()

	app, err := buildRouter(cfg, st)
	if err != nil {
		log.Fatalf("router: %v", err)
	}
	log.Printf("qtcloud-provider starting on %s (storage driver=%s path=%s)",
		cfg.Addr, cfg.Storage.Driver, cfg.Storage.Path)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.Run(ctx, cfg.Addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// buildRouter 组装路由：健康检查、租户、应用入口读写、结构清单与对话。
func buildRouter(cfg *config.Config, st storage.Storage) (*server.App, error) {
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
	audit := auth.NewAuditLogger(st)
	pats := auth.NewPATVerifier(cfg.AuthBaseURL, nil)
	authenticator := handler.NewAuth(cfg.AdminToken, verifier, pats, tenants)

	var workTokenSource workprovider.TokenSource
	if src := auth.NewServiceTokenSource(auth.ServiceCredential{
		TokenURL:     cfg.AuthTokenURL,
		ClientID:     cfg.WorkClientID,
		ClientSecret: cfg.WorkClientSecret,
		Audience:     cfg.WorkAudience,
		Scope:        cfg.WorkScope,
	}); src != nil {
		workTokenSource = src
	}
	workClient := workprovider.NewClient(workprovider.Config{
		BaseURL:     cfg.WorkBaseURL,
		Token:       cfg.WorkToken,
		TokenSource: workTokenSource,
	})

	app := server.New()
	app.Healthz(func() map[string]any {
		return map[string]any{"status": "ok", "driver": cfg.Storage.Driver}
	})
	app.Mount(
		handler.NewTenants(authenticator),
		handler.NewApps(st, authenticator),
		handler.NewMetadata(st, cfg.BucketName(), authenticator, audit),
		handler.NewChat(st, authenticator, audit, workClient),
	)
	app.Use(handler.CORS.Middleware)
	return app, nil
}
