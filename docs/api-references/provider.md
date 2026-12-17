# 云 API

qtcloud provider 对外两组接口：**products**（门户入口清单，已实现）与 **projects**（租户内容，按桶内结构新增，状态见端点表）。两组可以读同一套约定，但用途不同：products 是公开的门户数据，projects 是租户的私有内容。

产品入口接口有明确调用方：入口清单硬编码在三处客户端（`src/lite/src/pages/index/index.tsx` 的 `features`、`src/studio/lib/main.dart` 的 `entries`、`src/site/src/App.tsx` 的 `clouds`），上架一个新入口要改三处代码、发三个客户端版本。改为服务端供数后，上架只改数据，客户端只渲染。

projects 组的调用方是各端位与 agent：主站桶 `qtcloud-provider` 里按 `<租户>/<项目>/<类别>/<资源>` 存内容（如 `quanttide-founder/hermes/journal/2026-12-17-session-3f6c64e6.md`），这组接口就是把那条路径上的东西读写成 REST 形状。为什么由 `metadata.json` 管结构见 [provider 决策](../dev-guide/provider.md)。

## 基址与约定

- 基址：provider 由 `deploy-provider.yml` 部署到阿里云 FC，地址取 `terraform output fc_http_url`（`manifests/terraform`）；`https://api.quanttide.com/qtcloud` 尚未接入网关，本地开发默认 `:8080`（`LISTEN_ADDR` 可改）
- 路径不带版本前缀，禁止 `/api/v1/...`；对齐 qtclass-provider 的根级资源路径（`/courses`、`/me`、`/enroll`）
- 资源单位是 `products/{产品}/surfaces/{端}`：产品是产品矩阵里的云（身份云、支付云），端是三端（`lite` / `studio` / `site`），与“三端壳子已建”的说法一致
- 不叫 `catalog`：那只说明服务三份清单，没说明内容是什么，而且按消费端切分，数据身份反而不清楚
- 不叫 `scope`：与 `qtcloud-devops` 的发布 scope（`lite` / `cli` / `studio`）撞名，那边指发布单元，不是产品的端
- 不叫 `clients`：本仓三端本身就是接口的消费方（客户端），产品语境下 client 指用户，`products/auth/clients/lite` 会被读成“身份云的用户在 lite”
- 响应为 JSON，`Content-Type: application/json; charset=utf-8`（资源正文可用 `text/markdown; charset=utf-8`，见 GET resource）
- products 组的读接口无鉴权，回 `Cache-Control: public, max-age=60`，数据改动最长 60 秒生效；**projects 组全部需凭据**，回 `Cache-Control: private, no-store`（内容与身份相关，缓存一份就等于跨账号泄露）
- 读接口回 CORS 白名单头，来源限 `https://cloud.quanttide.com`、`https://lite.cloud.quanttide.com`、`https://studio.cloud.quanttide.com`，并处理 `OPTIONS` 预检
- 技术栈对齐 qtclass-provider：Go 标准库 + `net/http`，除阿里云 OSS SDK（仅 `oss` 驱动用到）外无第三方依赖
- 配置只经环境变量注入

## 租户：隔离单元，但不进路径

租户（tenant）是隔离单元：桶里是一级目录，在 API 里是**身份作用域**。它不进 URL。

- **身份只有一个来源：身份云 `qtcloud-auth` 的 API**。基址 `<API_BASE_URL>/qtcloud-auth`，本项目只用它两个面（详见下节「身份：qtcloud-auth 的 API」）：`GET /userinfo` 回当前账号，`/tokens` 是它自己的长期令牌面（我们只读不写客户端令牌）
- **凭据决定租户**：`Authorization: Bearer <令牌>` 原样交给 `GET /userinfo`，拿回 `sub` 等账号字段；再按 `sub` 查租户归属
- **选择租户用请求头**：`X-Qtcloud-Tenant: quanttide-founder`。只属一个租户时可省；属多个租户又没带这个头，回 400 `tenant_required`；带了但不在自己的租户里，回 403 `tenant_forbidden`
- **路径里不写租户**：`/projects/...` 而不是 `/tenants/{租户}/projects/...`。租户是服务端从凭据推出来的隔离边界，让它出现在路径里就等于把边界交给请求方自报——越权面从服务端挪到请求里
- 响应里回显 `tenant` 字段，调用方核对用
- `GET /tenants` 列当前凭据可用的租户（名字与在该租户里的角色）
- 平台角色可读写所有租户（见「凭据与权限」），但**每一次跨租户写都落审计**（见「审计」一节）

### 租户归属：`tenants` 集合（身份云现在给不出这个字段）

