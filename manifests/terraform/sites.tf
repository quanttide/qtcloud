# 静态站桶、CDN 与 DNS 统一走 quanttide-terraform-toolkit 的 aliyun-static-site 模块。
locals {
  static_sites = {
    site = {
      domain         = "cloud.quanttide.com"
      error_document = "404.html"
    }
    studio = {
      domain         = "studio.cloud.quanttide.com"
      error_document = "404.html"
    }
    lite = {
      domain         = "lite.cloud.quanttide.com"
      error_document = "index.html"
    }
  }
}

module "static_sites" {
  source   = "git::https://github.com/quanttide/quanttide-terraform-toolkit.git//modules/aliyun-static-site?ref=aliyun-static-site/v0.3.0"
  for_each = local.static_sites

  name                    = each.key
  domain                  = each.value.domain
  bucket                  = "qtcloud-${each.key}"
  bucket_acl              = "private"
  project                 = "qtcloud"
  error_document          = each.value.error_document
  spa_fallback_source_url = "^/$"
}
