# Studio 开发者设计

本页面向开发者，记录量潮云工作台（`src/studio/`，`qtcloud_studio`）的信息架构基线、工作台布局与实施优先级。页面线框与交互描述见 [Studio 页面参考](../api-references/studio.md)。

Studio 定位为：以 Tenant 为工作空间边界，以 Project 和 Product 为两大独立业务领域的管理工作台。它不再沿用“总览—管理系统—成员管理”的通用管理后台结构，而是从真实业务实体出发组织导航和页面。

## 1. 整体信息架构

```text
Studio
├── Tenant Selector
│   └── 按 Organization 分组展示可访问的 Tenant
└── Current Tenant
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
        └── Tenant Information
```

Overview 是当前 Tenant 的业务概览，不是管理系统入口集合。

## 2. 整体页面布局

采用固定的工作台布局：顶部负责上下文，左侧负责业务导航，右侧负责业务内容。

```text
┌──────────────────────────────────────────────────────────────┐
│  QuantTide Studio       Organization / Tenant       Account  │
├───────────────┬──────────────────────────────────────────────┤
│               │                                              │
│  WORKSPACE    │                                              │
│               │              Main Content                    │
│  Overview     │                                              │
│               │                                              │
│  Projects     │                                              │
│               │                                              │
│  Products     │                                              │
│               │                                              │
│               │                                              │
│  ───────────  │                                              │
│  Settings     │                                              │
│               │                                              │
└───────────────┴──────────────────────────────────────────────┘
```

- 顶栏高度 56px；
- 侧边栏宽度 224px；
- 主内容区自适应，设置合理的最大内容宽度；
- 侧边栏固定，业务内容区域独立滚动；
- Project 和 Product 的导航入口始终并列显示。

## 3. 核心页面设计

### 3.1 Tenant Overview

首页不再展示身份云、课程云等平台产品入口，而是展示当前 Tenant 内真实的业务对象。

```text
Overview

当前工作空间
Tenant Name
Tenant Description

Projects
├── 项目数量
├── 最近更新的项目
└── View all projects

Products
├── 产品数量
├── 最近更新的产品
└── View all products

Recent Activity
└── 最近操作记录（具备真实数据后再展示）
```

不必为了让首页丰富而增加没有可靠数据来源的统计指标。

### 3.2 Projects

Project 是现有 API 已经支持的核心业务对象。

列表：

```text
Projects                                  + Create Project

Manage projects in this workspace.

Name              Description        Categories    Updated
Project A         ...                4             ...
Project B         ...                2             ...
Project C         ...                6             ...
```

Project Detail：

```text
Project Name

Overview | Categories | Resources

Overview
├── Name
├── Title
├── Description
└── Metadata
```

Categories 页面负责管理项目启用的 Category。Resources 页面负责浏览和管理资源，支持 Markdown 编辑、分页和乐观锁。

这里的页面直接对应现有 API：

- `GET /projects`
- `GET /projects/{project}`
- `GET /projects/{project}/categories`
- `GET /projects/{project}/categories/{category}/resources`

### 3.3 Products

Product 是与 Project 独立的业务领域。

列表：

```text
Products                                  + Create Product

Manage products in this workspace.

Name              Description             Updated
Product A         ...                     ...
Product B         ...                     ...
Product C         ...                     ...
```

Product Detail：

```text
Product Name

Overview | ...

Overview
├── Name
├── Description
└── Product-specific information
```

这里暂时不复制 Project 的 Category / Resource 结构。Product 的领域模型尚未定义，等模型确定后再设计详情页。

Tenant Product 不能直接使用现有 `/products` 平台产品目录接口，需要独立的业务 API。

### 3.4 Tenant Settings

设置页保持简单：

```text
Settings

Workspace
├── Tenant Name
├── Tenant ID
└── Organization
```

成员管理暂不放入正式导航，因为现有 API 参考尚未包含 Membership API。等成员模型和接口明确后，再加入 Members 页面。

## 4. 导航结构

```text
QuantTide Studio

Tenant First

CURRENT TENANT

Organization / Tenant Name

切换工作空间

Overview

Projects

Products

Settings
```

## 5. 实施优先级

分三个阶段推进，避免一次性扩展过多页面。

| **阶段** | **页面** | **数据支撑** |
|:--------|:--------|:------------|
| P0 | Tenant 选择、Overview、Projects 列表 | 现有 API |
| P1 | Project 详情、Categories、Resources | 现有 API |
| P2 | Products 列表、详情、Settings | 需要补充领域模型和 API |

核心架构判断：Studio 不应成为量潮云所有平台产品的导航目录，而应成为 Tenant 内业务对象的工作台。Project 和 Product 是两个真正的业务入口，平台级 Metadata、产品目录等管理能力不应混入普通 Tenant 的日常工作流。

这套架构作为新的信息架构基线。后续最值得先确定的是 Product 的领域模型，而不是继续扩展页面数量。
