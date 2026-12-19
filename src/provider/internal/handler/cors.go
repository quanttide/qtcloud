package handler

import "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"

// CORS 是跨域白名单：门户与三端客户端，其余来源不回写头，由浏览器拒绝。
var CORS = httpx.CORS{
	AllowedOrigins: []string{
		"https://cloud.quanttide.com",
		"https://lite.cloud.quanttide.com",
		"https://studio.cloud.quanttide.com",
	},
	AllowHeaders: []string{"Authorization", "Content-Type", "If-Match", "X-Qtcloud-Tenant"},
	Envelope:     httpx.Nested,
}
