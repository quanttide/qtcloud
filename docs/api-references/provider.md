# 云 API 参考

## 1. 概述

桶内路径为 `<租户>/<项目>/<类别>/<资源>`。接口分为租户、项目、类别、资源、结构清单、应用入口、Pi Agent 与对话八组，另提供健康检查端点。

项目、类别与资源一组是过渡接口：项目名即 qtcloud-work 的工作区名，类别与资源经工作区 API（`/workspaces/{workspace}/categories/{category}/artifacts/{artifact}`）读写；相关端点继续兼容到 v0.2.0，响应回带 `Deprecation: true` 与 `X-Qtcloud-Deprecation` 头。应用入口以 `/apps` 为准，旧 `/products` 路径同样兼容到 v0.2.0。

## 2. 基础信息

- 基址：本地默认 `http://127.0.0.1:8080`（`LISTEN_ADDR` 可改）；线上网关 `https://api.quanttide.com/qtcloud`，后端为 FC HTTP 触发器；
- 网关：`api.quanttide.com` 的 `qtcloud` 分组已接入 provider 路由，透传 `Authorization`、`X-Qtcloud-Tenant`、`If-Match` 与查询参数；
- 路径约定：根级资源路径，不带版本前缀；
- 响应格式：默认 `application/json; charset=utf-8`，资源正文支持 `text/markdown; charset=utf-8`；
- 健康检查：`GET /healthz` 返回 `{"status":"ok","driver":"file|oss"}`；
- Pi Agent 与对话：由 `QTCLOUD_PI_BASE_URL` 配置的 qtcloud-pi 服务提供执行能力，未配置时相关接口回 `503 service_unavailable`；
- 工作区上下文：由 `QTCLOUD_WORK_BASE_URL` 配置 qtcloud-work provider 基址（线上经网关 `https://api.quanttide.com/qtcloud-work`）、`QTCLOUD_WORK_TOKEN` 配置工作区接口令牌；未配置时对话带 `workspace` 或访问项目资源回 `503 service_unavailable`；
- CORS：读接口回写白名单来源并处理 `OPTIONS` 预检；
- 弃用标记：过渡端点响应带 `Deprecation: true` 与 `X-Qtcloud-Deprecation: <替代路径或下线说明>`。

CORS 白名单来源为 `https://cloud.quanttide.com`、`https://lite.cloud.quanttide.com` 与 `https://studio.cloud.quanttide.com`。

## 3. 鉴权

请求头：`Authorization: Bearer <token>`。任何凭据均不接受 URL 查询参数传递。

公开读接口（`GET /healthz`、`GET /apps`、`GET /apps/{app}` 及对应 `OPTIONS` 预检，旧 `/products*` 同）无需鉴权。其余接口按凭据类型鉴权：

- 管理口令（`QTCLOUD_ADMIN_TOKEN`）：平台级管理凭据，用于结构清单、应用入口写面、项目与类别管理及跨租户操作；租户级接口必须携带 `X-Qtcloud-Tenant`；
- 身份云 JWT（`qtcloud-auth` 签发的 RS256 JWT）：在 provider 进程内本地验签，取 `sub` 查桶内 `tenants/<租户>.json` 判定角色；
- 身份云个人访问令牌（`qtpat_*`，由 `qtcloud-auth login` 签发）：provider 带令牌调用身份云 `GET /userinfo` 取 `sub`，再按 `tenants/<租户>.json` 判定角色；未配置 `QTCLOUD_AUTH_BASE_URL` 时不接受 PAT；
- 本地验签仅校验签名、`exp`/`nbf` 及可选 `iss`/`aud`，不调 `/userinfo`；PAT 无法本地验签，每次请求向身份云确认，上游不可用时返回 `502 auth_upstream_unavailable`；
- 项目级 `agent` 凭据（`qtpt_*`）：绑定到单个项目，仅可读写该项目下的类别与资源，越项目或访问管理面、结构清单、应用写面一律返回 `403`。

角色权限矩阵：

