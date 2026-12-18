# lite ROADMAP

qtcloud lite（`src/lite/`，Taro 4 + React + TypeScript）。当前版本 `0.1.1`：底部标签栏为助理、应用、我的；助理页使用组织级 `/chat` 对话，应用页读取 `/apps?surface=lite`，我的页接入身份云 Lite。项目功能已迁往 qtcloud-work 的 workspace。
页面描述以 [Lite 页面参考](../../docs/api-references/lite.md) 为准，接口约定与代码模块见 [Lite 接口参考](../../docs/dev-guide/lite.md)。

## v0.2.0：助理页接入工作空间

### 做

| 项 | 对应文档 | 验收 |
|:---|:---------|:-----|
| 助理页路由 | Lite 接口参考第 4 节 | H5 路由由 `/work` 改为 `/chat`，与后端 `/chat` 命名一致 |
| 工作空间入口 | 云 API 参考的 `/chat` 与工作区接口 | 助理页选择组织后可查看该组织的工作空间；入口名称在“工作空间”与“知识库”之间实现前定稿 |
| 工作空间资料 | 同上 | 按类别查看产物列表与内容，Markdown 渲染，支持查看源码 |
| 对话携带工作空间 | `/chat` 消息的 `workspace` 字段、`/chat/{conversationId}/workspace/changes` 与 `/apply` | 选择工作空间后发送消息，provider 将产物同步到 Agent 沙箱；回复后列出待确认变更并可写回 |

### 不做（留给后续）

工作空间的新建、删除与权限管理；产物在线编辑；对话历史列表。

### 约束

- 不在客户端内置工作空间或产物兜底数据，接口失败展示原因与重试；
- 工作空间数据只经 provider 接口访问，Lite 不直连 qtcloud-work provider；
- 交互与视觉沿用 [Lite 接口参考](../../docs/dev-guide/lite.md) 的约定。

## 验证

```bash
cd src/lite && npm run build:weapp && npm run build:h5
qtcloud-devops release audit --scope lite
```

线上验收（`lite/v0.2.0` 之后）：

- 在助理页选择有工作区的组织，能列出工作空间并按类别浏览产物；
- 选择工作空间发送消息，provider 注入资料清单；Agent 产物变更可查看并写回；
- H5 的 `/chat`、`/apps`、`/mine` 路由可用。
