#!/bin/bash
# 为 cloud.quanttide.com 绑定 CDN HTTPS 证书。
#
# CDN 域名与 DNS 由 manifests/terraform/sites.tf 调用 aliyun-static-site 模块管理；
# 本脚本只处理 acme.sh 证书上传（证书私钥不进 Terraform）。
# 证书为 acme.sh 签发的泛域名证书 *.quanttide.com（ZeroSSL），续期后需重跑本脚本更新证书。
#
# 前置：本机已登录 aliyun CLI（AK 模式）；acme.sh 证书目录存在。
set -e

DOMAIN='cloud.quanttide.com'
CERT_DIR='/home/iguo/.acme.sh/*.quanttide.com_ecc'
CERT_NAME="cert-${DOMAIN}-$(date +%s)"

echo "=== 绑定 HTTPS 证书（CDN）==="
aliyun cdn SetCdnDomainSSLCertificate \
  --DomainName "$DOMAIN" \
  --CertName "$CERT_NAME" \
  --CertType upload \
  --SSLProtocol on \
  --SSLPub "$(cat "$CERT_DIR/fullchain.cer")" \
  --SSLPri "$(cat "$CERT_DIR/*.quanttide.com.key")"
