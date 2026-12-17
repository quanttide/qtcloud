"""qtcloud-provider HTTP 接口集成测试。

业务背景：
    `qtcloud-provider` 是量潮云门户与三端客户端（`lite` / `studio` / `site`）的统一数据通道，
    对外提供产品入口清单与桶内结构清单的只读 HTTP 接口。出于安全边界设计，上一版依赖共享管理员口令
    （`QTCLOUD_ADMIN_TOKEN`）的写接口（`PUT /products/{product}`、`PUT /metadata`、
    `POST /metadata/apply`）已全部移除，数据与结构清单改由人工写入存储桶；同时读接口需面向浏览器三端
    提供严格的 CORS 白名单控制与缓存策略。

验收规则：
    1. 健康检查 `GET /healthz` 返回 `200` 与 `{"status":"ok","driver":"file"}`，作为服务就绪与
       部署回读探针；
    2. 产品读接口 `GET /products?surface={端}` 仅接受 `lite` / `studio` / `site`，返回按 `order` 升序
       投影的扁平数组及 `Cache-Control: public, max-age=60`，规划中（`planned`）条目不输出 `url`；
       `GET /products/{product}` 返回单条完整记录，非法端、缺参或不存在产品返回 `404`；
    3. 已删除的写接口必须保持关闭：`PUT /products/{product}` 与 `PUT /metadata` 返回 `405`，
       `POST /metadata/apply` 返回 `404`；
    4. CORS 仅对白名单来源（`cloud` / `lite.cloud` / `studio.cloud`）回写
       `Access-Control-Allow-Origin`，非白名单来源不回写该头，且 `OPTIONS` 预检对白名单返回 `204`、
       非白名单返回 `403`；
    5. 结构清单接口 `GET /metadata` 与 `GET /metadata/check` 在缺少 `metadata.json` 时返回 `404`；
       写入合法清单后，`GET /metadata` 原样返回清单，`GET /metadata/check` 返回
       `Cache-Control: no-store` 并准确报告 `ok`、`missing`、`unexpected` 与 `checked` 计数
       （含平台级集合前缀与漂移目录检测）。
"""

from __future__ import annotations

import json
import os
import shutil
import socket
import subprocess
import time
import urllib.error
import urllib.request
from dataclasses import dataclass
from pathlib import Path
from typing import Any

import pytest

REPO_ROOT = Path(__file__).resolve().parent.parent
PROVIDER_DIR = REPO_ROOT / "src" / "provider"


@dataclass
class HttpResponse:
    status: int
    headers: dict[str, str]
    body: bytes

    def json(self) -> Any:
        return json.loads(self.body.decode("utf-8"))


def http_request(
    base_url: str,
    method: str,
    path: str,
    *,
    headers: dict[str, str] | None = None,
    body: bytes | None = None,
) -> HttpResponse:
    req = urllib.request.Request(
        f"{base_url}{path}",
        data=body,
        headers=headers or {},
        method=method,
    )
    try:
        with urllib.request.urlopen(req, timeout=5) as resp:
            return HttpResponse(
                status=resp.status,
                headers={k.lower(): v for k, v in resp.headers.items()},
                body=resp.read(),
            )
    except urllib.error.HTTPError as err:
        return HttpResponse(
            status=err.code,
            headers={k.lower(): v for k, v in err.headers.items()},
            body=err.read(),
        )


def free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.bind(("127.0.0.1", 0))
        return int(sock.getsockname()[1])


@pytest.fixture(scope="module")
def provider_bin(tmp_path_factory: pytest.TempPathFactory) -> Path:
    if shutil.which("go") is None:
        pytest.skip("go not installed")

    out = tmp_path_factory.mktemp("provider-bin") / "qtcloud-provider"
    res = subprocess.run(
        ["go", "build", "-o", str(out), "./cmd/server"],
        cwd=PROVIDER_DIR,
        text=True,
        capture_output=True,
        check=False,
    )
    assert res.returncode == 0, f"go build failed:\n{res.stderr}"
    return out


@pytest.fixture
def provider_server(provider_bin: Path, tmp_path: Path):
    data_dir = tmp_path / "data"
    port = free_port()
    base_url = f"http://127.0.0.1:{port}"
    env = os.environ.copy()
    env["LISTEN_ADDR"] = f"127.0.0.1:{port}"
    env["QTCLOUD_STORE_DRIVER"] = "file"
    env["QTCLOUD_STORE_PATH"] = str(data_dir)

    proc = subprocess.Popen(
        [str(provider_bin)],
        cwd=PROVIDER_DIR,
        env=env,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
    )
    try:
        deadline = time.monotonic() + 10.0
        while time.monotonic() < deadline:
            if proc.poll() is not None:
                stdout, stderr = proc.communicate()
                raise RuntimeError(
                    f"provider exited early ({proc.returncode}):\n{stdout}\n{stderr}"
                )
            try:
                resp = http_request(base_url, "GET", "/healthz")
                if resp.status == 200:
                    break
            except OSError:
                time.sleep(0.05)
        else:
            raise TimeoutError("provider did not become ready in time")
        yield base_url, data_dir
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            proc.kill()
            proc.wait(timeout=5)


class TestProviderHealth:
    """验证服务端基础存活探针，对应部署流水线回读与本地就绪检测。"""

    def test_healthz(self, provider_server) -> None:
        base_url, _ = provider_server
        resp = http_request(base_url, "GET", "/healthz")
        assert resp.status == 200
        assert resp.json() == {"status": "ok", "driver": "file"}


