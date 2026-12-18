# Changelog

本文件仅记录 **cli（量潮云 CLI，Rust）** 的版本变更。

## [0.1.0] - 2026-12-18

### Changed

- 0.1.0 正式版，代码与 `0.1.0-rc.1` 一致：`chat` 命令支持组织级对话、工作区资料注入与写回

## [0.1.0-rc.1] - 2026-12-18

### Changed

- 将 `0.1.0-beta.3` 提升为 `0.1.0-rc.1`：功能冻结，进入发布候选；`chat` 工作区读写链路已在线上验证

## [0.1.0-beta.3] - 2026-12-18

### Added

- `chat` 新增 `--workspace <名称>`（缺省读 `QTCLOUD_WORKSPACE`）：请求带 `workspace` 字段，让 provider 把 qtcloud-work 工作区产物同步到 Agent 沙箱并注入资料清单；回复后列出待确认变更，`--apply` 写回工作区产物

### Changed

- `--apply` 不再仅限已弃用的项目模式，`--workspace` 下同样生效；`--project` 仍为弃用兼容

## [0.1.0-beta.2] - 2026-12-18

### Added

- `chat` 未提供 `--token` 与环境变量时自动读取 `qtcloud-auth login` 落盘的本地凭据（`QTCLOUD_CREDENTIALS` 可覆盖路径，`QTCLOUD_AUTH_BASE_URL` 可改身份云基址）

### Fixed

- `chat` 交互模式不再静默丢弃每轮错误：发送失败时打印错误信息，会话继续

## [0.1.0-beta.1] - 2026-12-18

### Changed

- 将 `0.1.0-alpha.3` 提升为 `0.1.0-beta.1`：`chat` 命令面稳定（`--conversation`、`QTCLOUD_CONVERSATION_ID`）
- `chat` 的 `--project` 与 `--apply` 标记为已弃用（保留兼容到 v0.2.0）

## [0.1.0-alpha.3] - 2026-12-18

### Changed

- 文档与说明中的“办公 Agent”改为“助理”
- `chat` 改为接入 provider 的 `/chat*` 对话接口：`--agent` 改为 `--conversation`（保留 `--agent` 别名），环境变量新增 `QTCLOUD_CONVERSATION_ID`（兼容 `QTCLOUD_AGENT_ID`），本地缓存文件改为 `chat-conversation-<租户>.json`

## [0.1.0-alpha.2] - 2026-12-18

### Added

- 新增 `qtcloud chat` 主命令：通过 provider 的租户级 Agent 接口对话，支持一次性消息与交互模式、流式输出、`--project` 资料上下文、工作区变更查看与 `--apply` 写回、`--raw` SSE 调试；Agent 标识按租户本地缓存并在过期时自动重建

### Removed

- 内置 skill `qtcloud-devops-release` 迁出：源文件搬到 `quanttide/qtcloud-devops` 仓的 `assets/skills/qtcloud-devops-release/`（qtcloud 专属内容写成那份 skill 的 `references/qtcloud.md`：六个 scope 的 tag 触发表、只推 tag 不推分支、Release notes 取自根 CHANGELOG、常见错误表）。本仓 `src/cli/skills/` 目录与 `agent-skills-rs` 依赖一并删掉
- `skills list` / `skills install` 命令保留但已无内容可列：两条都退 3（NOT_FOUND）并指路到 qtcloud-devops——命令面冻结、废弃不删

## [0.1.0-alpha.1] - 2026-10-30

首个版本：命令面为 `skills`（内置 agent skills 管理），退出码契约冻结。

### Added

- `skills list` / `skills install`：内置 agent skills 的列出与安装（agent-skills-rs，canonical 目录 `.agents/skills/`，符号链接失败回落复制）
- 内置 skill `qtcloud-devops-release`：本仓发布流程（`qtcloud-devops release audit` → `publish`），源文件 `skills/qtcloud-devops-release/SKILL.md` 编译期嵌入
- 退出码契约 `src/core/exit.rs`：四码 0/1/2/3（OK / FINDINGS / USAGE / NOT_FOUND），冻结锚点测试钉住
- 发布脚本 `scripts/validate-version.sh`、`scripts/validate-changelog.sh`（对齐 qtcloud-work / qtcloud-devops）