`qtcloud-auth` 的 `GET /userinfo` 只回账号本身（`sub` / `username` / `email` / `phone` / `nickname` / `picture` / `is_active` / `updated_at`），**没有组织或租户归属**，也没有成员接口。所以归属表由 provider 自己维护：

- 平台级集合 `tenants`，键 `tenants/<租户>.json`，登记在 `metadata.json` 的 `collections` 里

```json
// tenants/quanttide-founder.json
{
  "name": "quanttide-founder",
  "members": [
    {"sub": "2e427416-fd73-448c-bc72-cc46893e2e50", "role": "admin"}
  ],
  "updatedAt": "2026-12-17T15:30:00+08:00"
}
```

- 判定：`userinfo.sub` 出现在哪些租户的 `members` 里，它就有哪些租户；`role` 按成员记录里那条判（`admin` 看全租户）
- 维护：`GET /tenants/{租户}`、`PUT /tenants/{租户}`（管理员口令），整份覆盖，写落审计
- **这是补偿而不是终态**：等身份云出组织/成员接口，这张表降级成覆盖表（身份云说有的以身份云为准），判定代码不动

### 身份：qtcloud-auth 的 API

| 用途 | 调用 | 说明 |
|:-----|:-----|:-----|
| 认人 | `GET /qtcloud-auth/userinfo` | 请求头 `Authorization` 原样透传；回账号字段（见上） |
| 令牌怎么来 | 不由我们发 | 用户向身份云要：`POST /qtcloud-auth/oauth/token`（`grant_type=password` / `sms_code` / `refresh_token`，access_token 是 RS256 JWT，有效期 7 天）；或登录后 `POST /qtcloud-auth/tokens` 建长期令牌（明文只回一次，`DELETE /tokens/{id}` 撤销即生效） |

- **不本地化判定**：不解析 JWT、不验签、不缓存 userinfo 结果——撤销要即时生效，缓存会让「撤销后还能用」出现一段窗口
- **失败映射**（按 `identity` 包的四类语义判，不比字符串）：`token_revoked` / `token_expired` / `authorization_required` → 401 带 `WWW-Authenticate`；身份云返回 404（令牌对应的账号不存在）与任何上游故障 → 401/502，**绝不放行**：

| 身份云给的 | 我们回 |
|:-----------|:-------|
| 401 + `token_revoked` | 401 `token_revoked` |
| 401 + `token_expired` | 401 `token_expired` |
| 401 无上面两码（头缺失、令牌无效或无效格式） | 401 `authorization_required` |
| 404（账号不存在） | 401 `authorization_required`（视为凭据无效） |
| 5xx、连不上、回包不可解析、回包 `sub` 为空 | 502 `auth_upstream_unavailable` |

- **超时**：`identity` 默认 5 秒；容器冷启动时第一次 TLS 握手能把 5 秒吃满，第一次 `/me` 式请求会假 502——**客户端超时给到 10~15 秒**，不改错误映射（`qtfounder-provider` 实测过的坑）
- 账号字段里我们只用 `sub`（唯一稳定标识）与 `is_active`（停用即不放行）；昵称、头像这些不进判定

**待定**（这几条先按上面的写法，接口面定死之前还会动）：

1. **租户归属的终态**。现在落 `tenants` 集合（上面那节）；身份云出组织接口后以它为准
2. **一个账号进多个租户时的默认租户**。现在要求显式带 `X-Qtcloud-Tenant`，不猜
3. **租户的新建与删除**。租户在桶里是一级目录，由人建、由 `metadata.json` 记；接口上只提供成员维护（`PUT /tenants/{租户}`），不提供建租户

## 凭据与权限

三种凭据，能力不相交——**能写内容的不许改结构，能改结构的不必拿内容口令**：

| 凭据 | 谁用 | 能做什么 | 不能做什么 |
|:-----|:-----|:---------|:---------|
| 用户凭据 `Authorization: Bearer <qtcloud-auth 的 access_token 或长期令牌>` | 各端位、人 | 读所属租户的 projects 组；写所属租户下的资源（成员记录里 `role=admin` 的看全租户） | 改 `metadata.json`、写 products 集合 |
| **项目令牌** `Authorization: Bearer qtpt_<...>` | agent（Hermes 写日志这类） | 只读写它绑定的那一个项目（`<租户>/<项目>/`）下的资源 | 碰别的项目、碰结构清单与产品集合 |
| 管理员口令 `Authorization: Bearer <QTCLOUD_ADMIN_TOKEN>` | 运维、CI | 写结构清单（`PUT /metadata`、`POST /metadata/apply`）、写 products 集合、跨租户写 | —— |

