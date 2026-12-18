// Package config 提供集中化环境变量配置。
package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-provider/internal/store"
)

// Config 是服务端全部配置。
type Config struct {
	Addr              string        // 监听地址，默认 ":8080"
	AdminToken        string        // 平台级管理口令（QTCLOUD_ADMIN_TOKEN），未配时管理口令鉴权一律 401
	AuthPublicKeyPath string        // 身份云 RSA 公钥 PEM 文件路径（QTCLOUD_AUTH_PUBLIC_KEY_PATH）
	AuthPublicKey     string        // 身份云 RSA 公钥 PEM 内容（QTCLOUD_AUTH_PUBLIC_KEY）
	AuthJWKSURL       string        // 身份云 JWKS 地址（QTCLOUD_AUTH_JWKS_URL）
	AuthIssuer        string        // 可选 JWT iss 校验（QTCLOUD_AUTH_ISSUER）
	AuthAudience      string        // 可选 JWT aud 校验（QTCLOUD_AUTH_AUDIENCE）
	AuthBaseURL       string        // 身份云基址（QTCLOUD_AUTH_BASE_URL），用于 PAT 校验；为空时不接受 PAT
	PiBaseURL         string        // qtcloud-pi 服务基址（QTCLOUD_PI_BASE_URL），为空时不启用 Agent 能力
	PiTrafficToken    string        // qtcloud-pi 沙箱流量令牌（QTCLOUD_PI_TRAFFIC_TOKEN，可选）
	PiCreateTimeout   time.Duration // 创建 Agent 超时（QTCLOUD_PI_CREATE_TIMEOUT_SECONDS，默认 120s）
	PiRequestTimeout  time.Duration // 普通 Pi 请求超时（QTCLOUD_PI_REQUEST_TIMEOUT_SECONDS，默认 30s）
	WorkBaseURL       string        // qtcloud-work provider 基址（QTCLOUD_WORK_BASE_URL），为空时不启用工作区能力
	WorkToken         string        // qtcloud-work provider 令牌（QTCLOUD_WORK_TOKEN），请求时放在 X-Qtcloud-Work-Token 头
	Store             store.Config  // 持久层：file 驱动本地目录，oss 驱动对象存储
}

// Load 从环境变量加载配置，缺失时使用默认值（开发态：本地 file 驱动）。
func Load() *Config {
	driver := getEnv("QTCLOUD_STORE_DRIVER", "file")
	return &Config{
		Addr:              getEnv("LISTEN_ADDR", ":8080"),
		AdminToken:        getEnv("QTCLOUD_ADMIN_TOKEN", ""),
		AuthPublicKeyPath: getEnv("QTCLOUD_AUTH_PUBLIC_KEY_PATH", ""),
		AuthPublicKey:     getEnv("QTCLOUD_AUTH_PUBLIC_KEY", ""),
		AuthJWKSURL:       getEnv("QTCLOUD_AUTH_JWKS_URL", ""),
		AuthIssuer:        getEnv("QTCLOUD_AUTH_ISSUER", ""),
		AuthAudience:      getEnv("QTCLOUD_AUTH_AUDIENCE", ""),
		AuthBaseURL:       strings.TrimRight(getEnv("QTCLOUD_AUTH_BASE_URL", ""), "/"),
		PiBaseURL:         strings.TrimRight(getEnv("QTCLOUD_PI_BASE_URL", ""), "/"),
		PiTrafficToken:    getEnv("QTCLOUD_PI_TRAFFIC_TOKEN", ""),
		PiCreateTimeout:   getEnvDuration("QTCLOUD_PI_CREATE_TIMEOUT_SECONDS", 120*time.Second),
		PiRequestTimeout:  getEnvDuration("QTCLOUD_PI_REQUEST_TIMEOUT_SECONDS", 30*time.Second),
		WorkBaseURL:       strings.TrimRight(getEnv("QTCLOUD_WORK_BASE_URL", ""), "/"),
		WorkToken:         getEnv("QTCLOUD_WORK_TOKEN", ""),
		Store: store.Config{
			Driver:          driver,
			Path:            getEnv("QTCLOUD_STORE_PATH", defaultStorePath(driver)),
			Endpoint:        getEnv("QTCLOUD_OSS_ENDPOINT", "oss-cn-hangzhou.aliyuncs.com"),
			AccessKeyID:     getEnv("QTCLOUD_OSS_ACCESS_KEY_ID", ""),
			AccessKeySecret: getEnv("QTCLOUD_OSS_ACCESS_KEY_SECRET", ""),
		},
	}
}

// BucketName 回当前桶名：oss 驱动下 Store.Path 就是桶名，file 驱动没有桶名（回空串）。
// 结构清单里的 bucket 字段拿它校验——清单写的是哪个桶，就得是当前这个。
func (c *Config) BucketName() string {
	if strings.EqualFold(c.Store.Driver, "oss") {
		return c.Store.Path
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

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	seconds, err := strconv.Atoi(v)
	if err != nil || seconds <= 0 {
		return fallback
	}
	return time.Duration(seconds) * time.Second
}
