# studio ROADMAP

qtcloud studio（`src/studio/`，Flutter Web）。当前版本 `0.1.0-alpha.3`：以 Organization（组织）为第一层单位，组织下设置项目看板与产品看板；数据全部接入 Provider 云 API，登录态与组织产品业务 API 待接入。
页面描述以 [Studio 页面参考](../../docs/api-references/studio.md) 为准，开发者设计以 [Studio 开发者设计](../../docs/dev-guide/studio.md) 为准。

## 0.1.0-alpha.3：以组织为第一层的项目看板与产品看板

按新信息架构重构 Studio：以 Organization（组织）为第一层组织单位，组织下设置项目看板与产品看板；Provider 当前以租户作为隔离单位，Studio 暂将租户映射为组织。

### 做

| 项 | 对应文档 | 验收 |
|:---|:---------|:-----|
| 导航与组织壳 | 开发者设计第 1、2 节 | 侧边栏为概览、项目看板、产品看板、设置；顶栏保留组织切换与个人菜单；224px 侧边栏与窄屏抽屉 |
| 概览页 | 开发者设计第 3.1 节 | 展示当前组织、项目看板与产品看板数量及最近更新对象；最近活动诚实标注待接入 |
| 项目看板与新建 | 开发者设计第 3.2 节 | 列表展示名称、说明、分类数、更新时间；新建表单校验项目名并处理重名 |
| 项目详情与分类 | 开发者设计第 3.2 节 | 概览、分类、资源选项卡；分类按词表启用、空分类可停用、非空分类不可停用 |
| 资源分页与编辑 | 开发者设计第 3.2 节 | 按名称排序分页、上一页/下一页、Markdown 编辑器、乐观锁冲突提示与重新加载 |
| 产品看板 | 开发者设计第 3.3 节 | 产品列表与详情，只读展示 Provider 产品入口清单（`surface=studio`） |
| 设置页 | 开发者设计第 3.4 节 | 只读展示组织名称、标识、角色与状态 |
| Repository 层 | 开发者设计第 5 节 | `OrganizationRepository`、`ProjectRepository`、`ProductRepository` 全部接入 Provider，页面无 Mock 数据 |
| 测试与文档 | 页面参考与开发者设计 | 覆盖分流、导航、项目/分类/资源/产品流程、乐观锁与 Provider 端点；同步 README、CHANGELOG 与路线图 |

### 不做（留给后续）

组织产品写接口与详情字段（等领域模型确定）；Membership API 与成员管理页面；真实登录态与 `qtcloud-auth` 令牌接入；操作记录（Recent Activity）真实数据；重型状态管理库。

### 约束

- 遵守 `AGENTS.md` 交互设计原则：正文 `≥ 14px`、辅助文字 `≥ 12px`；主行动唯一；动作有回应；不演戏（Mock 数据诚实标注）；
- 路由使用 Hash 策略，保证阿里云 OSS 静态托管下任意子路由刷新不 404；
- 页面不直接依赖硬编码常量，统一经 Repository 注入，便于切到 Provider API。

## 验证

```bash
cd src/studio && flutter analyze && flutter test && flutter build web --release
qtcloud-devops release audit --scope studio
```

线上验收（`studio/v0.1.0-alpha.3` 之后）：

- 打开 `studio.cloud.quanttide.com` 按单/多/无组织场景走通分流、切换组织、刷新子路由不 404；
- 以示例组织走通概览 → 项目看板 → 新建项目 → 详情 → 分类启停 → 资源分页与编辑 → 产品看板与新建 → 设置；
- 按 `AGENTS.md` 十二条原则完成整屏走查与自评分。