| **操作** | **管理口令** | **admin / owner** | **member** | **agent** |
|:---------|:-------------|:------------------|:-----------|:----------|
| 结构清单（`/metadata*`）与应用写面（`PUT/DELETE /apps*`，旧 `/products*` 同） | 允许 | 403 | 403 | 403 |
| 列出租户（`GET /tenants`） | 全部租户 | 所属租户 | 所属租户 | 绑定租户 |
| 项目与类别管理（`POST/PATCH/DELETE /projects*`、`PUT/DELETE .../categories/*`） | 允许 | 允许 | 403 | 403 |
| 项目凭据管理（`/projects/{project}/tokens*`） | 允许 | 允许 | 403 | 403 |
| 读项目与类别（`GET /projects*`、`GET .../categories*`） | 允许 | 允许 | 允许 | 仅绑定项目 |
| 资源读写删（`GET/PUT/DELETE .../resources*`） | 允许 | 允许 | 允许 | 仅绑定项目 |
| Agent 创建、对话、文件与删除（`/projects/{project}/agents*`） | 允许 | 允许 | 允许 | 仅绑定项目 |
| 对话、消息与工作区（`/chat*`） | 允许 | 允许 | 允许 | 403 |

项目、类别、资源与项目级 Agent 相关行是过渡权限，v0.2.0 随项目一起下线。

租户选择使用请求头 `X-Qtcloud-Tenant: <租户名>`：

- 身份云 JWT 或个人访问令牌仅归属单个租户时可省略该头；归属多个租户且未携带时返回 `400 tenant_required`；携带无权租户时返回 `403 forbidden`；
- 管理口令请求必须携带该头，缺失时返回 `400 tenant_required`；
- `agent` 凭据默认使用绑定租户，若携带不匹配的租户头返回 `403 forbidden`。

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
| 400 | `invalid_request` | 参数或请求体校验不通过（如名称不合法、JSON 格式错、非法 `limit`/`cursor`） |
| 400 | `tenant_required` | 凭据对应多个租户或使用管理口令时未携带 `X-Qtcloud-Tenant` |
| 400 | `category_unknown` | 启用类别或创建、修改项目时，类别不在结构清单词表内 |
| 401 | `unauthorized` | 缺少凭据、凭据无效、签名错误或管理口令未配置 |
| 401 | `token_expired` | 身份云 JWT、个人访问令牌或项目级 `agent` 凭据已过期 |
| 403 | `forbidden` | 凭据有效但无对应操作权限、越租户、agent 越项目或非白名单 CORS 预检 |
| 404 | `not_found` | 路径不存在，或项目、类别、资源、应用、对话不存在（含 `surface` 取值非法） |
| 409 | `conflict` | 资源状态冲突（项目已存在、删除非空项目未带 `force=1`、停用非空类别） |
| 409 | `etag_mismatch` | 写入资源时 `If-Match` 与当前对象 ETag 不符 |
| 412 | `metadata_missing` | 结构清单不存在（应用清单或依赖清单的写接口） |
| 413 | `payload_too_large` | 资源正文超过 1 MiB 且以 JSON 形态请求 |
| 500 | `internal_error` | 服务端或存储层错误 |
| 502 | `auth_upstream_unavailable` | JWKS 上游身份服务不可用 |
| 502 | `upstream_unavailable` | qtcloud-pi 上游调用失败 |
| 503 | `service_unavailable` | 未配置 `QTCLOUD_PI_BASE_URL`，Agent 与对话能力未启用 |

## 5. 租户

### 5.1 列出租户

`GET /tenants`

权限：管理口令、身份云 JWT、个人访问令牌、`agent` 凭据。

响应 `200`：

```json
{
  "tenants": [
    { "name": "example-tenant", "role": "owner" }
  ]
}
```

管理口令返回桶内 `tenants/` 已登记的全部租户（角色为 `admin`）；身份云 JWT 与个人访问令牌返回当前 `sub` 所属的租户与角色；`agent` 凭据返回绑定租户（角色为 `agent`）。

## 6. 项目（过渡，v0.2.0 下线）

项目元数据落桶键为 `projects/<租户>/<项目>.json`。整组接口在 v0.2.0 下线，内容迁往 qtcloud-work 的 workspace；过渡期内响应回带弃用头。

### 6.1 列出项目

`GET /projects`

权限：`member`、`admin`、`owner`、管理口令。

查询参数：

- `withCounts`：可选，传 `1` 时统计并返回 `resources`、`updatedAt` 与 `counted`；未设置时不返回这三个字段。计数上限为 `10000`，未超返回 `counted: true`，超过上限返回 `counted: false`（计数停在 `10000`）。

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
      "resources": 108,
      "updatedAt": "2026-12-17T14:55:00+08:00",
      "counted": true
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

