# CHANGELOG

## [0.1.0-alpha.3] - 2026-12-17

### Added

- **多工作空间管理控制台 MVP**：根路径按可访问 Tenant 数量分流——单 Tenant 直入总览、多 Tenant 进按 Organization 分组的选择页、无 Tenant 展示空状态
- 进入工作空间后提供总览、管理系统、成员管理与工作空间设置页面；顶栏可切换工作空间并重置到新总览
- 全局壳与响应式布局：56px 顶栏、232px 侧边栏、最大 1440px 主内容容器；窄屏隐藏侧边栏改为抽屉导航
- 领域模型 `Organization` / `Tenant` / `TenantMember` / `Product`
- Repository 层：`WorkspaceRepository`、`ProductRepository` 抽象接口，含本地 Mock 实现与 Provider 读接口适配预留；页面诚实标注演示数据
- 会话内最近访问记录：打开可访问管理系统后记录并在侧边栏与总览页展示，可再次打开；规划中系统不放无响应按钮
- 交互反馈：加载态、错误态与重试、空状态、打开外部地址与个人账号跳转的 SnackBar 提示；成员管理与工作空间设置只读展示并标注待接入
- Flutter 测试套件：模型解析、Mock 仓库与 Provider 适配、主题字号约束、多/单/无 Tenant 分流、权限切换、导航与窄屏抽屉流程

### Changed

- 路由改用 GoRouter 与 Hash 策略（`/#/workspaces/:tenant/...`），保证阿里云 OSS 静态托管下子路由刷新不 404
- 依赖新增 `go_router` 与 `http`，SDK 约束提升至 `^3.12.0`
- 移除静态 `entries` 常量与旧入口列表页，页面统一经 Repository 注入数据；`theme.dart` 迁至 `theme/app_theme.dart`
- 同步更新 `README.md`、`docs/api-references/studio.md`、`docs/dev-guide/studio.md`、门户工作台文案与上架指南

## [0.1.0-alpha.2] - 2026-12-08

### Added

- **工作台从空壳变成入口列表，首项为身份云管理后台**：每个入口一张卡，列出名称、一句话说明与地址，点开新标签进入 `studio.auth.cloud.quanttide.com`；Web 走 `window.open`，非 Web 只记录地址（部署目标只有 Web）
- 定位写清：工作台放「需要坐在电脑前做的管理操作」，Lite 放「自己手机端的小事」

### Removed

- **`cowork.cloud.quanttide.com` 全仓撤除**：该域名在 CDN 与 DNS 里都不存在
- **工作台域名定为 `studio.cloud.quanttide.com` 并上线**：对齐各云惯例 `studio.<云>.quanttide.com`——CDN 新增域名回源 `qtcloud-studio` 桶、acme.sh DNS-01 单域名证书绑定、DNS 加 CNAME；工作流的 `CDN_DOMAIN` 与刷新步骤随之恢复

### Removed

- studio 功能全部移除，仅保留入口壳：工作台首屏（WorkspaceScreen）、CoWork 模型层（lib/models/：Doc/Change/Task/Workflow/Workspace）、journal 日志模块（lib/journal/：红线自检、分流合并、写回序列化）、workspace_seed.json 资产与 11 例 journal 单测；main.dart 收敛为占位入口

### Added

- studio 日志更新平台化首批模块（lib/journal/）：红线自检（oc_/ou_ ID、飞书链接、真实姓名平台侧注入、经营敏感词）、来源群分流与同日合并、Doc→Markdown 写回序列化，附 11 例单测；飞书连接器与派活接线待落位决策
- CoWork 工作台占位骨架：核心对象定为 Workspace——流程 DAG 编排工作流程 + 单上下文；Workspace 间保持独立，先跑通量潮自己的工作流，跨 Workspace 委派为远期形态
- 工作台首屏：从 examples/studio v3 移植 CoWork 交互——方案工作物居中、内联 diff 验收、版本记录、河床自动流转与意图派活
- 模型层 lib/models.dart：Doc / Change / Task / WorkspaceState（概念契约最小 schema，含 seed 数据）

### Changed

- WorkspaceScreen 由占位骨架替换为可交互首屏（内存态，持久化待接）

### Removed

- 门户首页（产品矩阵导航）转移至 Site（React 门户，cloud.quanttide.com）；移除 url_launcher 依赖

## [0.1.0-alpha.1] - 2026-08-08

**Added**
- 新增量潮云系列产品定义与 PRD，涵盖知识云、写作云、沟通云、量潮云、智能体云、执行云和财务云
- 新增协作目录相关文档（PRD、交互设计、架构设计）及产品组合与边界说明
- 新增量潮云工作室 Flutter 客户端（qtcloud_studio）及编辑器示例
- 新增 qtcloud-cli 命令行工具基础工程、依赖锁文件与 gitignore 配置
- 新增 Apache 2.0 协议、README 及 devops-release 技能

**Changed**
- 将 studio 库迁移至 qtcloud-meta，并更新应用名为量潮云
- 重构量潮云工作台为门户化，协作目录代码与数据迁移至 qtcloud-meta
- 重写产品介绍和协作目录 PRD，采用面向场景的叙述方式
- 简化交互设计页面，围绕事件-契约-工作流概念重新组织
- 对齐 qtclass/qtdata 模式，新增 IaC 与部署 CI 配置

**Fixed**
- 重新设计页面，修复 GoRouter、TabBar、EventCard 溢出、ContractScreen 模型与导航问题
- 恢复之前误删的协作目录 ADD 文档

**Removed**
- 移除重复的 devops-release 技能