项目令牌的形状：绑定 `tenant` + `project` + 权限（现在只有 `rw`），由管理员签发；服务端只存哈希。它是 agent 的默认凭据——**写日志的 agent 不该拿着能改整个桶结构定义的口令**。

- 身份接线完成之前，项目令牌先由环境变量落一个：`QTCLOUD_PROJECT_TOKEN`（令牌值）配 `QTCLOUD_PROJECT_SCOPE=quanttide-founder/hermes`（它作用的 `<租户>/<项目>`）。一个进程只管一个项目；要管多个项目就起多个进程，不做一令牌多项目
- 身份接线之后：`POST /projects/{项目}/tokens` 签发、`GET /projects/{项目}/tokens` 列出（脱敏）、`DELETE /projects/{项目}/tokens/{id}` 撤销；令牌归属项目，只能读写项目的资源
- 任何凭据都不进 URL（不带 `?token=`），只认 `Authorization` 头
- **身份接线完成前的读**：projects 组的 GET 临时接受管理员口令（响应头带 `X-Qtcloud-Auth-Mode: token-preview`，注明这是过渡形态）；缺凭据一律 401，不做匿名读。身份接通后这条关闭，同一口令不再能读 projects 组

## 审计

跨租户写、结构写、项目令牌的每一次写，都落一条审计记录：

- 位置：平台级集合 `audit`，键 `audit/<YYYY-MM-DD>/<ulid>.json`，登记在 `metadata.json` 的 `collections` 里（同 `products`）
- 一条记录：`{at, actor, authMode, tenant, project, category, resource, action, method, path, requestId}`
  - `actor`：`user:<sub>` / `token:<项目令牌 id>` / `admin-token`
  - `action`：`resource.put` / `resource.delete` / `metadata.put` / `metadata.apply` / `product.put` / `token.create` / `token.revoke`
- 写入失败不阻断业务，但要打 `slog` 错误日志（审计丢条比请求失败更该被看见）
- **现状**：先只打日志（结构化 `slog` 一行），`audit` 集合与它的写入排在实现顺序里（第 13 步）；在那之前审计只在进程日志里

## products 组（已实现）

| 方法 | 路径 | 说明 | 状态 |
|:-----|:-----|:-----|:-----|
| GET | `/products?surface={端}` | 该端的产品入口清单，投影后按 `order` 升序 | 已实现 |
| GET | `/products/{产品}` | 单个产品记录，上架后核对与排障用 | 已实现 |
| PUT | `/products/{产品}` | 建或改产品，请求体是产品记录，可一次带多端 | 已实现 |
| PUT | `/products/{产品}/surfaces/{端}` | 上架或修改单端入口 | 已实现 |
| DELETE | `/products/{产品}/surfaces/{端}` | 下架单端；用 PUT 删掉该端键也能达到同样效果 | 后续 |

`surface` 不在 `lite` / `studio` / `site` 内回 404；产品不存在回 404。

### Product

一条记录一个产品，键是 `id`。

| 字段 | 类型 | 必填 | 说明 |
|:-----|:-----|:----:|:-----|
| `id` | string | 是 | 产品标识，如 `auth`；路径段与存储键都用它，取自现有 `lite.{id}.cloud.quanttide.com` 的中间段 |
| `name` | string | 是 | 产品名，如“身份云”，管理与缺省展示用 |
| `surfaces` | object | 是 | 键为端（`lite` / `studio` / `site`），值为该端入口；缺哪个端就是哪个端未上架 |

### SurfaceEntry

产品在某一端的入口，各端结构相同。

| 字段 | 类型 | 必填 | 说明 |
|:-----|:-----|:----:|:-----|
| `name` | string | 否 | 该端展示名，缺省用产品名；lite 端通常显式写“身份云 Lite” |
| `description` | string | 是 | 该端一句话说明，直接渲染 |
| `url` | string | 视情况 | 入口地址，`status` 为 `live` 时必填，`planned` 时省略 |
| `status` | string | 是 | 上线状态枚举，见下表 |
| `order` | number | 是 | 该端内的展示顺序，升序；三端顺序各自独立，重复时按 `id` 升序兜底 |

### status 枚举

| 值 | 含义 |
|:--|:-----|
| `"live"` | 已上线，卡片可点 |
| `"planned"` | 规划中，卡片置灰不可点 |

枚举值是数据不是文案：各端把标签渲染成本端语言（当前中文为已上线、规划中），不把中文写进接口。

三端清单的成员本就不同（身份云有 lite 与 studio、没有门户卡片；知识云只有门户卡片），所以一个产品只带自己已上架的端，不做“三端齐全”的假设。

### 读响应

`GET /products?surface=lite` 回该端的扁平数组，即客户端要渲染的形状，顺序已按 `order` 排好，`order` 不出现在响应里。

