# provider ROADMAP

qtcloud provider（`src/provider/`，Go）。当前版本 `0.1.0-alpha.4`：`/healthz`、products 组（读）、结构清单读面（`/metadata`、`/metadata/check`）。
接口面与数据模型以 [云 API](../../docs/api-references/provider/index.md) 为准，决策以 [provider 决策](../../docs/dev-guide/provider.md) 为准。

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

## 下一版：身份接线与写面

### 做

| 项 | 对应文档 | 验收 |
|:---|:---------|:-----|
| 身份接线 | 云 API index「认证与租户」 | `Authorization` 原样交 `GET /userinfo`（不缓存、不验签）；四类失败映射 401 三码 + 502；`sub` 查 `tenants` 定归属与角色；`X-Qtcloud-Tenant` 三态（唯一 / 未指定 400 / 越权 403） |
| projects 组随身份放行 | 云 API projects.md | 读面代码从 `fae84e2` 取回，接上凭据后按租户判归属；越租户 403 |
| 项目令牌 | 云 API projects.md「项目令牌管理」 | `qtpt_*` 只读写自己项目；`POST/GET/DELETE /projects/{项目}/tokens`；碰桶结构 403 `project_forbidden` |
| resources 写面 | 云 API projects.md「写入规则」 | 请求体只 `text/markdown`；整份覆盖 + `If-Match`（409 `etag_mismatch`）、`DELETE` 幂等；写前按 `contents` 判项目与类别（400 `project_unknown` / `category_unknown`） |
| 审计落对象 | provider 决策（docs/dev-guide/provider.md） | 跨租户写与令牌写各落 `audit/<YYYY-MM-DD>/<ulid>.json`，`collections` 里登记 `audit` |

### 不做

- products 写接口不复活（桶里手写就是正本），改桶结构的接口也不复活
- 三端接入 products 属各自 scope；计数索引等日志量把 `?withCounts=1` 拖慢再说

### 约束

- 结构清单的语义仍是**写按清单，读按桶**：读不设白名单，清单漏登记不影响读
- 过渡期凭据（`QTCLOUD_PROJECT_TOKEN` + `QTCLOUD_PROJECT_SCOPE`）只在身份接线完成前用，一个进程一个项目
- 验收离线可跑：`file` 驱动造夹具 + 对真桶跑 `check`

## 验证

```bash
cd src/provider && go build ./... && go vet ./... && go test ./...
qtcloud-devops release audit --scope provider
```

线上验收：`GET /metadata` 回桶内清单、`GET /metadata/check` 回 `missing` / `unexpected`、`GET /products?surface=lite` 200、
`PUT /products/demo` 应为 405（端点已删，不再是 401）。
