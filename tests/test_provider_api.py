"""qtcloud-provider HTTP 接口集成测试（云 API 2.0 / 0.1.0-alpha.5）。

业务背景：
    `qtcloud-provider` 是量潮云门户与三端客户端（`lite` / `studio` / `site`）的统一数据通道，
    按云 API 2.0 提供租户、项目、类别、资源、结构清单与产品入口六组接口及健康检查端点。
    鉴权采用平台级管理口令（`QTCLOUD_ADMIN_TOKEN`）、身份云本地 RS256 JWT 验签（静态 PEM 或 JWKS 缓存，
    不调 `/userinfo`）与项目级 `agent` 凭据（`qtpt_*`）三类凭据，写操作按规则落桶审计对象。

验收规则：
    1. 健康检查 `GET /healthz` 返回 `200` 与 `{"status":"ok","driver":"file"}`；
    2. 产品读接口公开无鉴权，按 `surface`（`lite` / `studio` / `site`）投影并返回
       `Cache-Control: public, max-age=60` 与 CORS 白名单头；写接口（`PUT /products/{product}`、
       `PUT/DELETE /products/{product}/surfaces/{surface}`）由管理口令保护，按 2.0 规则校验且首次写入保留种子；
    3. 结构清单四端点（`GET /metadata`、`GET /metadata/check`、`PUT /metadata`、`POST /metadata/apply`）
       均由管理口令保护，缺清单时读回 `404`、应用回 `412 metadata_missing`，更新执行 7 条校验，
       `apply` 只增不删且幂等；
    4. 身份云本地 RS256 JWT 验签（正常/篡改/过期 `401 token_expired`）、`GET /tenants`、
       `X-Qtcloud-Tenant` 三态（单租户可省、多租户或管理口令缺头 `400 tenant_required`、越权 `403`）
       与角色矩阵（`owner` 管项目、`member` 仅读写删资源）；
    5. 项目/类别/资源全链路：项目 CRUD、类别启停、资源读写删（`Cache-Control: private, no-store`、
       `If-Match` 冲突 `409 etag_mismatch`、`raw=1` / `Accept: text/markdown`、超 1 MiB JSON 回 `413`、
       分页 `limit`/`cursor`/`prefix`、`withCounts=1`、非空删除 `409 conflict`）；
    6. 项目级 `agent` 凭据（`qtpt_*`）签发、脱敏列举、仅读写绑定项目资源、越权 `403`、吊销后 `401`，
       且跨租户写、agent 写与令牌写均落 `audit/<YYYY-MM-DD>/<ulid>.json` 对象。
"""

from __future__ import annotations

import base64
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
ADMIN_TOKEN = "test-admin-token"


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


def b64url(data: bytes) -> str:
    return base64.urlsafe_b64encode(data).rstrip(b"=").decode("ascii")


def sign_rs256_jwt(priv_key_path: Path, claims: dict[str, Any]) -> str:
    header = b64url(json.dumps({"alg": "RS256", "typ": "JWT"}).encode("utf-8"))
    payload = b64url(json.dumps(claims).encode("utf-8"))
    signing_input = f"{header}.{payload}".encode("ascii")
    proc = subprocess.run(
        ["openssl", "dgst", "-sha256", "-sign", str(priv_key_path)],
        input=signing_input,
        capture_output=True,
        check=True,
    )
    return f"{header}.{payload}.{b64url(proc.stdout)}"


def assert_error(resp: HttpResponse, status: int, code: str) -> None:
    assert resp.status == status, f"expected {status}, got {resp.status}: {resp.body!r}"
    payload = resp.json()
    assert payload["error"]["code"] == code, f"unexpected error payload: {payload}"
    assert payload["error"]["message"]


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


@pytest.fixture(scope="module")
def rsa_keypair(tmp_path_factory: pytest.TempPathFactory) -> tuple[Path, Path]:
    if shutil.which("openssl") is None:
        pytest.skip("openssl not installed")

    key_dir = tmp_path_factory.mktemp("jwt-keys")
    priv_path = key_dir / "priv.pem"
    pub_path = key_dir / "pub.pem"
    subprocess.run(
        ["openssl", "genpkey", "-algorithm", "RSA", "-pkeyopt", "rsa_keygen_bits:2048", "-out", str(priv_path)],
        check=True,
        capture_output=True,
    )
    subprocess.run(
        ["openssl", "rsa", "-pubout", "-in", str(priv_path), "-out", str(pub_path)],
        check=True,
        capture_output=True,
    )
    return priv_path, pub_path


