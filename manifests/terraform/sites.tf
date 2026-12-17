# 静态站桶统一走 quanttide-terraform-toolkit 的 aliyun-oss-static-site 模块：
# site（React 门户）、studio（Flutter Web）、lite（Taro H5，错误页回退 index.html）。
locals {
  static_sites = {
    site = {
      error_document = "404.html"
    }
    studio = {
      error_document = "404.html"
    }
    lite = {
      error_document = "index.html"
    }
  }
}

module "static_sites" {
  source   = "git::https://github.com/quanttide/quanttide-terraform-toolkit.git//modules/aliyun-oss-static-site?ref=aliyun-oss-static-site/v0.1.0"
  for_each = local.static_sites

  bucket         = "qtcloud-${each.key}"
  error_document = each.value.error_document
}
