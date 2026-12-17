# Studio 开发者设计

本页面向开发者，记录量潮云工作台（`src/studio/`，`qtcloud_studio`）的领域模型、当前实现架构、数据层设计、路由与构建部署链路。`0.1.0-alpha.3` 已完成以 Tenant 为中心的多工作空间管理控制台 MVP。页面线框与交互描述见 [Studio 页面参考](../api-references/studio.md)。

## 1. 核心领域模型

Studio 坚持一条核心原则：Tenant 是工作空间的主体，Product 是工作空间提供的管理能力。Organization 仅作为 Tenant 的归属信息存在，不成为首页第一层导航，也不自动产生 Tenant 访问权限。

```text
User
 │
 ├── Membership ──────────────┐
 │                            │
 │                            v
Organization ────────────── Tenant
                              │
                              ├── Identity Cloud
                              ├── Course Cloud
                              ├── Recruitment Cloud
                              └── Other Products
```

四个核心概念在 Studio 中的职责划分如下：

| **概念** | **在 Studio 中的含义** | **边界约束** |
|:---------|:-----------------------|:-------------|
| User | 当前登录的用户 | 身份由 `qtcloud-auth` 签发，个人资料跳转 Lite |
| Organization | 工作空间所属的组织 | 仅用于分组与归属展示，不隐式继承权限 |
| Tenant | 独立的数据与权限隔离空间 | Studio 第一层组织单位，以实际授权结果为准 |
| Product | 工作空间内可用的管理系统 | 仅提供入口与上下文，业务留在各云后台 |

一个 Organization 可以拥有多个 Tenant，一个用户也可以访问多个 Tenant。Studio 展示的工作空间必须以服务端实际授权结果为准。

## 2. 当前实现架构（0.1.0-alpha.3）

### 2.1 目录结构

依赖只有 `go_router`、`http`、`web` 与 Flutter SDK，不引入重型状态管理库：

```text
src/studio/
├── pubspec.yaml              # 版本 0.1.0-alpha.3，SDK ^3.12.0
├── lib/
│   ├── main.dart             # 入口：runApp(const QtCloudApp())
│   ├── open_url.dart         # UrlOpener 类型与条件导出入口
│   ├── open_url_web.dart     # Web 端 window.open(url, '_blank')
│   ├── open_url_io.dart      # 非 Web 端打日志
│   ├── app/
│   │   ├── app.dart          # QtCloudApp：依赖注入与 MaterialApp.router
│   │   ├── router.dart       # GoRouter 路由表与未知路由兜底
│   │   ├── routes.dart       # 路由路径常量
│   │   ├── shell.dart        # AppShell：加载 Tenant、顶栏、侧边栏与抽屉
│   │   └── app_links.dart    # 外部入口地址（个人账号跳 Lite）
│   ├── models/
│   │   ├── organization.dart # Organization
│   │   ├── tenant.dart       # Tenant、TenantMember 与角色/状态展示
│   │   └── product.dart      # Product 与 fromJson
│   ├── data/
│   │   ├── workspace_repository.dart # 抽象接口、Mock 与 Provider 适配
│   │   ├── product_repository.dart   # 抽象接口、Mock 与 Provider 适配
│   │   ├── recent_visits.dart        # 会话内最近访问控制器
│   │   └── repository_exception.dart # RepositoryException 与错误文案提取
│   ├── pages/
│   │   ├── startup_gate_page.dart    # 根路径按 Tenant 数量分流
│   │   ├── workspace_select_page.dart
│   │   ├── workspace_overview_page.dart
│   │   ├── products_page.dart
│   │   ├── members_page.dart
│   │   └── settings_page.dart
│   ├── widgets/
│   │   ├── app_header.dart           # 56px 顶栏、个人菜单
│   │   ├── app_sidebar.dart          # 232px 侧边栏与最近访问
│   │   ├── workspace_switcher.dart   # 工作空间切换器
│   │   ├── product_card.dart         # 管理系统卡片
│   │   ├── badges.dart               # AppBadge 状态/角色徽标
│   │   ├── notice_banner.dart        # 提示条与演示数据标注
│   │   ├── state_views.dart          # 加载、错误、空状态视图
│   │   └── page_container.dart       # 1440px 主内容容器
│   └── theme/
│       └── app_theme.dart            # AppTheme、AppColors、AppDimensions
└── test/
    ├── models_test.dart
    ├── repositories_test.dart
    ├── theme_test.dart
    └── app_flow_test.dart
```

