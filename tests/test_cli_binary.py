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


def test_cli_version(qtcloud_bin: Path) -> None:
    res = subprocess.run(
        [str(qtcloud_bin), "--version"],
        text=True,
        capture_output=True,
        check=False,
    )
    assert res.returncode == 0, res.stderr
    assert res.stdout.strip().startswith("qtcloud ")


def test_cli_skills_list_exits_not_found(qtcloud_bin: Path) -> None:
    res = subprocess.run(
        [str(qtcloud_bin), "skills", "list"],
        text=True,
        capture_output=True,
        check=False,
    )
    assert res.returncode == 3
    assert "qtcloud-devops" in res.stderr


def test_cli_skills_install_exits_not_found(qtcloud_bin: Path) -> None:
    res = subprocess.run(
        [str(qtcloud_bin), "skills", "install"],
        text=True,
        capture_output=True,
        check=False,
    )
    assert res.returncode == 3
    assert "qtcloud-devops" in res.stderr
