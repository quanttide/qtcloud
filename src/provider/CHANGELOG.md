# CHANGELOG

## [0.1.0-alpha.1] - 2026-12-14

### Added

- 服务骨架：Go 标准库 + `/healthz`，环境变量配置（`LISTEN_ADDR`），Dockerfile 多阶段构建
- 持久层 `internal/store`：`file`（本地 JSON 目录）与 `oss`（阿里云对象存储）双驱动同接口——`List` / `Get` / `Create` / `Update` / `Put` / `Delete`，键映射为 `<集合>/<id>.json`
- 存储配置走环境变量：`QTCLOUD_STORE_DRIVER`、`QTCLOUD_STORE_PATH`、`QTCLOUD_OSS_ENDPOINT`、`QTCLOUD_OSS_ACCESS_KEY_ID`、`QTCLOUD_OSS_ACCESS_KEY_SECRET`；开发默认 `file` 驱动落 `data/`
- `oss` 驱动缺桶名或缺凭据在启动时报错，不等到第一次读写；`oss` 驱动不给默认桶名
- `/healthz` 回带当前存储驱动（`{"status":"ok","driver":"file|oss"}`），部署后不必翻日志确认环境变量是否生效
