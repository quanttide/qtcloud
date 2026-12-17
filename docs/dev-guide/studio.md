# Studio 开发者设计

本页面向开发者，记录量潮云工作台（`src/studio/`，`qtcloud_studio`）的领域模型、当前代码架构、构建部署链路，以及 `0.2.0` 演进的路由、API 契约与代码结构设计。页面线框与交互描述见 [Studio 页面参考](../api-references/studio.md)。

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

## 2. 当前代码架构（0.1.0-alpha.2）

### 2.1 代码结构与运行时组件

`src/studio/lib/` 下仅保留 5 个 Dart 文件，依赖只有 `flutter` 与 `web: ^1.1.1`，不引入路由库、状态管理库或 HTTP 客户端：

```text
src/studio/
├── pubspec.yaml          # 版本 0.1.0-alpha.2，SDK ^3.11.5，依赖 flutter + web
└── lib/
    ├── main.dart         # Entry 模型、entries 常量、QtCloudApp、_EntryList
    ├── theme.dart        # AppTheme.lightTheme（Material 3，seedColor #1565C0）
    ├── open_url.dart     # 条件导出入口（按 dart.library.js_interop 分流）
    ├── open_url_web.dart # Web 端：web.window.open(url, '_blank')
    └── open_url_io.dart  # 非 Web 端：dart:developer 打日志（部署目标仅 Web）
```

运行时组件关系如下：

```text
+-------------------------------------------------------------------+
|  QtCloudApp (MaterialApp, title: "量潮云工作台")                   |
|  theme: AppTheme.lightTheme (Material 3, seedColor: #1565C0)     |
+-------------------------------------------------------------------+
                                 |
                                 v
+-------------------------------------------------------------------+
|  _EntryList (StatelessWidget)                                    |
|  +-------------------------------------------------------------+  |
|  | AppBar: 居中标题 "量潮云工作台" (elevation: 0)                |  |
|  +-------------------------------------------------------------+  |
|  | ListView (padding: vertical 8)                              |  |
|  |   +-------------------------------------------------------+ |  |
|  |   | Card (elevation: 1, margin: H16 / V4)                 | |  |
|  |   |  ListTile (isThreeLine: true)                         | |  |
|  |   |   - title:    entry.name                              | |  |
|  |   |   - subtitle: "${entry.description}\n${entry.url}"    | |  |
|  |   |   - trailing: Icon(Icons.open_in_new, size: 18)       | |  |
|  |   |   - onTap:    openUrl(entry.url)                      | |  |
|  |   +-------------------------------------------------------+ |  |
|  +-------------------------------------------------------------+  |
+-------------------------------------------------------------------+
                                 |
                 openUrl(entry.url)
                                 |
         +-----------------------+-----------------------+
         | dart.library.js_interop 为真                      | 为假
         v                                               v
+-------------------------+                     +-------------------------+
| open_url_web.dart       |                     | open_url_io.dart        |
| window.open(url,_blank) |                     | developer.log(url)      |
+-------------------------+                     +-------------------------+
```

### 2.2 当前数据模型与接口对应

当前 `Entry` 定义在 `src/studio/lib/main.dart`，字段与 `provider` 云 API 2.0 的 `GET /products?surface=studio` 投影结果一一对应，后续接入服务端清单时无需改 UI 渲染层：

| **Studio 字段** | **类型** | **provider 对应字段** | **用途** |
|:----------------|:---------|:-----------------------|:---------|
| `name` | `String` | `name` | 卡片主标题 |
| `description` | `String` | `description` | 卡片副标题首行说明 |
| `url` | `String` | `url` | 卡片副标题次行展示及点击跳转地址 |

### 2.3 构建与部署链路

Studio 是纯 Web 静态站，推送 `studio/**` tag 后由 `.github/workflows/deploy-studio.yml` 自动构建并发布到阿里云 OSS 与 CDN：

```text
git tag studio/v0.1.0-alpha.2 && git push --tags
        |
        v
GitHub Actions: .github/workflows/deploy-studio.yml
  1. Setup Flutter 3.44.8（对齐 pubspec.yaml SDK ^3.11.5）
  2. flutter pub get && flutter build web --release
        |
        v
上传 OSS 桶 qtcloud-studio（静态网站托管 index.html / 404.html）
  ├── 哈希资源（assets/、canvaskit/ 等）
  │     Cache-Control: public, max-age=31536000
  └── 固定名入口（index.html、main.dart.js、flutter_bootstrap.js、
        flutter.js、manifest.json、version.json、
        flutter_service_worker.js、favicon.png、404.html）
        Cache-Control: no-cache
        |
        v
阿里云 CDN 目录刷新：https://studio.cloud.quanttide.com/
  （单域名证书由 acme.sh DNS-01 签发，续期自动重绑）
        |
        v
用户浏览器访问 https://studio.cloud.quanttide.com/
```

## 3. 0.2.0 路由设计与静态托管策略

