# qtcloud 部署选型（IaC）

对齐 qtclass 与 qtdata 的部署模式，作为 Terraform 基础设施代码的设计依据。

## 部署选型

| 维度 | 选型 | 说明 |
|------|------|------|
| 门户（Site） | React 静态站（`src/site`，`npm run build`） | 承载 cloud.quanttide.com 主域：产品矩阵 + 工作台入口（门户职责自 Studio 迁入） |
| 工作台（Studio） | Flutter Web（`src/studio`，`flutter build web --release`） | CoWork 形态客户端，落在 `studio.cloud.quanttide.com`（对齐各云惯例 `studio.<云>.quanttide.com`） |
| 发布分发 | 阿里云 OSS 桶 `qtcloud-site` / `qtcloud-studio` | 均静态网站托管（index.html 默认页）+ 公共读 |
| CDN | 阿里云 CDN `cloud.quanttide.com`（回源 qtcloud-site）、`studio.cloud.quanttide.com`（回源 qtcloud-studio，已配置） | 主域用泛域名证书 `*.quanttide.com`；studio 子域是三级域名，用 acme.sh DNS-01 单域名证书（ZeroSSL ECC） |
| 服务端（provider） | FC 3.0 容器函数 `qtcloud-prod` + 桶 `qtcloud-provider` | Go 单二进制，`src/provider`；挂载平台 VPC，自有数据落自己的对象存储桶（store 驱动 oss），不进镜像；项目资源正文在 qtcloud-work 的 workspace，经工作区 API 访问；Agent 能力经 PrivateLink 调用 qtcloud-pi |

## 本 IaC 范围

- **应用级**（`qtcloud-<env>` 命名）：
  - `sites.tf`：调用 `quanttide-terraform-toolkit` 的 `aliyun-static-site` 模块（桶 `qtcloud-site`、`qtcloud-studio`、`qtcloud-lite` 及对应 CDN、DNS）
  - `provider.tf`：调用 `quanttide-terraform-toolkit` 的 `aliyun-fc-service` 模块（FC 函数、角色、HTTP 触发器）+ 私有桶 `qtcloud-provider`；通过平台远程状态挂载系统级 VPC，供 Agent PrivateLink 私网访问
- **不含** 数据库、API 网关挂载与证书内容；证书由 acme.sh 与脚本绑定，不进 tfstate

## provider 发布

- 基础设施：`terraform apply`（`provider.tf`，状态 key `qtcloud/provider.tfstate`，与站点状态分开；FC 函数调用 `aliyun-fc-service` 模块）
- 构建上传：`.github/workflows/deploy-provider.yml`（推送 tag `provider/*` 触发 → go vet/test → 构建镜像推 ACR → terraform apply -target → 回读 `/healthz`）
- 环境变量：`QTCLOUD_STORE_DRIVER=oss`、`QTCLOUD_STORE_PATH=qtcloud-provider`（provider 自己的桶）、`QTCLOUD_OSS_*`（AK/SK 由 workflow 从 org secrets 注入，明文落 tfstate）、`QTCLOUD_PI_BASE_URL`（仓库变量）、`QTCLOUD_PI_TRAFFIC_TOKEN`（密钥，可选）、`QTCLOUD_WORK_BASE_URL`、`QTCLOUD_WORK_TOKEN`（qtcloud-work 工作区接口，密钥）
- 数据维护：桶内对象键 `<集合>/<id>.json`，改数据不发版、不重启

## site 门户发布

- 基础设施：`terraform apply`（`sites.tf`）
- 构建上传：`.github/workflows/deploy-site.yml`（推送 tag `site/*` 触发 → vite build → ossutil cp → 刷新 CDN）
- **已执行**（2026-12-05）：cloud.quanttide.com CDN 回源从 `qtcloud-studio.oss-cn-hangzhou.aliyuncs.com` 切至 `qtcloud-site.oss-cn-hangzhou.aliyuncs.com`（`ModifyCdnDomain`）；桶 `qtcloud-site` 按 site.tf 手动补齐（website 托管 + 关闭阻止公共访问 + 公共读，terraform provider 镜像缺包未走 apply），`site/v0.1.2` 发布验证门户可达

## studio 客户端发布

- 基础设施：`terraform apply`（`sites.tf`）
- 构建上传：`.github/workflows/deploy-studio.yml`（推送 tag `studio/*` 触发 → flutter build web → ossutil cp）
- **已执行**（2026-12-08）：工作台域名定为 `studio.cloud.quanttide.com` 并上线——CDN 新增该域名（源站 OSS `qtcloud-studio.oss-cn-hangzhou.aliyuncs.com`，type=oss, port=80，公共读桶无需回源鉴权）、acme.sh DNS-01 签单域名证书并绑定（reloadcmd `~/.acme.sh/deploy-cdn-cert-cloud-studio.sh` 续期自动重绑）、DNS CNAME `studio.cloud` → CDN 生效地址；工作流恢复 `CDN_DOMAIN` 与刷新步骤

## 关键操作记录（手动部署踩坑，参考 qtclass）

1. **阻止公共访问**：2023 后新 OSS 桶默认开启"阻止公共访问"，即使 ACL=public-read 匿名访问也返回 `AccessDenied`。现统一走私有桶 + CDN 私有回源（`l2_oss_key`），桶 ACL 由 `aliyun-static-site` 模块设为 `private`。
2. **静态网站托管**：桶需配置 `website`（index.html 默认页），否则 CDN 根路径 403。
3. **CDN 与 DNS**：由 `aliyun-static-site` 模块管理域名、源站、`https_force`、`l2_oss_key`、根路径改写与 DNS CNAME；HTTPS 证书由 `scripts/configure-cloud-cdn.sh` / `scripts/configure-lite-cdn.sh` 上传（`SetCdnDomainSSLCertificate`，acme.sh 续期）；三层子域（如 `studio.cloud.quanttide.com`、`lite.cloud.quanttide.com`）需单域名证书，不走泛域名

## 使用

静态站桶、CDN 与 DNS 引用 [quanttide-terraform-toolkit](https://github.com/quanttide/quanttide-terraform-toolkit) 的 `aliyun-static-site` 模块（固定 tag `aliyun-static-site/v0.3.0`）；桶为私有，CDN 开启私有回源鉴权。

```sh
terraform init \
  -backend-config="bucket=quanttide-terraform-state" \
  -backend-config="key=qtcloud/terraform.tfstate" \
  -backend-config="region=cn-hangzhou"
terraform plan -var-file=terraform.tfvars
terraform apply -var-file=terraform.tfvars
```
