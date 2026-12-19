# CHANGELOG

## [0.2.0-alpha.4] - 2026-12-19

### Changed

- 调 qtcloud-work 的客户端 `internal/workprovider` 收敛到 core `upstream.Client`（core 升至 `v0.1.0-alpha.3`）：服务令牌动态注入、旧 `X-Qtcloud-Work-Token` 回退、SSE 原始响应与错误解析走通用层，本包只保留 DTO、路径与工作区名校验
- 对话上游错误映射改用 `upstream.APIError`，404/502 响应形状与文案保持不变

## [0.2.0-alpha.3] - 2026-12-19

### Changed

- 通用层收口到 `quanttide-core-toolkit/packages/go v0.1.0-alpha.2`：响应与错误体改用 `httpx`（保留 `Nested` 错误体）、CORS 预检改 `httpx.CORS` 中间件、环境变量读取改 `config.Env`、路由装配与健康检查/优雅启停改 `server.App`
- 持久层删除本地 `internal/store`，改用 core `storage` + `storage/oss`：接口、键映射与错误语义不变，错误值改为 `storage.ErrNotFound` / `storage.ErrETagMismatch`；`Config.Store` 字段更名 `Storage`，环境变量名仍为 `QTCLOUD_STORE_*`
- `file` 驱动记录落盘改为 `<集合>/<id>.json`（与 `oss` 键映射一致），本地开发旧 `data/` 集合文件需重建

## [0.2.0-alpha.2] - 2026-12-19

### Changed

- 调 qtcloud-work 改用身份云服务账号：`client_credentials` 换取 15 分钟 RS256 服务 JWT（`Authorization: Bearer`），按过期前 60 秒刷新并缓存；新增配置 `QTCLOUD_AUTH_TOKEN_URL`、`QTCLOUD_WORK_CLIENT_ID` / `QTCLOUD_WORK_CLIENT_SECRET` / `QTCLOUD_WORK_AUDIENCE` / `QTCLOUD_WORK_SCOPE`；`QTCLOUD_WORK_TOKEN`（`X-Qtcloud-Work-Token`）降为过渡方案

## [0.2.0-alpha.1] - 2026-12-19

### Changed

- 对话的工作区上下文与 qtcloud-pi 调用下沉到 qtcloud-work provider（`v0.1.1`）：带 `workspace` 的消息、`workspace/changes` 与 `workspace/apply` 委托 qtcloud-work provider 的 assistant 会话接口（`/assistant/sessions/{sessionId}/messages`、`workspace/changes`、`workspace/apply`、删除会话），provider 保留 `/chat*` 对外接口、会话与消息历史、鉴权、SSE 透传与写回审计；会话记录不再保存 pi Agent 映射与同步状态
- 删除项目与旧实现：`/projects*`、`/projects/{project}/agents*`、`/projects/{project}/tokens*`、对话请求体 `project` 模式、`internal/workcontext`、`internal/pi` 与直接读写工作区产物的逻辑；删除 `QTCLOUD_PI_*` 配置、terraform VPC 与 PrivateLink 绑定及对应部署变量
- 下线旧 `/products*` 路径与 `products/` 集合读取回退，应用入口以 `/apps*` 为准
- 移除项目级 `agent` 凭据（`qtpt_*`）的签发与校验
- 本地 JWT 验签的公钥加载与 JWKS 缓存改用 `quanttide-auth-toolkit v0.1.2`：静态公钥支持多块 PEM、PKCS1、base64(PEM) 与文件路径统一加载；JWKS 未知 `kid` 刷新改用 `jwks.CachedProvider`（保留原有缓存语义与上游故障返回 `502 auth_upstream_unavailable`）；`mapAuthError` 改用 `identity.ErrorMapper` 映射领域错误


## [0.1.1] - 2026-12-18

### Changed

- 0.1.1 正式版，代码与 `0.1.1-rc.2` 一致：对话与工作区读写链路（qtcloud-work 工作区、qtcloud-pi 0.1.1）已通过发布候选验证

## [0.1.1-rc.2] - 2026-12-18

### Changed

- 重新部署以接入 qtcloud-pi `0.1.1-rc.1` 的新服务实例（`QTCLOUD_PI_BASE_URL` 变量更新），修复 `rc.1` 部署仍指向旧实例的问题

## [0.1.1-rc.1] - 2026-12-18

### Changed

- 将 `0.1.1-beta.5` 提升为 `0.1.1-rc.1`：功能冻结，进入发布候选；对话与工作区读写链路已在线上验证

## [0.1.1-beta.5] - 2026-12-18

