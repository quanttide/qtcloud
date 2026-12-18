# qtcloud-provider

量潮云门户与三端客户端（`lite` / `studio` / `site`）的统一数据通道（Go）。按云 API 2.0 提供健康检查、租户、项目、类别、资源、结构清单、应用入口、Pi Agent 与对话八组接口；支持管理口令、身份云本地 RS256 JWT 验签、身份云个人访问令牌（PAT）校验、项目级 `agent` 凭据与租户级对话。项目、类别、资源与项目级 Agent 相关接口是过渡能力，保留兼容到 v0.2.0；应用入口以 `/apps` 为准，旧 `/products` 路径同样兼容到 v0.2.0。

## 运行

```bash
# 开发：file 驱动，数据落 data/
LISTEN_ADDR=:8080 \
QTCLOUD_ADMIN_TOKEN=dev-admin-token \
go run ./cmd/server

# 生产：oss 驱动，数据落桶
LISTEN_ADDR=:8080 \
QTCLOUD_STORE_DRIVER=oss \
QTCLOUD_STORE_PATH=<桶名> \
QTCLOUD_OSS_ENDPOINT=oss-cn-hangzhou.aliyuncs.com \
QTCLOUD_OSS_ACCESS_KEY_ID=... \
QTCLOUD_OSS_ACCESS_KEY_SECRET=... \
QTCLOUD_ADMIN_TOKEN=... \
QTCLOUD_AUTH_PUBLIC_KEY_PATH=/etc/qtcloud/auth-pub.pem \
go run ./cmd/server
```

## 配置

| 环境变量 | 默认 | 用途 |
|:---------|:-----|:-----|
| `LISTEN_ADDR` | `:8080` | 监听地址 |
| `QTCLOUD_STORE_DRIVER` | `file` | 持久层驱动：`file` 或 `oss` |
| `QTCLOUD_STORE_PATH` | `data`（file）/ 必填（oss） | file 驱动是本地目录，oss 驱动是桶名 |
| `QTCLOUD_OSS_ENDPOINT` | `oss-cn-hangzhou.aliyuncs.com` | oss 驱动端点 |
| `QTCLOUD_OSS_ACCESS_KEY_ID` / `QTCLOUD_OSS_ACCESS_KEY_SECRET` | 无 | oss 驱动凭据，缺了启动即报错 |
| `QTCLOUD_ADMIN_TOKEN` | 无 | 平台级管理口令，未配时管理口令鉴权一律 `401` |
| `QTCLOUD_AUTH_PUBLIC_KEY_PATH` / `QTCLOUD_AUTH_PUBLIC_KEY` | 无 | 身份云 RSA 公钥 PEM 路径或内容，支持 base64(PEM) 单行（对应 `qtcloud-auth` 的 `JWT_PRIVATE_KEY`） |
| `QTCLOUD_AUTH_JWKS_URL` | 无 | 可选身份云 JWKS 地址，冷启动或遇未知 `kid` 时拉取并缓存 |
| `QTCLOUD_AUTH_ISSUER` / `QTCLOUD_AUTH_AUDIENCE` | 无 | 可选 JWT `iss` / `aud` 声明校验 |
| `QTCLOUD_AUTH_BASE_URL` | 无 | 身份云基址（如 `https://api.quanttide.com/qtcloud-auth`），用于 PAT 校验（`GET {base}/userinfo`）；为空时不接受 PAT |
| `QTCLOUD_PI_BASE_URL` | 无 | qtcloud-pi 服务私网基址；为空时不启用 Agent 与对话能力，相关接口回 `503 service_unavailable` |
| `QTCLOUD_PI_TRAFFIC_TOKEN` | 无 | 可选 qtcloud-pi 沙箱流量令牌，请求时放在 `e2b-traffic-access-token` 头 |
| `QTCLOUD_PI_CREATE_TIMEOUT_SECONDS` | `120` | 创建 Agent 超时（秒） |
| `QTCLOUD_PI_REQUEST_TIMEOUT_SECONDS` | `30` | 普通 Pi 请求超时（秒），SSE 消息不受此限制 |
| `QTCLOUD_WORK_BASE_URL` | 无 | qtcloud-work provider 基址（线上 `https://api.quanttide.com/qtcloud-work`）；为空时工作区上下文与项目资源读写回 `503 service_unavailable` |
| `QTCLOUD_WORK_TOKEN` | 无 | qtcloud-work provider 工作区接口令牌，请求时放在 `X-Qtcloud-Work-Token` 头 |

## 接口

