# CHANGELOG

## [0.1.2] - 2026-12-05

### Added

- 产品矩阵增产品云入口 → `product.cloud.quanttide.com`（产品决策平台，已上线），与议事云、数据云并列

### Changed

- 版本线对齐：package 归 0.1.2，与 CHANGELOG、`site/*` tag 同笔

## [0.1.1] - 2026-09-08

### Added

- 门户职责自 Studio 迁入：产品矩阵扩展为 9 云完整卡片（含已上线 / 规划中状态），新增量潮云工作台入口（cowork.cloud.quanttide.com）
- 部署链路：deploy-site 工作流（site/* tag 触发）+ Terraform 站点桶（qtcloud-site）

### Changed

- 各云子域 URL 对齐 Studio 门户实现（delib / data.cloud.quanttide.com）

## [0.1.0] - 2026-09-08

### Added

- 工程初始化：React 19 + TypeScript + Vite + ESLint，技术栈对齐 qtclass-site
- 门户首页雏形：产品理念与产品矩阵卡片（议事云 / 数据云 / 工作台）
