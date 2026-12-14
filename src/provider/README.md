# qtcloud-provider

量潮云门户的服务端骨架：为 Studio / Site 预留统一数据通道。当前提供健康检查与持久层，门户数据落持久层（本地目录或对象存储）而非二进制，接口按需立项后在此挂载。

## 运行

```bash
# 开发：file 驱动，数据落 data/
LISTEN_ADDR=:8080 go run ./cmd/server

# 生产：oss 驱动，数据落桶
LISTEN_ADDR=:8080 \
QTCLOUD_STORE_DRIVER=oss \
QTCLOUD_STORE_PATH=<桶名> \
QTCLOUD_OSS_ENDPOINT=oss-cn-hangzhou.aliyuncs.com \
QTCLOUD_OSS_ACCESS_KEY_ID=... \
QTCLOUD_OSS_ACCESS_KEY_SECRET=... \
go run ./cmd/server
```

## 配置

| 环境变量 | 默认 | 说明 |
|:---------|:-----|:-----|
| `LISTEN_ADDR` | `:8080` | 监听地址 |
| `QTCLOUD_STORE_DRIVER` | `file` | 持久层驱动：`file` 或 `oss` |
| `QTCLOUD_STORE_PATH` | `data`（file）/ 必填（oss） | file 驱动是本地目录，oss 驱动是桶名 |
| `QTCLOUD_OSS_ENDPOINT` | `oss-cn-hangzhou.aliyuncs.com` | oss 驱动端点 |
| `QTCLOUD_OSS_ACCESS_KEY_ID` / `QTCLOUD_OSS_ACCESS_KEY_SECRET` | 无 | oss 驱动凭据，缺了启动即报错 |

## 接口

| 方法 | 路径 | 说明 |
|:-----|:-----|:-----|
| GET | `/healthz` | 健康检查，回带当前存储驱动：`{"status":"ok","driver":"file"}` |

## 存储

`internal/store` 给两种驱动同一套接口，键映射为 `<集合>/<id>.json`：

- `file`：本地目录，一个集合一个 JSON 文件，内容形如 `{"records":{...}}`
- `oss`：对象存储，一条记录一个对象，对象体就是该记录本身

对象存储会失联，「读不到」与「读到空」在接口层分开表达，不用空数组冒充零条记录。

技术栈：Go 标准库 + `net/http`，配置经环境变量注入，唯一第三方依赖是阿里云 OSS SDK（仅 oss 驱动用到）。
