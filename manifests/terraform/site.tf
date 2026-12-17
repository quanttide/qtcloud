# site 门户静态托管桶（IaC）
#
# 桶 qtcloud-site：命名对齐站点规范 {repo}-{type}（如 qtclass-site）。
# 产物：React 门户（vite build，index.html + assets/）。
# 静态网站托管：门户作为默认首页（cloud.quanttide.com 根路径）。
# 部署流水线：.github/workflows/deploy-site.yml（site/* tag 触发 → vite build → ossutil cp → 刷新 CDN）。
# 模块：quanttide-terraform-toolkit 的 aliyun-oss-static-site。

module "site" {
  source = "git::https://github.com/quanttide/quanttide-terraform-toolkit.git//modules/aliyun-oss-static-site?ref=aliyun-oss-static-site/v0.1.0"

  bucket         = "qtcloud-site"
  error_document = "404.html"
}
