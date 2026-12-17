# 云 API 参考

- 服务：`qtcloud provider`
- 版本：`2.0`
- 更新日期：`2026-12-17`

相对上一版的主要变化：

- 项目成为可管理的资源：新增创建、修改、删除项目的接口，项目有显示名和说明；
- 类别可在项目内启用和停用：启用时校验词表并建目录，不必每次修改结构清单；
- 类别词表带说明：清单里的 `categories` 从字符串数组改为对象数组；
- 写入资源前项目必须已存在：不再由写入资源自动建项目。

## 1. 概述

桶内路径为 `<租户>/<项目>/<类别>/<资源>`。接口分为租户、项目、类别、资源、结构清单与产品入口六组，另提供健康检查端点。

## 2. 基础信息

- 基址：本地默认 `http://127.0.0.1:8080`（`LISTEN_ADDR` 可改）；线上部署在阿里云 FC，地址取 `terraform output fc_http_url`；
- 网关：`https://api.quanttide.com/qtcloud` 尚未接入网关；
- 路径约定：根级资源路径，不带版本前缀；
- 响应格式：默认 `application/json; charset=utf-8`，资源正文支持 `text/markdown; charset=utf-8`；
- 健康检查：`GET /healthz` 返回 `{"status":"ok","driver":"file|oss"}`；
- CORS：读接口回写白名单来源并处理 `OPTIONS` 预检。

CORS 白名单来源为 `https://cloud.quanttide.com`、`https://lite.cloud.quanttide.com` 与 `https://studio.cloud.quanttide.com`。

## 3. 鉴权

请求头：`Authorization: Bearer <token>`。

角色：

- `admin`：租户管理员，可管理租户下的项目、类别与资源；
- `owner`：租户所有者，权限同 `admin`；
- `member`：租户成员，可读写已启用类别下的资源；
- `agent`：绑定到单个项目的 agent 凭据，仅可读写该项目下的资源；
- 管理口令：平台级管理凭据，用于结构清单、产品入口、项目与类别管理及跨租户操作。

租户选择使用请求头 `X-Qtcloud-Tenant: <租户名>`：

- 凭据对应多个租户时必须携带，否则返回 `400 tenant_required`；
- 管理口令请求必须携带。

## 4. 错误码

错误响应体：

```json
{
  "error": {
    "code": "invalid_request",
    "message": "name must match ^[a-z0-9][a-z0-9-]*$"
  }
}
```

| **HTTP** | **code** | **场景** |
|:---------|:---------|:--------|
| 400 | `invalid_request` | 参数或请求体校验不通过（如名称不合法） |
| 400 | `tenant_required` | 凭据对应多个租户或使用管理口令时未携带 `X-Qtcloud-Tenant` |
| 400 | `category_unknown` | 启用类别或创建项目时，类别不在结构清单词表内 |
| 401 | — | 缺少凭据或凭据无效 |
| 403 | — | 凭据有效但无对应操作权限 |
| 404 | — | 路径不存在，或项目、类别、资源、产品不存在（含 `surface` 取值非法） |
| 409 | `conflict` | 资源状态冲突（项目已存在、删除非空项目未带 `force=1`、停用非空类别） |
| 409 | `etag_mismatch` | 写入资源时 `If-Match` 与当前对象 ETag 不符 |
| 412 | — | 结构清单不存在（应用清单时） |
| 413 | — | 资源正文超过 1 MiB 且以 JSON 形态请求 |
| 500 | — | 服务端或存储层错误 |
| 502 | — | 上游身份服务不可用 |

## 5. 租户

### 5.1 列出租户

`GET /tenants`

响应 `200`：

```json
{
  "tenants": [
    { "name": "example-tenant", "role": "owner" }
  ]
}
```

## 6. 项目

### 6.1 列出项目

`GET /projects`

查询参数：

- `withCounts`：可选，传 `1` 时统计并返回 `resources` 与 `updatedAt`；未设置时不返回这两个字段。

响应 `200`：

```json
{
  "tenant": "example-tenant",
  "projects": [
    {
      "name": "demo",
      "title": "Demo",
      "description": "示例项目的工作记录",
      "categories": ["journal", "profile"],
      "createdAt": "2026-11-02T10:00:00+08:00",
      "updatedAt": "2026-12-17T14:55:00+08:00"
    }
  ]
}
```

### 6.2 创建项目

`POST /projects`

权限：`admin`、`owner`、管理口令。

请求体：

```json
{
  "name": "demo",
  "title": "Demo",
  "description": "示例项目的工作记录",
  "categories": ["journal", "profile"]
}
```

