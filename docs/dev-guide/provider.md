# provider 决策

本页记 provider 已经定下、并会影响后续接口设计的决策。一条决策写四段：背景、决定、理由、边界与后果。推翻或改写时改同一节并注明日期，不另起一份。

## 通过 `metadata.json` 管理 OSS 的数据（2026-12-17，2026-12-17 按 v2.0 修订）

### 背景

主站的内容都放在私有桶 `qtcloud-provider` 里，桶内结构是三层：

```
<租户>/<项目>/<类别>/<资源>
<租户>/<项目>/<类别>/<日期>-<会话>.md
```

这套结构最初由人手工建目录对象并在桶根维护 `metadata.json`。2026-12-17 明确不把目录结构写进 IaC：terraform 只建桶本身（`manifests/terraform/provider.tf`），租户、项目、类别这些目录对象不进 terraform。于是结构靠什么维持一致成为核心问题。

### 决定

provider 通过桶根的 `metadata.json` 管理 OSS 的数据。这份清单是桶内结构的唯一正本（期望状态），v2.0 将结构模型从静态 `contents` 白名单升级为全局 `categories` 词表，并恢复管理口令（`QTCLOUD_ADMIN_TOKEN`）作为平台级管理凭据。

写入路径按清单解析（租户 → 项目 → 类别），类别名必须来自 `metadata.json` 的 `categories` 词表，项目内启用后才能写资源。项目元数据落平台级集合 `projects`（键 `projects/<租户>/<项目>.json`），类别可在项目内启停；`PUT /metadata` 执行 7 条校验，`GET /metadata/check` 比对期望与实际前缀，`POST /metadata/apply` 幂等补齐缺失目录对象（只增不删）。

不属于三级结构的平台级集合（`products`、`projects`、`tenants`、`audit`）均登记在 `metadata.json` 的 `collections` 里，桶根因此固定为租户目录、登记集合前缀与 `metadata.json` 自己。

### 理由

结构是数据，不是资源。租户与项目会变，做成 terraform resource 每加一个租户就要走一次 plan/apply；`metadata.json` 就在桶里，改它就是改结构，改数据不发版、不重启。这与“不进 IaC”的取舍自洽：terraform 管桶（建错代价大、变化少），provider 管桶里的结构（增删频繁、是业务决定），两边不重叠也不互相拉扯。

清单跟着数据走。谁读这个桶——端位、agent、人——第一件事都是读 `metadata.json`。文档会过期，数据旁边那份清单不会。写入口收在一处，路径合法性由 provider 判，不散在几个客户端脚本里各写一套。

### 边界与后果

只增不删：`POST /metadata/apply` 只补清单里缺的目录对象；桶里多出来的前缀报进差异报告，删不删由人定——前缀下面可能已经有对象，自动删等于删数据。

`metadata.json` 不是权限系统：租户隔离靠前缀与凭据角色判定（桶保持 private，凭据按租户或项目发）。清单只描述结构，不代表谁能读。清单缺失时读接口照常服务（结构未知不影响已知集合），写接口回 `412 metadata_missing`——不能往一个不知道结构的桶里写。

结构变更的流程固定三步：改 `metadata.json` 一次 → 跑一致性检查 → 收敛补齐。三步都只看这一份文件；没有第四条路（不在控制台手点、不在 terraform 里补资源、不在客户端脚本里硬编码路径）。代价是清单与实际会漂移，靠检查那一步发现，没有强一致；桶根的清单对象本身由管理口令或人工维护。

## 配套决定（2026-12-17，2026-12-17 按 v2.0 与本地校验修订）

`categories` 是全局词表，项目内启用后可写。`metadata.json` 的 `categories` 定义合法类别集合，项目通过 `POST /projects`、`PATCH /projects/{project}` 或 `PUT /projects/{project}/categories/{category}` 启用；不在词表内回 `400 category_unknown`，停用非空类别回 `409 conflict`。一句话概括：写按清单，读按桶。

管理口令与分权凭据并存。恢复 `QTCLOUD_ADMIN_TOKEN` 作为平台级管理凭据，负责结构清单（`/metadata*`）、产品入口写面（`PUT/DELETE /products*`）、跨租户排障与项目/类别管理；租户级接口必须携带 `X-Qtcloud-Tenant`。租户内容由身份云 JWT、个人访问令牌（`qtpat_*`）或项目级 `agent` 凭据（`qtpt_*`，仅存哈希、常量时间比对）访问，不设共享口令给 agent。

