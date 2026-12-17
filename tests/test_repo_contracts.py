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


def test_pyproject_configuration() -> None:
    data = tomllib.loads((REPO_ROOT / "pyproject.toml").read_text(encoding="utf-8"))
    assert data["project"]["name"] == "qtcloud"
    assert data["tool"]["pytest"]["ini_options"]["testpaths"] == ["tests"]


def test_seed_products_invariants() -> None:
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


def test_workflows_cover_all_six_scopes() -> None:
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


def test_cli_exit_codes_frozen() -> None:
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
