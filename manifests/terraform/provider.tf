# ============================================================
# provider（qtcloud 门户服务端）—— 阿里云 FC 3.0 容器部署
#
# 镜像由 .github/workflows/deploy-provider.yml 构建推送，函数本身由该 workflow
# 的 terraform apply 创建（-target 只带本文件里的资源，不碰站点/CDN 桶）。
#
# 运行时数据全在对象存储（store 驱动 oss，桶 <应用>-provider）：
# 门户内容与工作区记录不进镜像、不进二进制，改数据不发版、不重启。
#
# 环境变量：本应用用 LISTEN_ADDR 与 QTCLOUD_STORE_* / QTCLOUD_OSS_*（见 src/provider/README.md）。
# ============================================================

# FC 默认角色：允许 FC 服务挂载弹性网卡访问 VPC
resource "alicloud_ram_role" "fc" {
  role_name = "${local.app_name_prefix}-fc"
  assume_role_policy_document = jsonencode({
    Statement = [{
      Action    = "sts:AssumeRole"
      Effect    = "Allow"
      Principal = { Service = ["fc.aliyuncs.com"] }
    }]
    Version = "1"
  })
  description = "Function Compute 默认角色（qtcloud）"
}

resource "alicloud_ram_role_policy_attachment" "fc_vpc" {
  policy_name = "AliyunECSNetworkInterfaceManagementAccess"
  policy_type = "System"
  role_name   = alicloud_ram_role.fc.role_name
}

# provider 的持久化桶（私有）：store 驱动 oss 的桶名来自这里。
# 桶内对象键为 <集合>/<id>.json，内容由 qtcloud-content 一类的导入工具写入。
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

# 函数计算（FC 3.0）：custom-container 容器镜像，端口与 provider 默认监听一致
resource "alicloud_fcv3_function" "this" {
  function_name   = local.app_name_prefix
  description     = "qtcloud 门户服务端（内容与工作区记录的存取与下发，数据落 OSS）"
  runtime         = "custom-container"
  handler         = "index.handler"
  cpu             = 0.5
  memory_size     = var.fc_memory
  disk_size       = 512
  timeout         = var.fc_timeout
  internet_access = true
  role            = alicloud_ram_role.fc.arn

  custom_container_config {
    image = var.image
    port  = 8080
  }

  environment_variables = {
    LISTEN_ADDR                    = ":8080"
    QTCLOUD_STORE_DRIVER           = "oss"
    QTCLOUD_STORE_PATH             = alicloud_oss_bucket.provider.bucket
    QTCLOUD_OSS_ENDPOINT           = var.oss_endpoint
    QTCLOUD_OSS_ACCESS_KEY_ID      = var.oss_access_key_id
    QTCLOUD_OSS_ACCESS_KEY_SECRET  = var.oss_access_key_secret
    QTCLOUD_AUTH_PUBLIC_KEY        = var.auth_public_key
  }

  tags = {
    project     = var.project
    environment = var.environment
  }
}

# HTTP 触发器：直连入口（后续经系统级 API 网关统一接入）
resource "alicloud_fcv3_trigger" "http" {
  function_name = alicloud_fcv3_function.this.function_name
  trigger_name  = "http"
  trigger_type  = "http"
  qualifier     = "LATEST"
  trigger_config = jsonencode({
    authType = "anonymous"
    methods  = ["GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"]
  })
}
