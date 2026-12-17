# Changelog

## [0.1.0] - 2026-12-17

### Added

- **Provider 0.1.0**：云 API 2.0 数据面全量落地——租户、项目、类别、资源、结构清单与产品入口；身份云本地 RS256 JWT 验签、租户角色矩阵、项目级 `agent` 凭据、审计落对象与项目可用类别词表接口
- **Studio 0.1.0**：以 Organization 为第一层的 Flutter Web 工作台，组织内设置概览、项目看板、产品看板与设置；接入量潮账号登录、项目资源编辑（乐观锁）与统一可读错误提示
- **Lite 0.1.0**：产品、项目、我的三标签栏的微信小程序与 H5 客户端；产品页读取 Provider 入口清单，项目页只读浏览工作空间内的项目、类别与资源并渲染 Markdown，我的页接入身份云 Lite 登录与注册；H5 使用 `/products`、`/projects`、`/mine` 路径
- 文档站与部署链路：`docs/` 独立成站并部署至文档域名；Site、Studio、Lite、Provider 各有部署流水线，Provider 经 API 网关对外提供接口

### Changed

- 根仓库版本基线更新为 `0.1.0`，与 Provider、Studio、Lite 正式版对齐
- Lite 部署改由 `lite/*` tag 单独触发，主仓库 `v*.*.*` tag 不再触发客户端部署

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
