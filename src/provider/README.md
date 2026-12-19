# qtcloud-provider

量潮云门户与三端客户端（`lite` / `studio` / `site`）的统一数据通道（Go）。按云 API 提供健康检查、租户、结构清单、应用入口与对话五组接口；支持管理口令、身份云本地 RS256 JWT 验签与身份云个人访问令牌（PAT）校验。

对话由本服务维护会话与消息历史，工作区上下文与 qtcloud-pi 调用委托 qtcloud-work provider 的 assistant 会话接口（`QTCLOUD_WORK_BASE_URL`）。调用 qtcloud-work 用身份云服务账号（`client_credentials`）换取的短期服务 JWT，不再使用静态共享密钥；`QTCLOUD_WORK_TOKEN` 仅作过渡。项目能力在 v0.2.0 下线，内容迁往 qtcloud-work 工作区。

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
QTCLOUD_WORK_BASE_URL=https://api.quanttide.com/qtcloud-work \
QTCLOUD_WORK_CLIENT_ID=qtcloud-provider \
QTCLOUD_WORK_CLIENT_SECRET=... \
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
| `QTCLOUD_WORK_BASE_URL` | 无 | qtcloud-work provider 基址（线上 `https://api.quanttide.com/qtcloud-work`）；为空时对话能力回 `503 service_unavailable` |
| `QTCLOUD_AUTH_TOKEN_URL` | `https://api.quanttide.com/qtcloud-auth/oauth/token` | 身份云令牌端点，用于服务账号 `client_credentials` |
| `QTCLOUD_WORK_CLIENT_ID` / `QTCLOUD_WORK_CLIENT_SECRET` | 无 | qtcloud-work 服务账号凭据；配齐后以 `Authorization: Bearer` 调用，取代静态令牌 |
| `QTCLOUD_WORK_AUDIENCE` / `QTCLOUD_WORK_SCOPE` | `qtcloud-work` / `work:provider` | 换取服务令牌时声明的 audience 与 scope |
| `QTCLOUD_WORK_TOKEN` | 无 | **已弃用**。旧的 qtcloud-work 共享令牌，请求时放在 `X-Qtcloud-Work-Token` 头；仅在没有服务账号凭据时使用 |

## 接口

| 方法 | 路径 | 权限 | 行为 |
|:-----|:-----|:-----|:-----|
| GET | `/healthz` | 公开 | 健康检查，回带当前存储驱动：`{"status":"ok","driver":"file"}` |
| GET | `/tenants` | 任意凭据 | 列出当前凭据可用租户与角色 |
| GET / PUT | `/metadata` | 管理口令 | 读取或更新结构清单（7 条校验） |
| GET | `/metadata/check` | 管理口令 | 清单与桶内实际前缀的比对报告 |
| POST | `/metadata/apply` | 管理口令 | 按清单补齐缺失目录对象（只增不删、幂等） |
| GET | `/apps?surface={端}` | 公开 | 该端应用入口清单（`lite` / `studio` / `site`） |
| GET / PUT | `/apps/{app}` | 读：公开；写：管理口令 | 读取（含种子回退）或创建/更新应用记录 |
| PUT / DELETE | `/apps/{app}/surfaces/{surface}` | 管理口令 | 更新或下架单端入口 |
| POST / GET | `/chat` | 租户成员 | 创建或列出当前租户的对话 |
| GET / DELETE | `/chat/{conversationId}` | 租户成员 | 获取或删除对话（删除时释放 qtcloud-work 侧会话） |
| GET | `/chat/{conversationId}/messages` | 租户成员 | 列出消息历史 |
| POST | `/chat/{conversationId}/messages` | 租户成员 | 发送消息（SSE，可选 `workspace` 取工作区上下文并同步产物到沙箱） |
| GET | `/chat/{conversationId}/workspace/changes?workspace={workspace}` | 租户成员 | 列出工作区待确认变更（委托 qtcloud-work） |
| POST | `/chat/{conversationId}/workspace/apply` | 租户成员 | 请求体 `{"workspace":"…"}`，写回工作区产物并逐条记录 `artifact.put` / `artifact.delete` 审计 |

端点约定、角色矩阵与数据模型见 [云 API 参考](../../docs/api-references/provider.md)，架构决策见 [provider 决策](../../docs/dev-guide/provider.md)。

## 存储

持久层用 `quanttide-core-toolkit` 的 `storage` 包（`github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage`），服务内不再保留本地存储实现；`oss` 驱动在 `storage/oss` 子包，空导入即注册。两种驱动同一套集合面与对象面接口：

- 集合面（`List` / `Get` / `Create` / `Update` / `Put` / `Delete`）：键映射为 `<集合>/<id>.json`；
- 对象面（`GetObject` / `StatObject` / `PutObject` / `PutObjectIfMatch` / `DeleteObject` / `DeletePrefix` / `ListObjects`）：按对象键直接读写与前缀列举，`file` 驱动计算确定性 MD5 ETag，`oss` 驱动走 `oss.IfMatch` 乐观锁。

对象存储会失联，“读不到”与“读到空”在接口层分开表达，缺键报 `storage.ErrNotFound`，乐观锁冲突报 `storage.ErrETagMismatch`。

provider 只读写自己的桶（`qtcloud-provider`）；工作区产物在 qtcloud-work 的桶，经 `QTCLOUD_WORK_BASE_URL` 的 assistant 会话 API 访问，不直接访问 qtcloud-work 的桶，也不直连 qtcloud-pi。

自有桶内布局：

- `metadata.json`：结构清单正本（全局 `categories` 词表与 `collections` 登记）；
- `tenants/<租户>.json`：租户成员与角色归属表；
- `audit/<YYYY-MM-DD>/<ulid>.json`：跨租户写、管理口令写与对话相关写的审计对象；
- `chat/<租户>/<conversationId>.json` 与 `chat/<租户>/<conversationId>/messages/<messageId>.json`：租户级对话记录与消息历史；
- `apps/<id>.json`：应用入口清单（`apps` 为空时读接口回退编译内嵌种子）；
- `projects/<租户>/<项目>.json` 与 `<租户>/<项目>/<类别>/`：历史项目记录与目录占位（项目接口已下线，结构清单比对仍按历史记录推导）。

技术栈：Go 标准库 + `net/http`；路由装配、响应/错误体、CORS、配置读取与持久层用 `quanttide-core-toolkit`（`server` / `httpx` / `config` / `storage` / `storage/oss`），身份凭据用 `quanttide-auth-toolkit`，OSS SDK 由 core 的 `storage/oss` 引入。
