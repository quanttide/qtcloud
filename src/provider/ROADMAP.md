# provider ROADMAP

qtcloud provider（`src/provider/`，Go）。当前版本 `0.1.1`：对齐云 API 2.0——数据面、身份云本地 RS256 JWT 与 PAT（`qtpat_*`）校验、租户角色、租户级 `/chat` 对话与审计落对象；对话支持操作 qtcloud-work 工作区（产物同步到 Agent 沙箱、清单注入、变更列出与写回）。
接口面与数据模型以 [云 API](../../docs/api-references/provider.md)（v2.0）为准，决策以 [provider 决策](../../docs/dev-guide/provider.md) 为准。

## v0.2.0：工作区上下文与 pi 调用下沉到 qtcloud-work，provider 保留 /chat

qtcloud-provider 保留 `/chat*` 对外接口与全部会话能力：创建、列出、获取、删除对话，保存消息历史，身份云与租户鉴权，SSE 透传与写回审计。

WorkspaceContext（工作区快照、资料清单、沙箱路径与摘要）与 qtcloud-pi 调用（Agent 创建/删除、消息 SSE、文件读写、产物同步与写回）下沉到 qtcloud-work-provider（`v0.1.1`）：qtcloud-provider 在发送带 `workspace` 的消息、查询变更与写回时调用 qtcloud-work-provider 的 API；qtcloud-work-provider 内部组装工作区上下文、同步产物到 Agent 沙箱、调用 qtcloud-pi，并返回 SSE、变更与写回结果。

调用链固定为：Lite / CLI → qtcloud-provider `/chat*` → qtcloud-work-provider API → qtcloud-pi。

### 做

| 项 | 对应文档 | 验收 |
|:---|:---------|:-----|
| 保留 chat | 云 API 参考 `/chat` | `/chat*` 路径、请求与响应不变；会话与消息历史仍落 qtcloud 桶，鉴权、租户校验、SSE 透传与删除会话由 provider 处理；Lite 与 CLI 不用改调用 |
| 调用 qtcloud-work API | 云 API 参考 `/chat`、provider 决策 | 带 `workspace` 的消息发往 qtcloud-work-provider 的会话接口并透传 SSE；`workspace/changes` 与 `workspace/apply` 委托 qtcloud-work-provider，据返回的变更记录 `artifact.put` / `artifact.delete` 审计；会话记录不再保存 pi Agent 与同步状态 |
| 删除项目与旧实现 | provider 决策 | 删除 `/projects*`、`/projects/{project}/agents*`、请求体 `project` 模式、`internal/workcontext`、`internal/pi` 与直接读写工作区产物的逻辑；删除 `QTCLOUD_PI_*` 配置、terraform VPC/PrivateLink 与对应部署变量；保留调用 qtcloud-work-provider API 的客户端 |
| 文档同步 | — | 更新 `docs/api-references/provider.md`、`docs/dev-guide/provider.md`、README 与 CHANGELOG；项目接口下线说明改由 qtcloud-work 工作区能力承接 |

### 下线项

| 下线项 | 替代 |
|:-------|:-----|
| `/products*` 旧路径与 `products/` 集合读取回退 | `/apps*` 与 `apps/` 集合 |
| `/projects*`、`/projects/{project}/categories*`、`/projects/{project}/resources*`、`/projects/{project}/tokens*` | qtcloud-work provider 的 `/workspaces/{workspace}/categories/{category}/artifacts*` |
| `/projects/{project}/agents*` | qtcloud-work provider 的工作区能力 |
| `/chat` 请求体 `project` 字段与工作区变更/写回的 `project` 模式 | 工作区模式（`workspace` 参数）已提供同等能力 |
| `/chat` 工作区的本地快照、同步与写回实现 | qtcloud-work-provider 的会话与工作区接口 |

过渡期内上述接口继续可用，响应回带 `Deprecation: true` 与 `X-Qtcloud-Deprecation`。

### 不做（留在 qtcloud-work）

工作区快照渲染、资料清单、沙箱文件同步、变更比较、写回产物与 pi Agent 生命周期均不在 provider 实现；对话记录、消息历史与对外 `/chat*` 接口不迁往 qtcloud-work。

### 约束

- 不直连 qtcloud-pi，不持有 `QTCLOUD_PI_BASE_URL` 与 `QTCLOUD_PI_TRAFFIC_TOKEN`；工作区数据只经 qtcloud-work 接口访问；
- 对外 `/chat*` 路径与 `workspace` 参数不变，Lite 与 CLI 不用改调用；
- 版本节奏：先发 qtcloud-work `v0.1.1`，再发 provider `v0.2.0`；provider 先走预发布验证链路，正式版由人类确认。

## 验证

```bash
cd src/provider && go build ./... && go vet ./... && go test ./...
pytest -v
qtcloud-devops release audit --scope provider
```

线上验收（`provider/v0.2.0` 之后）：

- 线上 `qtcloud chat --workspace pi` 经 provider 的 `/chat` 调用 qtcloud-work-provider 返回对话结果，`workspace/changes` 与 `--apply` 正常；
- provider 配置与日志中不再出现 qtcloud-pi 调用；
- `/projects*`、`/projects/{project}/agents*` 与 `project` 模式已下线。