### 3.1 路由结构

```text
/
├── /workspaces
└── /workspaces/:tenant
     ├── /overview
     ├── /products
     ├── /members
     └── /settings
```

URL 中的 `:tenant` 仅作路由定位信息，不能作为授权凭据；所有数据请求仍须由 Provider 校验 Membership 或其他授权主体。

### 3.2 静态托管刷新策略

当前部署链路（`manifests/terraform/studio.tf` 与 `.github/workflows/deploy-studio.yml`）使用阿里云 OSS 静态网站托管，且流水线显式上传了字面量 `404.html`。若直接启用 Path 路由，用户在子路由刷新或分享链接时 OSS 会返回 `404.html`。

落地时二选一：

- 方案 A（零基础设施改动）：第一阶段采用 Hash 路由（`/#/workspaces/:tenant/overview`），刷新永不 404；
- 方案 B（保留 Path 路由）：将 `deploy-studio.yml` 的 `404.html` 改为 SPA 回退页（或由 CDN 配置 404 改写至 `index.html`）。

## 4. 与 Provider API 的对应关系

### 4.1 数据来源映射

| **Studio 页面** | **数据来源** | **说明** |
|:----------------|:-------------|:---------|
| 工作空间选择 | `GET /tenants` | 当前用户可访问的 Tenant 列表 |
| 工作空间详情 | `GET /tenants/{tenant}` | Tenant 基本信息、所属组织与状态 |
| 管理系统 | `GET /products?surface=studio` + 租户可用范围 | 平台目录结合 Tenant 启用产品过滤 |
| 成员管理 | `GET /tenants/{tenant}/members` | 当前 Tenant 成员与角色 |
| 最近访问 | Studio 本地状态 | 第一阶段可暂缓 |

### 4.2 API 边界与最小补齐

`GET /products?surface=studio` 返回的是平台级产品目录，不代表当前 Tenant 一定拥有全部产品。前端不得自行推断租户可用范围，应由独立的 Tenant-Product 关联或租户产品投影给出。

对照当前 `provider` v2.0 实现，落地前建议做以下向后兼容的最小只读扩展（不引入写面）：

- `tenants/<租户>.json` 增加可选字段：`title`、`organization`（`{id, name}`）、`status`、`products`（产品 ID 列表）；
- `GET /tenants` 补充返回 `title`、`organization`、`status` 与可用产品数；
- 新增 `GET /tenants/{tenant}` 与 `GET /tenants/{tenant}/members` 两条只读接口，按现有角色矩阵鉴权。

## 5. 代码结构演进与 MVP 范围

### 5.1 目录结构

第一阶段保持依赖轻量（仅补充 `go_router` 与 `http`），不引入重型状态管理库，明确 Repository 与 UI 边界：

```text
src/studio/lib/
├── main.dart
├── app/
│   ├── app.dart
│   ├── router.dart
│   └── shell.dart
├── models/
│   ├── tenant.dart
│   ├── organization.dart
│   └── product.dart
├── data/
│   ├── workspace_repository.dart
│   └── product_repository.dart
├── pages/
│   ├── workspace_select_page.dart
│   ├── workspace_overview_page.dart
│   ├── products_page.dart
│   ├── members_page.dart
│   └── settings_page.dart
├── widgets/
│   ├── app_sidebar.dart
│   ├── app_header.dart
│   ├── workspace_switcher.dart
│   └── product_card.dart
└── theme/
    └── app_theme.dart
```

### 5.2 MVP 实施清单（0/13）

- 基础框架：建立全局顶部导航、建立 Tenant 工作空间侧边栏、建立统一页面容器和主题；
- 工作空间：实现工作空间选择页、实现工作空间总览页、实现 Tenant 切换；
- 管理系统：重构管理系统卡片、保留当前身份云入口、为后续产品目录接入预留数据接口；
- 状态处理：无 Tenant 空状态、单 Tenant 自动进入、多 Tenant 选择、加载与错误状态。

第一阶段可先用本地 Mock 数据完成 UI，但须通过 Repository 隔离并在界面诚实标注演示数据，避免页面直接依赖硬编码常量。

## 6. 设计原则与落地约束

1. Tenant First：工作空间是 Studio 的第一层组织单位；
2. Organization as Ownership：Organization 表示归属关系，不自动继承访问权限；
3. Product as Capability：管理系统是 Tenant 内可用的业务管理能力；
4. Workspace Scoped Navigation：侧边导航与主内容始终属于当前 Tenant；
5. Authorization by Provider：前端展示不能代替服务端授权；
6. Business Logic Remains Independent：具体业务管理仍由各云自己的后台负责。

落地时同时遵守仓库 `AGENTS.md` 的交互设计原则：正文 `≥ 14px`、辅助文字 `≥ 12px`；每个可点击控件必须有明确回应，未实现真实操作的页面不放假按钮；上线时同步更新 `src/site/src/App.tsx` 中过时的 CoWork 工作台文案。
