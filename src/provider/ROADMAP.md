# provider ROADMAP

qtcloud provider（`src/provider/`，Go）。当前版本 `0.1.1-beta.4`：对齐云 API 2.0——全量数据面、身份云本地 RS256 JWT 校验与 PAT（`qtpat_*`）经 `/userinfo` 校验、租户角色、项目级 `agent` 凭据、租户级 `/chat` 对话与审计落对象；对话支持操作 qtcloud-work 工作区（产物同步到 Agent 沙箱、清单注入、变更列出与写回）。
接口面与数据模型以 [云 API](../../docs/api-references/provider.md)（v2.0）为准，决策以 [provider 决策](../../docs/dev-guide/provider.md) 为准。

## v0.2.0：删除已弃用的过渡接口

| 下线项 | 替代 |
|:-------|:-----|
| `/products*` 旧路径与 `products/` 集合读取回退 | `/apps*` 与 `apps/` 集合 |
| `/projects*`、`/projects/{project}/categories*`、`/projects/{project}/resources*`、`/projects/{project}/tokens*` | qtcloud-work provider 的 `/workspaces/{workspace}/categories/{category}/artifacts*` |
| `/projects/{project}/agents*` | qtcloud-work provider 的工作区能力 |
| `/chat` 请求体 `project` 字段与工作区变更/写回的 `project` 模式 | 工作区模式（`workspace` 参数）已提供同等能力 |

过渡期内上述接口继续可用，响应回带 `Deprecation: true` 与 `X-Qtcloud-Deprecation`。

## 0.1.0-alpha.4：删掉共享管理员口令那组接口

`QTCLOUD_ADMIN_TOKEN` 与以它为凭据的一切一起删：

| 删掉的东西 | 现在的替代 |
|:---|:---|
| 环境变量 `QTCLOUD_ADMIN_TOKEN`（`internal/config` 里那个字段） | 无凭据配置；将来只有身份云凭据与项目令牌 |
| `PUT /products/{产品}`、`PUT /products/{产品}/surfaces/{端}`、写校验与首次落种子 | 人手写桶：`ossutil cp <产品>.json oss://qtcloud-provider/products/<产品>.json` |
| `PUT /metadata`、`POST /metadata/apply`、六条清单校验 | 人手改桶里的 `metadata.json`，改完 `GET /metadata/check` 验；缺的目录 `ossutil mkdir` 补 |
| projects 组的过渡读（响应头 `X-Qtcloud-Auth-Mode: token-preview`） | 整组等身份接线（见下）；在那之前缺凭据 401，不留口令后门 |

**理由**：一个共享口令同时能改桶结构、改产品清单、跨租户写，等于把所有写权限压在一处；写日志的 agent 反而最不该拿着它。
凭据只有两种才对得上权责——用户凭据（身份云）与项目令牌——两者都还没接上，所以写面整体往后排。

保留没动：`GET /products`（三端投影 + 种子兜底）、`GET /products/{产品}`、`GET /metadata`、
`GET /metadata/check`（期望前缀含 `contents` 与 `collections`）。projects 读面的代码随口令门一起移除，在 `0.1.0-alpha.3`（`fae84e2`）里可取回。

## 0.1.0-alpha.5：对齐云 API 2.0——数据面、身份云本地校验与凭据闭环

云 API 2.0 把结构模型从静态 `contents` 白名单升级为「全局 `categories` 词表 + 项目/类别生命周期 + 资源读写 + 产品写面」，并恢复管理口令作为平台级管理凭据。
身份云不再通过 `GET /qtcloud-auth/userinfo` 远程透传校验，改为在 provider 进程内本地验签 `qtcloud-auth` 签发的 RS256 JWT，消除每请求上游 RTT、冷启动假 502 与上游可用性耦合。
本版一次性闭环 v2.0 数据面、身份云本地校验、租户角色、项目级 `agent` 凭据与审计落对象。

### 做

