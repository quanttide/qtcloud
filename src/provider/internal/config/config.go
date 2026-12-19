// Package config 提供集中化环境变量配置。
package config

import (
	"strings"

	qtconfig "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/config"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

// Config 是服务端全部配置。
type Config struct {
	Addr              string         // 监听地址，默认 ":8080"
	AdminToken        string         // 平台级管理口令（QTCLOUD_ADMIN_TOKEN），未配时管理口令鉴权一律 401
	AuthPublicKeyPath string         // 身份云 RSA 公钥 PEM 文件路径（QTCLOUD_AUTH_PUBLIC_KEY_PATH）
	AuthPublicKey     string         // 身份云 RSA 公钥 PEM 内容（QTCLOUD_AUTH_PUBLIC_KEY）
	AuthJWKSURL       string         // 身份云 JWKS 地址（QTCLOUD_AUTH_JWKS_URL）
	AuthIssuer        string         // 可选 JWT iss 校验（QTCLOUD_AUTH_ISSUER）
	AuthAudience      string         // 可选 JWT aud 校验（QTCLOUD_AUTH_AUDIENCE）
	AuthBaseURL       string         // 身份云基址（QTCLOUD_AUTH_BASE_URL），用于 PAT 校验；为空时不接受 PAT
	AuthTokenURL      string         // 身份云令牌端点（QTCLOUD_AUTH_TOKEN_URL），用于服务账号 client_credentials
	WorkBaseURL       string         // qtcloud-work provider 基址（QTCLOUD_WORK_BASE_URL），为空时不启用对话能力
	WorkToken         string         // qtcloud-work 旧的静态共享密钥（QTCLOUD_WORK_TOKEN），仅过渡使用，已弃用
	WorkClientID      string         // qtcloud-work 服务账号 client_id（QTCLOUD_WORK_CLIENT_ID）
	WorkClientSecret  string         // qtcloud-work 服务账号 client_secret（QTCLOUD_WORK_CLIENT_SECRET）
	WorkAudience      string         // qtcloud-work 服务令牌 audience（QTCLOUD_WORK_AUDIENCE）
	WorkScope         string         // qtcloud-work 服务令牌 scope（QTCLOUD_WORK_SCOPE）
	Storage           storage.Config // 持久层：file 驱动本地目录，oss 驱动对象存储
}

// Load 从环境变量加载配置，缺失时使用默认值（开发态：本地 file 驱动）。
func Load() *Config {
	env := qtconfig.OS()
	driver := env.String("QTCLOUD_STORE_DRIVER", "file")
	return &Config{
		Addr:              env.String("LISTEN_ADDR", ":8080"),
		AdminToken:        env.String("QTCLOUD_ADMIN_TOKEN", ""),
		AuthPublicKeyPath: env.String("QTCLOUD_AUTH_PUBLIC_KEY_PATH", ""),
		AuthPublicKey:     env.String("QTCLOUD_AUTH_PUBLIC_KEY", ""),
		AuthJWKSURL:       env.String("QTCLOUD_AUTH_JWKS_URL", ""),
		AuthIssuer:        env.String("QTCLOUD_AUTH_ISSUER", ""),
		AuthAudience:      env.String("QTCLOUD_AUTH_AUDIENCE", ""),
		AuthBaseURL:       env.BaseURL("QTCLOUD_AUTH_BASE_URL", ""),
		AuthTokenURL:      env.String("QTCLOUD_AUTH_TOKEN_URL", "https://api.quanttide.com/qtcloud-auth/oauth/token"),
		WorkBaseURL:       env.BaseURL("QTCLOUD_WORK_BASE_URL", ""),
		WorkToken:         env.String("QTCLOUD_WORK_TOKEN", ""),
		WorkClientID:      env.String("QTCLOUD_WORK_CLIENT_ID", ""),
		WorkClientSecret:  env.String("QTCLOUD_WORK_CLIENT_SECRET", ""),
		WorkAudience:      env.String("QTCLOUD_WORK_AUDIENCE", "qtcloud-work"),
		WorkScope:         env.String("QTCLOUD_WORK_SCOPE", "work:provider"),
		Storage: storage.Config{
			Driver:          driver,
			Path:            env.String("QTCLOUD_STORE_PATH", defaultStorePath(driver)),
			Endpoint:        env.String("QTCLOUD_OSS_ENDPOINT", "oss-cn-hangzhou.aliyuncs.com"),
			AccessKeyID:     env.String("QTCLOUD_OSS_ACCESS_KEY_ID", ""),
			AccessKeySecret: env.String("QTCLOUD_OSS_ACCESS_KEY_SECRET", ""),
		},
	}
}

// BucketName 回当前桶名：oss 驱动下 Store.Path 就是桶名，file 驱动没有桶名（回空串）。
// 结构清单里的 bucket 字段拿它校验——清单写的是哪个桶，就得是当前这个。
func (c *Config) BucketName() string {
	if strings.EqualFold(c.Storage.Driver, "oss") {
		return c.Storage.Path
	}
	return ""
}

// defaultStorePath 按驱动给路径默认值：file 驱动默认本地 data 目录，
// oss 驱动不给默认桶名——桶名猜不出来，缺了就该当场报错而不是写进某个叫 data 的桶。
func defaultStorePath(driver string) string {
	if driver == "oss" {
		return ""
	}
	return "data"
}