```json
// GET /products?surface=lite
[
  {
    "id": "auth",
    "name": "身份云 Lite",
    "description": "自己的账号：登录后看昵称、用户名、手机号、邮箱，改昵称改密码",
    "url": "https://lite.auth.cloud.quanttide.com/",
    "status": "live"
  }
]
```

三个端的响应形状一致，都是这个数组；门户顶部的工作台卡片是门户自身的固定入口，不属产品矩阵，留在 `src/site/src/App.tsx` 的 `workspace` 常量里，不进接口。

### 写请求体

`PUT` 的请求体是产品记录本体，`surfaces` 里带上要上架的端。

```json
// PUT /products/auth
{
  "id": "auth",
  "name": "身份云",
  "surfaces": {
    "lite": {
      "name": "身份云 Lite",
      "description": "自己的账号：登录后看昵称、用户名、手机号、邮箱，改昵称改密码",
      "url": "https://lite.auth.cloud.quanttide.com/",
      "status": "live",
      "order": 1
    },
    "studio": {
      "name": "身份云 · 管理后台",
      "description": "账号管理：登录后列出系统里的全部账号，含昵称、手机号、邮箱与角色",
      "url": "https://studio.auth.cloud.quanttide.com/",
      "status": "live",
      "order": 1
    }
  }
}
```

### 存储（products）

- 集合固定为 `products`，键为产品 id，用 `store.Put` 整存整取；展示顺序存在记录的 `order` 里，因为 `store.List` 按键排序，按键序不等于展示序
- **这个集合在桶根 `metadata.json` 的 `collections` 里登记**（`keys: products/<产品id>.json`、`tenant: null`）：它不属于任何租户，前缀直接落桶根，因此桶根是三类——租户目录、登记的集合前缀、`metadata.json` 本身
- 驱动沿用 `QTCLOUD_STORE_DRIVER`：`file` 一个集合一个文件，落 `data/products.json`，内容形如 `{"records":{"auth":{...}}}`；`oss` 一条记录一个对象，落桶内 `products/auth.json`
- store 里没有该键时回退编译内嵌的种子产品（当前三处清单合并后的产品记录），保证读接口始终 200，不出现空列表；store 报错则回 500，不拿种子冒充读到的数据——“读不到”与“读到空”按 `internal/store` 的既有语义分开表达
- 新增环境变量只有 `QTCLOUD_ADMIN_TOKEN`，写接口鉴权用；存储相关配置不新增

### 写接口（products）

- 鉴权：`Authorization: Bearer <QTCLOUD_ADMIN_TOKEN>`，不匹配回 401；服务端没配这个环境变量时同样一律 401，宁可写不进去
- 校验：`id` 缺失、带 `/`、与路径不一致；`surfaces` 的键不在三端内；`status` 不在枚举内；`live` 条目缺 `url` 或非 https；任一不满足回 400 且不落库
- `PUT /products/{产品}/surfaces/{端}` 只改该端，产品不存在回 404，先建产品再上架单端
- 成功回 200 与写入后的产品记录；写入时在记录里写 `updatedAt`（ISO 8601），供排查“什么时候改的”，首次写入前无此字段
- 上架一个新云是 `PUT /products/{产品}` 一次带齐要上的端；只上一端用单端 PUT；下架用 DELETE，或 PUT 时去掉该端键
- 首次写入前先把种子落进 store，否则只上架一个产品，读接口就从“种子全量”切成“store 里那一条”，其余产品凭空消失
- 单一共享口令是现阶段的取舍，后续接身份云按 `role=admin` 收口，先例是 qtclass-provider 的 `/admin/enrollments`

### 客户端接入

三处硬编码清单降级为兜底常量：先请求，失败、超时或非 200 时回退内置数据，网络抖动不出空列表。响应形状与现有数组一致，客户端只需把“读常量”换成“读接口 + 常量兜底”。

- lite：`Taro.request` 拉取，超时 3 秒，基址由 `QTCLOUD_API_BASE` 注入 `.env.development` / `.env.test` / `.env.production`
- studio：用 `package:http` 拉取，Flutter Web 上 `dart:io` 的 `HttpClient` 不可用，需在 `pubspec.yaml` 加依赖
- site：模块加载时 `fetch`，`status` 枚举映射已上线与规划中
- 接入只发一次客户端版本，之后上架新入口不再动客户端代码

## projects 组（新增）

路径四段：`/projects/{项目}/categories/{类别}/resources/{资源}`。租户不在路径里（见上节）。