### Fixed

- qtcloud-pi 客户端在响应体关闭时才取消请求上下文，修复大文件读取报 `context canceled` 的问题（影响对话工作区变更对比）

## [0.1.1-beta.4] - 2026-12-18

### Changed

- 重新部署以接入新版 qtcloud-pi 服务实例（`QTCLOUD_PI_BASE_URL` 变量更新）：修复文件列表带尾斜杠前缀的校验错误

## [0.1.1-beta.3] - 2026-12-18

### Added

- 对话带 `workspace` 时把 qtcloud-work 工作区产物同步到 Agent 沙箱 `workspaces/{workspace}/categories/{category}/artifacts/{artifact}`，并注入工作区资料清单（不含正文）；非 UTF-8 产物不同步并在清单中列出
- 对话工作区变更/写回支持 `workspace` 参数：`GET /chat/{conversationId}/workspace/changes?workspace=<名称>` 列出沙箱与产物的差异，`POST /chat/{conversationId}/workspace/apply`（请求体 `{"workspace":"<名称>"}`）写回 qtcloud-work 产物，审计记录 `artifact.put` / `artifact.delete`（带 `workspace` 字段）

### Changed

- `project` 模式的对话变更/写回保留兼容并回带弃用头，`workspace` 模式不带弃用头；二者不能同时指定

## [0.1.1-beta.2] - 2026-12-18

### Added

- 接受身份云个人访问令牌（`qtpat_*`）：带令牌调用身份云 `GET /userinfo` 取 `sub`，与 JWT 走同一租户归属解析；新增配置 `QTCLOUD_AUTH_BASE_URL`（未配置时不接受 PAT）；JWT 仍本地验签

## [0.1.1-beta.1] - 2026-12-18

### Changed

- 将 `0.1.1-alpha.9` 提升为 `0.1.1-beta.1`：应用入口（`/apps*`）、租户级 `/chat` 对话、qtcloud-work 工作区接口（`/workspaces/{workspace}/categories/{category}/artifacts*`）与 provider 存储边界重划纳入 beta 基线；项目与旧 `/products*` 接口保留兼容到 v0.2.0

## [0.1.1-alpha.9] - 2026-12-18

### Changed

- 存储边界重划：provider 只读写自己的桶 `qtcloud-provider`（`QTCLOUD_STORE_PATH` 回到自有桶），桶内只留 metadata、apps/products、projects 元数据、tenants、agents、audit、chat；项目资源正文归 qtcloud-work 的 workspace
- 项目类别/资源接口改为经 qtcloud-work 工作区 API（`workspaces/{workspace}/categories/{category}/artifacts/{artifact}`）读写，项目名即工作区名；项目创建、修改、删除同步工作区；workspace 上下文与 Agent 工作区同步写回同样走该 API
- 对话 `workspace` 参数由 `workbench/workspace` 改为工作区名；新增 `QTCLOUD_WORK_TOKEN`（`X-Qtcloud-Work-Token` 头）用于调用 qtcloud-work 工作区接口

## [0.1.1-alpha.8] - 2026-12-18

### Added

- 对话发送消息支持可选 `workspace`（`workbench/workspace`）：经 `QTCLOUD_WORK_BASE_URL` 调用 qtcloud-work provider 读取工作区与子资源摘要，注入对话上下文；消息历史记录 `workspace`
- 新增 `/apps*` 应用入口接口：`GET /apps?surface=`、`GET/PUT /apps/{app}`、`PUT/DELETE /apps/{app}/surfaces/{surface}`，记录落 `apps` 集合（`apps/<id>.json`），种子改为 `seed/apps.json`；读接口在 `apps` 为空时回退旧 `products` 集合与种子

### Changed

- 产品概念改称应用；旧 `/products*` 路径保留兼容，响应回带 `Deprecation: true` 与 `X-Qtcloud-Deprecation`，标记 v0.2.0 下线
- 项目、类别、资源与项目级 Agent 接口保留兼容，响应回带弃用头，标记 v0.2.0 下线（内容迁往 qtcloud-work 的 workspace）
- 运行时数据桶改为 `qtcloud-work-provider`（`QTCLOUD_STORE_PATH` 由 terraform 变量 `provider_store_bucket` 指定）

### Removed

- 移除 Gitea 内网 API 集成、`GET /gitea/health` 诊断接口及 `QTCLOUD_GITEA_BASE_URL` / `QTCLOUD_GITEA_TOKEN` 配置（相关配置迁移至 qtcloud-pi）

## [0.1.1-alpha.7] - 2026-12-18

