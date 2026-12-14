package config

import "testing"

// 开发态默认：file 驱动落本地 data 目录。
func TestLoadDefaults(t *testing.T) {
	t.Setenv("QTCLOUD_STORE_DRIVER", "")
	t.Setenv("QTCLOUD_STORE_PATH", "")
	t.Setenv("QTCLOUD_ADMIN_TOKEN", "")

	cfg := Load()
	if cfg.Addr != ":8080" {
		t.Errorf("Addr = %q", cfg.Addr)
	}
	if cfg.Store.Driver != "file" || cfg.Store.Path != "data" {
		t.Errorf("Store = %+v", cfg.Store)
	}
	// 没配口令时留空：写接口据此一律拒绝，不能默默给个默认口令。
	if cfg.AdminToken != "" {
		t.Errorf("AdminToken = %q, want 空", cfg.AdminToken)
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
	t.Setenv("QTCLOUD_STORE_DRIVER", "oss")
	t.Setenv("QTCLOUD_STORE_PATH", "demo-bucket")
	t.Setenv("QTCLOUD_OSS_ACCESS_KEY_ID", "ak")
	t.Setenv("QTCLOUD_OSS_ACCESS_KEY_SECRET", "sk")
	t.Setenv("QTCLOUD_ADMIN_TOKEN", "secret")

	cfg := Load()
	if cfg.Addr != ":9000" {
		t.Errorf("Addr = %q", cfg.Addr)
	}
	if cfg.Store.Driver != "oss" || cfg.Store.Path != "demo-bucket" ||
		cfg.Store.AccessKeyID != "ak" || cfg.Store.AccessKeySecret != "sk" {
		t.Errorf("Store = %+v", cfg.Store)
	}
	if cfg.AdminToken != "secret" {
		t.Errorf("AdminToken = %q", cfg.AdminToken)
	}
}