| 方法 | 路径 | 说明 | 状态 |
|:-----|:-----|:-----|:-----|
| GET | `/tenants` | 当前凭据可用的租户清单（按 `tenants` 集合 + userinfo.sub 算） | 后续 |
| GET | `/tenants/{租户}` | 租户成员表（脱敏） | 后续 |
| PUT | `/tenants/{租户}` | 维护租户成员（管理员口令，整份覆盖，落审计） | 后续 |
| GET | `/projects` | 当前租户的项目清单 | 后续 |
| GET | `/projects/{项目}` | 项目详情：类别清单与各自的资源数 | 后续 |
| GET | `/projects/{项目}/categories` | 项目下的类别清单 | 后续 |
| GET | `/projects/{项目}/categories/{类别}` | 类别详情：资源数、最近更新 | 后续 |
| GET | `/projects/{项目}/categories/{类别}/resources` | 资源清单（`prefix` / `limit` / `cursor`） | 后续 |
| GET | `/projects/{项目}/categories/{类别}/resources/{资源}` | 取一个资源（元信息 + 正文） | 后续 |
| PUT | `/projects/{项目}/categories/{类别}/resources/{资源}` | 建或整份覆盖一个资源（写接口） | 后续 |
| DELETE | `/projects/{项目}/categories/{类别}/resources/{资源}` | 删一个资源（写接口） | 后续 |
| POST | `/projects/{项目}/tokens` | 签发项目令牌（管理员口令） | 后续 |
| GET | `/projects/{项目}/tokens` | 列出项目的令牌（脱敏，管理员口令） | 后续 |
| DELETE | `/projects/{项目}/tokens/{id}` | 撤销项目令牌（管理员口令） | 后续 |

资源写接口认两种凭据：**项目令牌**（只能写它自己项目的资源）与用户凭据里 `role=admin` 的人；管理员口令在过渡期也认。结构与产品的写接口只认管理员口令（见「凭据与权限」）。

### 写入白名单：`metadata.json` 的 `contents` 说了算

`contents` 就是白名单，**它管项目也管类别，按路径各判各的**：

- **项目**：`contents.<租户>` 下没有这个项目 → `PUT` 回 400 `project_unknown`。**不自动建**——自动建等于桶里凭空多一个未登记的项目，`GET /metadata/check` 立刻报 `unexpected`，与「结构变更三步（改清单 → check → apply）」直接打架。开新项目＝改清单一次
- **类别**：`contents.<租户>.<项目>` 下没有这个类别 → `PUT` 回 400 `category_unknown`。`GET` 一律按桶里实情回，清单里没有但桶里有对象照样读得出来（读不设白名单，写才设）
- **白名单是哪一份**：树状嵌套那一份，每个项目有自己的一张类别表。标准范畴名（`journal` / `profile` / …）只是命名约定，**不是全局白名单**——某个项目下没登记 `journal`，往那个项目写 `journal` 就是 400
- 所有写路径先过这一层判定，再碰桶：不合法就 400，什么都不落

### 与桶内路径的对应

一个资源就是桶里的一个对象，键由三段加资源名拼成：

| API | 桶内键 |
|:-----|:-----|
| `GET /projects/hermes/categories/journal/resources/2026-12-17.md` | `<租户>/hermes/journal/2026-12-17.md` |
| `GET /projects` | 列 `<租户>/` 下的二级前缀 |

- 写入合法性的判定见上节「写入白名单」：读按桶里实情，写按 `contents`
- 资源名就是对象键的最后一段，带扩展名（`2026-12-17-session-3f6c64e6.md`），不得含 `/`
- 桶内可能还有 `README.md` 这类说明对象，它们同样是资源，不特殊处理

### Project

| 字段 | 类型 | 必填 | 说明 |
|:-----|:-----|:----:|:-----|
| `name` | string | 是 | 项目标识（路径段与桶内二级目录同名），小写字母、数字与连字符；`default` 是未分项目时的落点 |
| `categories` | array | 是 | 该项目下现有类别的名字清单（只读投影） |

```json
// GET /projects/hermes?withCounts=1
{
  "name": "hermes",
  "categories": [
    {"name": "journal", "resources": 108, "updatedAt": "2026-12-17T14:55:00+08:00"}
  ]
}
```

**`resources` 与 `updatedAt` 是可选字段，要 `?withCounts=1` 才算**：OSS 没有目录元信息，数一遍就是把这前缀下的对象全列一次；日志类内容持续增长，缺省每个请求都重算会越来越慢。规矩：

- 不带 `withCounts` → `categories` 只回 `[{"name":"journal"}]`，一次 `ListObjects` 的分隔符列目录就够
- 带 `withCounts=1` → 再逐个前缀数对象、取最近修改时间；**上限 10000 个对象**，超过就回 `counted: false` 并说明（不为了个数字把请求拖死）
- 要常看计数的地方走索引（provider 写入时维护），那属于后续优化，不在本版