身份云改为本地 RS256 JWT 验签。不再远程调用 `GET /qtcloud-auth/userinfo`，改为在 provider 进程内校验 `qtcloud-auth` 签发的 RS256 JWT（签名、`exp`/`nbf`、可选 `iss`/`aud`），取 `sub` 认人；公钥支持静态 PEM（`QTCLOUD_AUTH_PUBLIC_KEY_PATH` / `QTCLOUD_AUTH_PUBLIC_KEY`）或 JWKS 本地缓存（`QTCLOUD_AUTH_JWKS_URL`）。消除每请求上游 RTT、冷启动假 502 与上游可用性耦合。

本地校验的边界与取舍：JWT 文本地验签，不调 `/userinfo`；本地验签无法感知 `exp` 前的即时撤销与账号停用，依赖短有效期 access token + refresh token（或后续补 `jti` 黑名单）。静态公钥模式零网络依赖，JWKS 模式仅在冷启动或遇未知 `kid` 时拉取并缓存，拉取失败回 `502 auth_upstream_unavailable`（已缓存密钥不受影响）。

2026-12-18 补 PAT 接入：`qtcloud-auth login` 落盘的是不透明长期令牌（`qtpat_*`），本地无法验签，CLI 无法直接用登录态调 provider。provider 对 `qtpat_*` 前缀改为带令牌调用身份云 `GET /userinfo` 取 `sub`（基址 `QTCLOUD_AUTH_BASE_URL`），随后与 JWT 走同一租户归属解析；JWT 仍本地验签，不增加 RTT。代价是 PAT 请求引入一次上游调用，撤销与账号停用即时生效；身份云不可用时该路径回 `502 auth_upstream_unavailable`。

租户归属落桶。`qtcloud-auth` 的 JWT 里没有组织/租户字段（也没有成员接口），归属表放平台级集合 `tenants`（`tenants/<租户>.json`：`members[{sub, role}]`，登记在 `collections`），等身份云出组织接口后降级成覆盖表。

审计有落点。跨租户写、管理口令写、agent 写与令牌写先打结构化 `slog`，再落平台级集合 `audit`（键 `audit/<YYYY-MM-DD>/<ulid>.json`，登记在 `collections`）；落桶失败打错误日志不阻断业务。计数按需：`resources` / `updatedAt` / `counted` 只有 `?withCounts=1` 才算（上限 10000，超了回 `counted: false`）——OSS 没有目录元信息，数一遍就是列一遍前缀。

## 相关

- 接口面与数据模型：[云 API](../api-references/provider.md)（基址、鉴权与角色矩阵、错误码、租户、项目、类别、资源、结构清单 `/metadata*`、产品入口 `/products*`）
- 命令行用法：[命令行参考](../api-references/cli.md)
- 桶与部署：`manifests/terraform/provider.tf`、`.github/workflows/deploy-provider.yml`

## 接入 qtcloud-pi（2026-12-18）

provider 增加项目级 Agent 与租户级对话能力，通过私网调用 `qtcloud-pi` 适配服务。项目级路由为 `/projects/{project}/agents*`，绑定项目；租户级路由为 `/chat*`，不绑定项目，由 provider 维护会话与消息历史，内部调用 qtcloud-pi 的 Agent 执行。

### 约定

- `qtcloud-pi` 只开内网访问，provider FC 挂在 `quanttide-platform` 的系统级 VPC；PrivateLink 终端节点由 `qtcloud-pi/manifests/terraform/` 管理，入口服务名为 `com.aliyuncs.privatelink.cn-hangzhou.sandbox`；
- provider 通过 `QTCLOUD_PI_BASE_URL` 读取 qtcloud-pi 服务沙箱的私网地址（`https://3000-<sandbox-id>.cn-hangzhou-vpc.sandbox.aliyuncs.com`）；如沙箱需要流量令牌，用 `QTCLOUD_PI_TRAFFIC_TOKEN` 注入 `e2b-traffic-access-token` 请求头；
- provider 是唯一对外的鉴权入口。项目级 Agent 路由按项目鉴权，复用 `AuthenticateTenant`，项目级 `agent` 凭据只能访问绑定项目的 Agent；对话 `/chat*` 只接受租户级凭据（管理口令、身份云 JWT 或个人访问令牌），项目级 `agent` 凭据回 `403 forbidden`；
- Agent 归属记录落桶：项目级 `agents/<租户>/<项目>/<agentId>.json`；对话记录落桶：`chat/<租户>/<conversationId>.json` 与 `chat/<租户>/<conversationId>/messages/<messageId>.json`。`qtcloud-pi` 的 Agent 映射仅存在服务进程内存，provider 需要独立记录归属与 Agent 映射，才能在多实例 FC 上判断越权并处理上游重启后的 404；
- 对话接口透传 SSE，设置 `Cache-Control: no-cache` 与 `X-Accel-Buffering: no`，客户端断开时取消上游请求；
- 文件接口限定在 Agent 沙箱工作区 `/tmp/qtcloud-workspace` 内，拒绝绝对路径与 `..`；文本上限 16 MiB。