响应 `201`：`Project` 对象。

错误：`400` 名称不合法或类别不在词表内；`409 conflict` 项目已存在。

### 6.3 获取项目

`GET /projects/{project}`

路径参数：`project` 为项目标识。

查询参数：`withCounts`，同 6.1。

响应 `200`：`Project` 对象。

错误：`404`。

### 6.4 修改项目

`PATCH /projects/{project}`

权限：`admin`、`owner`、管理口令。

请求体：只传需要修改的字段（`title`、`description`、`categories`），`name` 不能修改。

响应 `200`：更新后的 `Project` 对象。

错误：`400` 类别不在词表内或字段不合法；`404`。

### 6.5 删除项目

`DELETE /projects/{project}`

权限：`admin`、`owner`、管理口令。

查询参数：`force`，传 `1` 时强制删除非空项目。

说明：项目非空且未带 `force=1` 时返回 `409 conflict`。

响应：`204`。

错误：`404`；`409 conflict`。

## 7. 类别

类别名必须来自结构清单的词表（见第 9 节）。在某个项目里启用后，才能向该类别写入资源。

### 7.1 列出项目内的类别

`GET /projects/{project}/categories`

查询参数：`withCounts`，同 6.1。

响应 `200`：

```json
{
  "project": "demo",
  "categories": [
    {
      "name": "journal",
      "title": "日志",
      "resources": 108,
      "updatedAt": "2026-12-17T14:55:00+08:00"
    }
  ]
}
```

错误：`404` 项目不存在。

### 7.2 获取类别

`GET /projects/{project}/categories/{category}`

查询参数：`withCounts`，同 7.1。

响应 `200`：`Category` 对象。

错误：`404` 项目不存在，或该项目未启用该类别。

### 7.3 在项目内启用类别

`PUT /projects/{project}/categories/{category}`

权限：`admin`、`owner`、管理口令。

请求体：无。

说明：校验类别在词表内，创建对应的目录对象。重复调用无效果。

响应 `200`：`Category` 对象。

错误：`400 category_unknown`；`404` 项目不存在。

### 7.4 在项目内停用类别

`DELETE /projects/{project}/categories/{category}`

权限：`admin`、`owner`、管理口令。

说明：类别下有资源时返回 `409 conflict`，需要先删除资源。

响应：`204`。

错误：`404`；`409 conflict`。

## 8. 资源

所有响应头：`Cache-Control: private, no-store`。

### 8.1 列出资源

`GET /projects/{project}/categories/{category}/resources`

查询参数：

- `prefix`：可选，按资源名前缀过滤；
- `limit`：可选，单页条数上限；
- `cursor`：可选，上一页返回的 `nextCursor`。

响应 `200`：

```json
{
  "project": "demo",
  "category": "journal",
  "resources": [
    {
      "name": "2026-12-17.md",
      "size": 1834,
      "etag": "5A2F1C0B8E1F2C9D1B6F0E2C3A4B5C6D",
      "updatedAt": "2026-12-17T09:12:00+08:00"
    }
  ],
  "nextCursor": "eyJrZXkiOiIuLiJ9"
}
```

`nextCursor` 为空表示最后一页。

错误：`404`。

### 8.2 获取资源

`GET /projects/{project}/categories/{category}/resources/{resource}`

路径参数：`project`、`category`、`resource`。

查询参数：`raw`，传 `1` 时直接返回资源原文（`Content-Type: text/markdown; charset=utf-8`）。

响应 `200`（JSON 形态）：

```json
{
  "name": "2026-12-17.md",
  "size": 1834,
  "etag": "5A2F1C0B8E1F2C9D1B6F0E2C3A4B5C6D",
  "updatedAt": "2026-12-17T09:12:00+08:00",
  "contentType": "text/markdown; charset=utf-8",
  "content": "# 2026-12-17\n\n正文"
}
```

约束：正文超过 1 MiB 时，JSON 形态返回 `413`，只能使用 `raw=1`。

错误：`404`；`413`。

### 8.3 写入资源

`PUT /projects/{project}/categories/{category}/resources/{resource}`

权限：`member`、`admin`、`owner`、该项目的 `agent` 凭据、管理口令。

请求头：

- `Content-Type: text/markdown; charset=utf-8`；
- `If-Match: <etag>`：可选，乐观锁校验当前对象 ETag。

请求体：正文本身。

说明：整份覆盖。对象不存在时新建。项目或类别未启用时返回 `404`。

响应 `200`：

