# CHANGELOG

## [0.1.6] - 2026-12-18

### Changed

- 门户工作台卡片文案更新：移除过时的 Cowork 描述，改为“以工作空间为入口的云管理工作台：统一工作空间、权限与业务系统入口”

## [0.1.5] - 2026-12-08

### Changed

- **量潮云工作台卡恢复为「入口」并挂链接** → `studio.cloud.quanttide.com`（工作台已于同日上线，`studio/v0.1.0-alpha.2`）

## [0.1.4] - 2026-12-08

### Changed

- **量潮云工作台卡从「入口」改回「规划中」，撤掉链接**：原指向的 `cowork.cloud.quanttide.com` 在 CDN 与 DNS 里都不存在，点进去是打不开的地址；工作台部署域名待定，卡先不挂链接

## [0.1.3] - 2026-12-07

### Added

- 产品矩阵增支付云入口 → `lite.pay.cloud.quanttide.com`（商品与价格，已上线）

### Changed

- 执行云由规划中转为已上线 → `lite.execute.cloud.quanttide.com`（执行清单：各业务线按周推进的任务与目标）
- 客服云由规划中转为已上线 → `support.cloud.quanttide.com`（问题留下解决方案，而不是一单归档）

## [0.1.2] - 2026-12-05

### Added

- 产品矩阵增产品云入口 → `product.cloud.quanttide.com`（产品决策平台，已上线），与议事云、数据云并列

### Changed

- 版本线对齐：package 归 0.1.2，与 CHANGELOG、`site/*` tag 同笔

## [0.1.1] - 2026-09-08

### Added

- 门户职责自 Studio 迁入：产品矩阵扩展为 9 云完整卡片（含已上线 / 规划中状态），新增量潮云工作台入口
- 部署链路：deploy-site 工作流（site/* tag 触发）+ Terraform 站点桶（qtcloud-site）

### Changed

- 各云子域 URL 对齐 Studio 门户实现（delib / data.cloud.quanttide.com）

## [0.1.0] - 2026-09-08

### Added

- 工程初始化：React 19 + TypeScript + Vite + ESLint，技术栈对齐 qtclass-site
- 门户首页雏形：产品理念与产品矩阵卡片（议事云 / 数据云 / 工作台）
