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


def test_validate_version_matches_cargo_toml(tmp_path: Path) -> None:
    (tmp_path / "Cargo.toml").write_text(
        '[package]\nname = "qtcloud-cli"\nversion = "0.1.0-alpha.1"\n',
        encoding="utf-8",
    )

    res = run_script(VALIDATE_VERSION, "cli/v0.1.0-alpha.1", cwd=tmp_path)
    assert res.returncode == 0, res.stderr
    assert res.stdout.strip() == "0.1.0-alpha.1"


def test_validate_version_accepts_unscoped_tag(tmp_path: Path) -> None:
    (tmp_path / "Cargo.toml").write_text(
        '[package]\nname = "qtcloud-cli"\nversion = "0.2.0"\n',
        encoding="utf-8",
    )

    res = run_script(VALIDATE_VERSION, "v0.2.0", cwd=tmp_path)
    assert res.returncode == 0, res.stderr
    assert res.stdout.strip() == "0.2.0"


def test_validate_version_rejects_mismatch(tmp_path: Path) -> None:
    (tmp_path / "Cargo.toml").write_text(
        '[package]\nname = "qtcloud-cli"\nversion = "0.1.0-alpha.1"\n',
        encoding="utf-8",
    )

    res = run_script(VALIDATE_VERSION, "cli/v0.2.0", cwd=tmp_path)
    assert res.returncode != 0
    assert "version mismatch" in res.stderr


def test_validate_version_rejects_missing_cargo_toml(tmp_path: Path) -> None:
    res = run_script(VALIDATE_VERSION, "cli/v0.1.0", cwd=tmp_path)
    assert res.returncode != 0
    assert "Cargo.toml" in res.stderr


def test_validate_version_checks_optional_pyproject(tmp_path: Path) -> None:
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


def test_validate_version_requires_argument(tmp_path: Path) -> None:
    res = run_script(VALIDATE_VERSION, cwd=tmp_path)
    assert res.returncode != 0
    assert "usage:" in res.stderr


def test_validate_changelog_finds_version_entry(tmp_path: Path) -> None:
    (tmp_path / "CHANGELOG.md").write_text(
        "# Changelog\n\n## [Unreleased]\n\n## [0.1.0-alpha.1] - 2026-10-30\n\n- init\n",
        encoding="utf-8",
    )

    res = run_script(VALIDATE_CHANGELOG, "0.1.0-alpha.1", cwd=tmp_path)
    assert res.returncode == 0, res.stderr


def test_validate_changelog_rejects_missing_version(tmp_path: Path) -> None:
    (tmp_path / "CHANGELOG.md").write_text(
        "# Changelog\n\n## [0.1.0-alpha.1] - 2026-10-30\n\n- init\n",
        encoding="utf-8",
    )

    res = run_script(VALIDATE_CHANGELOG, "0.2.0", cwd=tmp_path)
    assert res.returncode != 0
    assert "missing entry" in res.stderr


def test_validate_changelog_rejects_missing_file(tmp_path: Path) -> None:
    res = run_script(VALIDATE_CHANGELOG, "0.1.0", cwd=tmp_path)
    assert res.returncode != 0
    assert "CHANGELOG.md not found" in res.stderr


def test_validate_changelog_requires_argument(tmp_path: Path) -> None:
    res = run_script(VALIDATE_CHANGELOG, cwd=tmp_path)
    assert res.returncode != 0
    assert "usage:" in res.stderr
