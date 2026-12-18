# 命令行参考

`qtcloud` 是量潮云的命令行工具（`src/cli/`，Rust）。一次意图一条命令；本页记录已接入的命令面：`chat`（对话）与计划中的 `metadata` 域。

## 命令总览

| 命令 | 做什么 | 对应端点 | 状态 |
|:-----|:-----|:-----|:-----|
| `qtcloud chat` | 与租户级对话交互（`--project` / `--apply` 已弃用） | `/chat*` | 已接入 |
| `qtcloud metadata show` | 打印桶内结构清单（期望状态） | `GET /metadata` | 后续 |
| `qtcloud metadata check` | 清单与桶里实际前缀逐层比对，回差异 | `GET /metadata/check` | 后续 |
| `qtcloud metadata apply` | 按清单补齐缺失的目录对象（只增不删） | `POST /metadata/apply` | 后续 |
| `qtcloud metadata push --file <路径>` | 把本地一份 `metadata.json` 写进桶根 | `PUT /metadata` | 后续 |

另有一条已废弃的 `qtcloud skills list|install`（内置 skill 管理，退 3 指路到 qtcloud-devops）。

云 API 2.0 恢复了管理口令（`QTCLOUD_ADMIN_TOKEN`）保护的结构清单写面（见 [云 API](provider.md) 第 9 节），`apply` 与 `push` 对应端点已恢复，CLI 命令待后续接入。

## 对话

`qtcloud chat` 通过 provider 的对话接口调试助理，不直接连接 qtcloud-pi。

```bash
# 先登录身份云；qtcloud chat 自动读本地登录凭据
qtcloud-auth login
QTCLOUD_TENANT=<租户> qtcloud chat "整理一下资料"

# 也可以用一次性令牌或环境变量
QTCLOUD_API_BASE=http://127.0.0.1:8080 \
QTCLOUD_TOKEN=<token> \
QTCLOUD_TENANT=<租户> \
qtcloud chat "整理一下资料"

# 对 qtcloud-work 工作区操作：产物同步到沙箱，回复后列出待确认变更
qtcloud chat --workspace hermes "整理这周的日志"
qtcloud chat --workspace hermes --apply "把刚才的修改写回"

# 指定项目资料（已弃用，v0.2.0 下线）
qtcloud chat --project identity "汇总文档"

# 不带消息进入交互模式；/exit 退出
qtcloud chat
```

| 选项 | 说明 |
|:-----|:-----|
| `[MESSAGE]...` | 要发送的消息；省略时逐行从标准输入读取，进入交互模式 |
| `--tenant <name>` | 租户标识；缺省读 `QTCLOUD_TENANT` |
| `--workspace <name>` | qtcloud-work 工作区名；缺省读 `QTCLOUD_WORKSPACE`。指定后把工作区产物同步到 Agent 沙箱并注入资料清单，回复后列出待确认变更 |
| `--project <name>` | 附加项目资料；缺省读 `QTCLOUD_PROJECT`。已弃用，随项目在 v0.2.0 下线 |
| `--conversation <id>` | 复用指定对话；缺省复用本地缓存的对话；`--agent` 仍作为别名接受 |
| `--new` | 强制创建新对话 |
| `--reset` | 清除本地缓存的对话后重新开始 |
| `--api-base <url>` | API 基址；缺省读 `QTCLOUD_API_BASE`，再缺省 `https://api.quanttide.com/qtcloud` |
| `--token <token>` | 访问令牌；缺省依次读 `QTCLOUD_TOKEN`、`QTCLOUD_ADMIN_TOKEN`，再取 `qtcloud-auth login` 落盘的本地凭据 |
| `--raw` | 打印原始 SSE 事件，便于排查上游事件 |
| `--apply` | 回复结束后把待确认变更写回（工作区产物或已弃用的项目资源） |

行为约定：

