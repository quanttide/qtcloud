# provider 决策

本页记 provider 已经定下、并会影响后续接口设计的决策。一条决策写四段：背景、决定、理由、边界与后果。推翻或改写时改同一节并注明日期，不另起一份。

## 通过 `metadata.json` 管理 OSS 的数据（2026-12-17）

### 背景

主站的内容都放在私有桶 `qtcloud-provider` 里，桶内结构是三层：

```
<租户>/<项目>/<类别>/<文件名>
<租户>/<项目>/<类别>/<日期>-<会话>.md
```

这套结构目前是**手工建的**——目录对象（以 `/` 结尾的 0 字节对象）由人用 `ossutil mkdir` 建；桶根的 `metadata.json` 记着现有结构（层级含义、租户清单、已落地的类别与对象数）。

2026-12-17 明确**不把这套结构写进 IaC**：terraform 只建桶本身（`manifests/terraform/provider.tf`），租户、项目、类别这些目录对象不进 terraform。于是马上出现一个问题：**结构靠什么维持一致？** 桶在 IaC 里、结构不在，重建一次桶，目录与清单一起消失，而代码里没有任何东西知道结构应该长什么样。

### 决定

**provider 通过桶根的 `metadata.json` 管理 OSS 的数据。** 这份清单是桶内结构的唯一正本（期望状态），provider 读它做三件事：

1. **定位**：写入路径按清单解析（租户 → 项目 → 类别），不按调用方自带的路径盲写；
2. **判定**：清单里没有的租户、项目、类别一律拒收，写不进去；
3. **比对**：桶里实际存在的顶层前缀与清单两侧对齐，对不上即出差异报告。

**不属于三级结构的东西也要登记**：`products` 是平台级集合（门户入口清单，键 `products/<产品id>.json`，不属任何租户），它登记在清单的 `collections` 里——桶根因此固定三类：租户目录、登记的集合前缀、`metadata.json` 自己。不登记就会出现「桶里多一个前缀，清单解释不了」的漂移。

### 理由

- **结构是数据，不是资源**：租户与项目会变，做成 terraform resource 每加一个租户就要走一次 plan/apply；`metadata.json` 就在桶里，改它就是改结构，改数据不发版、不重启。
- **与「不进 IaC」的取舍自洽**：terraform 管桶（建错代价大、变化少），provider 管桶里的结构（增删频繁、是业务决定）。两边不重叠，也不互相拉扯。
- **清单跟着数据走**：谁读这个桶——端位、agent、人——第一件事都是读 `metadata.json`。文档会过期，数据旁边那份清单不会。
- **写入口收在一处**：路径合法性由 provider 判，不散在几个客户端脚本里各写一套。

### 边界与后果

- **只增不删**：provider 只补清单里缺的目录对象；桶里多出来的前缀报进差异报告，删不删由人定——前缀下面可能已经有对象，自动删等于删数据。
- **`metadata.json` 不是权限系统**：租户隔离靠前缀与另授的读写权限（桶保持 private，凭据按租户发）。清单只描述结构，不代表谁能读。
- **清单缺失时写接口一律拒**：读接口照常服务（结构未知不影响已知集合），写接口回 `412 metadata_missing`——不能往一个不知道结构的桶里写。这是「读不到不伪装成读到空」那条老规矩在结构层的同一条判据。
- **结构变更的流程固定三步**：改 `metadata.json` 一次 → 跑一致性检查 → 收敛补齐。三步都只看这一份文件；没有第四条路（不在控制台手点、不在 terraform 里补资源、不在客户端脚本里硬编码路径）。
- **代价**：清单与实际会漂移，靠检查那一步发现，没有强一致；桶根的清单对象本身也只由人写。

## 配套决定（2026-12-17 评审后）

- **`contents` 是写入白名单**，不只是现状说明：项目与类别都受它约束（缺则 400 `project_unknown` / `category_unknown`，不自动建）；白名单按路径判，每个项目一张自己的类别表，标准范畴名只是命名约定。一句话概括：**写按清单，读按桶**
- **凭据分权，但不设共享口令**：结构（`metadata.json`）与产品集合没有写接口——它们由人手改桶，provider 只读；租户内容是用户凭据或**项目令牌**（agent 用，只能读写自己项目）；身份接线前用 `QTCLOUD_PROJECT_TOKEN` + `QTCLOUD_PROJECT_SCOPE` 过渡。一个环境变量的共享管理员口令试过并删了：它能改结构、改产品、跨租户写，等于把所有写权限压在一处，而写日志的 agent 恰恰不该拿着它
- **审计有落点**：跨租户写、结构写、项目令牌写各落一条到平台级集合 `audit`（键 `audit/<YYYY-MM-DD>/<ulid>.json`，登记在 `collections`）；落成对象之前先打 `slog`
- **管理员可跨租户写**（不是只读）：否则跨租户排障得找租户的人代劳；写必留审计
- **计数按需**：`resources` / `updatedAt` 只有 `?withCounts=1` 才算（上限 10000，超了回 `counted: false`）——OSS 没有目录元信息，数一遍就是列一遍前缀
- **账号系统直接用 `qtcloud-auth` 的 API**：认人只调 `GET /qtcloud-auth/userinfo`（`Authorization` 原样透传，不验签、不缓存）；令牌不由我们发，用户向身份云要（`/oauth/token` 或 `/tokens`）。失败映射照 `qtfounder-provider` 那套（401 三码 + 502 上游故障，404 按 401 算），超时给 10~15 秒避开冷启动假 502
- **租户归属落桶**：`qtcloud-auth` 的 userinfo 里没有组织/租户字段（也没有成员接口），所以归属表放平台级集合 `tenants`（`tenants/<租户>.json`：`members[{sub, role}]`，登记在 `collections`），等身份云出组织接口后降级成覆盖表

## 相关

- 接口面与数据模型：[云 API](../api-references/provider/index.md)（基址、认证与租户、结构清单 `/metadata*`）——[products 组](../api-references/provider/products.md)（门户入口清单）与 [projects 组](../api-references/provider/projects.md)（租户内容，`/projects/{项目}/categories/{类别}/resources/{资源}`，规划中）
- 命令行用法：[命令行参考](../api-references/cli.md)
- 桶与部署：`manifests/terraform/provider.tf`、`.github/workflows/deploy-provider.yml`