项目与类别的显示名、说明还没落（等 `metadata.json` 收进来），现在缺省等于 `name`。

### Category

| 字段 | 类型 | 必填 | 说明 |
|:-----|:-----|:----:|:-----|
| `name` | string | 是 | 量潮标准范畴名（`journal`、`profile`、`roadmap` …），与桶内三级目录同名 |
| `resources` | number | 否 | 该类别下现有资源数，仅在 `?withCounts=1` 时给（同上限） |
| `updatedAt` | string | 否 | 该类别下最近一次写入的时间，同样只在 `?withCounts=1` 时给 |

### Resource

资源的元信息（列表里逐条给出）与正文分开取：列表只回元信息，正文在单条 GET 里。

| 字段 | 类型 | 必填 | 说明 |
|:-----|:-----|:----:|:-----|
| `name` | string | 是 | 资源名，桶内键的最后一段，带扩展名 |
| `size` | number | 是 | 正文字节数 |
| `etag` | string | 是 | 对象 ETag，用作并发写的判定（`If-Match`） |
| `updatedAt` | string | 是 | 最后写入时间（ISO 8601） |
| `content` | string | 否 | 正文，只在单条 GET 且不超过 1 MiB 时内联 |

```json
// GET /projects/hermes/categories/journal/resources/2026-12-17.md
{
  "name": "2026-12-17.md",
  "size": 1834,
  "etag": "5A2F1C0B8E1F2C9D1B6F0E2C3A4B5C6D",
  "updatedAt": "2026-12-17T09:12:00+08:00",
  "content": "# 2026-12-17\n\n…"
}
```

### 读资源正文的两种形态

- 缺省：JSON 包装（上例），元信息与正文一起回，适合解析
- `?raw=1` 或 `Accept: text/markdown`：原样回对象内容，`Content-Type: text/markdown; charset=utf-8`，**正文超过 1 MiB 时只能走这条**（JSON 不内联）

`GET /projects/{项目}/categories/{类别}/resources` 的列表回 `{"resources":[...], "nextCursor":"..."}`：

- `prefix` 按资源名前缀过滤（取某一天的流水很顺手）
- `limit` 缺省 100、上限 1000；超过上限按 1000 回
- `cursor` 是上一页回的 `nextCursor`，不透明串，别自己拼

### 写资源

- 请求体只有一种形态：**正文原文**，`Content-Type: text/markdown; charset=utf-8`（不接受 `{"content":"..."}` 包装——资源就是桶里那个对象，多一层包装只让客户端与测试各多一个分支）
- 成功回 200 与写入后的元信息（`name` / `size` / `etag` / `updatedAt`）
- **整份覆盖**，不支持追加——OSS 没有追加写。要续写就 GET 回来拼好再 PUT 回去，或用 `If-Match` 防覆盖
- `If-Match: <etag>`：与当前对象 ETag 不符回 409 `etag_mismatch`；对象不存在而带了 `If-Match` 也回 409（说明客户端持有的是过期视图）
- 资源不存在时 `PUT` 直接建；`DELETE` 幂等，对象不存在也回 204

### 读缓存与鉴权

- projects 组所有响应 `Cache-Control: private, no-store`：这些内容与身份绑定，任何一层缓存一份都等于跨账号泄露
- 读接口也要凭据：缺凭据或凭据无效 401；凭据有效但不属该租户 403
- 写资源认项目令牌或 `role=admin` 的用户凭据；**身份接线完成之前**另认管理员口令（过渡），并在响应头标 `X-Qtcloud-Auth-Mode: token-preview`
- 结构清单与 products 的写接口只认管理员口令，项目令牌碰不到（见「凭据与权限」）

## 结构清单

桶内结构由桶根的 `metadata.json` 管，provider 读它定位写入、判定合法性、比对实际前缀。为什么这么定见 [provider 决策](../dev-guide/provider.md)。

### GET /metadata

回清单本体（桶根 `metadata.json` 的内容），读接口，沿用 `Cache-Control: public, max-age=60`。桶里没有这份对象时回 404，不拿空对象冒充。

```json
// GET /metadata
{
  "schema": "qtcloud.tenancy/1",
  "bucket": "qtcloud-provider",
  "path_rule": "<租户>/<项目>/<类别>/<文件名>",
  "levels": [
    {"level": 1, "unit": "租户", "meaning": "隔离单位，桶里的一级目录"},
    {"level": 2, "unit": "项目", "meaning": "租户内的项目（hermes、pi 这类主体名）；无归属落 default/"},
    {"level": 3, "unit": "类别", "meaning": "内容类别（量潮标准范畴名）"}
  ]
}
```

