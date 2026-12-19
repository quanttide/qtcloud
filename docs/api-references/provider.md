# 云 API 参考

## 1. 概述

接口分为租户、结构清单、应用入口与对话四组，另提供健康检查端点。

项目能力在 v0.2.0 下线：项目内容迁往 qtcloud-work 的工作区（工作区、类别与产物接口由 qtcloud-work provider 提供：`/workspaces/{workspace}/categories/{category}/artifacts/{artifact}`）。本服务保留租户、结构清单、应用入口与对话；对话的工作区上下文、产物同步与 qtcloud-pi 调用委托 qtcloud-work provider 的 assistant 会话接口。

## 2. 基础信息

- 基址：本地默认 `http://127.0.0.1:8080`（`LISTEN_ADDR` 可改）；线上网关 `https://api.quanttide.com/qtcloud`，后端为 FC HTTP 触发器；
- 网关：`api.quanttide.com` 的 `qtcloud` 分组已接入 provider 路由，透传 `Authorization`、`X-Qtcloud-Tenant` 与查询参数；
- 路径约定：根级资源路径，不带版本前缀；
- 响应格式：`application/json; charset=utf-8`；
- 健康检查：`GET /healthz` 返回 `{"status":"ok","driver":"file|oss"}`；
- 对话：由 `QTCLOUD_WORK_BASE_URL` 配置 qtcloud-work provider 基址（线上经网关 `https://api.quanttide.com/qtcloud-work`）、`QTCLOUD_WORK_TOKEN` 配置共享令牌；未配置时对话接口回 `503 service_unavailable`；
- CORS：读接口回写白名单来源并处理 `OPTIONS` 预检。

CORS 白名单来源为 `https://cloud.quanttide.com`、`https://lite.cloud.quanttide.com` 与 `https://studio.cloud.quanttide.com`。

## 3. 鉴权

请求头：`Authorization: Bearer <token>`。任何凭据均不接受 URL 查询参数传递。

公开读接口（`GET /healthz`、`GET /apps`、`GET /apps/{app}` 及对应 `OPTIONS` 预检）无需鉴权。其余接口按凭据类型鉴权：

- 管理口令（`QTCLOUD_ADMIN_TOKEN`）：平台级管理凭据，用于结构清单与应用入口写面；租户级接口必须携带 `X-Qtcloud-Tenant`；
- 身份云 JWT（`qtcloud-auth` 签发的 RS256 JWT）：在 provider 进程内本地验签，取 `sub` 查桶内 `tenants/<租户>.json` 判定角色；
- 身份云个人访问令牌（`qtpat_*`，由 `qtcloud-auth login` 签发）：provider 带令牌调用身份云 `GET /userinfo` 取 `sub`，再按 `tenants/<租户>.json` 判定角色；未配置 `QTCLOUD_AUTH_BASE_URL` 时不接受 PAT；
- 本地验签仅校验签名、`exp`/`nbf` 及可选 `iss`/`aud`，不调 `/userinfo`；PAT 无法本地验签，每次请求向身份云确认，上游不可用时返回 `502 auth_upstream_unavailable`。

角色权限矩阵：

| **操作** | **管理口令** | **admin / owner** | **member** |
|:---------|:-------------|:------------------|:-----------|
| 结构清单（`/metadata*`）与应用写面（`PUT/DELETE /apps*`） | 允许 | 403 | 403 |
| 列出租户（`GET /tenants`） | 全部租户 | 所属租户 | 所属租户 |
| 对话、消息与工作区（`/chat*`） | 允许 | 允许 | 允许 |

租户选择使用请求头 `X-Qtcloud-Tenant: <租户名>`：

- 身份云 JWT 或个人访问令牌仅归属单个租户时可省略该头；归属多个租户且未携带时返回 `400 tenant_required`；携带无权租户时返回 `403 forbidden`；
- 管理口令请求必须携带该头，缺失时返回 `400 tenant_required`。

## 4. 错误码

错误响应体：

```json
{
  "error": {
    "code": "invalid_request",
    "message": "workspace 须为工作区名称"
  }
}
```

| **HTTP** | **code** | **场景** |
|:---------|:---------|:--------|
| 400 | `invalid_request` | 参数或请求体校验不通过（如名称不合法、JSON 格式错、`workspace` 缺失或非法） |
| 400 | `tenant_required` | 凭据对应多个租户或使用管理口令时未携带 `X-Qtcloud-Tenant` |
| 401 | `unauthorized` | 缺少凭据、凭据无效、签名错误或管理口令未配置 |
| 401 | `token_expired` | 身份云 JWT 或个人访问令牌已过期 |
| 403 | `forbidden` | 凭据有效但无对应操作权限、越租户或非白名单 CORS 预检 |
| 404 | `not_found` | 路径不存在，或应用、对话、工作区不存在（含 `surface` 取值非法） |
| 412 | `metadata_missing` | 结构清单不存在（应用清单或依赖清单的写接口） |
| 413 | `payload_too_large` | 请求体或消息超过 1 MiB |
| 500 | `internal_error` | 服务端或存储层错误 |
| 502 | `auth_upstream_unavailable` | JWKS 上游身份服务不可用 |
| 502 | `upstream_unavailable` | qtcloud-work provider 调用失败 |
| 503 | `service_unavailable` | 未配置 `QTCLOUD_WORK_BASE_URL`，对话能力未启用 |