### 2.2 运行时组件关系

`QtCloudApp` 持有 Repository、`RecentVisitsController`、`UrlOpener` 与 GoRouter，所有页面通过构造函数接收依赖，不直接读取硬编码常量：

```text
QtCloudApp
 ├── WorkspaceRepository（MockWorkspaceRepository 或注入实现）
 ├── ProductRepository（MockProductRepository 或注入实现）
 ├── RecentVisitsController（会话内存态）
 ├── UrlOpener（默认 openUrl，测试可注入）
 └── GoRouter
      ├── /                      -> StartupGatePage
      ├── /workspaces            -> WorkspaceSelectPage
      └── ShellRoute /workspaces/:tenant/*
           └── AppShell（加载 Tenant 与可访问列表）
                ├── AppHeader（顶栏 + WorkspaceSwitcher + 个人菜单）
                ├── AppSidebar（导航 + 最近访问）
                └── 子页面（总览 / 管理系统 / 成员管理 / 设置）
```

### 2.3 依赖注入与测试接缝

- `QtCloudApp` 构造参数可覆盖 `workspaceRepository`、`productRepository` 与 `urlOpener`，测试用内存仓库与记录列表替换真实实现；
- 页面只依赖抽象 Repository 与 `UrlOpener`，不直接调用 `openUrl` 或读取全局常量；
- `RecentVisitsController` 继承 `ChangeNotifier`，侧边栏与总览页通过 `ListenableBuilder` 响应变化。

## 3. 路由与静态托管策略

### 3.1 路由结构

第一阶段采用 GoRouter 默认的 Hash 路由（`/#/workspaces/:tenant/overview`），未调用 Path UrlStrategy：

```text
/
├── /workspaces
└── /workspaces/:tenant
     ├── /overview
     ├── /products
     ├── /members
     └── /settings
```

URL 中的 `:tenant` 仅作路由定位信息，不能作为授权凭据；所有数据请求仍须由 Provider 校验 Membership 或其他授权主体。未知路由落到错误页并提供“返回工作空间列表”。

### 3.2 静态托管刷新策略

当前部署链路（`manifests/terraform/studio.tf` 与 `.github/workflows/deploy-studio.yml`）使用阿里云 OSS 静态网站托管，且流水线显式上传了字面量 `404.html`。Hash 路由让任意子路由刷新与分享链接都落在根 `index.html`，永不触发 `404.html`。

若后续切换回 Path 路由，须同时将 `deploy-studio.yml` 的 `404.html` 改为 SPA 回退页，或由 CDN 配置 404 改写至 `index.html`。

## 4. 数据层与 Provider 对应关系

### 4.1 页面数据来源映射

| **Studio 页面** | **目标数据来源** | **当前实现** |
|:----------------|:-----------------|:-------------|
| 工作空间选择 | `GET /tenants` | `MockWorkspaceRepository.listTenants()` |
| 工作空间详情 | `GET /tenants/{tenant}` | `findTenant()`（Mock 全量字段） |
| 管理系统 | `GET /products?surface=studio` 与租户可用范围 | `MockProductRepository.listTenantProducts()` |
| 成员管理 | `GET /tenants/{tenant}/members` | `MockWorkspaceRepository.listMembers()` |
| 最近访问 | Studio 本地状态 | `RecentVisitsController` 会话内存态 |

### 4.2 Provider 适配现状与缺口

`ProviderWorkspaceRepository` 与 `ProviderProductRepository` 已实现读接口预留，对已有端点完成 HTTP 与 JSON 解析：

- `ProviderWorkspaceRepository.listTenants()` 调用 `GET /tenants`，解析 `{name, role}` 并对缺失字段补默认值；
- `ProviderProductRepository.listStudioProducts()` 调用 `GET /products?surface=studio`，按 `Product.fromJson` 解析；
- 两者均支持注入 `http.Client` 与 `Authorization` 头，测试用 `MockClient` 验证。

Provider 当前还缺以下能力，适配层显式抛 `UnsupportedError`，不伪造数据：