- 令牌解析顺序为 `--token`、`QTCLOUD_TOKEN`、`QTCLOUD_ADMIN_TOKEN`、`qtcloud-auth` 凭据文件 `~/.config/quanttide/credentials.json`（`QTCLOUD_CREDENTIALS` 可指定路径，`QTCLOUD_AUTH_BASE_URL` 可改身份云基址，缺省 `https://api.quanttide.com/qtcloud-auth`）；令牌可以是身份云 JWT、个人访问令牌（`qtpat_*`）或管理口令；
- 首次运行时创建对话（`POST /chat`），对话标识按租户缓存在 `$XDG_CACHE_HOME/qtcloud/` 或 `~/.cache/qtcloud/`；缓存中的对话过期回 `404` 时自动重建并重试一次（环境变量 `QTCLOUD_CONVERSATION_ID`，仍兼容 `QTCLOUD_AGENT_ID`）；
- 交互模式下单轮错误打印到标准错误，会话继续；
- 消息流式输出 `token` 事件文本；`error` 事件按错误返回；`--raw` 时原样打印每个事件块；
- 指定 `--workspace` 时，消息带 `workspace` 字段；provider 把工作区产物同步到 Agent 沙箱并注入资料清单，回复后读取 `GET /chat/{conversationId}/workspace/changes?workspace=...` 列出待确认的新增、更新、删除项；只有显式传 `--apply` 才调用 `POST /chat/{conversationId}/workspace/apply` 写回 qtcloud-work 产物；
- 指定 `--project` 时行为相同但走已弃用的项目模式（`project` 参数，v0.2.0 下线）；同时指定 `--workspace` 与 `--project` 时只看工作区；
- 错误按退出码契约返回：参数、鉴权、连接或上游错误退 `2`，对话、工作区或项目等对象不存在退 `3`。

## 形态：读写分离

四条命令各做一件事：

- `show` —— 期望状态长什么样
- `check` —— 现在差在哪
- `apply` —— 按清单补齐缺失目录对象（只增不删、幂等）
- `push` —— 校验并更新桶根 `metadata.json`

**没有删除命令，因此也没有 `--yes` / `--force`**：多出来的前缀报在 `check` 里，删不删是人的决定。

## 通用约定

| 项 | 说明 |
|:---|:-----|
| 基址 | `QTCLOUD_API_BASE`，缺省 `https://api.quanttide.com/qtcloud`（未接网关时本地 `http://127.0.0.1:8080`） |
| 口令 | 需携带 `Authorization: Bearer <QTCLOUD_ADMIN_TOKEN>`（见 [云 API](provider.md) 第 9 节） |
| `--json` | 原样打印服务端 JSON（脚本用）；缺省是人读的三段输出 |
| 目录对象 | OSS 没有真目录，命令里说的“目录”都是指以 `/` 结尾的 0 字节对象 |

## 退出码

沿用 `src/core/exit.rs` 的四码，不新增：

| 码 | 常量 | 在本域的含义 |
|:--:|------|------|
| 0 | OK | 跑通：清单读到了、或比对一致 |
| 1 | FINDINGS | 跑通，有发现：`check` 报出 `missing` 或 `unexpected` |
| 2 | USAGE | 用法或环境错：参数不认识、连不上服务端、服务端回 4xx（除 404） |
| 3 | NOT_FOUND | 对象缺席：桶里没有 `metadata.json`（服务端 404） |

## 各命令的判据

### `qtcloud metadata show`

人读输出：逐层打印（租户 → 应用或项目 → 类别），末尾一行 `schema` 与 `updated_at`。

- 200 → 打印，退 0
- 404 → 退 3，并提示「桶里还没有 metadata.json，先用 ossutil 把清单传进桶根」

### `qtcloud metadata check`

缺省输出逐条列 `missing` 与 `unexpected`，末尾一行计数；`--json` 原样回报告。

- `ok: true` → 退 0
- `ok: false` → 退 1；`missing` 非空时补一句「缺的目录用 `ossutil mkdir` 补：<列出前缀>」

## 不做什么

不写桶：不建桶、不传清单、不删前缀、不改权限。桶在 terraform 里（`manifests/terraform/provider.tf`），桶内目录由 `POST /metadata/apply` 或 `ossutil` 补，权限按租户另授，CLI 不碰这些基础设施动作。

不提供“新建租户”“新建类别”这类单独命令：加一个租户就是改清单一次，再 `check`。单独立命令会让结构出现第二处正本。也不把清单内容编进 CLI：`show` 永远读服务端，不在本地留副本。

## 与历史命令的关系

本域是新增，没有旧命令要迁移。`skills` 域不动。若后续把结构清单接入 `qtcloud-devops` 的发布链，那属于发布 scope 的事，不塞进本域。