```json
{
  "name": "2026-12-17.md",
  "size": 1834,
  "etag": "1A2B3C4D5E6F7A8B9C0D1E2F3A4B5C6D",
  "updatedAt": "2026-12-17T15:02:00+08:00"
}
```

错误：`404`；`409 etag_mismatch`。

### 8.4 删除资源

`DELETE /projects/{project}/categories/{category}/resources/{resource}`

权限：同 8.3。

响应：`204`。

说明：幂等，资源不存在也返回 `204`。

## 9. 结构清单

### 9.1 获取清单

`GET /metadata`

权限：管理口令。

响应 `200`：

```json
{
  "schema": "qtcloud.tenancy/1",
  "bucket": "qtcloud-provider",
  "path_rule": "<租户>/<项目>/<类别>/<资源>",
  "levels": [
    { "level": 1, "unit": "租户", "meaning": "隔离单位" },
    { "level": 2, "unit": "项目", "meaning": "租户内的项目" },
    { "level": 3, "unit": "类别", "meaning": "内容类别" }
  ],
  "categories": [
    { "name": "journal", "title": "日志", "description": "按日的工作记录" },
    { "name": "profile", "title": "画像", "description": "人物或项目画像" },
    { "name": "roadmap", "title": "路线", "description": "规划与路线图" }
  ],
  "collections": [
    { "name": "products", "keys": "products/<id>.json", "tenant": null }
  ]
}
```

### 9.2 一致性检查

`GET /metadata/check`

权限：管理口令。

响应 `200`：

```json
{
  "ok": false,
  "missing": ["example-org/"],
  "unexpected": ["example-tenant/demo/old-journal/"],
  "checked": 7
}
```

### 9.3 更新清单

`PUT /metadata`

权限：管理口令。

请求体：完整的 `Metadata` 对象。

校验规则：

- `schema` 必须为 `qtcloud.tenancy/1`；
- `bucket` 必须与当前桶一致；
- `path_rule` 段数必须等于 `levels` 条数；
- `levels[].level` 必须为从 1 开始的连续整数；
- 名称只能包含小写字母、数字和连字符；
- `categories[].name` 不能重复；
- 更新后的词表必须包含所有项目已启用的类别。

响应 `200`：更新后的 `Metadata` 对象。

### 9.4 应用清单

`POST /metadata/apply`

权限：管理口令。

说明：为每个已启用类别的项目补齐缺失的目录对象。只增不删，幂等。

响应 `200`：

```json
{
  "applied": ["example-tenant/demo/journal/"],
  "unchanged": 5,
  "unexpected": ["example-tenant/demo/old-journal/"]
}
```

错误：`412` 结构清单不存在。

## 10. 产品入口

读接口响应头：`Cache-Control: public, max-age=60`。

### 10.1 列出产品

`GET /products`

查询参数：`surface`，取 `lite`、`studio` 或 `site`。

响应 `200`：

```json
[
  {
    "id": "auth",
    "name": "身份云 Lite",
    "description": "自己的账号：登录后查看与修改个人信息",
    "url": "https://lite.auth.cloud.quanttide.com/",
    "status": "live"
  }
]
```

结果按 `order` 升序排列。

错误：`404` `surface` 取值非法。

### 10.2 获取产品

`GET /products/{product}`

响应 `200`：`Product` 对象。

错误：`404`。

### 10.3 创建或更新产品

`PUT /products/{product}`

权限：管理口令。

请求体：

```json
{
  "id": "auth",
  "name": "身份云",
  "surfaces": {
    "lite": {
      "name": "身份云 Lite",
      "description": "自己的账号：登录后查看与修改个人信息",
      "url": "https://lite.auth.cloud.quanttide.com/",
      "status": "live",
      "order": 1
    }
  }
}
```

校验规则：

- `id` 必填，不能含 `/`，必须与路径一致；
- `surfaces` 的键只能是 `lite`、`studio`、`site`；
- `status` 只能为 `live` 或 `planned`；
- `status` 为 `live` 时，`url` 必填且必须为 `https`。

响应 `200`：`Product` 对象。

### 10.4 更新单端入口

`PUT /products/{product}/surfaces/{surface}`

权限：管理口令。

请求体：`SurfaceEntry` 对象。

响应 `200`：`Product` 对象。

错误：`404` 产品不存在。

### 10.5 下架单端入口

`DELETE /products/{product}/surfaces/{surface}`

权限：管理口令。

响应：`204`。

## 11. 数据模型

### Tenant