### GET /metadata/check

把清单与桶里实际存在的顶层前缀逐层比对，回差异报告。读接口但**不缓存**——它的全部价值就是当下那一刻。

```json
// GET /metadata/check
{
  "ok": false,
  "missing": ["quanttide-tech/", "quanttide-founder/pi/journal/"],
  "unexpected": ["quanttide-founder/hermes/old-journal/"],
  "checked": 7
}
```

`ok` 为 `true` 时 `missing` 与 `unexpected` 都是空数组；`checked` 是比过的前缀数（排查时看它有没有把整棵树都走完）。

期望前缀来自两处：`contents` 里出现过的租户 / 项目 / 类别，以及 `collections` 登记的集合前缀（`products/<产品id>.json` → `products/`）——后者不登记就会被自己的集合报成 `unexpected`。

### Metadata

| 字段 | 类型 | 必填 | 说明 |
|:-----|:-----|:----:|:-----|
| `schema` | string | 是 | 清单格式版本，当前只认 `qtcloud.tenancy/1` |
| `bucket` | string | 是 | 这份清单描述的桶名，与当前命中 provider 的桶一致 |
| `path_rule` | string | 是 | 给人看的路径形状，段数等于 `levels` 条数或 `levels` 条数 + 1（末段写文件名） |
| `levels` | array | 是 | 逐层的 `level` / `unit` / `meaning`，决定前缀按几层解析 |
| `collections` | array | 否 | **不属于三级结构的平台级集合**登记：`name` / `keys` / `tenant`（为 `null`）/ `owner` / `note` / `status`；`products` 就登记在这里 |
| `contents` | object | 否 | **写入白名单**，按 租户 → 项目 → 类别 嵌套；同时是现状投影（`missing` 按它算，`apply` 按它补目录对象） |

**`contents` 一个角色：写入白名单**（顺带充当期望状态）。判读写两处：

- `PUT` 一个资源：`contents.<租户>.<项目>.<类别>` 里没有这条路径 → 400（项目缺 `project_unknown`、类别缺 `category_unknown`）。写不进去
- `GET /metadata/check` 的 `missing`：按 `levels` 定层数、按 `contents` 取应当存在的前缀，逐层比对；`POST /metadata/apply` 只补这几层

也就是说：**写按清单，读按桶**。清单是写入白名单（也是期望状态），桶里实际有什么、读接口就回什么——清单漏登记不影响读，只影响写。

`collections` 里的集合按各自的 `keys` 落前缀（`products/<产品id>.json`），不套三级结构。桶根的规矩因此是三类：租户目录、这些集合前缀、`metadata.json` 自己。

### PUT /metadata

写接口，鉴权与 `/products` 的写接口同一条（`Authorization: Bearer <QTCLOUD_ADMIN_TOKEN>`）。请求体就是新的清单本体，整份覆盖桶根对象。

校验不通过回 400 且不落库：`schema` 不是 `qtcloud.tenancy/1`；`bucket` 与当前桶不一致；`path_rule` 的段数既不是 `levels` 条数也不是 `levels` 条数 + 1；`levels` 的 `level` 不是从 1 起的连续整数；`contents` 里的名字不是小写字母、数字与连字符；`collections` 的 `name` 不合字符集或 `keys` 不以 `<name>/` 开头。

### POST /metadata/apply

按清单补齐缺失的目录对象（OSS 没有真目录，就是补一串以 `/` 结尾的 0 字节对象），写接口同上鉴权。

- **只增不删**：`unexpected` 里的前缀一个都不动，删不删由人定；前缀下面可能已经有对象，自动删等于删数据
- **幂等**：已经存在的目录对象不重写，`applied` 只数这一次真补上的
- 桶里没有 `metadata.json` 时回 412——先把清单写进去，再谈收敛

```json
// POST /metadata/apply → 200
{
  "applied": ["quanttide-tech/", "quanttide-founder/pi/journal/"],
  "unchanged": 5,
  "unexpected": ["quanttide-founder/hermes/old-journal/"]
}
```

## 错误码

