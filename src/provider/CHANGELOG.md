# CHANGELOG

## [Unreleased]

## [0.1.0-alpha.2] - 2026-12-17

### Added

- 产品入口清单读写：`GET /products?surface={端}` 按端投影出三端要渲染的数组（按 `order, id` 升序，`name` 缺省回退产品名），`GET /products/{产品}` 读单条，`PUT /products/{产品}` 建改产品，`PUT /products/{产品}/surfaces/{端}` 上架单端；路径不带版本前缀
- 写接口鉴权 `QTCLOUD_ADMIN_TOKEN`：Bearer 口令缺失或不匹配回 401，服务端没配口令时同样一律 401
- 写入校验：`id` 与路径一致、端在三端内、`status` 在 `live` / `planned` 内、`live` 必须给 https `url`、`order` 必填，不通过回 400 且不落库
- 种子回退 `internal/handler/seed/products.json`：当前三处硬编码清单（lite `features`、studio `entries`、site `clouds`）合并成产品记录，store 一条没有时读接口回退种子；首次写入前先把种子落进 store，避免只上架一个产品就把种子顶掉
- 读接口回 `Cache-Control: public, max-age=60` 与 CORS 白名单头（门户与两端客户端三个来源），并处理 `OPTIONS` 预检
- handler 与 store 两侧测试（`products_test.go`、`store_test.go` 补 `ErrNotFound` 用例）

### Changed

- `store` 新增 `ErrNotFound`：缺键报哨兵错误，驱动失联等其余错误照常上报；`oss` 驱动的 `NoSuchKey` 按此翻译，桶名配错不会被当成“还没写过”
- `buildRouter` 接收持久层实例：`store.New` 建好的实例原先建完即关，没有任何路由能用它
- `src/provider/README.md` 同步：接口表补 products 四条、环境变量补 `QTCLOUD_ADMIN_TOKEN`

## [0.1.0-alpha.1] - 2026-12-14

### Added

- 服务骨架：Go 标准库 + `/healthz`，环境变量配置（`LISTEN_ADDR`），Dockerfile 多阶段构建
- 持久层 `internal/store`：`file`（本地 JSON 目录）与 `oss`（阿里云对象存储）双驱动同接口——`List` / `Get` / `Create` / `Update` / `Put` / `Delete`，键映射为 `<集合>/<id>.json`
- 存储配置走环境变量：`QTCLOUD_STORE_DRIVER`、`QTCLOUD_STORE_PATH`、`QTCLOUD_OSS_ENDPOINT`、`QTCLOUD_OSS_ACCESS_KEY_ID`、`QTCLOUD_OSS_ACCESS_KEY_SECRET`；开发默认 `file` 驱动落 `data/`
- `oss` 驱动缺桶名或缺凭据在启动时报错，不等到第一次读写；`oss` 驱动不给默认桶名
- `/healthz` 回带当前存储驱动（`{"status":"ok","driver":"file|oss"}`），部署后不必翻日志确认环境变量是否生效