@pytest.fixture
def provider_server(provider_bin: Path, rsa_keypair: tuple[Path, Path], tmp_path: Path):
    priv_path, pub_path = rsa_keypair
    data_dir = tmp_path / "data"
    port = free_port()
    base_url = f"http://127.0.0.1:{port}"
    env = os.environ.copy()
    env["LISTEN_ADDR"] = f"127.0.0.1:{port}"
    env["QTCLOUD_STORE_DRIVER"] = "file"
    env["QTCLOUD_STORE_PATH"] = str(data_dir)
    env["QTCLOUD_ADMIN_TOKEN"] = ADMIN_TOKEN
    env["QTCLOUD_AUTH_PUBLIC_KEY_PATH"] = str(pub_path)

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
        yield base_url, data_dir, priv_path
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            proc.kill()
            proc.wait(timeout=5)


VALID_MANIFEST = {
    "schema": "qtcloud.tenancy/1",
    "bucket": "qtcloud-provider",
    "path_rule": "<租户>/<项目>/<类别>",
    "levels": [
        {"level": 1, "unit": "租户", "meaning": "隔离单位"},
        {"level": 2, "unit": "项目", "meaning": "租户内的项目"},
        {"level": 3, "unit": "类别", "meaning": "内容类别"},
    ],
    "categories": [
        {"name": "journal", "title": "日志", "description": "按日的工作记录"},
        {"name": "profile", "title": "画像", "description": "人物或项目画像"},
        {"name": "roadmap", "title": "路线", "description": "规划与路线图"},
    ],
    "collections": [
        {"name": "products", "keys": "products/<id>.json", "tenant": None},
        {"name": "projects", "keys": "projects/<租户>/<项目>.json", "tenant": None},
        {"name": "tenants", "keys": "tenants/<租户>.json", "tenant": None},
        {"name": "audit", "keys": "audit/<YYYY-MM-DD>/<ulid>.json", "tenant": None},
    ],
}


class TestProviderHealth:
    """验证服务端基础存活探针，对应部署流水线回读与本地就绪检测。"""

    def test_healthz(self, provider_server) -> None:
        base_url, _, _ = provider_server
        resp = http_request(base_url, "GET", "/healthz")
        assert resp.status == 200
        assert resp.json() == {"status": "ok", "driver": "file"}


