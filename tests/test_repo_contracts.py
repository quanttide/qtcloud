"""仓库级静态契约与不变量测试。

业务背景：
    量潮云仓库采用多组件并行发布架构（`docs` / `lite` / `provider` / `site` / `studio` / `cli`
    六个独立 scope），同时在根目录维护统一的 `pytest` 测试入口、内嵌种子产品清单与 CLI 冻结退出码。
    本模块以静态契约测试的方式锁定跨文件不变量，防止配置漂移、种子数据破坏排序规则、发布流水线漏配
    或退出码被意外修改。

验收规则：
    1. 根目录 `pyproject.toml` 的项目名必须为 `qtcloud`，且 `pytest` 的 `testpaths` 固定为 `["tests"]`；
    2. 种子产品文件 `src/provider/internal/handler/seed/products.json` 必须包含非空 `records`，每条记录的
       `id` 与键一致、具备非空 `name` 与 `surfaces`，端名仅限 `lite` / `studio` / `site`，状态仅限
       `live` / `planned`；`live` 条目必须提供 `https://` 开头的 `url`，`planned` 条目不得提供 `url`，
       且同一端内 `order` 为正整数并互不重复；
    3. `.github/workflows/` 下六条发布工作流文件必须全部存在，且各自包含对应 scope 的触发路径或 tag 前缀；
    4. `src/cli/src/core/exit.rs` 中四个退出码常量必须保持冻结值：`OK = 0`、`FINDINGS = 1`、
       `USAGE = 2`、`NOT_FOUND = 3`。
"""

from __future__ import annotations

import json
import re
import tomllib
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent
SEED_PRODUCTS = (
    REPO_ROOT
    / "src"
    / "provider"
    / "internal"
    / "handler"
    / "seed"
    / "products.json"
)
WORKFLOWS_DIR = REPO_ROOT / ".github" / "workflows"


class TestRepoContracts:
    """集中校验仓库级静态不变量，不依赖外部编译工具链，任何环境均可快速执行。"""

    def test_pyproject_configuration(self) -> None:
        data = tomllib.loads((REPO_ROOT / "pyproject.toml").read_text(encoding="utf-8"))
        assert data["project"]["name"] == "qtcloud"
        assert data["tool"]["pytest"]["ini_options"]["testpaths"] == ["tests"]

    def test_seed_products_invariants(self) -> None:
        payload = json.loads(SEED_PRODUCTS.read_text(encoding="utf-8"))
        records = payload["records"]
        assert isinstance(records, dict) and records

        valid_surfaces = {"lite", "studio", "site"}
        valid_statuses = {"live", "planned"}
        orders_by_surface: dict[str, list[int]] = {s: [] for s in valid_surfaces}

        for key, record in records.items():
            assert record["id"] == key
            assert record["name"]
            surfaces = record["surfaces"]
            assert surfaces
            for surface_name, surface in surfaces.items():
                assert surface_name in valid_surfaces
                assert surface["status"] in valid_statuses
                assert surface["description"]
                if surface["status"] == "live":
                    assert surface.get("url", "").startswith("https://")
                else:
                    assert not surface.get("url")
                order = surface["order"]
                assert isinstance(order, int) and order > 0
                orders_by_surface[surface_name].append(order)

        for surface_name, orders in orders_by_surface.items():
            assert len(orders) == len(set(orders)), f"duplicate order in {surface_name}"

    def test_workflows_cover_all_six_scopes(self) -> None:
        expected = {
            "deploy-docs.yml": "docs/",
            "deploy-lite.yml": "lite/",
            "deploy-provider.yml": "provider/",
            "deploy-site.yml": "site/",
            "deploy-studio.yml": "studio/",
            "release-cli.yml": "cli/",
        }
        for filename, tag_prefix in expected.items():
            path = WORKFLOWS_DIR / filename
            assert path.is_file(), f"missing workflow {filename}"
            content = path.read_text(encoding="utf-8")
            assert tag_prefix in content, f"{filename} does not trigger on {tag_prefix}"

    def test_cli_exit_codes_frozen(self) -> None:
        exit_rs = (REPO_ROOT / "src" / "cli" / "src" / "core" / "exit.rs").read_text(
            encoding="utf-8"
        )
        expected = {
            "OK": 0,
            "FINDINGS": 1,
            "USAGE": 2,
            "NOT_FOUND": 3,
        }
        for name, value in expected.items():
            pattern = rf"pub const {name}: i32 = {value};"
            assert re.search(pattern, exit_rs), f"missing frozen exit code {name}={value}"
