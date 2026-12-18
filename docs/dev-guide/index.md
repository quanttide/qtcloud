# 开发者指南

## 仓库结构

```
src/cli/       – 命令行李生（发布、流水线相关命令）
src/lite/      – 微信小程序（Taro 4 + React + TypeScript），产物进微信开发者工具
src/provider/  – Go 服务端（标准库 net/http）：健康检查与应用入口清单读写
src/site/      – 展示站（React + Vite）
src/studio/    – 观测面（Flutter Web）
manifests/     – 部署相关配置
docs/          – 文档站（本页所在）
```

## 部署流水线

六个 scope（site / lite / studio / provider / cli / docs）各有自己的部署工作流，以 `.github/workflows/` 下的文件为准：

| 端位 | 工作流 | 触发 |
|:-----|:-----|:-----|
| `site` | `deploy-site.yml` | `site/**` tag |
| `lite` | `deploy-lite.yml` | `lite/v*`、`v*.*.*` tag，另可 `workflow_dispatch` 手工填版本号 |
| `studio` | `deploy-studio.yml` | `studio/**` tag |
| `provider` | `deploy-provider.yml` | `provider/**` tag |
| `cli` | `release-cli.yml` | `cli/*` tag |
| `docs` | `deploy-docs.yml` | `docs/**` tag |

新增端位或新增工作流时，这张表与 `.github/workflows/` 一起改。仓内曾有一份 `.quanttide/devops/contract.yaml` 做 scope 注册，2026-12-17 判为过时删除——它记的 `ci_workflow` 只是上面这层映射，与真实工作流重复。

## 当前状态

- provider 提供 `/healthz`、应用入口清单读写（`GET /apps*`，旧 `/products*` 兼容到 v0.2.0）与结构清单读写（`/metadata*`）：`LISTEN_ADDR` 注入监听地址，持久层 `file` / `oss` 双驱动（`QTCLOUD_STORE_*`）；项目相关接口保留兼容但已标弃用，v0.2.0 下线
- lite 是小程序：`npm run build:weapp` 出 `dist/`，`project.config.json` 的 AppID 还是占位值，上架前要换成真实 AppID 并重跑构建
- 展示站与观测面已接入各自域名

## 本地跑

```bash
# 服务端
cd src/provider && go run ./cmd/server

# 展示站
cd src/site && npm ci && npm run dev

# 小程序
cd src/lite && npm ci && npm run dev:weapp
```

## 边界

数据层（日志、档案、知识库）在 `quanttide-tech` 的 `data/`，本仓只放代码与部署配置。业务接口按需立项：先有调用方，再进代码。