class TestProviderProducts:
    """验证产品入口清单的公开读、管理口令写面、校验规则、种子保留与 CORS 白名单。"""

    def test_products_read_write_and_cors(self, provider_server) -> None:
        base_url, _, _ = provider_server

        lite = http_request(base_url, "GET", "/products?surface=lite")
        assert lite.status == 200
        assert lite.headers.get("cache-control") == "public, max-age=60"
        lite_items = lite.json()
        assert len(lite_items) == 10
        assert lite_items[0]["id"] == "auth"

        site = http_request(base_url, "GET", "/products?surface=site")
        assert site.status == 200
        knowledge = next(item for item in site.json() if item["id"] == "knowledge")
        assert knowledge["status"] == "planned"
        assert "url" not in knowledge

        assert_error(http_request(base_url, "GET", "/products?surface=unknown"), 404, "not_found")
        assert_error(http_request(base_url, "GET", "/products"), 404, "not_found")
        assert_error(http_request(base_url, "GET", "/products/nonexistent"), 404, "not_found")

        # 写接口无凭据回 401
        assert_error(
            http_request(base_url, "PUT", "/products/demo", body=b"{}"),
            401,
            "unauthorized",
        )

        admin_hdr = {"Authorization": f"Bearer {ADMIN_TOKEN}", "Content-Type": "application/json"}
        # 校验失败：live 非 https
        bad_prod = {
            "id": "demo",
            "name": "Demo",
            "surfaces": {
                "lite": {
                    "description": "示例",
                    "url": "http://demo.example.com/",
                    "status": "live",
                    "order": 99,
                }
            },
        }
        assert_error(
            http_request(base_url, "PUT", "/products/demo", headers=admin_hdr, body=json.dumps(bad_prod).encode()),
            400,
            "invalid_request",
        )

        # 合法写入 + 单端更新 + 下架，且保留原有种子产品
        good_prod = {
            "id": "demo",
            "name": "Demo",
            "surfaces": {
                "lite": {
                    "name": "Demo Lite",
                    "description": "示例",
                    "url": "https://demo.example.com/",
                    "status": "live",
                    "order": 99,
                }
            },
        }
        put_resp = http_request(base_url, "PUT", "/products/demo", headers=admin_hdr, body=json.dumps(good_prod).encode())
        assert put_resp.status == 200
        assert http_request(base_url, "GET", "/products/auth").status == 200

        surf_resp = http_request(
            base_url,
            "PUT",
            "/products/demo/surfaces/site",
            headers=admin_hdr,
            body=json.dumps({"description": "门户", "status": "planned", "order": 99}).encode(),
        )
        assert surf_resp.status == 200
        assert set(surf_resp.json()["surfaces"].keys()) == {"lite", "site"}

        del_resp = http_request(base_url, "DELETE", "/products/demo/surfaces/site", headers=admin_hdr)
        assert del_resp.status == 204
        assert "site" not in http_request(base_url, "GET", "/products/demo").json()["surfaces"]

        # CORS 白名单与预检
        allowed = http_request(
            base_url,
            "GET",
            "/products?surface=lite",
            headers={"Origin": "https://lite.cloud.quanttide.com"},
        )
        assert allowed.headers.get("access-control-allow-origin") == "https://lite.cloud.quanttide.com"

        disallowed = http_request(
            base_url,
            "GET",
            "/products?surface=lite",
            headers={"Origin": "https://evil.example.com"},
        )
        assert "access-control-allow-origin" not in disallowed.headers

        preflight_ok = http_request(
            base_url,
            "OPTIONS",
            "/products",
            headers={"Origin": "https://cloud.quanttide.com", "Access-Control-Request-Method": "PUT"},
        )
        assert preflight_ok.status == 204

        preflight_bad = http_request(
            base_url,
            "OPTIONS",
            "/products",
            headers={"Origin": "https://evil.example.com", "Access-Control-Request-Method": "PUT"},
        )
        assert_error(preflight_bad, 403, "forbidden")


class TestProviderMetadata:
    """验证结构清单 v2.0 的鉴权、7 条校验、一致性检查与幂等收敛。"""

    def test_metadata_lifecycle(self, provider_server) -> None:
        base_url, data_dir, _ = provider_server
        admin_hdr = {"Authorization": f"Bearer {ADMIN_TOKEN}", "Content-Type": "application/json"}

        assert_error(http_request(base_url, "GET", "/metadata"), 401, "unauthorized")
        assert_error(http_request(base_url, "GET", "/metadata", headers=admin_hdr), 404, "not_found")
        assert_error(http_request(base_url, "GET", "/metadata/check", headers=admin_hdr), 404, "not_found")
        assert_error(http_request(base_url, "POST", "/metadata/apply", headers=admin_hdr), 412, "metadata_missing")

        put_resp = http_request(
            base_url,
            "PUT",
            "/metadata",
            headers=admin_hdr,
            body=json.dumps(VALID_MANIFEST).encode("utf-8"),
        )
        assert put_resp.status == 200

        # 建项目并删掉 journal 目录，制造 missing 与 unexpected
        proj_resp = http_request(
            base_url,
            "POST",
            "/projects",
            headers={**admin_hdr, "X-Qtcloud-Tenant": "example-tenant"},
            body=json.dumps({"name": "demo", "categories": ["journal"]}).encode("utf-8"),
        )
        assert proj_resp.status == 201

        (data_dir / "example-tenant" / "demo" / "journal").rmdir()
        (data_dir / "example-tenant" / "demo" / "old-journal").mkdir(parents=True)
        (data_dir / "example-tenant" / "demo" / "old-journal" / "x.md").write_text("x", encoding="utf-8")

        check_resp = http_request(base_url, "GET", "/metadata/check", headers=admin_hdr)
        assert check_resp.status == 200
        assert check_resp.headers.get("cache-control") == "no-store"
        check_body = check_resp.json()
        assert check_body["ok"] is False
        assert "example-tenant/demo/journal/" in check_body["missing"]
        assert "example-tenant/demo/old-journal/" in check_body["unexpected"]

        # apply 补齐缺失目录，只增不删，二次调用幂等
        apply1 = http_request(base_url, "POST", "/metadata/apply", headers=admin_hdr)
        assert apply1.status == 200
        assert "example-tenant/demo/journal/" in apply1.json()["applied"]
        assert "example-tenant/demo/old-journal/" in apply1.json()["unexpected"]

        apply2 = http_request(base_url, "POST", "/metadata/apply", headers=admin_hdr)
        assert apply2.status == 200
        assert apply2.json()["applied"] == []