### 部署联动

- `quanttide-platform` 的 VPC 增加 `cn-hangzhou-h` 交换机（PrivateLink 在 `cn-hangzhou` 仅支持 g、h、i）；终端节点复用平台安全组并放行 VPC 网段 TCP 443；
- `qtcloud/manifests/terraform/provider.tf` 给 FC 增加 VPC 配置并注入 `QTCLOUD_PI_BASE_URL` / `QTCLOUD_PI_TRAFFIC_TOKEN`；`deploy-provider.yml` 从仓库变量与密钥注入；
- `qtcloud-pi` 的服务沙箱默认最长存活 24 小时，重启后 Agent 映射丢失；调用方需要按 `404 not_found` 重新创建 Agent。

## Agent 项目资源上下文（2026-12-18）

### 背景

租户级 Agent 不绑定项目，原本只转发用户消息文本，读不到项目资源。需要让 Agent 能回答项目资料相关的问题，同时遵守分层：qtcloud 是应用层，qtcloud-work 是领域层，qtcloud-pi 是基础设施层。

### 决定

采用“工作区文件 + 资料清单注入”的方案：资源正文写入 Agent 工作区，消息里只注入项目资料清单（项目、类别、工作区文件路径与更新时间，不含正文），需要内容时由 Agent 读取工作区文件。清单的模型与渲染集中在 `internal/workcontext`（纯逻辑，不依赖存储与 qtcloud-pi；quanttide-work-toolkit 的 Go 包目前仍是空壳，就绪后可迁入领域层），对象存储读数由 `contextSource` 端口实现；provider 在 `POST .../messages` 时按项目读取资源，写入工作区，并把清单与用户消息拼成一条消息交给 `qtcloud-pi`。项目级路径默认使用路径项目；对话路径 `/chat/{conversationId}/messages` 通过请求体可选 `project` 指定项目。

上下文按项目与资源摘要记在 Agent 归属记录里：同项目且资源未变化时不重复注入，资源更新或切换项目后重新注入；项目没有资源时不注入。

### 理由

注入文本让 qtcloud-pi 只负责推理与对话，不解释资源目录结构，也不反向依赖应用层 API；依赖方向保持应用层→领域快照→基础设施适配。快照可以在未来复用于把资源写入 Agent 沙箱工作区，应用层无需改动。不采用 Agent 回调 provider API 的工具方案，因为那会让基础设施反向依赖应用层，并把鉴权凭据扩散到沙箱。

### 边界与后果

上下文按项目与快照摘要注入；资源变化下次发送才重新注入，旧消息里的上下文仍留在会话历史里。项目资料选择必须显式指定，对话不自动拼接全租户资源。资源规模超过上下文预算时只保留前部分资源正文，其余列路径；点击项目详情“与助理对话”会把项目写入助理页选择器。

## Agent 工作区同步与写回（2026-12-18）

### 背景

只把资源快照拼进消息文本时，Agent 能在对话里读到资源，但沙箱中没有对应文件，编辑结果只能留在 Agent 自己的工作区，用户需要手工搬回项目资源。需要让 Agent 直接处理项目资源文件，并且改动不能未经确认直接覆盖项目资源。

### 决定

工作区根目录由 qtcloud-pi 统一为 `/tmp/qtcloud-workspace`：文件接口与该路径一致，Pi 进程也以该目录为工作目录启动；qtcloud-pi 增加 `GET /agents/{id}/files/list?prefix=...` 列出工作区文件。

provider 在发送带项目的消息前，把项目资源按 `projects/{project}/categories/{category}/resources/{resource}` 写入 Agent 工作区；上下文文本只给资料清单（项目、类别、文件路径与更新时间），不放资源正文，避免把大量原始文档塞进 pi 的会话上下文。是否重新同步按完整资源内容的 `WorkspaceDigest` 判断：同项目且内容未变化时跳过，避免覆盖 Agent 在两轮之间对工作区的修改；资源更新或删除时更新、删除已同步文件。最近同步的项目、摘要与文件列表记在 Agent 归属记录里。