### Changed

- `GET /gitea/health` 鉴权由管理口令改为任意有效 qtcloud 凭据（生产未配置 `QTCLOUD_ADMIN_TOKEN`，身份云 JWT 或项目 `agent` 凭据可直接调用）

## [0.1.1-alpha.6] - 2026-12-18

### Added

- 接入 Gitea API：新增 `QTCLOUD_GITEA_BASE_URL` / `QTCLOUD_GITEA_TOKEN` 配置与 `internal/gitea` 客户端；新增管理口令保护的 `GET /gitea/health` 诊断接口，返回 Gitea 版本与机器账号

## [0.1.1-alpha.5] - 2026-12-18

### Added

- 新增租户级对话接口 `/chat`：provider 维护会话记录与消息历史（创建/列出/获取/删除对话、列出消息、发送消息 SSE、列出与写回工作区变更），推理与项目文件处理交给 qtcloud-pi 的 Agent 执行；会话记录落桶 `chat/<租户>/<conversationId>.json`，消息落桶 `chat/<租户>/<conversationId>/messages/<messageId>.json`；上游 Agent 过期时自动重建并重试一次

### Changed

- 根目录 `/agents*` 下线：租户级 Agent 创建、对话、文件与删除路由移除，项目级 `/projects/{project}/agents*` 保留

## [0.1.1-alpha.4] - 2026-12-18

### Added

- Agent 发送消息前把项目资源同步到 qtcloud-pi 工作区（`projects/{project}/categories/{category}/resources/{resource}`），按完整内容摘要判断是否需要更新；上下文文本补充工作区文件路径与修改说明
- 新增 `GET .../workspace/changes` 与 `POST .../workspace/apply`：比较工作区与项目资源列出待确认变更，用户确认后写回资源对象并记录审计
- qtcloud-pi 客户端新增 `ListFiles`，调用工作区文件列表接口

### Changed

- 项目资料上下文改为工作区文件加短清单（项目、类别、工作区路径与更新时间），不再把资源正文拼入消息；正文由 Agent 按需读取工作区文件

## [0.1.1-alpha.3] - 2026-12-18

### Added

- Agent 消息接口支持项目资源上下文：项目级路径默认使用路径项目，租户级 `/agents*` 可通过请求体可选 `project` 指定项目；provider 将项目资源快照（单资源 8 KiB、单次上下文 32 KiB 上限，超出列路径）注入用户消息，同项目且资源未变化时不重复注入
- 新增 `internal/workcontext` 与 `contextSource` 端口：领域快照渲染与摘要独立于对象存储和 qtcloud-pi

## [0.1.1-alpha.2] - 2026-12-18

### Added

- 新增租户级一级 Agent 入口（`/agents*`）：不绑定项目，供 Lite 办公页使用；覆盖创建、SSE 对话、删除与工作区文件读写，归属记录落桶 `agents/<租户>/_/<agentId>.json`，项目级 `agent` 凭据访问回 `403 forbidden`

## [0.1.1-alpha.1] - 2026-12-18

### Added

- 新增项目级 Pi Agent 能力：`POST /projects/{project}/agents`、`POST .../agents/{agentId}/messages`（SSE）、`DELETE .../agents/{agentId}` 与 `PUT/GET/DELETE .../agents/{agentId}/files?path=...`，通过 `QTCLOUD_PI_BASE_URL` 私网代理 qtcloud-pi
- Agent 归属记录落桶 `agents/<租户>/<项目>/<agentId>.json`，创建/对话/删除/文件写操作接入现有审计
- provider FC 挂载平台 VPC 并接入 Agent Sandbox PrivateLink；新增 `QTCLOUD_PI_*` 配置项与文档

### Changed

- Agent 工作区文件接口改用 `?path=...` 查询参数（与 qtcloud-pi 对齐，兼容 API 网关参数透传）

## [0.1.0] - 2026-12-17

### Changed

- 由 `0.1.0-beta.2` 晋升为正式版：云 API 2.0 全量数据面、身份云本地 RS256 JWT 验签、租户角色矩阵、项目级 agent 凭据、审计与可用类别词表接口进入稳定版

## [0.1.0-beta.2] - 2026-12-17

### Added

- 新增 `GET /projects/{project}/categories/available`：向租户成员与绑定项目的 agent 返回全局类别词表，供 Studio 启用分类时选择，不再要求客户端读取仅管理口令可访问的 `/metadata`

## [0.1.0-beta.1] - 2026-12-17

### Changed

