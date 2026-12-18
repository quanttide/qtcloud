variable "region" {
  description = "阿里云地域"
  type        = string
  default     = "cn-hangzhou"
}

variable "project" {
  description = "项目名（资源命名前缀）"
  type        = string
  default     = "qtcloud"
}

variable "environment" {
  description = "环境：dev / prod"
  type        = string
  default     = "prod"
}

# ---- provider（FC 容器函数）----

variable "image" {
  description = "provider 的 FC 容器镜像（ACR 地址）。由 deploy-provider.yml 注入"
  type        = string
  default     = ""
}

variable "oss_data_bucket" {
  description = "provider 运行时持久化桶（私有，QTCLOUD_STORE_PATH）；命名规范 <应用>-provider"
  type        = string
  default     = "qtcloud-provider"
}

variable "work_base_url" {
  description = "qtcloud-work provider 基址（QTCLOUD_WORK_BASE_URL），为空时不启用工作区能力"
  type        = string
  default     = "https://api.quanttide.com/qtcloud-work"
}

variable "work_token" {
  description = "qtcloud-work provider 工作区接口令牌（QTCLOUD_WORK_TOKEN）"
  type        = string
  sensitive   = true
  default     = ""
}

variable "oss_endpoint" {
  description = "阿里云 OSS Endpoint（provider 运行时 QTCLOUD_OSS_ENDPOINT）"
  type        = string
  default     = "oss-cn-hangzhou.aliyuncs.com"
}

variable "oss_access_key_id" {
  description = "provider 运行时访问 OSS 的 AccessKey ID（会明文落入 tfstate）"
  type        = string
  sensitive   = true
  default     = ""
}

variable "oss_access_key_secret" {
  description = "provider 运行时访问 OSS 的 AccessKey Secret（会明文落入 tfstate）"
  type        = string
  sensitive   = true
  default     = ""
}

variable "auth_public_key" {
  description = "身份云 RS256 JWT 验签公钥（base64(PEM)，对应 qtcloud-auth 的 JWT_PRIVATE_KEY）"
  type        = string
  default     = "LS0tLS1CRUdJTiBQVUJMSUMgS0VZLS0tLS0KTUlJQklqQU5CZ2txaGtpRzl3MEJBUUVGQUFPQ0FROEFNSUlCQ2dLQ0FRRUFuYlk5MWNDdzVtd05KMFZINnErZgpVdjFocEIyZzUwczZHVGJyM1pkYTdES3dkdFhrcUlTUCt2bll2SGJwYU5kUFdvUVR2UjZXOHVYQVZ4VjhuMEVPCnhTMUt3TGVTN2xKRHZ6MitVR3VDYXRVbC81OCtGUnFPS2tITFFGcWtzM0xaUW1YMlg0dUFsMDM0djAxMVBrWEgKVFlxNHlVMTRqYnhWdnpzbDhjaGpKemRNYlgyRGVnN3U4VDBNdm5naFhmWWMvMnJkUTV5SjBMUUlwb3o1VjlEawpnMHNwcWtMMnRxZ2FwNHFBRU93YW5QeGxXS3JSTkhZQ3VSNUVZNFNGVS9ScjgwRkVkWmFJMVUvTzAvVURVdmYvClJ5VGFjeGpQUTdackN5Z25aWTk3Z0drbUR6eEFOWjMzT0w1KzhhRGw4V1Bha0Rza0xLYkNjVytKMEZkeUU1NjAKQlFJREFRQUIKLS0tLS1FTkQgUFVCTElDIEtFWS0tLS0tCg=="
}

variable "auth_base_url" {
  description = "身份云基址（QTCLOUD_AUTH_BASE_URL），provider 用它校验 PAT（GET {base}/userinfo）；为空时不接受 PAT"
  type        = string
  default     = "https://api.quanttide.com/qtcloud-auth"
}

variable "fc_memory" {
  description = "FC 函数内存（MB）"
  type        = number
  default     = 512
}

variable "fc_timeout" {
  description = "FC 函数超时（秒）；Agent 创建与 SSE 对话需要更长窗口"
  type        = number
  default     = 300
}

variable "pi_base_url" {
  description = "qtcloud-pi 服务私网基址（QTCLOUD_PI_BASE_URL），为空时 provider 不启用 Agent 能力"
  type        = string
  default     = ""
}

variable "pi_traffic_token" {
  description = "qtcloud-pi 沙箱流量令牌（QTCLOUD_PI_TRAFFIC_TOKEN）；会进入 tfstate，按密钥管理"
  type        = string
  sensitive   = true
  default     = ""
}