工作区改动不自动落库。provider 提供 `GET .../workspace/changes` 比较工作区文件与项目当前资源，返回 `create`/`update`/`delete` 待确认变更；用户在 Lite 助理页确认后调用 `POST .../workspace/apply`，provider 读取工作区正文写回资源对象，删除对应资源，逐条记录 `resource.put`/`resource.delete` 审计，并清空该 Agent 的上下文与工作区同步记录。工作区新增文件仍须落在项目已启用类别的资源目录下，其他路径不参与比较。

### 理由

provider 读取并同步工作区、写回对象存储，qtcloud-pi 只提供通用文件接口，依赖方向保持应用层 → 基础设施层，pi 不反向调用 provider API，也不持有 provider 凭据。由用户确认写回，避免模型改动直接覆盖项目资源；写回走与 Studio 相同的资源对象与审计路径，权限与记录保持一致。

### 边界与后果

工作区差异按文件内容比较，没有三路合并：资源被外部修改时，`update` 以工作区内容覆盖当前资源，确认前用户能看到待变更列表。工作区文件超过资源上传上限（16 MiB）时拒绝写回。Agent 工作区随 qtcloud-pi 沙箱生命周期存在，沙箱重建后需重新同步；旧版本 `workspaceFiles` 缺失时不做 `delete` 推断。

## 对话由 provider 维护（2026-12-18）

### 背景

根目录 `/agents*` 直接把 qtcloud-pi 的 Agent 概念暴露给客户端，会话历史只存在 qtcloud-pi 进程内存里，客户端还要自己保存 Agent 标识；沙箱过期后 Agent 丢失，对话与历史也随之断掉。

### 决定

根目录 `/agents*` 下线，改由 provider 提供 `/chat*` 对话接口。provider 自己维护会话记录（`chat/<租户>/<conversationId>.json`）与消息历史（`chat/<租户>/<conversationId>/messages/<messageId>.json`），会话标识由 provider 生成；每个会话在 qtcloud-pi 侧对应一个 Agent，映射记在会话记录里。provider 负责创建/列出/获取/删除会话、保存用户与助手消息、Agent 过期时重建并重试一次；SSE 逐块透传的同时从 `token` 事件累积助手回复并落桶。

provider 只做会话编排与记录，不自己完成推理或项目文件处理：推理、工具调用与工作区操作全部由 qtcloud-pi 执行；provider 调用其 Agent 接口，并在需要时同步项目资源与读取工作区差异。

项目级 `/projects/{project}/agents*` 保留，产品概念仍是项目绑定 Agent。

### 理由

对话是应用层的业务对象，Agent 是基础设施层的执行实例。把会话与消息留在 provider，客户端只需关心对话标识与消息历史；qtcloud-pi 沙箱过期或重建后，会话记录与历史仍在，下一次发送时 provider 可重建 Agent 继续。对话接口不再要求客户端理解或缓存上游 Agent 标识。

### 边界与后果

消息历史只记录用户原文与助手 `token` 拼接文本，不保存工具事件与上下文注入文本；`GET /chat/{conversationId}/messages` 按 ULID 正序返回。Agent 过期重建时新沙箱没有旧会话上下文，provider 会重新注入当前项目资料上下文并重新同步工作区，但此前对话轮次不会重放给新 Agent。删除会话时同时删除消息前缀与 qtcloud-pi 侧 Agent。对话接口不对外暴露工作区文件读写端点，项目文件处理仍通过工作区变更与写回接口完成。

## 应用概念取代产品（2026-12-18）

### 决定

产品改称应用：provider 的入口清单接口以 `/apps` 为准（`GET /apps?surface=`、`GET/PUT /apps/{app}`、`PUT/DELETE /apps/{app}/surfaces/{surface}`），记录写 `apps` 集合，种子文件为 `seed/apps.json`；Lite 的“产品”页、模型、接口与文案同步改为“应用”。

旧 `/products*` 路径保留兼容到 v0.2.0，响应回带 `Deprecation: true` 与 `X-Qtcloud-Deprecation`；读取时 `apps` 集合为空则回退旧 `products` 集合与内嵌种子，写入只落 `apps` 集合。

### 理由

“应用”与上层对话入口的说法一致：用户在助理页通过对话访问各个应用。provider 与 Lite 用同一个词，避免一边叫产品一边叫应用。分阶段替换让已发布的 Lite 与 Studio 继续可用，v0.2.0 再删旧路径。

