# ============================================================
# provider（qtcloud 门户服务端）—— 阿里云 FC 3.0 容器部署
#
# 镜像由 .github/workflows/deploy-provider.yml 构建推送，函数本身由该 workflow
# 的 terraform apply 创建（-target 只带 provider 相关资源，不碰站点/CDN 桶）。
#
# 运行时数据全在对象存储（store 驱动 oss，桶 <应用>-provider）：
# 门户内容与工作区记录不进镜像、不进二进制，改数据不发版、不重启。
#
# 环境变量：本应用用 LISTEN_ADDR 与 QTCLOUD_STORE_* / QTCLOUD_OSS_*（见 src/provider/README.md）。
# ============================================================

# provider 的持久化桶（私有）：只存 qtcloud 自己的数据（metadata、apps/products、
# projects 元数据、tenants、agents、audit、chat）。项目资源正文属于 qtcloud-work 的
# workspace，不落此桶，由 provider 经 qtcloud-work 工作区 API 读写。
resource "alicloud_oss_bucket" "provider" {
  bucket = var.oss_data_bucket

  tags = {
    project     = var.project
    environment = var.environment
  }
}

# 私有 ACL：provider 数据不出桶，只有函数实例与运维凭据可读
resource "alicloud_oss_bucket_acl" "provider" {
  bucket = alicloud_oss_bucket.provider.bucket
  acl    = "private"
}

# 系统级 VPC 与安全组由 quanttide-platform 管理；Provider 挂到同一 VPC 才能访问
# qtcloud-pi 的 Agent Sandbox PrivateLink 终端节点。
data "terraform_remote_state" "platform" {
  backend = "oss"

  config = {
    bucket = "quanttide-terraform-state"
    key    = "quanttide-platform/terraform.tfstate"
    region = var.region
  }
}

# FC 3.0 函数、默认角色与 HTTP 触发器由 aliyun-fc-service 模块管理。
module "provider" {
  source = "git::https://github.com/quanttide/quanttide-terraform-toolkit.git//modules/aliyun-fc-service?ref=aliyun-fc-service/v0.2.1"

  name        = local.app_name_prefix
  description = "qtcloud 门户服务端（内容与工作区记录的存取与下发，数据落 OSS）"
  image       = var.image
  port        = 8080
  cpu         = 0.5
  memory_size = var.fc_memory
  timeout     = var.fc_timeout
  region      = var.region
  project     = var.project
  environment = var.environment

  vpc_id            = data.terraform_remote_state.platform.outputs.vpc_id
  vswitch_ids       = [data.terraform_remote_state.platform.outputs.vswitch_id]
  security_group_id = data.terraform_remote_state.platform.outputs.security_group_id

  environment_variables = {
    LISTEN_ADDR                   = ":8080"
    QTCLOUD_STORE_DRIVER          = "oss"
    QTCLOUD_STORE_PATH            = alicloud_oss_bucket.provider.bucket
    QTCLOUD_OSS_ENDPOINT          = var.oss_endpoint
    QTCLOUD_OSS_ACCESS_KEY_ID     = var.oss_access_key_id
    QTCLOUD_OSS_ACCESS_KEY_SECRET = var.oss_access_key_secret
    QTCLOUD_AUTH_PUBLIC_KEY       = var.auth_public_key
    QTCLOUD_AUTH_BASE_URL         = var.auth_base_url
    QTCLOUD_PI_BASE_URL           = var.pi_base_url
    QTCLOUD_PI_TRAFFIC_TOKEN      = var.pi_traffic_token
    QTCLOUD_WORK_BASE_URL         = var.work_base_url
    QTCLOUD_WORK_TOKEN            = var.work_token
  }
}