| 项 | 对应文档 | 验收 |
|:---|:---------|:-----|
| 统一错误体与鉴权骨架 | 云 API 第 3、4 节 | 错误体改为 `{"error":{"code","message"}}`；恢复 `QTCLOUD_ADMIN_TOKEN`（常量时间比对，未配回 `401`）；公开读保持无鉴权；任何凭据不进 URL 查询参数，只认 `Authorization: Bearer <token>` |
| 身份云本地 JWT 校验 | 云 API 第 3 节 | 进程内校验 RS256 JWT（签名、`exp`/`nbf`、可选 `iss`/`aud`），取 `sub` 认人；公钥支持静态 PEM 或 JWKS 本地缓存；不调 `/userinfo`，不认不透明令牌；签名错回 `401`，过期回 `401 token_expired` |
| 租户归属与 `GET /tenants` | 云 API 第 5 节 | 平台级集合 `tenants`（`tenants/<租户>.json` 记成员角色，入 `collections`）；`GET /tenants` 回可用租户与角色；`X-Qtcloud-Tenant` 三态：单租户可省、多租户或管理口令缺头 `400 tenant_required`、越权 `403` |
| 角色权限矩阵落地 | 云 API 第 3、6–8 节 | `admin` / `owner` 可管项目、类别与资源；`member` 可读项目/类别并读写删资源；管理口令保持平台级全权；越权统一回 `403` |
| 存储层补齐 | — | `internal/store` 增 `StatObject`、`PutObjectIfMatch`（`oss` 走 `oss.IfMatch`，`file` 算确定性 ETag 加锁比对，冲突回 `ErrETagMismatch`）与 `DeletePrefix`；定死项目元数据落桶键 |
| 结构清单 v2.0 | 云 API 第 9 节 | `Metadata` 从 `contents` 切为 `categories` 词表；`GET /metadata`、`GET /metadata/check`（按已启用类别项目 + `collections` 推导）、`PUT /metadata`（7 条校验）、`POST /metadata/apply`（幂等，缺清单 `412`） |
| 项目管理面 | 云 API 第 6 节 | `GET /projects`（`withCounts`）、`POST /projects`（`201`，校验名称与初始类别，重名 `409 conflict`）、`GET /projects/{project}`、`PATCH /projects/{project}`（`name` 不可改）、`DELETE /projects/{project}`（非空未带 `force=1` 回 `409 conflict`） |
| 类别启停面 | 云 API 第 7 节 | `GET /projects/{project}/categories`、`GET /projects/{project}/categories/{category}`、`PUT .../categories/{category}`（校验词表 + 建目录 + 幂等，不在词表 `400 category_unknown`）、`DELETE`（有资源 `409 conflict`） |
| 资源读写面 | 云 API 第 8 节 | 响应带 `Cache-Control: private, no-store`；`GET .../resources`（`prefix`/`limit`/`cursor` 回 `nextCursor`）；`GET .../{resource}`（JSON > 1 MiB 回 `413`，`raw=1` 回 `text/markdown`）；`PUT`（`If-Match` 冲突 `409 etag_mismatch`，未启用回 `404`）；`DELETE`（幂等 `204`） |
| 项目级 `agent` 凭据 | 云 API 第 3、8 节 | `qtpt_*` 签发、仅存哈希、常量时间比对；仅读写绑定项目资源，越项目或碰管理面/结构/产品一律 `403`；补 `POST/GET/DELETE /projects/{project}/tokens`（列表脱敏） |
| 审计落对象 | provider 决策 | 跨租户写、agent 写与令牌写先打结构化 `slog`，再落 `audit/<YYYY-MM-DD>/<ulid>.json`（登记进 `collections`）；落桶失败打错误日志不阻断业务 |
| 产品入口写面恢复 | 云 API 第 10 节 | 保留 `GET /products`、`GET /products/{product}`（含 CORS 与 `Cache-Control: public, max-age=60`）；恢复 `PUT /products/{product}`、`PUT/DELETE /products/{product}/surfaces/{surface}`（管理口令保护，按 2.0 校验） |
| 文档同步 | — | 同步更新 `docs/api-references/provider.md`（第 3、4、5、12 节）、`docs/dev-guide/provider.md`、`src/provider/README.md`、`docs/myst.yml` 与 `docs/index.md`（含本地 JWT 校验方案、角色权限矩阵、agent 凭据端点、错误码与旧版拆分页断链） |

