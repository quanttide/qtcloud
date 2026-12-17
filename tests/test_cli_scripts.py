"""CLI 发布前置校验脚本测试。

业务背景：
    `src/cli/scripts/validate-version.sh` 与 `src/cli/scripts/validate-changelog.sh` 是
    `.github/workflows/release-cli.yml` 发布流水线 `check` 作业的前置门禁。推送 `cli/v*` tag 时，
    流水线在构建多平台二进制与发布 crates.io 之前，先校验 tag 版本与 `Cargo.toml`（及可选
    `pyproject.toml`）一致，并确认 `CHANGELOG.md` 中存在对应版本条目，防止错标版本或漏写变更记录
    进入发布阶段。

验收规则：
    1. `validate-version.sh` 同时接受带 scope 前缀（`cli/v0.1.0-alpha.1`）与无前缀（`v0.2.0`）
       的 tag，成功时退出码为 `0` 并在 `stdout` 输出去掉 `v` 前缀的纯版本号；
    2. tag 与 `Cargo.toml` 版本不一致、缺少 `Cargo.toml`、或传入可选 `pyproject.toml` 且版本不一致
       时，脚本必须以非零码退出并在 `stderr` 输出明确错误；
    3. 缺少参数时两个脚本均以非零码退出并在 `stderr` 输出 `usage:`；
    4. `validate-changelog.sh` 在 `CHANGELOG.md` 存在且包含 `## [<version>]` 条目时退出码为 `0`；
       缺文件或缺少对应版本条目时以非零码退出并输出对应错误。
"""

from __future__ import annotations

import subprocess
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent
SCRIPTS_DIR = REPO_ROOT / "src" / "cli" / "scripts"
VALIDATE_VERSION = SCRIPTS_DIR / "validate-version.sh"
VALIDATE_CHANGELOG = SCRIPTS_DIR / "validate-changelog.sh"


def run_script(script: Path, *args: str, cwd: Path) -> subprocess.CompletedProcess[str]:
    return subprocess.run(
        ["bash", str(script), *args],
        cwd=cwd,
        text=True,
        capture_output=True,
        check=False,
    )


class TestValidateVersion:
    """验证 `validate-version.sh` 的版本提取、多文件一致性校验与异常拦截规则。"""

    def test_validate_version_matches_cargo_toml(self, tmp_path: Path) -> None:
        (tmp_path / "Cargo.toml").write_text(
            '[package]\nname = "qtcloud-cli"\nversion = "0.1.0-alpha.1"\n',
            encoding="utf-8",
        )

        res = run_script(VALIDATE_VERSION, "cli/v0.1.0-alpha.1", cwd=tmp_path)
        assert res.returncode == 0, res.stderr
        assert res.stdout.strip() == "0.1.0-alpha.1"

    def test_validate_version_accepts_unscoped_tag(self, tmp_path: Path) -> None:
        (tmp_path / "Cargo.toml").write_text(
            '[package]\nname = "qtcloud-cli"\nversion = "0.2.0"\n',
            encoding="utf-8",
        )

        res = run_script(VALIDATE_VERSION, "v0.2.0", cwd=tmp_path)
        assert res.returncode == 0, res.stderr
        assert res.stdout.strip() == "0.2.0"

    def test_validate_version_rejects_mismatch(self, tmp_path: Path) -> None:
        (tmp_path / "Cargo.toml").write_text(
            '[package]\nname = "qtcloud-cli"\nversion = "0.1.0-alpha.1"\n',
            encoding="utf-8",
        )

        res = run_script(VALIDATE_VERSION, "cli/v0.2.0", cwd=tmp_path)
        assert res.returncode != 0
        assert "version mismatch" in res.stderr

    def test_validate_version_rejects_missing_cargo_toml(self, tmp_path: Path) -> None:
        res = run_script(VALIDATE_VERSION, "cli/v0.1.0", cwd=tmp_path)
        assert res.returncode != 0
        assert "Cargo.toml" in res.stderr

    def test_validate_version_checks_optional_pyproject(self, tmp_path: Path) -> None:
        (tmp_path / "Cargo.toml").write_text(
            '[package]\nname = "qtcloud-cli"\nversion = "0.1.0"\n',
            encoding="utf-8",
        )
        (tmp_path / "pyproject.toml").write_text(
            '[project]\nname = "qtcloud"\nversion = "0.1.0"\n',
            encoding="utf-8",
        )

        ok = run_script(VALIDATE_VERSION, "cli/v0.1.0", cwd=tmp_path)
        assert ok.returncode == 0, ok.stderr

        (tmp_path / "pyproject.toml").write_text(
            '[project]\nname = "qtcloud"\nversion = "0.0.9"\n',
            encoding="utf-8",
        )
        bad = run_script(VALIDATE_VERSION, "cli/v0.1.0", cwd=tmp_path)
        assert bad.returncode != 0
        assert "pyproject=" in bad.stderr

    def test_validate_version_requires_argument(self, tmp_path: Path) -> None:
        res = run_script(VALIDATE_VERSION, cwd=tmp_path)
        assert res.returncode != 0
        assert "usage:" in res.stderr


class TestValidateChangelog:
    """验证 `validate-changelog.sh` 对 `CHANGELOG.md` 存在性与版本标题条目的门禁规则。"""

    def test_validate_changelog_finds_version_entry(self, tmp_path: Path) -> None:
        (tmp_path / "CHANGELOG.md").write_text(
            "# Changelog\n\n## [Unreleased]\n\n## [0.1.0-alpha.1] - 2026-10-30\n\n- init\n",
            encoding="utf-8",
        )

        res = run_script(VALIDATE_CHANGELOG, "0.1.0-alpha.1", cwd=tmp_path)
        assert res.returncode == 0, res.stderr

    def test_validate_changelog_rejects_missing_version(self, tmp_path: Path) -> None:
        (tmp_path / "CHANGELOG.md").write_text(
            "# Changelog\n\n## [0.1.0-alpha.1] - 2026-10-30\n\n- init\n",
            encoding="utf-8",
        )

        res = run_script(VALIDATE_CHANGELOG, "0.2.0", cwd=tmp_path)
        assert res.returncode != 0
        assert "missing entry" in res.stderr

    def test_validate_changelog_rejects_missing_file(self, tmp_path: Path) -> None:
        res = run_script(VALIDATE_CHANGELOG, "0.1.0", cwd=tmp_path)
        assert res.returncode != 0
        assert "CHANGELOG.md not found" in res.stderr

    def test_validate_changelog_requires_argument(self, tmp_path: Path) -> None:
        res = run_script(VALIDATE_CHANGELOG, cwd=tmp_path)
        assert res.returncode != 0
        assert "usage:" in res.stderr