- 将 `0.1.0-alpha.7` 提升为 `0.1.0-beta.1`：云 API 2.0 数据面、身份云本地 RS256 JWT 验签、租户角色矩阵、项目级 agent 凭据与生产环境公钥注入纳入 beta 基线

## [0.1.0-alpha.7] - 2026-12-17

### Fixed

- 生产 FC 注入身份云验签公钥（`QTCLOUD_AUTH_PUBLIC_KEY`，支持 base64(PEM)），修复登录后解析身份云 JWT 返回 401 的问题

## [0.1.0-alpha.6] - 2026-12-17

### Fixed

- 补齐 `OPTIONS /tenants` 与项目凭据端点的 CORS 预检路由，修复 H5 携带 Authorization 访问租户列表被预检拦截

## [0.1.0-alpha.5] - 2026-12-17

### Added
- 实现对齐云 API 2.0 的全量数据面能力
- 补齐 provider 本地鉴权闭环

### Changed
- 更新 provider README 与 ROADMAP，同步云 API 拆分引用及迭代规划，并合并 alpha.5 与 alpha.6 的规划内容

### Added

- 统一错误体 `{"error":{"code","message"}}` 与完整错误码枚举（`invalid_request` / `tenant_required` / `category_unknown` / `unauthorized` / `token_expired` / `forbidden` / `not_found` / `conflict` / `etag_mismatch` / `metadata_missing` / `payload_too_large` / `internal_error` / `auth_upstream_unavailable`）
- 恢复平台级管理口令 `QTCLOUD_ADMIN_TOKEN`（常量时间比对，租户级接口必带 `X-Qtcloud-Tenant`）
- 身份云本地 RS256 JWT 验签（`internal/auth`，静态 PEM 或 JWKS 本地缓存，不调 `/userinfo`，不认不透明令牌）
- 租户归属表（`tenants/<租户>.json`）、`GET /tenants`、`X-Qtcloud-Tenant` 三态与 `admin` / `owner` / `member` / `agent` 角色权限矩阵
- 项目级 `agent` 凭据（`qtpt_*`，仅存 SHA-256 哈希）与 `POST/GET/DELETE /projects/{project}/tokens` 管理端点
- 审计落对象：跨租户写、管理口令写、agent 写与令牌写先打结构化 `slog`，再落 `audit/<YYYY-MM-DD>/<ulid>.json`（落桶失败不阻断业务）
- 存储层补齐：`StatObject`、`PutObjectIfMatch`（`oss` 走 `oss.IfMatch`，`file` 计算确定性 MD5 ETag 加锁比对）、`DeleteObject` 与 `DeletePrefix`
- 结构清单 v2.0：`Metadata` 切为全局 `categories` 词表，恢复 `PUT /metadata`（7 条校验）与 `POST /metadata/apply`（幂等，缺清单 `412`）
- 项目与类别 CRUD：项目元数据落 `projects/<租户>/<项目>.json`，类别启停校验词表，支持 `?withCounts=1`（上限 10000）
- 资源 CRUD：支持 `If-Match` 乐观锁、`raw=1` / `Accept: text/markdown`、超 1 MiB JSON 回 `413`、分页游标与幂等删除
- 恢复产品入口写面：`PUT /products/{product}`、`PUT/DELETE /products/{product}/surfaces/{surface}`（管理口令保护，首次写入保留内嵌种子）

## [0.1.0-alpha.4] - 2026-12-17

### Removed

- **共享管理员口令整套删除**：`QTCLOUD_ADMIN_TOKEN` 配置项与以它为唯一凭据的接口全部移除。一个环境变量同时能改桶结构、改产品清单、跨租户写，等于把所有写权限压在一处；写日志的 agent 恰恰最不该拿着它。凭据只留两种——身份云的用户凭据与项目令牌，两者都等身份接线
  - products 写面：`PUT /products/{产品}`、`PUT /products/{产品}/surfaces/{端}`、写校验、首次写入落种子——产品记录改由人手写桶（`products/<产品id>.json`）；`GET /products`、`GET /products/{产品}` 与种子兜底不动
  - 结构清单写面：`PUT /metadata`、`POST /metadata/apply`、六条清单校验——改清单改由人手改桶，改完 `GET /metadata/check` 验；`GET /metadata`、`GET /metadata/check` 不动
  - projects 组整组移除（`internal/handler/projects.go`）：这组接口的凭据只有用户凭据与项目令牌，两者都要等身份接线；过渡期的 `X-Qtcloud-Auth-Mode: token-preview` 口令读随之消失。读面代码在 `0.1.0-alpha.3`（`fae84e2`）里，身份接线时取回

