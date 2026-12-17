# lite 门户静态托管桶（IaC）
#
# 桶 qtcloud-lite：命名对齐站点规范 {repo}-{type}（如 qtcloud-site）。
# 产物：Taro h5（npm run build:h5，dist-h5/）。
# 静态网站托管：index.html 为入口；H5 使用浏览器路由，deploy-lite.yml 同时写入
# /products、/projects、/mine 三个 index.html 副本，未匹配路径由 error_document 回退首页。
# 部署流水线：.github/workflows/deploy-lite.yml 的 deploy-web job（lite/* tag 触发）。
# 域名：lite.cloud.quanttide.com，CDN 与 DNS 见 scripts/configure-lite-cdn.sh（本仓惯例：
# 桶进 terraform，CDN/证书走脚本，对齐 configure-cloud-cdn.sh）。
# 模块：quanttide-terraform-toolkit 的 aliyun-oss-static-site。

module "lite" {
  source = "git::https://github.com/quanttide/quanttide-terraform-toolkit.git//modules/aliyun-oss-static-site?ref=aliyun-oss-static-site/v0.1.0"

  bucket         = "qtcloud-lite"
  error_document = "index.html"
}