### 边界与后果

桶根 `metadata.json` 的 `collections` 需登记 `apps`（`apps/<id>.json`），旧 `products/` 前缀不自动删除。旧 `/products*` 的写接口与 `/apps*` 共用同一份数据，改名后行为一致。

## 项目下线，内容迁往 qtcloud-work workspace（2026-12-18）

### 背景

项目是 qtcloud 应用层自造的容器（`<租户>/<项目>/<类别>/<资源>`），与 qtcloud-work 领域规范里的 Workspace 重叠。分层约定是 qtcloud 应用层、qtcloud-work 领域层、qtcloud-pi 基础设施层，项目内容应归领域层。

### 决定

项目功能整体下线，内容迁移到 qtcloud-work 的 workspace：qtcloud-work 的 provider 按 `/workspaces`、`/workspaces/{workspace}`、`/workspaces/{workspace}/categories/{category}/artifacts/{artifact}` 提供工作区、类别与产物接口（去掉工作台层级）；项目名即工作区名，类别与资源分别对应类别与产物。工作区对象键为 `workspaces/<工作区>.json`，产物键为 `workspaces/<工作区>/categories/<类别>/artifacts/<产物>`。工作区接口须带 `X-Qtcloud-Work-Token` 头（`QTCLOUD_WORK_TOKEN`），未配置时不挂载路由。

qtcloud provider 的 `/projects*`、`/projects/{project}/agents*` 与 `/chat/{conversationId}/workspace/*` 先保留兼容，响应回带弃用头，标记在 v0.2.0 下线；`/chat` 请求体的 `project` 字段同样在 v0.2.0 随项目下线。Lite 先下线“项目”页与助理页的项目资料选择器，底部标签改为助理、应用、我的；上层通过对话访问各个应用。

### 理由

项目与 workspace 是同一个位置上的两层模型，保留两份会让资源归属、权限与界面导航各走各的。把 workspace API 放到领域层，qtcloud 只做应用层的入口与对话编排，依赖方向保持应用层 → 领域层 → 基础设施层。先兼容再下线，已发布的 Studio 与 CLI 在过渡期内仍可用。

### 边界与后果

provider 各自只访问自己的桶：qtcloud provider 的 `QTCLOUD_STORE_PATH` 是自己的桶 `qtcloud-provider`，只存 metadata、apps/products、projects 元数据、tenants、agents、audit、chat 与目录占位；项目资源正文在 qtcloud-work 的桶 `qtcloud-work-provider`，qtcloud provider 经工作区 API 读写，不直接访问对方桶。`qtcloud-work-provider` 的 `metadata.json` 只登记 qtcloud-work 自己的工作区（schema `qtcloud.work/1`）。hermes 写日志直接写新桶的 `workspaces/hermes/categories/journal/artifacts/`。项目级 `agent` 凭据随项目一起退役；Studio 项目看板在 v0.2.0 前仍走旧接口，之后改接 qtcloud-work workspace。Lite 助理页暂时不选工作区，助手支持带 `workspace` 取工作区上下文（见下条）。

## 对话接入 qtcloud-work 工作区（2026-12-18）

### 背景

项目下线后内容归 qtcloud-work 的 workspace；Lite 与 CLI 的对话不再选项目，需要让助理按工作区取到上下文。qtcloud 应用层不直接读领域层桶里的内容，经 qtcloud-work provider 的 API 取摘要。

### 决定

qtcloud provider 新增 `QTCLOUD_WORK_BASE_URL`（线上指向网关 `https://api.quanttide.com/qtcloud-work`）与 `QTCLOUD_WORK_TOKEN`。`POST /chat/{conversationId}/messages` 请求体增加可选 `workspace`，取值为工作区名：provider 调 qtcloud-work provider 读取工作区、类别、产物元信息与正文，把产物同步到 Agent 沙箱 `workspaces/{workspace}/categories/{category}/artifacts/{artifact}`，并把工作区标题、说明与类别/产物名称清单（不含正文）拼进用户消息，再交给 qtcloud-pi；消息历史记录 `workspace`。会话记录的同步状态以 `workspace:<名称>` 为键，产物变化时重新同步并重新注入清单。指定 `workspace` 时忽略已弃用的 `project`。

