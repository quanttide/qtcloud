# 开发者指南

## 仓库结构

```
src/cli/       – 命令行李生（发布、流水线相关命令）
src/lite/      – 微信小程序（Taro 4 + React + TypeScript），产物进微信开发者工具
src/provider/  – Go 服务端骨架（标准库 net/http，仅 /healthz）
src/site/      – 展示站（React + Vite）
src/studio/    – 观测面（Flutter Web）
manifests/     – 部署相关配置
docs/          – 文档站（本页所在）
```

## 当前状态

- provider 只有 `/healthz`：`LISTEN_ADDR` 注入监听地址，无持久层、无业务表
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
