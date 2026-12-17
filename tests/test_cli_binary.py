"""qtcloud CLI 二进制黑盒契约测试。

业务背景：
    `qtcloud` CLI 的命令面、输出与退出码属于对外冻结的 API 面（`cli/v0.1.0` 起冻结，
    废弃命令不删）。原先内嵌在本仓的 agent skills 已迁出至 `quanttide/qtcloud-devops`，
    但 `skills list` 与 `skills install` 命令必须保留，按「目标缺席」语义返回退出码 `3`
    （`NOT_FOUND`）并在标准错误中给出迁移指引，避免破坏既有调用方与 agent 脚本。

验收规则：
    1. 使用 `cargo build --locked` 构建出的 `qtcloud` 二进制执行 `--version` 时退出码为 `0`，
       且标准输出以 `qtcloud ` 开头；
    2. 执行 `qtcloud skills list` 与 `qtcloud skills install` 时退出码严格为 `3`（`NOT_FOUND`），
       且 `stderr` 包含 `qtcloud-devops` 迁移指引；
    3. 环境未安装 `cargo` 时自动跳过，不阻塞纯 Python / Go 环境执行其余测试。
"""

from __future__ import annotations

import shutil
import subprocess
from pathlib import Path

import pytest

REPO_ROOT = Path(__file__).resolve().parent.parent
CLI_DIR = REPO_ROOT / "src" / "cli"


@pytest.fixture(scope="module")
def qtcloud_bin() -> Path:
    if shutil.which("cargo") is None:
        pytest.skip("cargo not installed")

    res = subprocess.run(
        ["cargo", "build", "--locked"],
        cwd=CLI_DIR,
        text=True,
        capture_output=True,
        check=False,
    )
    assert res.returncode == 0, f"cargo build failed:\n{res.stderr}"
    binary = CLI_DIR / "target" / "debug" / "qtcloud"
    assert binary.is_file(), f"expected binary at {binary}"
    return binary


class TestCliBinary:
    """通过编译真实二进制做黑盒验收，锁定版本输出与已迁出 `skills` 子命令的冻结契约。"""

    def test_cli_version(self, qtcloud_bin: Path) -> None:
        res = subprocess.run(
            [str(qtcloud_bin), "--version"],
            text=True,
            capture_output=True,
            check=False,
        )
        assert res.returncode == 0, res.stderr
        assert res.stdout.strip().startswith("qtcloud ")

    def test_cli_skills_list_exits_not_found(self, qtcloud_bin: Path) -> None:
        res = subprocess.run(
            [str(qtcloud_bin), "skills", "list"],
            text=True,
            capture_output=True,
            check=False,
        )
        assert res.returncode == 3
        assert "qtcloud-devops" in res.stderr

    def test_cli_skills_install_exits_not_found(self, qtcloud_bin: Path) -> None:
        res = subprocess.run(
            [str(qtcloud_bin), "skills", "install"],
            text=True,
            capture_output=True,
            check=False,
        )
        assert res.returncode == 3
        assert "qtcloud-devops" in res.stderr
