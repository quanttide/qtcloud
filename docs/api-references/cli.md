# 命令行参考

`qtcloud` 是量潮云的命令行工具（`src/cli/`，Rust）。一次意图一条命令；本页定 `metadata` 域的命令面，与 [云 API](provider.md) 的 `/metadata*` 端点一一对应。

## 命令总览

| 命令 | 做什么 | 对应端点 | 状态 |
|:-----|:-----|:-----|:-----|
| `qtcloud metadata show` | 打印桶内结构清单（期望状态） | `GET /metadata` | 后续 |
| `qtcloud metadata check` | 清单与桶里实际前缀逐层比对，回差异 | `GET /metadata/check` | 后续 |
| ~~`qtcloud metadata apply`~~ | 按清单补齐缺失的目录对象 | 端点已删 | **撤下** |
| ~~`qtcloud metadata push --file <路径>`~~ | 把本地一份 `metadata.json` 写进桶根 | 端点已删 | **撤下** |

现有命令只有 `qtcloud skills list|install`（内置 skill 管理），本域与它并列，不嵌套、不改名。

`apply` 与 `push` 撤下：它们对应的写接口随共享管理员口令一起删了（见 [云 API](provider.md)「凭据与权限」），改桶结构现在是手工动作——`ossutil cp` 换桶里的 `metadata.json`、`ossutil mkdir` 补缺的目录。这个域暂时只有两条只读命令。

## 形态：只读

两条命令各看一件事，没有第三条：

- `show` —— 期望状态长什么样
- `check` —— 现在差在哪

**没有写命令，因此也没有 `--yes` / `--force`**：改结构是人手改桶。多出来的前缀报在 `check` 里，删不删是人的决定。

## 通用约定

| 项 | 说明 |
|:---|:-----|
| 基址 | `QTCLOUD_API_BASE`，缺省 `https://api.quanttide.com/qtcloud`（未接网关时本地 `http://127.0.0.1:8080`） |
| 口令 | 不需要：两条命令都打不鉴权的读端点 |
| `--json` | 原样打印服务端 JSON（脚本用）；缺省是人读的三段输出 |
| 目录对象 | OSS 没有真目录，命令里说的「目录」都是指以 `/` 结尾的 0 字节对象 |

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

- **不写桶**：不建桶、不传清单、不补目录、不删前缀、不改权限。桶在 terraform 里（`manifests/terraform/provider.tf`），桶内目录由 `ossutil` 补，权限按租户另授。CLI 都不碰。
- **不提供「新建租户」「新建类别」这类单独命令**：加一个租户就是改清单一次（手改桶），再 `check`。单独立命令会让结构出现第二处正本。
- **不把清单内容编进 CLI**：`show` 永远读服务端，不在本地留副本。

## 与历史命令的关系

本域是新增，没有旧命令要迁移。`skills` 域不动。若后续把结构清单接入 `qtcloud-devops` 的发布链，那属于发布 scope 的事，不塞进本域。
