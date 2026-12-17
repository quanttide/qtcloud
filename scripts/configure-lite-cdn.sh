#!/bin/bash
# 为 lite.cloud.quanttide.com 绑定 CDN HTTPS 证书。
#
# CDN 域名与 DNS 由 manifests/terraform/sites.tf 调用 aliyun-static-site 模块管理；
# 本脚本只处理 acme.sh 证书上传（证书私钥不进 Terraform）。
# 证书为 acme.sh 单域名（*.quanttide.com 不覆盖两层子域），续期 reloadcmd 自动重绑：
#   ~/.acme.sh/deploy-cdn-cert-qtcloud-lite.sh
#
# 前置：acme.sh 已签发该域名证书。
set -euo pipefail

DOMAIN='lite.cloud.quanttide.com'
ALIYUN="$HOME/.local/bin/aliyun"
CERT_DIR="$HOME/.acme.sh/${DOMAIN}_ecc"

[ -f "$CERT_DIR/fullchain.cer" ] || { echo "证书不存在：$CERT_DIR（先 acme.sh --issue）" >&2; exit 1; }

echo "=== 绑定 HTTPS 证书（CDN）==="
# PEM 保留换行（压成单行会报 InvalidSSLPub）
"$ALIYUN" cdn SetCdnDomainSSLCertificate \
  --DomainName "$DOMAIN" \
  --CertType upload \
  --SSLProtocol on \
  --SSLPub "$(cat "$CERT_DIR/fullchain.cer")" \
  --SSLPri "$(cat "$CERT_DIR/${DOMAIN}.key")"
echo "证书已绑定"