2026-12-18 补齐写回：`GET /chat/{conversationId}/workspace/changes?workspace=<名称>` 对比沙箱文件与 qtcloud-work 产物，列出新增/更新/删除；`POST /chat/{conversationId}/workspace/apply` 请求体 `{"workspace":"<名称>"}` 把变更写回 qtcloud-work 产物（PUT/DELETE），每条记录 `artifact.put` / `artifact.delete` 审计并带 `workspace` 字段。写回后清空上下文与同步状态。产物名与类别名按工作区接口规则校验；超过 16 MiB 回 `413`。`project` 模式与对应接口保留弃用头到 v0.2.0。

项目兼容接口与 Agent 上下文：项目内容通过 qtcloud-work 工作区 API 读写（项目名即工作区名）；项目创建、修改、删除同步工作区元信息；发送带 `project` 的消息时经工作区 API 读取产物并同步到 Agent 工作区，写回同样经工作区 API。`workspaceChanges` 与 `applyWorkspace` 不再用对象存储直读项目内容。

### 理由

应用层只通过领域层 API 取数，不反向理解 workspace 内部存储；摘要注入延续项目资料上下文的最小暴露原则，不把大量正文塞进会话。provider 隔离后，每个 provider 只持有自己的存储与凭据，跨 provider 访问只走 API 与共享令牌。

### 边界与后果

工作区上下文只给工作区信息与类别/产物名称，不给正文；正文由 Agent 读沙箱文件，写回由用户确认后经工作区接口落地。非 UTF-8 产物不同步并在清单中列出。qtcloud-work provider 鉴权目前是共享令牌 `X-Qtcloud-Work-Token`，尚未接身份云 JWT；网关只透传该头与 `If-Match`。`qtcloud-work-provider` 桶只放工作区数据与自己的 `metadata.json`，不再与 qtcloud provider 共用桶。

## 工作区上下文与 pi 调用下沉到 qtcloud-work（2026-12-19）

### 背景

v0.1.1 里 qtcloud provider 既维护对话，又直接组装工作区快照、把产物同步到 qtcloud-pi 沙箱并调用 qtcloud-pi；这跨越了层次——qtcloud 是应用层、qtcloud-work 是领域层、qtcloud-pi 是基础设施层。provider 还持有 qtcloud-pi 私网地址与流量令牌，并为此挂在平台 VPC 下。

### 决定

调用链固定为：Lite / CLI → qtcloud-provider `/chat*` → qtcloud-work-provider assistant API → qtcloud-pi。

qtcloud-provider 保留 `/chat*` 对外接口与全部会话能力（创建、列出、获取、删除、消息历史、鉴权、SSE 透传、写回审计）；工作区上下文、产物同步、变更比较与写回、qtcloud-pi 调用下沉到 qtcloud-work-provider（`v0.1.1`）。qtcloud-work-provider 提供 `/assistant/sessions/{sessionId}/messages`、`DELETE /assistant/sessions/{sessionId}`、`/workspace/changes` 与 `/workspace/apply`，会话状态落自己的桶 `assistant/sessions/<sessionId>.json`（只存 Agent 标识与同步摘要，不存消息历史），共享令牌 `X-Qtcloud-Work-Token` 鉴权；qtcloud provider 的 `conversationId` 即 `sessionId`。

qtcloud-provider 删除 `/projects*`、`/projects/{project}/agents*`、`/projects/{project}/tokens*`、对话请求体 `project` 模式、`internal/workcontext`、`internal/pi` 与 `QTCLOUD_PI_*` 配置、terraform VPC/PrivateLink；旧 `/products*` 路径与 `products/` 集合回退同步删除。qtcloud-work provider 的 terraform 改挂平台 VPC 访问 pi PrivateLink，注入 `QTCLOUD_PI_BASE_URL` 与 `QTCLOUD_PI_TRAFFIC_TOKEN`。

### 理由

依赖方向保持应用层 → 领域层 → 基础设施层：provider 只经 qtcloud-work API 取工作区能力，不再直连 pi；qtcloud-work 作为领域服务在内部调用 pi，pi 不反向依赖应用层。pi 私网入口与流量令牌只留在一处。

### 边界与后果

对话消息历史与对话列表仍在 qtcloud provider 的桶；qtcloud-work 的 `metadata.json` 仍只登记工作区。写回审计仍落 qtcloud provider 桶（按返回的变更逐条记 `artifact.put` / `artifact.delete`）。网关 `/qtcloud-work/*` 新增 assistant 路由并透传 `workspace` 查询参数。项目级 `agent` 凭据随项目下线。Studio 仍使用旧 `/projects*` 与 `/products*` 接口，需在后续版本改接 qtcloud-work 工作区与 `/apps`。