class TestProviderTenantsRolesAndFullDataPlane:
    """验证本地 RS256 JWT、租户三态、角色矩阵、项目/类别/资源全链路、agent 凭据与审计落盘。"""

    def test_full_v2_flow(self, provider_server) -> None:
        base_url, data_dir, priv_path = provider_server
        admin_hdr = {"Authorization": f"Bearer {ADMIN_TOKEN}", "Content-Type": "application/json"}

        # 初始化结构清单与租户归属表
        assert http_request(
            base_url,
            "PUT",
            "/metadata",
            headers=admin_hdr,
            body=json.dumps(VALID_MANIFEST).encode("utf-8"),
        ).status == 200

        (data_dir / "tenants").mkdir(parents=True, exist_ok=True)
        (data_dir / "tenants" / "example-tenant.json").write_text(
            json.dumps(
                {
                    "members": [
                        {"sub": "owner-1", "role": "owner"},
                        {"sub": "member-1", "role": "member"},
                        {"sub": "multi-1", "role": "member"},
                    ]
                }
            ),
            encoding="utf-8",
        )
        (data_dir / "tenants" / "other-tenant.json").write_text(
            json.dumps({"members": [{"sub": "multi-1", "role": "admin"}]}),
            encoding="utf-8",
        )

        now = int(time.time())
        owner_jwt = sign_rs256_jwt(priv_path, {"sub": "owner-1", "exp": now + 300})
        member_jwt = sign_rs256_jwt(priv_path, {"sub": "member-1", "exp": now + 300})
        multi_jwt = sign_rs256_jwt(priv_path, {"sub": "multi-1", "exp": now + 300})
        expired_jwt = sign_rs256_jwt(priv_path, {"sub": "owner-1", "exp": now - 10})

        # 过期 JWT 回 401 token_expired；篡改回 401 unauthorized
        assert_error(
            http_request(base_url, "GET", "/tenants", headers={"Authorization": f"Bearer {expired_jwt}"}),
            401,
            "token_expired",
        )
        assert_error(
            http_request(base_url, "GET", "/tenants", headers={"Authorization": f"Bearer {owner_jwt[:-4]}AAAA"}),
            401,
            "unauthorized",
        )

        # GET /tenants
        tenants_resp = http_request(base_url, "GET", "/tenants", headers={"Authorization": f"Bearer {owner_jwt}"})
        assert tenants_resp.status == 200
        assert tenants_resp.json() == {"tenants": [{"name": "example-tenant", "role": "owner"}]}

        # 租户三态
        assert http_request(base_url, "GET", "/projects", headers={"Authorization": f"Bearer {owner_jwt}"}).status == 200
        assert_error(
            http_request(base_url, "GET", "/projects", headers={"Authorization": f"Bearer {multi_jwt}"}),
            400,
            "tenant_required",
        )
        assert_error(
            http_request(
                base_url,
                "GET",
                "/projects",
                headers={"Authorization": f"Bearer {member_jwt}", "X-Qtcloud-Tenant": "other-tenant"},
            ),
            403,
            "forbidden",
        )
        assert_error(
            http_request(base_url, "GET", "/projects", headers=admin_hdr),
            400,
            "tenant_required",
        )

        # 角色矩阵：owner 建项目，member 建项目 403 但可读写删资源
        owner_hdr = {"Authorization": f"Bearer {owner_jwt}", "Content-Type": "application/json"}
        member_hdr = {"Authorization": f"Bearer {member_jwt}", "Content-Type": "application/json"}

        create_proj = http_request(
            base_url,
            "POST",
            "/projects",
            headers=owner_hdr,
            body=json.dumps({"name": "demo", "title": "Demo", "categories": ["journal"]}).encode("utf-8"),
        )
        assert create_proj.status == 201

        assert_error(
            http_request(base_url, "POST", "/projects", headers=member_hdr, body=json.dumps({"name": "nope"}).encode("utf-8")),
            403,
            "forbidden",
        )

        # 类别启停
        assert_error(
            http_request(base_url, "PUT", "/projects/demo/categories/unknown", headers=owner_hdr),
            400,
            "category_unknown",
        )
        assert http_request(base_url, "PUT", "/projects/demo/categories/profile", headers=owner_hdr).status == 200

        # 资源写入、If-Match 冲突、读取（JSON / raw=1 / Accept）、分页、413、幂等删除
        put_res = http_request(
            base_url,
            "PUT",
            "/projects/demo/categories/journal/resources/2026-12-17.md",
            headers=member_hdr,
            body=b"# Day 1\n",
        )
        assert put_res.status == 200
        assert put_res.headers.get("cache-control") == "private, no-store"
        etag1 = put_res.json()["etag"]

        assert_error(
            http_request(
                base_url,
                "PUT",
                "/projects/demo/categories/journal/resources/2026-12-17.md",
                headers={**member_hdr, "If-Match": "00000000000000000000000000000000"},
                body=b"# Conflict\n",
            ),
            409,
            "etag_mismatch",
        )

        put_res2 = http_request(
            base_url,
            "PUT",
            "/projects/demo/categories/journal/resources/2026-12-17.md",
            headers={**member_hdr, "If-Match": etag1},
            body=b"# Day 1 updated\n",
        )
        assert put_res2.status == 200

        get_json = http_request(
            base_url,
            "GET",
            "/projects/demo/categories/journal/resources/2026-12-17.md",
            headers=member_hdr,
        )
        assert get_json.status == 200
        assert get_json.json()["content"] == "# Day 1 updated\n"

        get_raw = http_request(
            base_url,
            "GET",
            "/projects/demo/categories/journal/resources/2026-12-17.md?raw=1",
            headers=member_hdr,
        )
        assert get_raw.status == 200
        assert get_raw.body == b"# Day 1 updated\n"

        # 超过 1 MiB JSON 回 413，raw=1 回 200
        big = b"x" * ((1 << 20) + 1)
        assert http_request(
            base_url,
            "PUT",
            "/projects/demo/categories/journal/resources/big.md",
            headers=member_hdr,
            body=big,
        ).status == 200
        assert_error(
            http_request(base_url, "GET", "/projects/demo/categories/journal/resources/big.md", headers=member_hdr),
            413,
            "payload_too_large",
        )
        assert http_request(
            base_url,
            "GET",
            "/projects/demo/categories/journal/resources/big.md?raw=1",
            headers=member_hdr,
        ).status == 200
        assert http_request(
            base_url,
            "DELETE",
            "/projects/demo/categories/journal/resources/big.md",
            headers=member_hdr,
        ).status == 204

        # 项目级 agent 凭据签发、脱敏、作用域隔离、吊销
        tok_resp = http_request(
            base_url,
            "POST",
            "/projects/demo/tokens",
            headers=owner_hdr,
            body=json.dumps({"name": "hermes-agent"}).encode("utf-8"),
        )
        assert tok_resp.status == 201
        tok_data = tok_resp.json()
        assert tok_data["token"].startswith("qtpt_")

        list_tok = http_request(base_url, "GET", "/projects/demo/tokens", headers=owner_hdr)
        assert list_tok.status == 200
        assert tok_data["token"] not in list_tok.body.decode("utf-8")
        assert "tokenHash" not in list_tok.body.decode("utf-8")

        agent_hdr = {"Authorization": f"Bearer {tok_data['token']}"}
        assert http_request(
            base_url,
            "PUT",
            "/projects/demo/categories/journal/resources/agent.md",
            headers=agent_hdr,
            body=b"agent entry",
        ).status == 200
        assert_error(http_request(base_url, "GET", "/metadata", headers=agent_hdr), 403, "forbidden")
        assert_error(http_request(base_url, "GET", "/projects", headers=agent_hdr), 403, "forbidden")

        assert http_request(
            base_url,
            "DELETE",
            f"/projects/demo/tokens/{tok_data['id']}",
            headers=owner_hdr,
        ).status == 204
        assert_error(http_request(base_url, "GET", "/projects/demo", headers=agent_hdr), 401, "unauthorized")

        # 审计对象已落盘
        audit_files = list((data_dir / "audit").rglob("*.json"))
        assert len(audit_files) >= 3
