# qtcloud-cli

量潮云命令行工具。

## 命令

### chat

通过 provider 的对话接口与助理对话，用于直接调试对话入口。

```bash
qtcloud-auth login                     # 登录身份云
QTCLOUD_TENANT=<租户> qtcloud chat "你好"
QTCLOUD_TOKEN=<token> QTCLOUD_TENANT=<租户> qtcloud chat "你好"
qtcloud chat --workspace hermes "整理这周的日志"
QTCLOUD_WORKSPACE=hermes qtcloud chat --apply "把刚才的修改写回"
qtcloud chat --project identity "汇总文档"
qtcloud chat --project identity        # 进入交互模式，/exit 退出
```

未传 `--token` 也未设环境变量时，`chat` 读 `qtcloud-auth` 落盘的本地凭据（`~/.config/quanttide/credentials.json`，`QTCLOUD_CREDENTIALS` 可覆盖路径，`QTCLOUD_AUTH_BASE_URL` 可改身份云基址）。

选项：`--tenant`、`--workspace`、`--project`、`--conversation`（别名 `--agent`）、`--new`、`--reset`、`--api-base`、`--token`、`--raw`、`--apply`。环境变量：`QTCLOUD_TOKEN`（或 `QTCLOUD_ADMIN_TOKEN`）、`QTCLOUD_TENANT`、`QTCLOUD_WORKSPACE`、`QTCLOUD_PROJECT`、`QTCLOUD_CONVERSATION_ID`、`QTCLOUD_API_BASE`、`QTCLOUD_CREDENTIALS`、`QTCLOUD_AUTH_BASE_URL`。

指定 `--workspace` 时，provider 把 qtcloud-work 工作区产物同步到 Agent 沙箱并注入资料清单；回复后列出待确认的新增、更新、删除项，加 `--apply` 才写回工作区产物。`--project` 为已弃用的项目模式，保留兼容到 v0.2.0。

### skills（已迁出）

内置 skill 管理命令保留，但本仓不再内嵌任何 skill——原先那份 `qtcloud-devops-release` 已搬到
`quanttide/qtcloud-devops` 仓的 `assets/skills/qtcloud-devops-release/`（按仓差异见其 `references/qtcloud.md`）。

```bash
qtcloud skills list      # 退 3：目标缺席，并指路到 qtcloud-devops
qtcloud skills install   # 同上
```

命令不删（命令面冻结、废弃不删），但两条都按「没有这个对象」退出。

## 退出码

语义单点定义在 `src/core/exit.rs`，各命令只消费，不自带字面量：

| 码 | 常量 | 含义 |
|:--:|------|------|
| 0 | OK | 跑通，无命中 |
| 1 | FINDINGS | 跑通，有命中 |
| 2 | USAGE | 用法或环境错 |
| 3 | NOT_FOUND | 目标缺席（输入写法没错，对象不在） |

## 开发

```bash
cargo build        # 构建
cargo test         # 测试（含退出码冻结锚点）
cargo clippy       # lint
```
