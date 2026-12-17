# CHANGELOG

文档站的版本记录。每次 `docs/*` tag 对应一次发布，条目按站点内容写。首版走预发布（alpha），稳定后再转正式。

## [Unreleased]

### Added

- 决策记录：provider 通过桶根 `metadata.json` 管理 OSS 的结构（租户 → 应用或项目 → 类别三层）；桶本身在 terraform，桶内结构不进 IaC，由这份清单管
- 云 API 补「结构清单」一节：`GET /metadata`、`GET /metadata/check`、`PUT /metadata`、`POST /metadata/apply` 四个端点（状态：后续）与差异报告形状；错误码补 412 `metadata_missing`
- 命令行参考首版：`qtcloud metadata show|check|apply|push` 四条命令，与上述端点一一对应，沿用仓内四档退出码，不设 `--yes`（`apply` 只增不删、幂等）

### Changed

- 开发者指南「Scope 注册」一节改成「部署流水线」表：六个端位各自的 workflow 与触发，逐条按 `.github/workflows/` 实际写法核过（补上原先漏掉的 `cli` 与 `provider`）；`.quanttide/devops/contract.yaml` 已删，这张表以 workflow 为正本

## [0.1.0-alpha.2] - 2026-12-10

### Changed
- 开发者指南排在 API参考之前：先看仓库结构与本地跑法，再查端点

## [0.1.0-alpha.1] - 2026-12-10

### Added
- 文档站首版：介绍（execute / connect 两件事、与 qtdata 的边界、组件现状）、用户指南（三个入口现在能做什么、还不能做什么）、API参考（仅健康检查与后续接口的约定）、开发者指南（仓库结构、本地跑法、边界）。