| **字段** | **类型** | **说明** |
|:---------|:---------|:---------|
| `name` | string | 租户标识 |
| `role` | string | 当前凭据在该租户下的角色 |

### Project

| **字段** | **类型** | **说明** |
|:---------|:---------|:---------|
| `name` | string | 项目标识，小写字母、数字与连字符，创建后不可修改 |
| `title` | string | 项目显示名 |
| `description` | string | 项目说明 |
| `categories` | array | 该项目已启用的类别名列表 |
| `createdAt` | string | 创建时间（ISO 8601） |
| `updatedAt` | string | 最近更新时间，仅在 `withCounts=1` 时返回 |

### Category

| **字段** | **类型** | **说明** |
|:---------|:---------|:---------|
| `name` | string | 类别标识，来自结构清单词表 |
| `title` | string | 类别显示名，来自结构清单词表 |
| `resources` | number | 资源数，仅在 `withCounts=1` 时返回 |
| `updatedAt` | string | 最近更新时间，仅在 `withCounts=1` 时返回 |

### Resource

| **字段** | **类型** | **说明** |
|:---------|:---------|:---------|
| `name` | string | 资源文件名 |
| `size` | number | 正文字节数 |
| `etag` | string | 对象 ETag，用于 `If-Match` 校验 |
| `updatedAt` | string | 最后写入时间（ISO 8601） |
| `contentType` | string | 内容类型，单条 JSON 形态返回 |
| `content` | string | 正文内容，单条 JSON 形态且不超过 1 MiB 时返回 |

### ResourceList

| **字段** | **类型** | **说明** |
|:---------|:---------|:---------|
| `project` | string | 所属项目标识 |
| `category` | string | 所属类别标识 |
| `resources` | array | `Resource` 元信息数组 |
| `nextCursor` | string | 下一页游标，为空表示最后一页 |

### Metadata

| **字段** | **类型** | **说明** |
|:---------|:---------|:---------|
| `schema` | string | 清单格式版本，固定为 `qtcloud.tenancy/1` |
| `bucket` | string | 目标桶名 |
| `path_rule` | string | 桶内路径规则 |
| `levels` | array | `Level` 数组 |
| `categories` | array | `CategoryVocabulary` 数组 |
| `collections` | array | `Collection` 数组 |

### Level

| **字段** | **类型** | **说明** |
|:---------|:---------|:---------|
| `level` | number | 层级序号，从 1 开始连续递增 |
| `unit` | string | 层级单位名称 |
| `meaning` | string | 层级含义说明 |

### CategoryVocabulary

| **字段** | **类型** | **说明** |
|:---------|:---------|:---------|
| `name` | string | 类别标识，小写字母、数字与连字符，不可重复 |
| `title` | string | 类别显示名 |
| `description` | string | 类别说明 |

### Collection

| **字段** | **类型** | **说明** |
|:---------|:---------|:---------|
| `name` | string | 集合名称 |
| `keys` | string | 对象键模板 |
| `tenant` | string \| null | 归属租户，平台级集合为 `null` |

### Product

| **字段** | **类型** | **说明** |
|:---------|:---------|:---------|
| `id` | string | 产品标识 |
| `name` | string | 产品名称 |
| `surfaces` | object | 各端入口映射，键为 `lite`、`studio`、`site`，值为 `SurfaceEntry` |

### SurfaceEntry

| **字段** | **类型** | **说明** |
|:---------|:---------|:---------|
| `name` | string | 该端展示名，缺省回退产品名 |
| `description` | string | 该端入口说明 |
| `url` | string | 入口地址，`status` 为 `live` 时必填且须为 `https` |
| `status` | string | 上线状态，`live` 或 `planned` |
| `order` | number | 该端内展示顺序，升序 |

## 12. 待确认

- 基础信息：正式网关地址与路径前缀；
- 鉴权与错误码：各角色（`admin` / `owner` / `member` / `agent`）的完整读写权限矩阵、agent 凭据形态，以及 `401` / `403` / `412` / `502` 的具体 `code` 枚举；
- 项目接口：`POST /projects` 与 `PATCH /projects/{project}` 各字段的必填性与默认值，`withCounts=1` 超过计数上限时的响应约定；
- 资源接口：`GET .../resources` 的 `limit` 默认值与上限、`raw=1` 是否同时支持 `Accept: text/markdown`；
- 产品接口：`GET /products` 省略 `surface` 时的行为，以及 `GET /products/{product}` 是否保留种子回退；
- 数据模型：各字段的必填性、可空性及 `Collection` 是否保留 `kind` / `owner` / `note` / `status` 等扩展字段。
