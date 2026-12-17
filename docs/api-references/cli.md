# 命令行参考

`qtcloud` 是量潮云的命令行工具（`src/cli/`，Rust）。一次意图一条命令；本页定 `metadata` 域的命令面，与 [云 API](provider.md) 的 `/metadata*` 端点一一对应。

## 命令总览

| 命令 | 做什么 | 对应端点 | 状态 |
|:-----|:-----|:-----|:-----|
| `qtcloud metadata show` | 打印桶内结构清单（期望状态） | `GET /metadata` | 后续 |
| `qtcloud metadata check` | 清单与桶里实际前缀逐层比对，回差异 | `GET /metadata/check` | 后续 |
| `qtcloud metadata apply` | 按清单补齐缺失的目录对象 | `POST /metadata/apply` | 后续 |
| `qtcloud metadata push --file <路径>` | 把本地一份 `metadata.json` 写进桶根 | `PUT /metadata` | 后续 |

现有命令只有 `qtcloud skills list|install`（内置 skill 管理），本域与它并列，不嵌套、不改名。

## 形态：声明式收敛

四条命令对应四个动作，没有第五条：

- `show` —— 期望状态长什么样（只读）
- `check` —— 现在差在哪（只读）
- `apply` —— 把差异收敛掉（只增不删）
- `push` —— 换一份期望状态（写清单本身）

**不设 `--yes` / `--force`：** `apply` 只补缺失的目录对象、幂等、可重复跑；删除永不由 CLI 做（多出来的前缀报在 `check` 里，删不删是人的决定）。所以没有需要人按回车的那道关，也就没有绕过它的旗标。

## 通用约定

| 项 | 说明 |
|:---|:-----|
| 基址 | `QTCLOUD_API_BASE`，缺省 `https://api.quanttide.com/qtcloud`（未接网关时本地 `http://127.0.0.1:8080`） |
| 口令 | `QTCLOUD_ADMIN_TOKEN`，`apply` 与 `push` 必须有；缺了直接退 2 并说明要设哪个变量，不去打网络 |
| `--json` | 原样打印服务端 JSON（脚本用）；缺省是人读的三段输出 |
| 目录对象 | OSS 没有真目录，命令里说的「目录」都是指以 `/` 结尾的 0 字节对象 |

## 退出码

沿用 `src/core/exit.rs` 的四码，不新增：

| 码 | 常量 | 在本域的含义 |
|:--:|------|------|
| 0 | OK | 跑通：一致、或补齐后一致、或写入成功 |
| 1 | FINDINGS | 跑通，有发现：`check` 有差异、`apply` 之后仍有差异 |
| 2 | USAGE | 用法或环境错：缺 `QTCLOUD_ADMIN_TOKEN`、参数不认识、连不上服务端、服务端回 400 |
| 3 | NOT_FOUND | 对象缺席：桶里没有 `metadata.json`、`--file` 指的本地文件不存在、服务端回 404 |

服务端回 401（token 不匹配）也归 2——那是环境配错，不是「有发现」。

## 各命令的判据

### `qtcloud metadata show`

人读输出：逐层打印（租户 → 应用或项目 → 类别），末尾一行 `schema` 与 `updated_at`。

- 200 → 打印，退 0
- 404 → 退 3，并提示「桶里还没有 metadata.json，先 `qtcloud metadata push --file metadata.json`」

### `qtcloud metadata check`

缺省输出逐条列 `missing` 与 `unexpected`，末尾一行计数；`--json` 原样回报告。

- `ok: true` → 退 0
- `ok: false` → 退 1；`missing` 非空时补一句「跑 `qtcloud metadata apply` 补齐」

### `qtcloud metadata apply`

只补缺失的目录对象。跑完打印这次补上的（`applied`）、本来就在的（`unchanged`）、以及不动的多余前缀（`unexpected`）。

- 补齐后无差异 → 退 0
- 补了但仍有 `unexpected` → 退 1，并写清这些前缀不会被删、要删得人来
- 桶里没有 `metadata.json`（服务端 412 `metadata_missing`）→ 退 2，提示先 `push`

### `qtcloud metadata push --file <路径>`

`--file` 必填，读本地一份 `metadata.json` 整份覆盖桶根对象。

- 校验通过 → 退 0，并提示下一步跑 `check`
- 服务端 400 → 退 2，原样回服务端的错误码（哪一条校验没过）
- 本地文件不存在 → 退 3

## 不做什么

- **不建桶、不删前缀、不改权限**：桶在 terraform 里（`manifests/terraform/provider.tf`），桶内目录由 `apply` 补，权限按租户另授。CLI 三条都不碰。
- **不提供「新建租户」「新建类别」这类单独命令**：加一个租户就是改清单一次（`push`），再 `check` / `apply`。单独立命令会让结构出现第二处正本。
- **不把清单内容编进 CLI**：`show` 永远读服务端，不在本地留副本。

## 与历史命令的关系

本域是新增，没有旧命令要迁移。`skills` 域不动。若后续把结构清单接入 `qtcloud-devops` 的发布链，那属于发布 scope 的事，不塞进本域。
