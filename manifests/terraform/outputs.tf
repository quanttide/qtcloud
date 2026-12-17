output "studio_bucket" {
  description = "studio 客户端发布分发桶（部署产物见 .github/workflows/deploy-studio.yml）"
  value       = module.static_sites["studio"].bucket
}

output "provider_bucket" {
  description = "provider 的持久化桶（store 驱动 oss 的桶名）"
  value       = alicloud_oss_bucket.provider.bucket
}

output "fc_http_url" {
  description = "provider 的 FC HTTP 触发器公网地址（系统级 API 网关接入前的直连入口）"
  value       = try(alicloud_fcv3_trigger.http.http_trigger[0].url_internet, "尚未创建")
}
