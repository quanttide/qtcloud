# lite

量潮云的微信小程序与 H5 客户端，基于 Taro 4、React 与 TypeScript，构建产物输出到 `dist/`，由微信开发者工具导入运行。底部标签栏分为产品、项目、我的三个页面：

- 产品：从 Provider 的 `GET /products?surface=lite` 读取产品入口，以带产品标识的卡片展示；
- 项目：使用身份云登录态访问 Provider，在项目标签内浏览工作空间、项目、类别与资源，资源正文默认渲染 Markdown；
- 我的：接入身份云 Lite，支持密码登录、验证码登录、手机号注册与账号信息。

页面描述见 [Lite 页面参考](../../docs/api-references/lite.md)，接口约定与代码模块见 [Lite 接口参考](../../docs/dev-guide/lite.md)。

## 代码结构

```text
src/
├── config/api.ts               # Provider 与身份云基址（TARO_APP_API_BASE / TARO_APP_AUTH_BASE）
├── config/links.ts             # 身份云 Lite 网页地址
├── models/                     # 产品、项目与账号类型
├── services/                   # 产品、项目、身份云接口与错误解析
├── utils/                      # Markdown 解析、外部入口打开与格式化
├── components/                 # 产品卡片、产品标识与 Markdown 渲染
├── assets/tabbar/              # 三标签栏图标
└── pages/                      # 产品、项目（含详情与资源）、我的
```

## 本地开发

```bash
# 先启动 Provider（本地 file 驱动）
cd src/provider && LISTEN_ADDR=:8080 QTCLOUD_ADMIN_TOKEN=dev-admin-token go run ./cmd/server

# 身份云本地服务（默认 :8080，与 Provider 冲突时改用 :8081）
cd <qtcloud-auth>/src/provider && LISTEN_ADDR=:8081 go run ./cmd/server

cd src/lite && npm ci
npm run dev:weapp    # 监听构建
npm run build:weapp  # 构建产物到 dist/
npm run build:h5     # 构建 H5 产物到 dist-h5/
```

开发环境 `.env.development` 写入 `TARO_APP_API_BASE=http://127.0.0.1:8080` 与 `TARO_APP_AUTH_BASE=http://127.0.0.1:8081`；生产环境写入 `.env.production`，`TARO_APP_API_BASE` 指向 Provider 的 FC HTTP 触发器地址（`terraform output fc_http_url`），`TARO_APP_AUTH_BASE` 为 `https://api.quanttide.com/qtcloud-auth`。微信公众平台需把 Provider 与身份云域名加入 `request` 合法域名。

## 上架准备

1. 在微信公众平台注册小程序并取得 AppID，替换 `project.config.json` 中的 `appid`，当前占位值为 `touristappid`，替换后需重新执行构建。
2. 用微信开发者工具导入本目录，工具按 `project.config.json` 的 `miniprogramRoot` 指向 `dist/` 预览与调试。
3. 在小程序后台配置服务器域名，把 Provider 与身份云域名加入 request 合法域名，否则真机调试与线上请求会被拦截。
4. 选定服务类目并填写《用户隐私保护指引》，涉及用户信息的小程序在提审前必须完成，否则无法通过审核。
5. 上传体验版供内部验收，再提交审核；审核通过后发布，后续版本沿用同一 AppID 迭代。

## 发布（CI）

`.github/workflows/deploy-lite.yml` 在推送 `lite/v1.0.0` 或 `v1.0.0` 形式的 tag 时自动执行 `npm ci`、`npm run build:weapp`，再由 `scripts/upload.js` 调用 miniprogram-ci 上传体验版；也可在 Actions 页面手动触发并指定版本号，版本号取 tag 最后一段并去掉 `v` 前缀。

需在仓库 Secrets 配置 `MINIPROGRAM_PRIVATE_KEY`（公众平台「开发设置」下载的密钥文件全文）、`MINIPROGRAM_APPID`、`MINIPROGRAM_ROBOT`（可选，1-30，默认 1）。若公众平台开启了 IP 白名单需关闭，因 GitHub Actions 出口 IP 不固定。
