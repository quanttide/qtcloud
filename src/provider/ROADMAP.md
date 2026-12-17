# provider ROADMAP

qtcloud provider（`src/provider/`，Go）。当前版本 `0.1.0-alpha.2`：只有 `/healthz` 与 products 组（门户入口清单读写）。
本文件只写**下一版（0.1.0-alpha.3）的范围**；接口面与数据模型以 [云 API](../../docs/api-references/provider.md) 为准，决策以 [provider 决策](../../docs/dev-guide/provider.md) 为准。

## alpha.3：把知识结构读得出来

设计已经定完（租户 → 项目 → 类别 → 资源三层 + `metadata.json` 管结构），桶里也已手工建好目录：租户五个、项目 `hermes`/`pi`/`default`、类别 `journal` 下百来个对象。
alpha.3 只做一件事：**让这些已有的东西能按接口读出来**，并且读之前先能看清桶里到底长什么样。

### 做

| 项 | 对应文档 | 验收 |
|:---|:---------|:-----|
| 结构清单读面 `GET /metadata` | 云 API「结构清单」 | 回桶根 `metadata.json` 本体；桶里没有这份对象回 404，不拿空对象冒充 |
| 结构比对 `GET /metadata/check` | 同上 | 按 `levels` 层数列实际前缀，逐层出 `missing` / `unexpected` / `checked`；现有桶应回 `ok: true` |
| 清单写面 `PUT /metadata` + `POST /metadata/apply` | 同上 | 校验六条（schema、bucket、段数、level 连续、contents 名字字符集、collections 的 keys 前缀）；`apply` 只增不删、幂等 |
| projects 读面 `GET /projects`、`/projects/{项目}`、`.../categories`、`.../categories/{类别}` | 云 API「projects 组」 | 按前缀列目录；`?withCounts=1` 才算计数（上限 10000，超了回 `counted: false`） |
| resources 读面 `.../resources`、`.../resources/{资源}` | 同上 | 列表带 `prefix` / `limit` / `cursor`；单条 GET 回元信息 + 正文，>1 MiB 只走 `?raw=1` 或 `Accept: text/markdown` |
| 过渡期凭据 | 云 API「凭据与权限」 | projects 组读面临时认 `QTCLOUD_ADMIN_TOKEN`，响应头带 `X-Qtcloud-Auth-Mode: token-preview`；缺凭据 401，不做匿名读 |
| 存储层 | — | `store` 增加桶根对象读写（`metadata.json` 不走 `<集合>/<id>.json` 键映射）与前缀列举（`ListObjectsV2` 分隔符 / file 驱动遍历目录） |

> 进展（2026-12-17）：上表「做」的七项已实现并本地验收——`go build ./... && go vet ./... && go test ./...` 全绿，
> 并拿真桶内容（132 个对象）在本地跑通 `/metadata`、`/metadata/check`、`/metadata/apply`、`/projects` 三层与资源 `?raw=1`。
> 待发 `provider/v0.1.0-alpha.3`。

### 不做（留给 alpha.4 及以后）

- **资源写面**：`PUT` / `DELETE` 资源、`If-Match` 防覆盖（409 `etag_mismatch`）——先读通了再开写
- **身份接线**：`qtcloud-auth` 的 `GET /userinfo`（失败映射 401 三码 + 502）、`tenants` 集合定租户归属、`X-Qtcloud-Tenant` 选择与 403/400 判定
- **项目令牌**：`qtpt_*` 与 `POST/GET/DELETE /projects/{项目}/tokens`（过渡期那两个环境变量也留到这一版）
- **审计落对象**：`audit/<YYYY-MM-DD>/<ulid>.json`（alpha.3 只在进程里打 `slog` 一行）
- **三端接入 products**：lite / studio / site 拉取与兜底属各自 scope，不在 provider scope
- **计数索引**：写入时维护的索引表，等日志量真把 `?withCounts=1` 拖慢再说

### 前置与约束

- 桶与目录都已就位（`qtcloud-provider`，租户目录、`products/` 17 个对象、`tenants/` 2 份成员表、`metadata.json`），alpha.3 不需要再动桶
- 结构清单的语义只有一个：**写按清单，读按桶**——读接口不设白名单，清单漏登记不影响读
- 过渡口令只放行读：`PUT /metadata` 这一类写接口仍按 `QTCLOUD_ADMIN_TOKEN` 判（它本来就是管理员口令），projects 组写接口 alpha.3 不开
- 验收要能离线跑：`file` 驱动造一棵三级目录的夹具 + 对真桶跑一次 `check`

## 验证

```bash
cd src/provider && go build ./... && go vet ./... && go test ./...
qtcloud-devops release audit --scope provider
```

线上验收（`provider/v0.1.0-alpha.3` 之后）：`GET /metadata` 回桶内清单、`GET /metadata/check` 回 `ok: true`、`GET /projects/hermes/categories/journal/resources` 列出现有日志、
`GET /projects/hermes/categories/journal/resources/2026-12-17.md` 回正文、无凭据 401。
