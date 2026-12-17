# Studio 开发者设计

本页面向开发者，记录量潮云工作台（`src/studio/`，`qtcloud_studio`）的信息架构基线、工作台布局与实施优先级。页面线框、接口与交互描述见 [Studio 接口参考](../api-references/studio.md)。`0.1.0-beta.3` 已按本基线落地 P0、P1、P2 页面，数据全部来自 Provider 云 API，通过构建参数 `QTCLOUD_API_BASE` 与 `QTCLOUD_AUTH_BASE` 配置；登录态接入身份云 OAuth 密码登录，组织产品业务 API 待接入。

Studio 定位为：以 Organization 为第一层组织单位，组织下设置项目看板与产品看板。它不再沿用“总览—管理系统—成员管理”的通用管理后台结构，而是从真实业务实体出发组织导航和页面。

Provider 当前以租户（tenant）作为隔离单位，Studio 在此版本将租户映射为组织；`X-Qtcloud-Tenant` 请求头与 `/tenants` 接口保持不变。

## 1. 整体信息架构

```text
Studio
├── Organization Selector
│   └── 展示可访问的 Organization
└── Current Organization
    ├── Overview
    ├── Projects
    │   ├── Project List
    │   ├── Create Project
    │   └── Project Detail
    │       ├── Overview
    │       ├── Categories
    │       └── Resources
    │           └── Resource Editor
    ├── Products
    │   ├── Product List
    │   ├── Create Product
    │   └── Product Detail
    │       └── Product-specific information
        └── Settings
        └── Organization Information
```

Overview 是当前组织的业务概览，不是管理系统入口集合。

## 2. 整体页面布局

采用固定的工作台布局：顶部负责上下文，左侧负责业务导航，右侧负责业务内容。

```text
┌──────────────────────────────────────────────────────────────┐
│  量潮云 Studio       组织：创始团队              个人菜单     │
├───────────────┬──────────────────────────────────────────────┤
│  当前组织     │                                              │
│  创始团队     │                                              │
│  example-tenant                                              │
│  所有者       │              主内容区                        │
│               │                                              │
│  概览         │                                              │
│  项目看板     │                                              │
│  产品看板     │                                              │
│               │                                              │
│  设置         │                                              │
└───────────────┴──────────────────────────────────────────────┘
```

- 顶栏高度 56px；
- 侧边栏宽度 224px；
- 主内容区自适应，设置合理的最大内容宽度；
- 侧边栏固定，业务内容区域独立滚动；
- 项目看板与产品看板的导航入口始终并列显示。

## 3. 核心页面设计

### 3.1 组织概览

首页不再展示身份云、课程云等平台产品入口，而是展示当前组织内真实的业务对象。

```text
概览

当前组织
组织名称
组织说明
组织标识
我的角色

项目看板
├── 项目数量
├── 最近更新的项目
└── 查看全部

产品看板
├── 产品数量
├── 最近更新的产品
└── 查看全部

最近活动
└── 操作记录（具备真实数据后再展示）
```

不必为了让首页丰富而增加没有可靠数据来源的统计指标。

### 3.2 项目看板

Project 是现有 API 已经支持的核心业务对象。

```text
项目看板                                  + 新建项目

管理当前组织中的项目。

名称              说明              分类      更新时间
identity          身份云            2         2026-12-17
course            课程云            1         2026-12-16
recruitment       招聘云            1         2026-12-15
```

项目详情：

```text
项目名称

概览 | 分类 | 资源

概览
├── 名称
├── 标题
├── 说明
├── 创建时间
├── 更新时间
└── 元数据
```

分类页面负责管理项目启用的 Category。资源页面负责浏览和管理资源，支持 Markdown 编辑、分页和乐观锁。

这里的页面直接对应现有 API：

- `GET /projects`
- `GET /projects/{project}`
- `GET /projects/{project}/categories`
- `GET /projects/{project}/categories/{category}/resources`

### 3.3 产品看板

Product 是与 Project 独立的业务领域。

```text
产品看板

当前组织可用的产品。

名称              说明                    状态
产品 A            ...                     可访问
产品 B            ...                     规划中
```

产品看板只读展示 Provider 产品入口清单（`/products?surface=studio`）。

产品详情：

```text
产品名称

概览
├── 名称
├── 说明
├── 状态
└── 入口地址
```

这里暂时不复制 Project 的 Category / Resource 结构。组织产品写接口与详情字段待 Provider 补齐。

### 3.4 组织设置

设置页保持简单：

```text
设置

组织信息
├── 名称
├── 标识
├── 我的角色
└── 状态
```

成员管理暂不放入正式导航，因为现有 API 参考尚未包含 Membership API。等成员模型和接口明确后，再加入成员页面。

## 4. 导航结构

```text
QuantTide Studio

Organization First

CURRENT ORGANIZATION

组织名称

切换组织

概览

项目看板

产品看板

设置
```

## 5. 实施优先级

分三个阶段推进，避免一次性扩展过多页面。

| **阶段** | **页面** | **数据支撑** |
|:--------|:--------|:------------|
| P0 | 组织选择、概览、项目列表 | 现有 API |
| P1 | 项目详情、分类、资源 | 现有 API |
| P2 | 产品列表、详情、设置 | 需要补充领域模型和 API |

核心架构判断：Studio 不应成为量潮云所有平台产品的导航目录，而应成为组织内业务对象的工作台。Project 和 Product 是两个真正的业务入口，平台级 Metadata、产品目录等管理能力不应混入普通组织的日常工作流。

这套架构作为新的信息架构基线，`0.1.0-beta.3` 已按三个阶段落地。后续最值得先确定的是 Product 的领域模型，而不是继续扩展页面数量。

## 6. 登录态与错误展示约定

未登录时展示登录页，账号密码提交身份云 `POST /oauth/token`（`grant_type=password`），访问令牌写入浏览器本地存储，Provider 请求携带 `Authorization: Bearer <token>`；个人菜单提供“退出登录”。任一接口返回 401 时清除本地令牌并回到登录页，提示“登录状态已失效，请重新登录后再试。”。

页面只展示用户可读的错误文案，统一由数据层的 `repositoryErrorMessage` 输出；不包含接口路径、HTTP 状态码、响应原文或异常对象。状态码在数据层映射为登录失效、无权限、不存在、冲突、校验失败、限流、服务不可用与网络异常等分类，未知异常折叠为“操作未能完成，请稍后重试。”。资源保存冲突单独使用 `ResourceConflictException`，提示重新加载后再保存。