| HTTP | code | 场景 |
|:-----|:-----|:-----|
| 400 | `bad_request` / `project_unknown` / `category_unknown` / `tenant_required` | 写入校验不通过；项目或类别不在 `contents` 白名单里；凭据属多个租户又没带 `X-Qtcloud-Tenant` |
| 401 | `unauthorized` | 缺凭据或凭据无效；写接口口令不匹配或服务端没配口令；项目令牌过期或已撤销 |
| 403 | `tenant_forbidden` / `project_forbidden` | 凭据有效但不属该租户；项目令牌试图读写别的项目 |
| 404 | — | 路径不存在、`surface` 取值非法、产品 / 项目 / 类别 / 资源不存在；`GET /metadata` 时桶里没有这份清单 |
| 405 | — | 方法不匹配 |
| 409 | `etag_mismatch` | `If-Match` 与当前对象 ETag 不符，或对象已不存在 |
| 412 | `metadata_missing` | 桶里没有 `metadata.json` 却调了写结构接口（`POST /metadata/apply`） |
| 500 | — | 存储层错误 |
| 502 | `auth_upstream_unavailable` | 身份云不可用——身份判定失败不放行 |

## 实施顺序

1. provider 接线：`buildRouter(cfg)` 改为传入 `st`，当前 `store.New` 建好的实例没有路由能用它；新增 products handler，含投影读、种子回退、写校验、CORS 与缓存头，`QTCLOUD_ADMIN_TOKEN` 进 `internal/config`
2. products handler 测试：种子回退读到全量且按 `order` 排序、写后读到新数据、无 token 写 401、非法 `status` 400 且不落库、产品不存在读 404
3. 三端接入 products 拉取与兜底，内置清单保留为兜底常量，`status` 枚举映射标签
4. 把当前三处清单合并成产品记录 seed 进 store：有 `lite.{id}.cloud.quanttide.com` 的取该段为 id，只有门户卡片的云（知识云、写作云、沟通云、智能体云、资产云）另起 id；之后上架新入口只提交一次 PUT，不再改客户端代码、不再发客户端版本
5. 结构清单的读面：`internal/store` 增加桶根对象的读写（`metadata.json` 不走 `<集合>/<id>.json` 的键映射），`GET /metadata` 回本体、缺对象回 404，不拿空对象冒充
6. 一致性比对：`GET /metadata/check` 按 `levels` 的层数列实际前缀（OSS 驱动用 `ListObjectsV2` 的分隔符、file 驱动遍历目录），逐层出 `missing` / `unexpected`
7. 写面收口：`PUT /metadata` 校验六条（schema、bucket、段数、level 连续、contents 名字字符集、collections 的 keys 前缀）与 `POST /metadata/apply` 只增不删的幂等补齐
8. **projects 读面先通（不卡在身份上）**：`GET /projects`、`/projects/{项目}`、`.../categories`、`.../categories/{类别}`、`.../resources`——按前缀列目录，`?withCounts=1` 才算计数（上限 10000，超了回 `counted: false`）。**凭据在这一步先用管理员口令**，响应头标 `X-Qtcloud-Auth-Mode: token-preview`；缺凭据 401。桶里手工建的目录已经在那儿，这样第 5~7 步做完就能拿真路径验接口形状，不必等身份
9. resources 读面：列表带 `prefix` / `limit` / `cursor`，单条 GET 回元信息 + 正文（>1 MiB 只走 `?raw=1` 或 `Accept: text/markdown`）
10. resources 写面：请求体只有 `text/markdown` 一种形态；整份覆盖 + `If-Match` 防覆盖（409）、`DELETE` 幂等；写前按 `contents` 判项目与类别，缺则 400 `project_unknown` / `category_unknown`
11. 项目令牌：`QTCLOUD_PROJECT_TOKEN` + `QTCLOUD_PROJECT_SCOPE`（过渡）→ 之后 `POST/GET/DELETE /projects/{项目}/tokens`；项目令牌只能读写自己项目的资源，碰结构清单与 products 回 403 `project_forbidden`
12. 身份接线：`Authorization` 原样交 `qtcloud-auth` 的 `GET /userinfo`（客户端超时 10~15 秒；四类失败映射 401 `token_revoked` / `token_expired` / `authorization_required` 与 502 `auth_upstream_unavailable`，404 按 401 算；不缓存、不验签）；`sub` 查 `tenants` 集合定归属与角色，`X-Qtcloud-Tenant` 选择与 403/400 判定；`GET /tenants` 随之立起来；**接完即关掉第 8 步那条口令读**（同一口令不再能读 projects 组）
13. 审计：跨租户写、结构写、项目令牌写各落一条到 `audit/<YYYY-MM-DD>/<ulid>.json`（先只打 `slog`，这一步落成对象），并在 `metadata.json` 的 `collections` 里登记 `audit` 集合
14. 测试：租户选择三态（唯一 / 多租户未指定 400 / 越权 403）、清单外项目与类别写 400、项目令牌越项目 403、口令读只在 token-preview 下放行、`If-Match` 冲突 409、`?raw=1` 回原文与超大正文不内联、`?withCounts=1` 超上限回 `counted: false`、列表游标翻页不重不漏
