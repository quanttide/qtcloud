# provider ROADMAP

qtcloud provider（`src/provider/`，Go）。当前版本 `0.1.0-alpha.4`：`/healthz`、products 组（读）、结构清单读面（`/metadata`、`/metadata/check`）。
接口面与数据模型以 [云 API](../../docs/api-references/provider.md)（v2.0）为准，决策以 [provider 决策](../../docs/dev-guide/provider.md) 为准（v2.0 落地时同步更新）。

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

## 0.1.0-alpha.5：对齐云 API 2.0——数据面与管理口令闭环

云 API 2.0 把结构模型从静态 `contents` 白名单升级为「全局 `categories` 词表 + 项目/类别生命周期 + 资源读写 + 产品写面」，并恢复管理口令作为平台级管理凭据。
alpha.5 先把整套 v2.0 数据面与管理口令闭环立稳（完全离线可测），身份云接线与项目级 `agent` 凭据留到 alpha.6，避免外部身份依赖阻塞核心数据模型落地。

### 做

| 项 | 对应文档 | 验收 |
|:---|:---------|:-----|
| 统一错误体与管理口令鉴权 | 云 API 第 3、4 节 | 错误体改为 `{"error":{"code","message"}}`；恢复 `QTCLOUD_ADMIN_TOKEN`（常量时间比对，未配回 `401`）；管理口令必带 `X-Qtcloud-Tenant`（缺回 `400 tenant_required`）；公开读保持无鉴权 |
| 存储层补齐 | — | `internal/store` 增 `StatObject`、`PutObjectIfMatch`（`oss` 走 `oss.IfMatch`，`file` 算确定性 ETag 加锁比对，冲突回 `ErrETagMismatch`）与 `DeletePrefix`；定死项目元数据落桶键 |
| 结构清单 v2.0 | 云 API 第 9 节 | `Metadata` 从 `contents` 切为 `categories` 词表；`GET /metadata`、`GET /metadata/check`（按已启用类别项目 + `collections` 推导）、`PUT /metadata`（7 条校验）、`POST /metadata/apply`（幂等，缺清单 `412`） |
| 项目管理面 | 云 API 第 6 节 | `GET /projects`（`withCounts`）、`POST /projects`（`201`，校验名称与初始类别，重名 `409 conflict`）、`GET /projects/{project}`、`PATCH /projects/{project}`（`name` 不可改）、`DELETE /projects/{project}`（非空未带 `force=1` 回 `409 conflict`） |
| 类别启停面 | 云 API 第 7 节 | `GET /projects/{project}/categories`、`GET /projects/{project}/categories/{category}`、`PUT .../categories/{category}`（校验词表 + 建目录 + 幂等，不在词表 `400 category_unknown`）、`DELETE`（有资源 `409 conflict`） |
| 资源读写面 | 云 API 第 8 节 | 响应带 `Cache-Control: private, no-store`；`GET .../resources`（`prefix`/`limit`/`cursor` 回 `nextCursor`）；`GET .../{resource}`（JSON > 1 MiB 回 `413`，`raw=1` 回 `text/markdown`）；`PUT`（`If-Match` 冲突 `409 etag_mismatch`，未启用回 `404`）；`DELETE`（幂等 `204`） |
| 产品入口写面恢复 | 云 API 第 10 节 | 保留 `GET /products`、`GET /products/{product}`（含 CORS 与 `Cache-Control: public, max-age=60`）；恢复 `PUT /products/{product}`、`PUT/DELETE /products/{product}/surfaces/{surface}`（管理口令保护，按 2.0 校验） |
| 文档同步 | — | 同步更新 `docs/dev-guide/provider.md`、`src/provider/README.md`、`docs/myst.yml` 与 `docs/index.md` 中指向旧版拆分页的断链与 v1.0 决策 |

### 实现时顺手定死并回写云 API 的口径

- `401` / `403` / `412` / `502` 的具体 `code` 枚举（如 `unauthorized` / `forbidden` / `metadata_missing` / `auth_upstream_unavailable`）；
- `POST /projects` 与 `PATCH /projects/{project}` 的字段必填性与默认值，以及 `withCounts=1` 超过计数上限（10000）时的响应约定；
- `GET .../resources` 的 `limit` 默认值（100）与上限（1000），以及 `raw=1` 是否同时认 `Accept: text/markdown`；
- `GET /products` 省略 `surface` 保持 `404`，`GET /products/{product}` 保留种子回退，`Collection` 保留可选扩展字段透传。

### 不做（留给 alpha.6 及以后）

身份云接线（`qtcloud-auth` 的 `GET /userinfo`、`GET /tenants`、`tenants` 集合与 `admin` / `owner` / `member` 角色判定）、项目级 `agent` 凭据签发与校验、审计落对象（`audit/<YYYY-MM-DD>/<ulid>.json`，alpha.5 写操作先打结构化 `slog`）均留到 alpha.6。三端（lite / studio / site）接入 products 属各自 scope，不在 provider scope；写入时维护的计数索引等日志量把 `?withCounts=1` 拖慢再说。

### 约束

- 结构清单语义对齐 v2.0：类别名必须来自 `metadata.json` 的 `categories` 词表，项目内启用后才能写资源；读按桶里实情，写按已启用状态；
- 验收离线可跑：`file` 驱动造夹具覆盖全部读写与冲突分支（`409 conflict`、`409 etag_mismatch`、`412`、`413`、`400 category_unknown`、`400 tenant_required`），并对真桶跑一次 `GET /metadata/check`。

## 验证

```bash
cd src/provider && go build ./... && go vet ./... && go test ./...
pytest -v
qtcloud-devops release audit --scope provider
```

线上验收（`provider/v0.1.0-alpha.5` 之后）：无凭据打 `/projects` 回 `401`；带管理口令与 `X-Qtcloud-Tenant` 走通「`PUT /metadata` → `POST /projects` → `PUT .../categories/{category}` → `PUT/GET/DELETE .../resources/{resource}` → `GET /metadata/check`」全链路；`GET /products?surface=lite` 保持 `200`。