### 实现时顺手定死并回写云 API 的口径

- `401` / `403` / `412` / `502` 的 `code` 枚举（如 `unauthorized` / `token_expired` / `metadata_missing`）；
- `POST /projects` 与 `PATCH /projects/{project}` 的字段必填性与默认值，以及 `withCounts=1` 超过计数上限（10000）时的响应约定；
- `GET .../resources` 的 `limit` 默认值（100）与上限（1000），以及 `raw=1` 是否同时认 `Accept: text/markdown`；
- `GET /products` 省略 `surface` 保持 `404`，`GET /products/{product}` 保留种子回退，`Collection` 保留可选扩展字段透传；
- 项目级 `agent` 凭据管理端点（`POST/GET/DELETE /projects/{project}/tokens`）的请求/响应形状与令牌格式（`qtpt_*`）。

### 本地校验的边界与取舍

- 只认 `qtcloud-auth` 签发的 RS256 JWT，不再调 `/userinfo`，也不认不透明长期令牌；
- 本地验签无法感知 `exp` 前的即时撤销与账号停用，依赖短有效期 access token + refresh token（或后续补 `jti` 黑名单）；
- 静态公钥模式零网络依赖；JWKS 模式仅在冷启动或遇未知 `kid` 时拉取并缓存，拉取失败回 `502 auth_upstream_unavailable`（已缓存密钥不受影响）。

### 不做（留给后续）

不透明长期令牌（`/tokens`）的远程 introspection 接线、`jti` 实时撤销黑名单与账号停用同步、租户新建/删除接口（租户仍由桶目录与 `metadata.json` 管）均留到后续版本。
三端（lite / studio / site）接入 products 属各自 scope，不在 provider scope；写入时维护的计数索引等日志量把 `?withCounts=1` 拖慢再说。

### 约束

- 结构清单语义对齐 v2.0：类别名必须来自 `metadata.json` 的 `categories` 词表，项目内启用后才能写资源；读按桶里实情，写按已启用状态；
- 任何凭据不进 URL 查询参数，只认 `Authorization: Bearer <token>`；
- 离线验收：`file` 驱动造夹具覆盖全部读写与冲突分支（`409`、`412`、`413`、`400`），测试内动态生成 RSA 密钥对签发正常/篡改/过期 JWT 覆盖角色矩阵、租户三态、agent 越权与审计落盘；
- 真桶验收：对真桶跑一次 `GET /metadata/check`。

## 验证

```bash
cd src/provider && go build ./... && go vet ./... && go test ./...
pytest -v
qtcloud-devops release audit --scope provider
```

线上验收（`provider/v0.1.0-alpha.5` 之后）：

- 无凭据打 `/projects` 回 `401`；带管理口令与 `X-Qtcloud-Tenant` 走通「`PUT /metadata` → `POST /projects` → `PUT .../categories/{category}` → `PUT/GET/DELETE .../resources/{resource}` → `GET /metadata/check`」全链路；`GET /products?surface=lite` 保持 `200`；
- 带 `qtcloud-auth` 签发的 RS256 JWT 调 `GET /tenants` 回可用租户与角色；单租户可省 `X-Qtcloud-Tenant`、多租户缺头回 `400 tenant_required`；`member` 写资源成功、建项目回 `403`；`agent` 凭据仅读写绑定项目、碰其他项目或 `/metadata` 回 `403`；跨租户写与 agent 写均落 `audit/` 对象。