字段约定：`name` 必填且须匹配 `^[a-z0-9][a-z0-9-]*$`；`title` 缺省回退 `name`；`description` 缺省为空串；`categories` 缺省为空数组，非空时每项须在结构清单词表内。

响应 `201`：`Project` 对象。

错误：`400 invalid_request` 名称不合法；`400 category_unknown` 类别不在词表内；`409 conflict` 项目已存在；`412 metadata_missing` 结构清单不存在。

### 6.3 获取项目

`GET /projects/{project}`

权限：`member`、`admin`、`owner`、管理口令、绑定该项目的 `agent`。

路径参数：`project` 为项目标识。

查询参数：`withCounts`，同 6.1。

响应 `200`：`Project` 对象。

错误：`404 not_found`。

### 6.4 修改项目

`PATCH /projects/{project}`

权限：`admin`、`owner`、管理口令。

请求体：只传需要修改的字段（`title`、`description`、`categories`），`name` 不能修改。移除仍有资源的类别时返回 `409 conflict`。

响应 `200`：更新后的 `Project` 对象。

错误：`400 invalid_request` 字段不合法或尝试修改 `name`；`400 category_unknown` 类别不在词表内；`404 not_found`；`409 conflict` 移除非空类别。

### 6.5 删除项目

`DELETE /projects/{project}`

权限：`admin`、`owner`、管理口令。

查询参数：`force`，传 `1` 时强制删除非空项目（同时清理项目内容与项目凭据）。

说明：项目非空且未带 `force=1` 时返回 `409 conflict`。

响应：`204`。

错误：`404 not_found`；`409 conflict`。

## 7. 类别（过渡，v0.2.0 下线）

类别名必须来自结构清单的词表（见第 9 节）。在某个项目里启用后，才能向该类别写入资源。

### 7.1 列出项目内的类别

`GET /projects/{project}/categories`

