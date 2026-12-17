# Changelog

## [Unreleased]

### Added

- provider 决策与配套接口设计：桶内结构（租户 → 应用或项目 → 类别）不进 IaC，改由桶根 `metadata.json` 管——决策见 `docs/dev-guide/provider.md`，四个端点（`GET /metadata`、`GET /metadata/check`、`PUT /metadata`、`POST /metadata/apply`）见 `docs/api-references/provider.md`，配套命令 `qtcloud metadata show|check|apply|push` 见 `docs/api-references/cli.md`（文档已写，接口与命令待实现）
- 云 API 重写（`docs/api-references/provider.md`）：分 **products** 与 **projects** 两组；products 建模原样保留，projects 新增 `/projects/{项目}/categories/{类别}/resources/{资源}` 四段 REST，租户不进路径而由凭据决定（`X-Qtcloud-Tenant` 选租户、`GET /tenants` 列可用租户）；账号→租户映射等三项待定
- 产品入口服务端供数（provider）：`GET /products?surface={端}` 按端投影三端清单，`PUT /products/{产品}` 与 `PUT /products/{产品}/surfaces/{端}` 上架，种子清单即原三处硬编码数组，上架新入口改数据不改客户端
- 六个 scope（site / lite / studio / provider / cli / docs）注册进 `.quanttide/devops/contract.yaml`，`ci_workflow` 逐个指向仓内已有的部署流水线（provider 指向 deploy-provider），`qtcloud-devops build audit` 的 CI 工作流项全过
- 文档站上线：`docs/` 按 qtconsult 体例成站（介绍、用户指南、API参考、开发者指南），`docs/*` tag 构建 MyST 站并上传 OSS、刷新 CDN，入口 <https://docs.cloud.quanttide.com>（首版 docs/v0.1.0-alpha.1）

- **量潮云 Lite 功能列表加入身份云 Lite（第十个入口，排最前）**：账号是进任何云的入口，落在 `lite.auth.cloud.quanttide.com`，版本 0.1.0-alpha.8
- **量潮云 Studio 升级为多工作空间管理控制台**：以 Tenant 为第一层组织单位，落地选择、总览、管理系统、成员管理与设置页面（0.1.0-alpha.3，本地 Mock 数据，见 `src/studio/CHANGELOG.md`）
- **量潮云 Studio 从空壳变成入口列表，首项为身份云管理后台**：点开新标签进 `studio.auth.cloud.quanttide.com`，版本 0.1.0-alpha.2
- **`cowork.cloud.quanttide.com` 全仓撤除**：该域名在 CDN 与 DNS 里都不存在；Site 的工作台卡改「规划中」不挂链接（0.1.4）
- **工作台域名定为 `studio.cloud.quanttide.com` 并上线**：CDN 新增域名回源 `qtcloud-studio` 桶、acme.sh DNS-01 单域名证书、DNS CNAME；工作流恢复 `CDN_DOMAIN` 与刷新步骤

### Changed

- Studio `0.1.0-alpha.3` 文档与门户文案同步：拆分页面参考与开发者设计，更新门户工作台卡描述与上架指南
- 云 API 文档拆分重写：`docs/api-references/provider.md` 拆为 `provider/`（index、products、projects）三页，按标准 API 参考体例编写（端点、参数、请求/响应、数据模型、错误码），示例全部改用合成数据，不再含实现状态与开发细节；原文件从 git 历史移除
- 定位明文：职能执行仓（execute / connect）——README 与 AGENTS 补定位节；journal / profile 禁止移入本仓（住主仓库 `data/` 数据层）

### Removed

- `.quanttide/devops/contract.yaml`：scope 注册已过时删除（六个端位与各自部署工作流的映射，`workflow` 本身就是正本）；引用它的三处同步改——`docs/dev-guide/index.md` 的「Scope 注册」一节改成「部署流水线」表（逐条按 workflow 实际触发写，补上原先漏掉的 `cli` 与 `provider`）、`src/cli/skills/qtcloud-devops-release/SKILL.md` 的 scope 表补齐两行
- `src/cli/skills/qtcloud-devops-release/SKILL.md` 迁出到 `quanttide/qtcloud-devops` 仓（该仓早有同名 skill，qtcloud 专属内容写成它的 `references/qtcloud.md`，主文件只加一行指引）；本仓 `src/cli/skills/` 与 `agent-skills-rs` 依赖删掉，`qtcloud skills list|install` 命令保留但退 3 并指路（详见 `src/cli/CHANGELOG.md`）
- `.agents/` 整个删掉（`README.md` 与 `skills/` 下七个副本：devops-review、devops-commit、docs-deploy、product-studio、product-brd、product-drd、product-prd）——它们是当年 `qtcloud skills install` 散发的副本，正本在各职能仓，留着只会与正本各走各的；`AGENTS.md` 首段对 `.agents/README.md` 的指向同步去掉

## [0.1.0-alpha.1] - 2026-08-08

### Added

- 门户首页：量潮云产品线矩阵（九云卡片，已上线云跳转对应子域）
- 应用标识：量潮云 / 量潮云工作台（web/index.html 与 manifest.json）
- 部署 CI：`.github/workflows/deploy-studio.yml`（tag `studio/*` 触发，构建上传 OSS 并刷新 CDN）
- IaC：`manifests/terraform`（OSS 桶 `qtcloud-studio`，静态网站托管 + 公共读）
- CDN 配置脚本：`scripts/configure-cloud-cdn.sh`（cloud.quanttide.com）

### Changed

- 门户化：协作目录代码、数据资产与测试迁移至 qtcloud-meta，qtcloud 专注门户
- pubspec 精简依赖，版本基线 0.1.0