| 方法 | 路径 | 权限 | 行为 |
|:-----|:-----|:-----|:-----|
| GET | `/healthz` | 公开 | 健康检查，回带当前存储驱动：`{"status":"ok","driver":"file"}` |
| GET | `/tenants` | 任意凭据 | 列出当前凭据可用租户与角色 |
| GET / POST | `/projects` | 读：租户成员；写：admin/owner/管理口令 | 列出（`withCounts=1`）或创建项目（过渡，v0.2.0 下线） |
| GET / PATCH / DELETE | `/projects/{project}` | 读：租户成员/绑定 agent；写：admin/owner/管理口令 | 获取、修改或删除项目（非空需 `force=1`；过渡，v0.2.0 下线） |
| GET | `/projects/{project}/categories` | 租户成员/绑定 agent | 列出项目内已启用类别（过渡，v0.2.0 下线） |
| GET | `/projects/{project}/categories/available` | 租户成员/绑定 agent | 列出全局类别词表（供启用分类选择；过渡，v0.2.0 下线） |
| GET / PUT / DELETE | `/projects/{project}/categories/{category}` | 读：租户成员/绑定 agent；写：admin/owner/管理口令 | 获取、启用或停用项目类别（过渡，v0.2.0 下线） |
| GET | `/projects/{project}/categories/{category}/resources` | 租户成员/绑定 agent | 分页列出资源（`prefix` / `limit` / `cursor`；过渡，v0.2.0 下线） |
| GET / PUT / DELETE | `/projects/{project}/categories/{category}/resources/{resource}` | 租户成员/绑定 agent/管理口令 | 读写删资源（支持 `If-Match`、`raw=1`、>1 MiB JSON 回 `413`；过渡，v0.2.0 下线） |
| POST / GET / DELETE | `/projects/{project}/tokens[/{tokenId}]` | admin/owner/管理口令 | 签发、脱敏列举与吊销项目级 `agent` 凭据（`qtpt_*`；过渡，v0.2.0 下线） |
| GET / PUT | `/metadata` | 管理口令 | 读取或更新结构清单（7 条校验） |
| GET | `/metadata/check` | 管理口令 | 清单与桶内实际前缀的比对报告 |
| POST | `/metadata/apply` | 管理口令 | 按清单补齐缺失目录对象（只增不删、幂等） |
| GET | `/apps?surface={端}` | 公开 | 该端应用入口清单（`lite` / `studio` / `site`）；旧 `/products` 同，回带弃用头 |
| POST / GET / PUT / DELETE | `/projects/{project}/agents*` | 租户成员 / 绑定项目的 agent 凭据 | 创建 Agent、SSE 对话、删除 Agent 与读写 Agent 工作区文件（代理 qtcloud-pi） |
| POST / GET / DELETE | `/chat[/{conversationId}][/messages]` | 租户成员（项目级 agent 凭据回 403） | 租户级对话：创建/列出/获取/删除对话、列出消息历史、发送消息（SSE，可选 `workspace` 把 qtcloud-work 工作区产物同步到 Agent 沙箱并注入资料清单）、列出与写回工作区产物（`workspace`）或项目资源（`project`，过渡）（provider 维护会话，调用 qtcloud-pi 执行） |
| GET / PUT | `/apps/{app}` | 读：公开；写：管理口令 | 读取（含旧 `products` 集合与种子回退）或创建/更新应用记录 |
| PUT / DELETE | `/apps/{app}/surfaces/{surface}` | 管理口令 | 更新或下架单端入口 |

端点约定、角色矩阵与数据模型见 [云 API 参考](../../docs/api-references/provider.md)，架构决策见 [provider 决策](../../docs/dev-guide/provider.md)。

## 存储

`internal/store` 给两种驱动同一套集合面与对象面接口：

- 集合面（`List` / `Get` / `Create` / `Update` / `Put` / `Delete`）：键映射为 `<集合>/<id>.json`；
- 对象面（`GetObject` / `StatObject` / `PutObject` / `PutObjectIfMatch` / `DeleteObject` / `DeletePrefix` / `ListObjects`）：按对象键直接读写与前缀列举，`file` 驱动计算确定性 MD5 ETag，`oss` 驱动走 `oss.IfMatch` 乐观锁。

对象存储会失联，“读不到”与“读到空”在接口层分开表达，缺键报 `store.ErrNotFound`，乐观锁冲突报 `store.ErrETagMismatch`。

provider 只读写自己的桶（`qtcloud-provider`）；项目资源正文在 qtcloud-work 的 workspace（`workspaces/{workspace}/categories/{category}/artifacts/{artifact}`），只经 `QTCLOUD_WORK_BASE_URL` 的工作区 API 访问，不直接访问 qtcloud-work 的桶。

自有桶内布局：

- `metadata.json`：结构清单正本（全局 `categories` 词表与 `collections` 登记）；
- `projects/<租户>/<项目>.json` 与 `projects/<租户>/<项目>.tokens.json`：项目元数据与项目级 `agent` 凭据哈希；
- `tenants/<租户>.json`：租户成员与角色归属表；
- `audit/<YYYY-MM-DD>/<ulid>.json`：跨租户写、管理口令写、agent 写与令牌写的审计对象；
- `agents/<租户>/<项目>/<agentId>.json`：项目级 Pi Agent 归属记录（租户、项目、创建者）；
- `chat/<租户>/<conversationId>.json` 与 `chat/<租户>/<conversationId>/messages/<messageId>.json`：租户级对话记录与消息历史；qtcloud-pi 自身只在内存保存 Agent 映射；
- `apps/<id>.json`：应用入口清单（`apps` 为空时读接口回退旧 `products/` 集合与编译内嵌种子）；
- `<租户>/<项目>/<类别>/`：仅保留目录占位对象（结构清单比对用），不再存资源正文。

技术栈：Go 标准库 + `net/http`，配置经环境变量注入，唯一第三方依赖是阿里云 OSS SDK（仅 oss 驱动用到）。