权限：`member`、`admin`、`owner`、管理口令、绑定该项目的 `agent`。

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
      "updatedAt": "2026-12-17T14:55:00+08:00",
      "counted": true
    }
  ]
}
```

错误：`404 not_found` 项目不存在。

### 7.2 列出可用类别词表

`GET /projects/{project}/categories/available`

权限：`member`、`admin`、`owner`、管理口令、绑定该项目的 `agent`。

说明：返回结构清单中的全局类别词表，供客户端在项目内启用类别时选择；已启用的类别由客户端自行剔除。

响应 `200`：

```json
{
  "project": "demo",
  "categories": [
    {
      "name": "journal",
      "title": "日志",
      "description": "按日的工作记录"
    }
  ]
}
```

错误：`400 tenant_required`；`404 not_found` 项目不存在；`412 metadata_missing` 结构清单不存在。

### 7.3 获取类别

`GET /projects/{project}/categories/{category}`

权限：同 7.1。

查询参数：`withCounts`，同 7.1。

响应 `200`：`Category` 对象。

错误：`404 not_found` 项目不存在，或该项目未启用该类别。

### 7.4 在项目内启用类别

`PUT /projects/{project}/categories/{category}`

权限：`admin`、`owner`、管理口令。

请求体：无。

说明：校验类别在词表内，创建对应的目录对象。重复调用无效果。

响应 `200`：`Category` 对象。

错误：`400 category_unknown`；`404 not_found` 项目不存在；`412 metadata_missing`。

### 7.5 在项目内停用类别

`DELETE /projects/{project}/categories/{category}`

权限：`admin`、`owner`、管理口令。

说明：类别下有资源时返回 `409 conflict`，需要先删除资源。

响应：`204`。

错误：`404 not_found`；`409 conflict`。

## 8. 资源（过渡，v0.2.0 下线）

所有响应头：`Cache-Control: private, no-store`。

### 8.1 列出资源

`GET /projects/{project}/categories/{category}/resources`

权限：`member`、`admin`、`owner`、管理口令、绑定该项目的 `agent`。

查询参数：

- `prefix`：可选，按资源名前缀过滤；
- `limit`：可选，单页条数上限，默认 `100`，最大 `1000`（超过 `1000` 按 `1000` 截断，非正整数返回 `400 invalid_request`）；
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

错误：`400 invalid_request`；`404 not_found`。

### 8.2 获取资源

`GET /projects/{project}/categories/{category}/resources/{resource}`

权限：同 8.1。

路径参数：`project`、`category`、`resource`。

查询参数：`raw`，传 `1` 或请求头带 `Accept: text/markdown`（未显式传 `raw=0`）时直接返回资源原文（`Content-Type: text/markdown; charset=utf-8`）。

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

约束：正文超过 1 MiB 时，JSON 形态返回 `413 payload_too_large`，只能使用 `raw=1` 或 `Accept: text/markdown`。

错误：`404 not_found`；`413 payload_too_large`。

### 8.3 写入资源

`PUT /projects/{project}/categories/{category}/resources/{resource}`

权限：`member`、`admin`、`owner`、该项目的 `agent` 凭据、管理口令。

请求头：

- `Content-Type: text/markdown; charset=utf-8`；
- `If-Match: <etag>`：可选，乐观锁校验当前对象 ETag。

请求体：正文本身。

说明：整份覆盖。对象不存在时新建。项目或类别未启用时返回 `404 not_found`。

响应 `200`：

```json
{
  "name": "2026-12-17.md",
  "size": 1834,
  "etag": "1A2B3C4D5E6F7A8B9C0D1E2F3A4B5C6D",
  "updatedAt": "2026-12-17T15:02:00+08:00"
}
```

错误：`400 invalid_request`；`404 not_found`；`409 etag_mismatch`；`413 payload_too_large`。

### 8.4 删除资源

`DELETE /projects/{project}/categories/{category}/resources/{resource}`

权限：同 8.3。

响应：`204`。

说明：幂等，资源不存在也返回 `204`。

### 8.5 项目级 agent 凭据管理

凭据落桶键为 `projects/<租户>/<项目>.tokens.json`（仅存 SHA-256 哈希，不存明文）。权限均为 `admin`、`owner`、管理口令。

| **方法** | **路径** | **请求与响应** |
|:---------|:---------|:---------------|
| POST | `/projects/{project}/tokens` | 请求体可选 `name` 与 `expiresIn`/`expiresAt`；响应 `201` 返回含明文 `token`（`qtpt_*`）的对象，仅返回一次 |
| GET | `/projects/{project}/tokens` | 响应 `200` 返回脱敏列表（仅含 `id`、`name`、`createdAt`、`expiresAt`，不含明文与哈希） |
| DELETE | `/projects/{project}/tokens/{tokenId}` | 吊销指定凭据（幂等），响应 `204` |

错误：`400 invalid_request`；`403 forbidden`；`404 not_found`。

## 9. 结构清单

### 9.1 获取清单

`GET /metadata`

权限：管理口令。

响应 `200`：

```json
{
  "schema": "qtcloud.tenancy/1",
  "bucket": "qtcloud-provider",
  "path_rule": "<租户>/<项目>/<类别>",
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
    { "name": "apps", "keys": "apps/<id>.json", "tenant": null },
    { "name": "projects", "keys": "projects/<租户>/<项目>.json", "tenant": null },
    { "name": "tenants", "keys": "tenants/<租户>.json", "tenant": null },
    { "name": "audit", "keys": "audit/<YYYY-MM-DD>/<ulid>.json", "tenant": null }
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
- `bucket` 必须与当前桶一致（`file` 驱动下不能为空）；
- `path_rule` 段数必须等于 `levels` 条数；
- `levels[].level` 必须为从 1 开始的连续整数；
- 名称只能包含小写字母、数字和连字符；
- `categories[].name` 不能重复；
- 更新后的词表必须包含所有项目已启用的类别。

响应 `200`：更新后的 `Metadata` 对象。

### 9.4 应用清单

`POST /metadata/apply`

权限：管理口令。

说明：为每个已启用类别的项目与登记集合补齐缺失的目录对象。只增不删，幂等。

响应 `200`：

```json
{
  "applied": ["example-tenant/demo/journal/"],
  "unchanged": 5,
  "unexpected": ["example-tenant/demo/old-journal/"]
}
```

错误：`412 metadata_missing` 结构清单不存在。

## 10. 应用入口

读接口响应头：`Cache-Control: public, max-age=60`。

应用即原来的产品：`/apps` 为现行路径，旧 `/products` 路径保留到 v0.2.0，响应回带 `Deprecation: true` 与 `X-Qtcloud-Deprecation`。应用记录写 `apps` 集合；读接口在 `apps` 集合为空时回退旧 `products` 集合与内嵌种子。

### 10.1 列出应用

`GET /apps`

查询参数：`surface`，取 `lite`、`studio` 或 `site`（省略或取值非法均返回 `404 not_found`）。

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

错误：`404 not_found` `surface` 缺失或取值非法。

### 10.2 获取应用

`GET /apps/{app}`

说明：store 无记录时回退旧 `products` 集合与内嵌种子清单；store 报错时返回 `500`。

响应 `200`：`App` 对象。

错误：`404 not_found`。

### 10.3 创建或更新应用

`PUT /apps/{app}`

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
- `name` 与 `surfaces` 必填且非空；
- `surfaces` 的键只能是 `lite`、`studio`、`site`；
- `status` 只能为 `live` 或 `planned`；
- `status` 为 `live` 时，`url` 必填且必须为 `https`；`status` 为 `planned` 时不得提供 `url`；
- `description` 必填，`order` 必须为正整数。

响应 `200`：`App` 对象。

### 10.4 更新单端入口

`PUT /apps/{app}/surfaces/{surface}`

权限：管理口令。

请求体：`SurfaceEntry` 对象。

响应 `200`：`App` 对象。

错误：`400 invalid_request`；`404 not_found` 应用不存在。

### 10.5 下架单端入口

`DELETE /apps/{app}/surfaces/{surface}`

权限：管理口令。

响应：`204`。

错误：`400 invalid_request`；`404 not_found`。

## 11. Agent

Agent 能力通过 qtcloud-pi 适配服务提供；provider 负责租户/项目鉴权、Agent 归属记录、SSE 透传与审计。项目级 Agent `/projects/{project}/agents*` 绑定项目，随项目在 v0.2.0 下线（过渡期回带弃用头）。租户级的对话能力由 provider 的 `/chat*` 提供：provider 维护会话与消息历史，内部调用 qtcloud-pi 的 Agent 执行，不向客户端暴露 Agent 概念，见 11.10。Agent 自身记录在 qtcloud-pi 进程内存与服务沙箱中，服务重启或沙箱过期后会丢失。

### 11.1 创建 Agent

`POST /projects/{project}/agents`

权限：`member`、`admin`、`owner`、绑定该项目的 `agent` 凭据。

请求体可为空。响应 `201`：

```json
{
  "id": "sbx-xxxx"
}
```

失败状态：`502 upstream_unavailable`（qtcloud-pi 创建失败）、`503 service_unavailable`（未配置）。

### 11.2 发送消息（SSE）

`POST /projects/{project}/agents/{agentId}/messages`

请求体：

```json
{
  "message": "你好",
  "project": "identity"
}
```

`project` 可选。项目级路径始终使用路径里的项目，`project` 省略或与路径一致。指定项目后 provider 读取该项目资源，把资源正文同步到 Agent 工作区，并在消息中注入项目资料清单（项目名称、说明、类别与工作区文件路径、更新时间）。清单不包含资源正文，Agent 需要内容时读取工作区文件；未指定项目或项目下没有资源时按原文发送。上下文按项目与资源摘要记录在 Agent 归属中，同一项目且资源未变化时不重复注入，资源新增、更新、删除或切换项目后重新注入。

项目有资源时，provider 在发送消息前把资源写入 Agent 工作区，路径为 `projects/{project}/categories/{category}/resources/{resource}`。同项目且完整资源内容未变化时不重复写入；资源更新或删除时同步更新、删除已同步的工作区文件。工作区由 qtcloud-pi 提供，文件接口与 Agent 工作目录同为该工作区根目录。

成功返回 `200`，`Content-Type: text/event-stream`。事件与 qtcloud-pi 一致，常用事件包括 `token`、`thinking`、`tool_start`、`tool_output`、`tool_end`、`done`、`error` 等。SSE 响应逐块透传，不等待完整响应。

错误：消息为空或请求体非法回 `400 invalid_request`；Agent 不存在或已过期、指定项目不存在回 `404 not_found`；上游失败回 `502 upstream_unavailable`。

### 11.3 删除 Agent

`DELETE /projects/{project}/agents/{agentId}`

释放 Agent 运行环境并删除归属记录。成功返回 `204`；Agent 不存在或上游已失联清理后回 `404 not_found`。

### 11.4 写入文件

`PUT /projects/{project}/agents/{agentId}/files?path={path}`

请求体为该文件的 UTF-8 文本内容，最大 16 MiB。路径必须是工作区相对路径，不能以 `/` 开头，不能包含 `..`、空段或反斜杠。成功返回 `204`。

### 11.5 读取文件

`GET /projects/{project}/agents/{agentId}/files?path={path}`

成功返回 `200`，响应体为文件原始文本；`Content-Type` 按扩展名推断，缺省 `text/plain; charset=utf-8`。

### 11.6 删除文件

`DELETE /projects/{project}/agents/{agentId}/files?path={path}`

成功返回 `204`；文件不存在也返回 `204`。

### 11.7 归属与生命周期

provider 在 `agents/<租户>/<项目>/<agentId>.json` 保存项目级 Agent 归属，用于多 FC 实例下的越权校验；Agent 消息与文件接口在确认归属后才转发到 qtcloud-pi。对话的记录位置与生命周期见 11.10。Agent 创建、消息、删除与文件写操作记录审计对象；审计记录不包含消息正文与文件内容。

### 11.8 工作区变更

Agent 对工作区中项目资源文件的修改、新增与删除会与项目当前资源比较，形成待确认变更。

`GET /projects/{project}/agents/{agentId}/workspace/changes`

权限与所属 Agent 一致。响应 `200`：

```json
{
  "project": "identity",
  "changes": [
    {
      "action": "update",
      "category": "doc",
      "resource": "api-reference.md",
      "path": "projects/identity/categories/doc/resources/api-reference.md",
      "size": 120
    }
  ]
}
```

`action` 取 `create`、`update`、`delete`；只比较项目已启用类别下 `projects/{project}/categories/{category}/resources/{resource}` 形式的工作区文件。`delete` 仅针对最近一次同步到工作区的资源文件在工作区中缺失的情况。无变更时 `changes` 为空数组。

错误：`project` 与路径不一致回 `400 invalid_request`；项目不存在回 `404 not_found`；上游失败回 `502 upstream_unavailable`。

### 11.9 写回项目资源

`POST /projects/{project}/agents/{agentId}/workspace/apply`

请求体可省略或为 `{}`；携带 `project` 时必须与路径一致。按当前工作区差异依次写回：`create` 与 `update` 写入资源对象，`delete` 删除资源对象，每条记录 `resource.put` 或 `resource.delete` 审计。写入完成后清空该 Agent 的上下文与工作区同步记录，下次发送消息时重新同步。单个资源正文超过 16 MiB 回 `413 payload_too_large`。

响应 `200`：

```json
{
  "project": "identity",
  "applied": 1,
  "changes": [
    {
      "action": "update",
      "category": "doc",
      "resource": "api-reference.md",
      "path": "projects/identity/categories/doc/resources/api-reference.md",
      "size": 120
    }
  ]
}
```

错误约定同 11.8。

### 11.10 对话

对话是租户级的会话入口，不绑定项目，供助理页、CLI 等场景使用。provider 自己维护会话与消息历史：会话记录落桶 `chat/<租户>/<conversationId>.json`，消息落桶 `chat/<租户>/<conversationId>/messages/<messageId>.json`；每个会话在 qtcloud-pi 侧对应一个 Agent，客户端只看到 provider 生成的对话标识。provider 负责会话记录、项目资料上下文与消息持久化，推理和项目文件处理由 qtcloud-pi 完成。

鉴权与其他租户级接口一致，按 `X-Qtcloud-Tenant` 解析租户；项目级 `agent` 凭据访问对话接口返回 `403 forbidden`。

| **方法** | **路径** | **说明** |
|:---------|:---------|:---------|
| `POST` | `/chat` | 创建对话 |
| `GET` | `/chat` | 列出当前租户的对话 |
| `GET` | `/chat/{conversationId}` | 获取对话信息 |
| `DELETE` | `/chat/{conversationId}` | 删除对话与消息历史 |
| `GET` | `/chat/{conversationId}/messages` | 列出消息历史 |
| `POST` | `/chat/{conversationId}/messages` | 发送消息（SSE） |
| `GET` | `/chat/{conversationId}/workspace/changes?project={project}` | 列出工作区待确认变更 |
| `POST` | `/chat/{conversationId}/workspace/apply` | 将工作区变更写回项目资源 |

#### 11.10.1 创建对话

`POST /chat`

请求体可为空，或使用 `{"title":"整理资料"}` 指定标题。`title` 最多 200 个字符；不指定时首条消息自动生成标题。响应 `201`：

```json
{
  "id": "01J...",
  "title": "整理资料",
  "createdAt": "2026-12-18T10:00:00+08:00",
  "updatedAt": "2026-12-18T10:00:00+08:00"
}
```

失败状态：`502 upstream_unavailable`（qtcloud-pi 创建失败）、`503 service_unavailable`（未配置）。

#### 11.10.2 列出对话

`GET /chat`

响应 `200`：

```json
{
  "conversations": [
    {
      "id": "01J...",
      "title": "整理资料",
      "createdAt": "2026-12-18T10:00:00+08:00",
      "updatedAt": "2026-12-18T10:01:00+08:00"
    }
  ]
}
```

按 `updatedAt` 倒序排列；没有对话时 `conversations` 为空数组。

#### 11.10.3 获取对话

`GET /chat/{conversationId}`

成功返回 `200` 对话对象；不存在回 `404 not_found`。

#### 11.10.4 删除对话

`DELETE /chat/{conversationId}`

释放 qtcloud-pi 侧 Agent，删除对话记录与全部消息。成功返回 `204`；对话不存在回 `404 not_found`。上游 Agent 已不存在时仍按成功删除处理。

#### 11.10.5 列出消息历史

`GET /chat/{conversationId}/messages`

响应 `200`，消息按时间正序排列：

```json
{
  "messages": [
    {
      "id": "01J...",
      "role": "user",
      "content": "你好",
      "project": "identity",
      "createdAt": "2026-12-18T10:00:10+08:00"
    },
    {
      "id": "01J...",
      "role": "assistant",
      "content": "你好，需要我处理什么？",
      "createdAt": "2026-12-18T10:00:12+08:00"
    }
  ]
}
```

`role` 取 `user` 或 `assistant`；`project` / `workspace` 仅出现在指定了对应上下文的用户消息上。没有消息时 `messages` 为空数组。

#### 11.10.6 发送消息（SSE）

`POST /chat/{conversationId}/messages`

请求体：

```json
{
  "message": "总结一下",
  "workspace": "founder/daily"
}
```

`workspace` 可选，取值为工作区名。指定后 provider 调用 qtcloud-work provider 的 `GET /workspaces/{workspace}`、`/categories` 与各分类 `/artifacts` 及产物正文，把产物同步到 Agent 沙箱 `workspaces/{workspace}/categories/{category}/artifacts/{artifact}`，并把工作区与类别/产物名称清单（不含正文）拼在用户消息之前；工作区不存在回 `404 not_found`，qtcloud-work 不可达回 `502 upstream_unavailable`，未配置 `QTCLOUD_WORK_BASE_URL` 回 `503 service_unavailable`。非 UTF-8 产物不同步并在资料清单中列出。指定 `workspace` 时忽略 `project`。

`project` 可选（已弃用，随项目在 v0.2.0 下线）；指定后按 11.2 的方式读取项目资源、同步到 Agent 工作区并注入项目资料清单。provider 把用户消息与流式返回的 `token` 事件文本保存到消息历史；成功后流式响应结束，`GET .../messages` 可读取完整对话。

成功返回 `200`，`Content-Type: text/event-stream`，事件与 qtcloud-pi 一致（常用 `token`、`thinking`、`tool_start`、`tool_output`、`tool_end`、`done`、`error`），逐块透传。

错误：消息为空或请求体非法回 `400 invalid_request`；对话不存在、指定工作区或项目不存在回 `404 not_found`；上游失败回 `502 upstream_unavailable`。上游 Agent 过期（`404`）时 provider 自动重建 Agent 并重试一次。

#### 11.10.7 工作区变更

`GET /chat/{conversationId}/workspace/changes?workspace={workspace}`

`workspace` 可选，与 `project` 二选一。指定 `workspace` 时对比 Agent 沙箱内 `workspaces/{workspace}/categories/{category}/artifacts/{artifact}` 文件与 qtcloud-work 产物，返回待确认的新增、更新、删除项；响应 `{"workspace":"…","changes":[…]}`, 不带弃用头；工作区不存在回 `404 not_found`，名称不合法回 `400 invalid_request`。

`?project={project}` 为已弃用模式（带 `Deprecation: true`），行为同 11.8，v0.2.0 下线。

#### 11.10.8 写回产物

`POST /chat/{conversationId}/workspace/apply`

请求体 `{"workspace":"daily"}` 或已弃用的 `{"project":"identity"}`，二者不能同时指定。指定 `workspace` 时把沙箱内变更写回 qtcloud-work 产物（新增/更新调用 `PUT`，删除调用 `DELETE`，单产物上限 16 MiB），每条记录 `artifact.put` 或 `artifact.delete` 审计（带 `workspace` 字段）；响应 `{"workspace":"…","applied":2,"changes":[…]}`。

工作区不存在回 `404 not_found`，qtcloud-work 不可达回 `502 upstream_unavailable`；`project` 模式响应与错误约定同 11.9。

## 12. 数据模型

### Tenant

| **字段** | **类型** | **说明** |
|:---------|:---------|:---------|
| `name` | string | 租户标识 |
| `role` | string | 当前凭据在该租户下的角色 |

### Project

| **字段** | **类型** | **说明** |
|:---------|:---------|:---------|
| `name` | string | 项目标识，小写字母、数字与连字符，创建后不可修改 |
| `title` | string | 项目显示名，创建时缺省回退 `name` |
| `description` | string | 项目说明，缺省为空串 |
| `categories` | array | 该项目已启用的类别名列表 |
| `createdAt` | string | 创建时间（ISO 8601） |
| `resources` | number | 资源总数，仅在 `withCounts=1` 时返回 |
| `updatedAt` | string | 最近更新时间，仅在 `withCounts=1` 时返回 |
| `counted` | boolean | 是否未超 10000 计数上限，仅在 `withCounts=1` 时返回 |

### Category

| **字段** | **类型** | **说明** |
|:---------|:---------|:---------|
| `name` | string | 类别标识，来自结构清单词表 |
| `title` | string | 类别显示名，来自结构清单词表 |
| `resources` | number | 资源数，仅在 `withCounts=1` 时返回 |
| `updatedAt` | string | 最近更新时间，仅在 `withCounts=1` 时返回 |
| `counted` | boolean | 是否未超 10000 计数上限，仅在 `withCounts=1` 时返回 |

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
| `path_rule` | string | 桶内路径规则，段数须等于 `levels` 条数 |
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
| `kind` | string | 可选扩展字段，原样透传 |
| `owner` | string | 可选扩展字段，原样透传 |
| `note` | string | 可选扩展字段，原样透传 |
| `status` | string | 可选扩展字段，原样透传 |

### Agent

| **字段** | **类型** | **说明** |
|:---------|:---------|:---------|
| `id` | string | qtcloud-pi 返回的 Agent 标识，不透明字符串 |
| `tenant` | string | 归属租户 |
| `project` | string | 归属项目 |
| `createdBy` | string | 创建者凭据标识 |
| `createdAt` | string | 创建时间（ISO 8601） |

### Conversation

| **字段** | **类型** | **说明** |
|:---------|:---------|:---------|
| `id` | string | provider 生成的对话标识 |
| `title` | string | 对话标题；创建时未指定则由首条消息生成 |
| `createdAt` | string | 创建时间（ISO 8601） |
| `updatedAt` | string | 最近更新时间（ISO 8601） |

### ChatMessage

| **字段** | **类型** | **说明** |
|:---------|:---------|:---------|
| `id` | string | 消息标识 |
| `role` | string | 消息角色，`user` 或 `assistant` |
| `content` | string | 消息正文 |
| `project` | string | 附带项目资料的用户消息所指定的项目；其他消息不返回。随项目在 v0.2.0 下线 |
| `workspace` | string | 附带工作区上下文的用户消息所指定的工作区名；其他消息不返回 |
| `createdAt` | string | 创建时间（ISO 8601） |

### App

| **字段** | **类型** | **说明** |
|:---------|:---------|:---------|
| `id` | string | 应用标识 |
| `name` | string | 应用名称 |
| `surfaces` | object | 各端入口映射，键为 `lite`、`studio`、`site`，值为 `SurfaceEntry` |

### SurfaceEntry

| **字段** | **类型** | **说明** |
|:---------|:---------|:---------|
| `name` | string | 该端展示名，缺省回退应用名 |
| `description` | string | 该端入口说明 |
| `url` | string | 入口地址，`status` 为 `live` 时必填且须为 `https` |
| `status` | string | 上线状态，`live` 或 `planned` |
| `order` | number | 该端内展示顺序，正整数，升序 |

## 13. 待确认

- 基础信息：正式网关地址与路径前缀。
