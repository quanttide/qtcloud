# CHANGELOG

文档站的版本记录。每次 `docs/*` tag 对应一次发布，条目按站点内容写。首版走预发布（alpha），稳定后再转正式。

## [Unreleased]

### Added

- 决策记录：provider 通过桶根 `metadata.json` 管理 OSS 的结构（租户 → 应用或项目 → 类别三层）；桶本身在 terraform，桶内结构不进 IaC，由这份清单管
- 云 API 补「结构清单」一节：`GET /metadata`、`GET /metadata/check`、`PUT /metadata`、`POST /metadata/apply` 四个端点（状态：后续）与差异报告形状；错误码补 412 `metadata_missing`
- 命令行参考首版：`qtcloud metadata show|check|apply|push` 四条命令，与上述端点一一对应，沿用仓内四档退出码，不设 `--yes`（`apply` 只增不删、幂等）

### Changed

- 云 API 重写为两组：**products**（门户入口清单，建模原样保留）与 **projects**（新增，`/projects/{项目}/categories/{类别}/resources/{资源}`）；租户作为隔离单元但不进路径——由凭据回查身份云决定，`X-Qtcloud-Tenant` 选择，`GET /tenants` 列出可用租户（账号→租户映射、默认租户、租户读写接口三项标为待定）
- projects 组补齐数据模型（Project / Category / Resource）、桶内键的对应表、资源正文两种读法（JSON 内联 vs `?raw=1` / `Accept: text/markdown`）、整份覆盖 + `If-Match` 防覆盖、`private, no-store` 缓存口径；错误码补 403 `tenant_forbidden`、409 `etag_mismatch`、400 `tenant_required` / `category_unknown`、502 `auth_upstream_unavailable`；实施顺序排到 12 步
- `products` 集合登记进桶根清单的 `collections`（平台级集合，不属任何租户、键 `products/<产品id>.json` 直接落桶根）；决策文档与 API 的 Metadata 模型同步，桶根固定三类——租户目录、登记的集合前缀、`metadata.json` 自己；`PUT /metadata` 校验补 collections 一条
- 云 API 评审后的修订：`contents` 明确为**写入白名单**（项目与类别都受约束，缺则 400 `project_unknown` / `category_unknown`，按路径判、每个项目一张类别表）；新增「凭据与权限」一节（用户凭据 / **项目令牌** `qtpt_*` / 管理员口令三权分立，agent 用项目令牌、身份接通前用 `QTCLOUD_PROJECT_TOKEN` + `QTCLOUD_PROJECT_SCOPE` 过渡）；新增「审计」一节（`audit/<日期>/<ulid>.json`，登记进 `collections`）；`resources`/`updatedAt` 改为 `?withCounts=1` 才给；写请求体只保留 `text/markdown`；管理员改为可跨租户写（必留审计）；projects 读面在身份接通前用管理员口令并可先行验证；错误码表补 code 列与新码；实施顺序排到 14 步；用词统一为「项目」
- 账号系统落到 `qtcloud-auth` 的 API 上（再一轮）：身份只认 `GET /qtcloud-auth/userinfo`（`Authorization` 透传、不验签、不缓存），令牌不由本服务发（`/oauth/token` 与 `/tokens` 都归身份云）；失败映射逐条列表（401 三码 + 404→401 + 上游故障 502），点明 `identity` 默认 5 秒超时在冷启动会假 502、客户端给 10~15 秒；**userinfo 里没有组织/租户字段**，故租户归属落平台级集合 `tenants`（`tenants/<租户>.json` 的 `members[{sub, role}]`，登记进 `collections`），补 `GET/PUT /tenants/{租户}` 两个端点，等身份云出组织接口后降级为覆盖表
- 开发者指南「Scope 注册」一节改成「部署流水线」表：六个端位各自的 workflow 与触发，逐条按 `.github/workflows/` 实际写法核过（补上原先漏掉的 `cli` 与 `provider`）；`.quanttide/devops/contract.yaml` 已删，这张表以 workflow 为正本

## [0.1.0-alpha.2] - 2026-12-10

### Changed
- 开发者指南排在 API参考之前：先看仓库结构与本地跑法，再查端点

## [0.1.0-alpha.1] - 2026-12-10

### Added
- 文档站首版：介绍（execute / connect 两件事、与 qtdata 的边界、组件现状）、用户指南（三个入口现在能做什么、还不能做什么）、API参考（仅健康检查与后续接口的约定）、开发者指南（仓库结构、本地跑法、边界）。
