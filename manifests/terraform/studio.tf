# studio 客户端发布分发桶（IaC）
#
# 桶 qtcloud-studio：命名对齐站点规范 {repo}-{type}（如 qtclass-studio / qtdata-studio）。
# 产物：Flutter Web 版门户（index.html + flutter_bootstrap.js）。
# 静态网站托管：Web 版作为默认首页。
# 部署流水线：.github/workflows/deploy-studio.yml（tag 触发 → flutter build → ossutil cp → 刷新 CDN）。
# 模块：quanttide-terraform-toolkit 的 aliyun-oss-static-site。

module "studio" {
  source = "git::https://github.com/quanttide/quanttide-terraform-toolkit.git//modules/aliyun-oss-static-site?ref=aliyun-oss-static-site/v0.1.0"

  bucket         = "qtcloud-studio"
  error_document = "404.html"
}
