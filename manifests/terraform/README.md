# qtcloud 部署选型（IaC）

对齐 qtclass 与 qtdata 的部署模式，作为 Terraform 基础设施代码的设计依据。

## 部署选型

| 维度 | 选型 | 说明 |
|------|------|------|
| 门户（Site） | React 静态站（`src/site`，`npm run build`） | 承载 cloud.quanttide.com 主域：产品矩阵 + 工作台入口（门户职责自 Studio 迁入） |
| 工作台（Studio） | Flutter Web（`src/studio`，`flutter build web --release`） | CoWork 形态客户端，落在 `studio.cloud.quanttide.com`（对齐各云惯例 `studio.<云>.quanttide.com`） |
| 发布分发 | 阿里云 OSS 桶 `qtcloud-site` / `qtcloud-studio` | 均静态网站托管（index.html 默认页）+ 公共读 |
| CDN | 阿里云 CDN `cloud.quanttide.com`（回源 qtcloud-site）、`studio.cloud.quanttide.com`（回源 qtcloud-studio，已配置） | 主域用泛域名证书 `*.quanttide.com`；studio 子域是三级域名，用 acme.sh DNS-01 单域名证书（ZeroSSL ECC） |
| 服务端（provider） | FC 3.0 容器函数 `qtcloud-prod` + 桶 `qtcloud-provider` | Go 单二进制，`src/provider`；数据落对象存储（store 驱动 oss），不进镜像 |

## 本 IaC 范围

- **应用级**（`qtcloud-<env>` 命名）：
  - `site.tf`：调用 `quanttide-terraform-toolkit` 的 `aliyun-oss-static-site` 模块（桶 `qtcloud-site`）
  - `studio.tf`：同上（桶 `qtcloud-studio`）
  - `lite.tf`：同上（桶 `qtcloud-lite`，错误页回退 `index.html`）
  - `provider.tf`：FC 3.0 容器函数 `qtcloud-prod` + 私有桶 `qtcloud-provider` + RAM 角色 + HTTP 触发器
- **不含** 数据库与 API 网关挂载；CDN / DNS / 证书无组织级 IaC 先例（对齐 qtclass），在控制台配置并记录于本文件

## provider 发布

- 基础设施：`terraform apply`（`provider.tf`，状态 key `qtcloud/provider.tfstate`，与站点状态分开）
- 构建上传：`.github/workflows/deploy-provider.yml`（推送 tag `provider/*` 触发 → go vet/test → 构建镜像推 ACR → terraform apply -target → 回读 `/healthz`）
- 环境变量：`QTCLOUD_STORE_DRIVER=oss`、`QTCLOUD_STORE_PATH=qtcloud-provider`、`QTCLOUD_OSS_*`（AK/SK 由 workflow 从 org secrets 注入，明文落 tfstate）
- 数据维护：桶内对象键 `<集合>/<id>.json`，改数据不发版、不重启

## site 门户发布

- 基础设施：`terraform apply`（`site.tf`）
- 构建上传：`.github/workflows/deploy-site.yml`（推送 tag `site/*` 触发 → vite build → ossutil cp → 刷新 CDN）
- **已执行**（2026-12-05）：cloud.quanttide.com CDN 回源从 `qtcloud-studio.oss-cn-hangzhou.aliyuncs.com` 切至 `qtcloud-site.oss-cn-hangzhou.aliyuncs.com`（`ModifyCdnDomain`）；桶 `qtcloud-site` 按 site.tf 手动补齐（website 托管 + 关闭阻止公共访问 + 公共读，terraform provider 镜像缺包未走 apply），`site/v0.1.2` 发布验证门户可达

## studio 客户端发布

- 基础设施：`terraform apply`（`studio.tf`）
- 构建上传：`.github/workflows/deploy-studio.yml`（推送 tag `studio/*` 触发 → flutter build web → ossutil cp）
- **已执行**（2026-12-08）：工作台域名定为 `studio.cloud.quanttide.com` 并上线——CDN 新增该域名（源站 OSS `qtcloud-studio.oss-cn-hangzhou.aliyuncs.com`，type=oss, port=80，公共读桶无需回源鉴权）、acme.sh DNS-01 签单域名证书并绑定（reloadcmd `~/.acme.sh/deploy-cdn-cert-cloud-studio.sh` 续期自动重绑）、DNS CNAME `studio.cloud` → CDN 生效地址；工作流恢复 `CDN_DOMAIN` 与刷新步骤

## 关键操作记录（手动部署踩坑，参考 qtclass）

1. **阻止公共访问**：2023 后新 OSS 桶默认开启"阻止公共访问"，即使 ACL=public-read 匿名访问也返回 `AccessDenied`。已通过 `PutBucketPublicAccessBlock`（`BlockPublicAccess=false`）关闭，并在 `aliyun-oss-static-site` 模块中固化；如重建桶需注意。
2. **静态网站托管**：桶需配置 `website`（index.html 默认页），否则 CDN 根路径 403。
3. **CDN 配置**（控制台/CLI 完成，`scripts/configure-cloud-cdn.sh` 固化证书与 DNS）：
   - `AddCdnDomain`：`cloud.quanttide.com`，源站 OSS（**已由 qtcloud-studio 切换为 qtcloud-site**，见上方待执行记录）
   - `AddCdnDomain`（已执行 2026-12-08）：`studio.cloud.quanttide.com`，源站 OSS `qtcloud-studio.oss-cn-hangzhou.aliyuncs.com`
   - HTTPS：上传证书（`SetCdnDomainSSLCertificate`，acme.sh 3 个月续期）；三级子域（如 `studio.cloud.quanttide.com`）需单域名证书，不走泛域名
   - DNS：对应子域 CNAME → CDN 生效地址（如 `cloud.quanttide.com.w.kunlunaq.com`）

## 使用

静态站桶引用 [quanttide-terraform-toolkit](https://github.com/quanttide/quanttide-terraform-toolkit) 的 `aliyun-oss-static-site` 模块（固定 tag `aliyun-oss-static-site/v0.1.0`）。`moved.tf` 保留旧资源地址到模块地址的映射，迁移时不销毁重建桶。

```sh
terraform init \
  -backend-config="bucket=quanttide-terraform-state" \
  -backend-config="key=qtcloud/terraform.tfstate" \
  -backend-config="region=cn-hangzhou"
terraform plan -var-file=terraform.tfvars
terraform apply -var-file=terraform.tfvars
```