## [0.1.0-alpha.3] - 2026-12-17

### Added

- 结构清单管理面（桶根 `metadata.json`）：`GET /metadata` 回本体（缺对象 404）、`GET /metadata/check` 比对期望与实际前缀回 `{ok, missing, unexpected, checked}`、`PUT /metadata` 换清单（六条校验，任一不过 400 且不落库）、`POST /metadata/apply` 按清单补目录对象（只增不删、幂等，缺清单回 412）
  - 期望前缀来自两处：`contents` 的租户 / 项目 / 类别，以及 `collections` 登记的集合前缀（`products/<产品id>.json` → `products/`）
- 租户内容读面 `projects` 组：`GET /projects`、`/projects/{项目}`、`.../categories`、`.../categories/{类别}`、`.../resources`（`prefix` / `limit` / `cursor` 游标翻页）、`.../resources/{资源}`（JSON 内联正文，>1 MiB 不内联，`?raw=1` 或 `Accept: text/markdown` 原样回）
  - 计数按需：`resources` / `updatedAt` 只在 `?withCounts=1` 时算，上限 10000，超了回 `counted: false`
  - 过渡期凭据：读面临时认 `QTCLOUD_ADMIN_TOKEN`，响应头带 `X-Qtcloud-Auth-Mode: token-preview`；缺凭据 401，缺 `X-Qtcloud-Tenant` 400，所有响应 `Cache-Control: private, no-store`
- `store` 增加对象面：`GetObject` / `PutObject` / `ListObjects(prefix, delimiter)` 双驱动同接口；file 驱动的目录按「以 `/` 结尾的 0 字节对象」上报，与对象存储对齐

## [0.1.0-alpha.2] - 2026-12-17

### Added

- 产品入口清单读写：`GET /products?surface={端}` 按端投影出三端要渲染的数组（按 `order, id` 升序，`name` 缺省回退产品名），`GET /products/{产品}` 读单条，`PUT /products/{产品}` 建改产品，`PUT /products/{产品}/surfaces/{端}` 上架单端；路径不带版本前缀
- 写接口鉴权 `QTCLOUD_ADMIN_TOKEN`：Bearer 口令缺失或不匹配回 401，服务端没配口令时同样一律 401
- 写入校验：`id` 与路径一致、端在三端内、`status` 在 `live` / `planned` 内、`live` 必须给 https `url`、`order` 必填，不通过回 400 且不落库
- 种子回退 `internal/handler/seed/products.json`：当前三处硬编码清单（lite `features`、studio `entries`、site `clouds`）合并成产品记录，store 一条没有时读接口回退种子；首次写入前先把种子落进 store，避免只上架一个产品就把种子顶掉
- 读接口回 `Cache-Control: public, max-age=60` 与 CORS 白名单头（门户与两端客户端三个来源），并处理 `OPTIONS` 预检
- handler 与 store 两侧测试（`products_test.go`、`store_test.go` 补 `ErrNotFound` 用例）

### Changed

- `store` 新增 `ErrNotFound`：缺键报哨兵错误，驱动失联等其余错误照常上报；`oss` 驱动的 `NoSuchKey` 按此翻译，桶名配错不会被当成“还没写过”
- `buildRouter` 接收持久层实例：`store.New` 建好的实例原先建完即关，没有任何路由能用它
- `src/provider/README.md` 同步：接口表补 products 四条、环境变量补 `QTCLOUD_ADMIN_TOKEN`

## [0.1.0-alpha.1] - 2026-12-14

### Added

- 服务骨架：Go 标准库 + `/healthz`，环境变量配置（`LISTEN_ADDR`），Dockerfile 多阶段构建
- 持久层 `internal/store`：`file`（本地 JSON 目录）与 `oss`（阿里云对象存储）双驱动同接口——`List` / `Get` / `Create` / `Update` / `Put` / `Delete`，键映射为 `<集合>/<id>.json`
- 存储配置走环境变量：`QTCLOUD_STORE_DRIVER`、`QTCLOUD_STORE_PATH`、`QTCLOUD_OSS_ENDPOINT`、`QTCLOUD_OSS_ACCESS_KEY_ID`、`QTCLOUD_OSS_ACCESS_KEY_SECRET`；开发默认 `file` 驱动落 `data/`
- `oss` 驱动缺桶名或缺凭据在启动时报错，不等到第一次读写；`oss` 驱动不给默认桶名
- `/healthz` 回带当前存储驱动（`{"status":"ok","driver":"file|oss"}`），部署后不必翻日志确认环境变量是否生效
