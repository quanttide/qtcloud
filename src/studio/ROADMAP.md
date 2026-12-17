# studio ROADMAP

qtcloud studio（`src/studio/`，Flutter Web）。当前版本 `0.1.0-alpha.3`：以 Tenant 为中心的多工作空间管理控制台（本地 Mock 数据，Provider 真实接口与登录态待接入）。
页面描述以 [Studio 页面参考](../../docs/api-references/studio.md) 为准，开发者设计以 [Studio 开发者设计](../../docs/dev-guide/studio.md) 为准。

## 0.1.0-alpha.3：以 Tenant 为中心的多工作空间管理控制台（MVP）

从静态入口列表演进为以 Tenant（工作空间）为第一层组织单位的多工作空间管理控制台：先确定当前工作空间，再在工作空间内开展管理工作。
第一阶段通过独立 Repository 层接本地 Mock 数据跑通完整 UI 与交互闭环，不阻塞于 Provider 的组织与成员接口。

### 做

| 项 | 对应文档 | 验收 |
|:---|:---------|:-----|
| 依赖与目录骨架 | 开发者设计第 5.1 节 | 补 `go_router` 与 `http`；按 `app/`、`models/`、`data/`、`pages/`、`widgets/`、`theme/` 拆分，移除硬编码 `entries` 常量 |
| 领域模型与 Repository 层 | 开发者设计第 1、4 节 | 定义 `Organization`、`Tenant`、`Product` 模型与 `WorkspaceRepository` / `ProductRepository` 接口；先落本地 Mock 实现并预留 Provider 读接口适配 |
| 路由与静态托管适配 | 开发者设计第 3 节 | 落地 `/`、`/workspaces`、`/workspaces/:tenant/{overview,products,members,settings}` 路由；第一阶段采用 Hash 路由，避免 OSS 静态托管刷新 404 |
| 全局壳与主题 | 页面参考第 3.2 节 | 建立 56px 顶栏、232px 侧边栏与最大 1440px 主内容容器；正文 `≥ 14px`、辅助文字 `≥ 12px` |
| 工作空间选择页与分流 | 页面参考第 3.1、3.3 节 | 根路径按可访问 Tenant 数量分流：单 Tenant 直入总览、多 Tenant 进选择页（按 Organization 分组）、无 Tenant 展示空状态 |
| 工作空间总览页 | 页面参考第 3.2 节 | 落地标题区、工作空间信息、管理系统卡片、成员概览与最近访问；切换工作空间重置至新总览 |
| 管理系统页与卡片重构 | 页面参考第 3.2、3.4 节 | 保留身份云管理后台入口（`studio.auth.cloud.quanttide.com`）；卡片展示名称、说明、状态与新标签跳转，预留产品目录接口 |
| 成员管理与工作空间设置页 | 页面参考第 3.4 节 | 第一阶段只读展示或标明“待接入”，不放无响应假按钮；个人账号跳转 Lite |
| 状态处理与诚实标注 | 开发者设计第 5.2 节 | 覆盖加载、空状态、错误重试与演示数据诚实标注（不把 Mock 数据伪装成真实线上数据） |
| 文档与门户文案同步 | 开发者设计第 6 节 | 同步更新 `src/studio/README.md`、`docs/api-references/studio.md` 与 `src/site/src/App.tsx` 中过时的 CoWork 工作台文案 |

### 不做（留给后续）

组织成员管理、组织设置、租户创建与写面操作（等 Provider 对应写接口与权限模型就绪）。
真实登录态与 `qtcloud-auth` 令牌接入（等 Provider 补齐 `GET /tenants/{tenant}`、`GET /tenants/{tenant}/members` 与租户产品关联后切换真实 Repository）。
最近访问持久化与各云后台 Tenant 上下文透传（需逐云确认目标后台 URL 契约）；重型状态管理库（如 Bloc / Riverpod）不在本版范围。

### 约束

- 遵守 `AGENTS.md` 交互设计原则：正文 `≥ 14px`、辅助文字 `≥ 12px`；主行动唯一；动作有回应；不演戏（Mock 数据诚实标注）；
- 路由使用 Hash 策略，保证阿里云 OSS 静态托管下任意子路由刷新不 404；
- 任何页面不得直接依赖硬编码常量，统一经 Repository 注入，便于后续无痛切到 Provider API。

## 验证

```bash
cd src/studio && flutter analyze && flutter test && flutter build web --release
qtcloud-devops release audit --scope studio
```

线上验收（`studio/v0.1.0-alpha.3` 之后）：

- 打开 `studio.cloud.quanttide.com` 按单/多/无 Tenant 场景走通分流、切换工作空间、刷新子路由不 404、点击身份云卡片新标签打开 `studio.auth.cloud.quanttide.com`；
- 按 `AGENTS.md` 十二条原则完成整屏走查与自评分。