class TestProviderProducts:
    """验证产品入口清单的只读投影、缓存头、错误码、已删写接口关闭状态以及浏览器 CORS 白名单策略。"""

    def test_products_surfaces_and_get(self, provider_server) -> None:
        base_url, _ = provider_server

        lite = http_request(base_url, "GET", "/products?surface=lite")
        assert lite.status == 200
        assert lite.headers.get("cache-control") == "public, max-age=60"
        lite_items = lite.json()
        assert len(lite_items) == 10
        assert lite_items[0]["id"] == "auth"
        assert lite_items[0]["name"] == "身份云 Lite"

        studio = http_request(base_url, "GET", "/products?surface=studio")
        assert studio.status == 200
        studio_items = studio.json()
        assert len(studio_items) == 1
        assert studio_items[0]["id"] == "auth"

        site = http_request(base_url, "GET", "/products?surface=site")
        assert site.status == 200
        site_items = site.json()
        assert len(site_items) == 11
        knowledge = next(item for item in site_items if item["id"] == "knowledge")
        assert knowledge["status"] == "planned"
        assert "url" not in knowledge

        assert http_request(base_url, "GET", "/products?surface=unknown").status == 404
        assert http_request(base_url, "GET", "/products").status == 404

        auth = http_request(base_url, "GET", "/products/auth")
        assert auth.status == 200
        auth_body = auth.json()
        assert auth_body["id"] == "auth"
        assert len(auth_body["surfaces"]) == 2

        assert http_request(base_url, "GET", "/products/nonexistent").status == 404

    def test_removed_write_endpoints_return_405_or_404(self, provider_server) -> None:
        base_url, _ = provider_server
        assert http_request(base_url, "PUT", "/products/demo", body=b"{}").status == 405
        assert http_request(base_url, "PUT", "/metadata", body=b"{}").status == 405
        assert http_request(base_url, "POST", "/metadata/apply", body=b"{}").status == 404

    def test_products_cors(self, provider_server) -> None:
        base_url, _ = provider_server

        allowed = http_request(
            base_url,
            "GET",
            "/products?surface=lite",
            headers={"Origin": "https://lite.cloud.quanttide.com"},
        )
        assert allowed.status == 200
        assert (
            allowed.headers.get("access-control-allow-origin")
            == "https://lite.cloud.quanttide.com"
        )

        disallowed = http_request(
            base_url,
            "GET",
            "/products?surface=lite",
            headers={"Origin": "https://evil.example.com"},
        )
        assert disallowed.status == 200
        assert "access-control-allow-origin" not in disallowed.headers

        preflight_ok = http_request(
            base_url,
            "OPTIONS",
            "/products",
            headers={
                "Origin": "https://cloud.quanttide.com",
                "Access-Control-Request-Method": "GET",
            },
        )
        assert preflight_ok.status == 204

        preflight_bad = http_request(
            base_url,
            "OPTIONS",
            "/products",
            headers={
                "Origin": "https://evil.example.com",
                "Access-Control-Request-Method": "GET",
            },
        )
        assert preflight_bad.status == 403


class TestProviderMetadata:
    """验证桶内结构清单的只读读取与实时一致性比对（含缺失、一致与多余前缀漂移场景）。"""

    def test_metadata_read_and_check(self, provider_server) -> None:
        base_url, data_dir = provider_server

        assert http_request(base_url, "GET", "/metadata").status == 404
        assert http_request(base_url, "GET", "/metadata/check").status == 404

        manifest = {
            "schema": "qtcloud.tenancy/1",
            "bucket": "qtcloud-provider",
            "path_rule": "<租户>/<项目>/<类别>/<文件名>",
            "levels": [
                {"level": 1, "unit": "租户", "meaning": "一级目录"},
                {"level": 2, "unit": "项目", "meaning": "二级目录"},
                {"level": 3, "unit": "类别", "meaning": "三级目录"},
            ],
            "collections": [
                {"name": "products", "keys": "products/<产品id>.json", "tenant": None}
            ],
            "contents": {
                "quanttide-founder": {
                    "hermes": {"journal": {"logs": "日志"}},
                },
                "quanttide-tech": {},
            },
        }
        (data_dir / "metadata.json").write_text(
            json.dumps(manifest, ensure_ascii=False, indent=2),
            encoding="utf-8",
        )
        for rel_dir in (
            "quanttide-founder/hermes/journal",
            "quanttide-tech",
            "products",
        ):
            (data_dir / rel_dir).mkdir(parents=True, exist_ok=True)

        read_resp = http_request(base_url, "GET", "/metadata")
        assert read_resp.status == 200
        assert read_resp.json()["schema"] == "qtcloud.tenancy/1"

        check_ok = http_request(base_url, "GET", "/metadata/check")
        assert check_ok.status == 200
        assert check_ok.headers.get("cache-control") == "no-store"
        assert check_ok.json() == {
            "ok": True,
            "missing": [],
            "unexpected": [],
            "checked": 5,
        }

        (data_dir / "quanttide-founder" / "hermes" / "extra").mkdir(parents=True)
        check_drift = http_request(base_url, "GET", "/metadata/check")
        assert check_drift.status == 200
        drift_body = check_drift.json()
        assert drift_body["ok"] is False
        assert drift_body["unexpected"] == ["quanttide-founder/hermes/extra/"]
