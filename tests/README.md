# tests

量潮云仓库根目录的集成与契约测试套件，基于 `pytest`（配置见根目录 `pyproject.toml`），覆盖 CLI 二进制与发布脚本、provider HTTP 接口以及仓库级不变量。

## 环境要求

- Python `>= 3.10` 与 `pytest`（`>= 8.0`，见 `pyproject.toml` 的 `dev` 依赖组）
- `bash`（运行 `test_cli_scripts.py`）
- `cargo`（运行 `test_cli_binary.py`；未安装时自动跳过）
- `go`（运行 `test_provider_api.py`；未安装时自动跳过）

## 运行

在仓库根目录执行：

```bash
# 运行全部测试
pytest -v

# 运行单个测试文件
pytest tests/test_repo_contracts.py

# 按用例名筛选
pytest -k test_healthz
```

## 测试清单

| 文件 | 覆盖范围 |
|:-----|:---------|
| `test_cli_binary.py` | 构建 `src/cli`（`cargo build --locked`）后验证 `qtcloud --version`，以及 `qtcloud skills list` / `install` 退出码为 `3`（`NOT_FOUND`）并指向 `qtcloud-devops` |
| `test_cli_scripts.py` | 在临时目录验证 `src/cli/scripts/validate-version.sh`（tag 与 `Cargo.toml` / 可选 `pyproject.toml` 版本一致性、缺参报错）与 `validate-changelog.sh`（`CHANGELOG.md` 存在性与版本条目校验） |
| `test_provider_api.py` | 编译 `src/provider` 的 `./cmd/server`，以 `file` 驱动在随机本地端口启动进程，验证 `/healthz`、`/products`（按端投影、单产品读取、缓存头、404）、已删写接口返回 `405`/`404`、CORS 白名单与预检，以及 `/metadata` 与 `/metadata/check`（含漂移检测） |
| `test_repo_contracts.py` | 校验仓库级不变量：`pyproject.toml` 配置、种子产品 `src/provider/internal/handler/seed/products.json` 的字段与排序唯一性、`.github/workflows/` 六条发布工作流与 scope 映射，以及 `src/cli/src/core/exit.rs` 冻结的退出码常量 |

## 与组件内测试的分工

- 本目录（`tests/`）：黑盒集成、发布脚本行为与跨文件契约，统一用 `pytest` 运行。
- `src/provider/`：Go 单元测试，在组件目录执行 `go test ./...`。
- `src/cli/`：Rust 单元测试，在组件目录执行 `cargo test`。