- `tenants/<租户>.json` 尚未提供 `title`、`organization`、`status`、`products`；
- 尚无 `GET /tenants/{tenant}` 与 `GET /tenants/{tenant}/members`；
- 尚无租户可用产品投影，前端不得按平台目录自行推断。

`MockWorkspaceRepository` 与 `MockProductRepository` 的 `isDemoData` 为真，页面据此展示演示数据提示；切换到真实适配后会自动隐藏。

### 4.3 本地 Mock 数据约定

- 示例组织 `example-org`（显示名“示例组织”）下有两个工作空间：`example-tenant`（创始团队，所有者，12 名成员）与 `example-internal`（内部研发，成员，5 名成员）；
- 平台 Studio 目录包含 `auth`（身份云 · 管理后台，可访问）与 `course`（课程云 · 管理后台，规划中）；
- 租户可用范围：`example-tenant` 启用 `auth` 与 `course`，`example-internal` 只启用 `auth`；
- 所有名称均为合成示例数据，不含真实租户、项目或人员信息。

## 5. 交互设计约束与实现

落地遵守仓库 `AGENTS.md` 的交互设计原则：

- 页面正文 14px 与 16px，辅助文字 12px，不出现小于 12px 的中文；
- 顶栏 56px、侧边栏 232px、主内容最大宽度 1440px，卡片白底细边框轻圆角；
- 主行动清晰：管理系统卡片仅保留一个“进入系统”按钮；规划中卡片不放无响应按钮；
- 动作有回应：导航切换页面，打开外部地址弹出 SnackBar，错误态提供“重试”，空状态提供“重新加载”；
- 不演戏：Mock 数据统一标注演示数据，成员管理与工作空间设置只读展示并说明待接入。

## 6. 测试与验证

`src/studio/test/` 覆盖四类测试：

- `models_test.dart`：模型解析、缺省字段、角色与状态展示、可访问判定；
- `repositories_test.dart`：Mock 仓库行为、最近访问去重置顶与上限、Provider 适配解析与显式拒绝分支；
- `theme_test.dart`：尺寸常量与全部文本样式字号下限；
- `app_flow_test.dart`：多/单/无 Tenant 分流、加载与错误重试、总览内容与打开系统、工作空间切换、侧边栏导航、个人菜单跳转、窄屏抽屉。

验证命令：

```bash
cd src/studio && flutter analyze && flutter test && flutter build web --release
```

## 7. 构建与部署链路

Studio 是纯 Web 静态站，推送 `studio/**` tag 后由 `.github/workflows/deploy-studio.yml` 自动构建并发布到阿里云 OSS 与 CDN：

```text
git tag studio/v0.1.0-alpha.3 && git push --tags
        |
        v
GitHub Actions: .github/workflows/deploy-studio.yml
  1. Setup Flutter 3.44.8（对齐 pubspec.yaml SDK ^3.12.0）
  2. flutter pub get && flutter build web --release
        |
        v
上传 OSS 桶 qtcloud-studio（静态网站托管 index.html / 404.html）
  ├── 哈希资源（assets/、canvaskit/ 等）
  │     Cache-Control: public, max-age=31536000
  └── 固定名入口（index.html、main.dart.js、flutter_bootstrap.js 等）
        Cache-Control: no-cache
        |
        v
阿里云 CDN 目录刷新：https://studio.cloud.quanttide.com/
        |
        v
用户浏览器访问 https://studio.cloud.quanttide.com/
```

## 8. 设计原则与后续演进

1. Tenant First：工作空间是 Studio 的第一层组织单位；
2. Organization as Ownership：Organization 表示归属关系，不自动继承访问权限；
3. Product as Capability：管理系统是 Tenant 内可用的业务管理能力；
4. Workspace Scoped Navigation：侧边导航与主内容始终属于当前 Tenant；
5. Authorization by Provider：前端展示不能代替服务端授权；
6. Business Logic Remains Independent：具体业务管理仍由各云自己的后台负责。

后续演进不在 `0.1.0-alpha.3` 范围：组织成员管理、组织设置、租户创建与写面操作；真实登录态与 `qtcloud-auth` 令牌接入；最近访问持久化；各云后台 Tenant 上下文透传；重型状态管理库。