## 5. 租户

### 5.1 列出租户

`GET /tenants`

权限：管理口令、身份云 JWT、个人访问令牌。

响应 `200`：

```json
{
  "tenants": [
    { "name": "example-tenant", "role": "owner" }
  ]
}
```

管理口令返回桶内 `tenants/` 已登记的全部租户（角色为 `admin`）；身份云 JWT 与个人访问令牌返回当前 `sub` 所属的租户与角色。

## 6. 结构清单

### 6.1 获取清单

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
    { "name": "tenants", "keys": "tenants/<租户>.json", "tenant": null },
    { "name": "audit", "keys": "audit/<YYYY-MM-DD>/<ulid>.json", "tenant": null }
  ]
}
```

### 6.2 一致性检查

`GET /metadata/check`

权限：管理口令。

响应 `200`：

```json
{
  "ok": false,
  "missing": ["tenants/"],
  "unexpected": ["example-tenant/demo/old-journal/"],
  "checked": 7
}
```

### 6.3 更新清单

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
- 更新后的词表必须包含所有历史项目已启用的类别。

响应 `200`：更新后的 `Metadata` 对象。

### 6.4 应用清单

`POST /metadata/apply`

权限：管理口令。

说明：为历史项目已启用类别与登记集合补齐缺失的目录对象。只增不删，幂等。

响应 `200`：

```json
{
  "applied": ["example-tenant/demo/journal/"],
  "unchanged": 5,
  "unexpected": ["example-tenant/demo/old-journal/"]
}
```

错误：`412 metadata_missing` 结构清单不存在。

## 7. 应用入口

读接口响应头：`Cache-Control: public, max-age=60`。

应用即原来的产品，应用入口以 `/apps` 为准；应用记录写 `apps` 集合，读接口在 `apps` 集合为空时回退内嵌种子。

### 7.1 列出应用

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

### 7.2 获取应用

`GET /apps/{app}`

说明：store 无记录时回退内嵌种子清单；store 报错时返回 `500`。

响应 `200`：`App` 对象。

错误：`404 not_found`。

### 7.3 创建或更新应用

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

### 7.4 更新单端入口

`PUT /apps/{app}/surfaces/{surface}`

权限：管理口令。

请求体：`SurfaceEntry` 对象。

响应 `200`：`App` 对象。

错误：`400 invalid_request`；`404 not_found` 应用不存在。

### 7.5 下架单端入口

`DELETE /apps/{app}/surfaces/{surface}`

权限：管理口令。

响应：`204`。

错误：`400 invalid_request`；`404 not_found`。

## 8. 对话

对话是租户级的会话入口，不绑定项目或工作区。provider 自己维护会话与消息历史：会话记录落桶 `chat/<租户>/<conversationId>.json`，消息落桶 `chat/<租户>/<conversationId>/messages/<messageId>.json`；每个对话在 qtcloud-work provider 侧对应一个 assistant 会话（标识与 `conversationId` 相同），Agent 标识与工作区同步状态由 qtcloud-work provider 保存。客户端只看到 provider 生成的对话标识。

工作区上下文、产物同步到 Agent 沙箱、qtcloud-pi 调用、工作区变更与写回由 qtcloud-work provider 执行；provider 负责会话记录、消息持久化、鉴权、SSE 透传与写回审计。

| **方法** | **路径** | **说明** |
|:---------|:---------|:---------|
| `POST` | `/chat` | 创建对话 |
| `GET` | `/chat` | 列出当前租户的对话 |
| `GET` | `/chat/{conversationId}` | 获取对话信息 |
| `DELETE` | `/chat/{conversationId}` | 删除对话与消息历史 |
| `GET` | `/chat/{conversationId}/messages` | 列出消息历史 |
| `POST` | `/chat/{conversationId}/messages` | 发送消息（SSE） |
| `GET` | `/chat/{conversationId}/workspace/changes?workspace={workspace}` | 列出工作区待确认变更 |
| `POST` | `/chat/{conversationId}/workspace/apply` | 将工作区变更写回产物 |

### 8.1 创建对话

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

失败状态：`503 service_unavailable`（未配置 qtcloud-work 服务）。

### 8.2 列出对话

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

### 8.3 获取对话

`GET /chat/{conversationId}`

成功返回 `200` 对话对象；不存在回 `404 not_found`。

### 8.4 删除对话

`DELETE /chat/{conversationId}`

调用 qtcloud-work provider 释放该对话对应的 Agent 并删除会话状态，再删除对话记录与全部消息。成功返回 `204`；对话不存在回 `404 not_found`。上游 Agent 已不存在时仍按成功删除处理。

### 8.5 列出消息历史

`GET /chat/{conversationId}/messages`

响应 `200`，消息按时间正序排列：

```json
{
  "messages": [
    {
      "id": "01J...",
      "role": "user",
      "content": "总结一下",
      "workspace": "daily",
      "createdAt": "2026-12-18T10:00:10+08:00"
    },
    {
      "id": "01J...",
      "role": "assistant",
      "content": "好的，我来整理。",
      "createdAt": "2026-12-18T10:00:12+08:00"
    }
  ]
}
```

`role` 取 `user` 或 `assistant`；`workspace` 仅出现在指定了工作区上下文的用户消息上。没有消息时 `messages` 为空数组。

### 8.6 发送消息（SSE）

`POST /chat/{conversationId}/messages`

请求体：

```json
{
  "message": "总结一下",
  "workspace": "daily"
}
```

`workspace` 可选，取值为工作区名（`^[a-z0-9][a-z0-9-]*$`）。指定后 qtcloud-work provider 读取该工作区、类别与产物，把产物同步到 Agent 沙箱 `workspaces/{workspace}/categories/{category}/artifacts/{artifact}`，并把工作区与类别/产物名称清单（不含正文）拼在用户消息之前；工作区不存在回 `404 not_found`，qtcloud-work 不可达回 `502 upstream_unavailable`，未配置 `QTCLOUD_WORK_BASE_URL` 回 `503 service_unavailable`。非 UTF-8 产物不同步并在资料清单中列出。

provider 把用户消息与流式返回的 `token` 事件文本保存到消息历史；成功后流式响应结束，`GET .../messages` 可读取完整对话。上游 Agent 过期（`404`）时由 qtcloud-work provider 自动重建 Agent 并重试一次。

成功返回 `200`，`Content-Type: text/event-stream`，事件与 qtcloud-pi 一致（常用 `token`、`thinking`、`tool_start`、`tool_output`、`tool_end`、`done`、`error`），逐块透传。

错误：消息为空、请求体非法或 `workspace` 名称不合法回 `400 invalid_request`；对话不存在、工作区不存在回 `404 not_found`；上游失败回 `502 upstream_unavailable`。

### 8.7 工作区变更

`GET /chat/{conversationId}/workspace/changes?workspace={workspace}`

`workspace` 必填。委托 qtcloud-work provider 对比 Agent 沙箱内 `workspaces/{workspace}/categories/{category}/artifacts/{artifact}` 文件与工作区产物，返回待确认的新增、更新、删除项。

响应 `200`：

```json
{
  "workspace": "daily",
  "changes": [
    {
      "action": "update",
      "category": "journal",
      "resource": "report.md",
      "path": "workspaces/daily/categories/journal/artifacts/report.md",
      "size": 120
    }
  ]
}
```

`action` 取 `create`、`update`、`delete`；`delete` 仅针对最近一次同步到沙箱的产物文件在沙箱中缺失的情况；无变更时 `changes` 为空数组。

错误：`workspace` 缺失或不合法回 `400 invalid_request`；对话、会话或工作区不存在回 `404 not_found`；上游失败回 `502 upstream_unavailable`。

### 8.8 写回产物

`POST /chat/{conversationId}/workspace/apply`

请求体：`{"workspace":"daily"}`。

委托 qtcloud-work provider 把沙箱内变更写回工作区产物（新增/更新写入，删除移除；单产物上限 16 MiB），每条变更在本服务记录 `artifact.put` 或 `artifact.delete` 审计（带 `workspace` 字段）。

响应 `200`：

```json
{
  "workspace": "daily",
  "applied": 2,
  "changes": [
    {
      "action": "update",
      "category": "journal",
      "resource": "report.md",
      "path": "workspaces/daily/categories/journal/artifacts/report.md",
      "size": 120
    }
  ]
}
```

错误：`workspace` 缺失或不合法、请求体非法回 `400 invalid_request`；单个产物超过 16 MiB 回 `413 payload_too_large`；对话、会话或工作区不存在回 `404 not_found`；上游失败回 `502 upstream_unavailable`。

## 9. 数据模型

### Tenant

| **字段** | **类型** | **说明** |
|:---------|:---------|:---------|
| `name` | string | 租户标识 |
| `role` | string | 当前凭据在该租户下的角色 |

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

## 10. 待确认

- 基础信息：正式网关地址与路径前缀。
