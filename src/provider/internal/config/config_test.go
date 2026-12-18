package config

import "testing"

// 开发态默认：file 驱动落本地 data 目录。
func TestLoadDefaults(t *testing.T) {
	t.Setenv("QTCLOUD_STORE_DRIVER", "")
	t.Setenv("QTCLOUD_STORE_PATH", "")
	t.Setenv("QTCLOUD_ADMIN_TOKEN", "")
	t.Setenv("QTCLOUD_AUTH_PUBLIC_KEY_PATH", "")
	t.Setenv("QTCLOUD_AUTH_PUBLIC_KEY", "")
	t.Setenv("QTCLOUD_AUTH_JWKS_URL", "")
	t.Setenv("QTCLOUD_AUTH_ISSUER", "")
	t.Setenv("QTCLOUD_AUTH_AUDIENCE", "")
	t.Setenv("QTCLOUD_GITEA_BASE_URL", "")
	t.Setenv("QTCLOUD_GITEA_TOKEN", "")

	cfg := Load()
	if cfg.Addr != ":8080" {
		t.Errorf("Addr = %q", cfg.Addr)
	}
	if cfg.AdminToken != "" || cfg.AuthPublicKeyPath != "" || cfg.AuthJWKSURL != "" {
		t.Errorf("Auth defaults = %+v", cfg)
	}
	if cfg.GiteaBaseURL != "" || cfg.GiteaToken != "" {
		t.Errorf("Gitea defaults = %+v", cfg)
	}
	if cfg.Store.Driver != "file" || cfg.Store.Path != "data" {
		t.Errorf("Store = %+v", cfg.Store)
	}
}

// oss 驱动不给默认桶名：桶名猜不出来，缺了要在启动时报错，不能写进一个叫 data 的桶。
func TestLoadOSSWithoutBucket(t *testing.T) {
	t.Setenv("QTCLOUD_STORE_DRIVER", "oss")
	t.Setenv("QTCLOUD_STORE_PATH", "")

	cfg := Load()
	if cfg.Store.Path != "" {
		t.Errorf("oss 驱动缺桶名时 Path 应为空，得到 %q", cfg.Store.Path)
	}
}

// 环境变量覆盖默认值。
func TestLoadOverrides(t *testing.T) {
	t.Setenv("LISTEN_ADDR", ":9000")
	t.Setenv("QTCLOUD_ADMIN_TOKEN", "secret-admin")
	t.Setenv("QTCLOUD_AUTH_PUBLIC_KEY_PATH", "/tmp/pub.pem")
	t.Setenv("QTCLOUD_AUTH_JWKS_URL", "https://auth.example.com/.well-known/jwks.json")
	t.Setenv("QTCLOUD_AUTH_ISSUER", "https://auth.example.com")
	t.Setenv("QTCLOUD_AUTH_AUDIENCE", "qtcloud")
	t.Setenv("QTCLOUD_STORE_DRIVER", "oss")
	t.Setenv("QTCLOUD_STORE_PATH", "demo-bucket")
	t.Setenv("QTCLOUD_OSS_ACCESS_KEY_ID", "ak")
	t.Setenv("QTCLOUD_OSS_ACCESS_KEY_SECRET", "sk")
	t.Setenv("QTCLOUD_GITEA_BASE_URL", "https://gitea.example.com/")
	t.Setenv("QTCLOUD_GITEA_TOKEN", "machine-pat")

	cfg := Load()
	if cfg.Addr != ":9000" {
		t.Errorf("Addr = %q", cfg.Addr)
	}
	if cfg.AdminToken != "secret-admin" || cfg.AuthPublicKeyPath != "/tmp/pub.pem" ||
		cfg.AuthJWKSURL != "https://auth.example.com/.well-known/jwks.json" ||
		cfg.AuthIssuer != "https://auth.example.com" || cfg.AuthAudience != "qtcloud" {
		t.Errorf("Auth overrides = %+v", cfg)
	}
	if cfg.Store.Driver != "oss" || cfg.Store.Path != "demo-bucket" ||
		cfg.Store.AccessKeyID != "ak" || cfg.Store.AccessKeySecret != "sk" {
		t.Errorf("Store = %+v", cfg.Store)
	}
	if cfg.BucketName() != "demo-bucket" {
		t.Errorf("BucketName = %q, want demo-bucket", cfg.BucketName())
	}
	if cfg.GiteaBaseURL != "https://gitea.example.com" || cfg.GiteaToken != "machine-pat" {
		t.Errorf("Gitea overrides = %q %q", cfg.GiteaBaseURL, cfg.GiteaToken)
	}
}
