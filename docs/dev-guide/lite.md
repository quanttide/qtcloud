# Lite 接口参考

`qtcloud_lite`（`src/lite/`，Taro 4 + React + TypeScript）是量潮云的客户端，构建为微信小程序与 H5（`https://lite.cloud.quanttide.com`）。页面按微信底部标签栏组织为产品、项目、我的三个入口；本页记录三类数据来源、构建配置与代码模块，页面线框与交互描述见 [Lite 页面参考](../api-references/lite.md)。

## 1. 定位与边界

Lite 面向手机端：产品页展示各产品的 Lite 入口，项目页只读浏览组织内的项目、类别与资源，我的页承接身份云 Lite 的登录、注册与账号信息。需要桌面完成的管理工作留给 Studio。

Lite 不写入项目与资源，不提供产品入口管理，也不实现密码修改与访问令牌管理；这些操作在身份云 Lite 与 Studio 完成。

## 2. 数据接口

### 2.1 产品入口

`GET /products?surface=lite`

公开接口，无需鉴权。响应按 `order` 升序排列，字段为 `id`、`name`、`description`、`url` 与 `status`；`status` 取 `live` 或 `planned`，`planned` 时不返回 `url`。接口细节见 [云 API 参考](../api-references/provider.md)。

### 2.2 项目、类别与资源

项目相关请求携带 `Authorization: Bearer <access_token>`，其中 `access_token` 来自身份云登录；除 `/tenants` 外还需携带 `X-Qtcloud-Tenant: <组织标识>`，组织标识取自 `GET /tenants` 返回的 `tenants` 列表。

- `GET /tenants`：当前账号可访问的组织与角色；
- `GET /projects?withCounts=1`：项目列表，含类别、资源数、更新时间；
- `GET /projects/{project}?withCounts=1`：项目详情；
- `GET /projects/{project}/categories?withCounts=1`：项目启用的类别与资源数；
- `GET /projects/{project}/categories/{category}/resources?limit=20&cursor=...`：按名称分页读取资源元信息，响应含 `resources` 与 `nextCursor`；
- `GET /projects/{project}/categories/{category}/resources/{resource}`：读取资源正文与元信息。

资源正文超过 1 MiB 时 JSON 形态返回 `413 payload_too_large`，Lite 直接展示错误提示，不在移动端继续拉取原文。

### 2.3 身份云账号

身份云基址由 `TARO_APP_AUTH_BASE` 指定。公开端点包括 `POST /oauth/sms/send`（发送短信验证码）与 `POST /oauth/token`；登录态请求携带 `Authorization: Bearer <access_token>`。

- `POST /oauth/token`（`grant_type=password`）：账号密码登录，提交 `username` 与 `password`；
- `POST /oauth/token`（`grant_type=sms_code`）：手机验证码登录，提交 `phone` 与 `code`；
- 注册沿用手机验证码首登建号：未注册的手机号验证通过后自动创建账号并登录；
- `GET /userinfo`：读取昵称、用户名、手机号、邮箱与更新时间。

登录成功后 `access_token` 存入本地存储键 `quanttide-auth-jwt`，项目页与资源页复用该令牌访问 Provider；退出登录只清除本地存储。身份云接口定义见同域 `qtcloud-auth` 的 API 参考。

## 3. 配置

Provider 与身份云的基址由构建环境变量注入，代码中保留生产地址作为缺省值。

| 环境 | `TARO_APP_API_BASE` | `TARO_APP_AUTH_BASE` |
|:-----|:--------------------|:---------------------|
| 开发 | `http://127.0.0.1:8080` | `http://127.0.0.1:8081` |
| 生产 | `https://api.quanttide.com/qtcloud` | `https://api.quanttide.com/qtcloud-auth` |

微信小程序需在公众平台“开发设置 → 服务器域名”把 Provider 与身份云的域名加入 `request` 合法域名，否则真机请求会被拦截。H5 请求受两侧的 CORS 约束：Provider 需把 `https://lite.cloud.quanttide.com` 列入白名单，身份云回显请求来源。

## 4. 代码模块

```text
src/lite/src/
├── config/api.ts               # Provider 与身份云基址、接口地址
├── config/links.ts             # 身份云 Lite 网页地址
├── models/product.ts           # LiteProduct 类型与状态展示
├── models/project.ts           # 组织、项目、类别与资源类型
├── models/account.ts           # 账号信息类型
├── services/http.ts            # Taro.request 封装与错误解析
├── services/product_api.ts     # 请求 /products?surface=lite
├── services/project_api.ts     # 请求组织、项目、类别与资源
├── services/auth_api.ts        # 登录、注册、验证码与账号信息
├── utils/open_feature.ts       # 外部入口打开与规划中提示
├── utils/format.ts             # 日期、大小、手机号脱敏
├── components/FeatureCard.tsx  # 产品入口卡片
├── assets/tabbar/              # 三标签栏图标
└── pages/                      # 产品、项目、项目详情、资源内容、我的
```

## 5. 不做什么

列表不内置兜底数据：接口失败就展示错误与重试，不拿写死的入口或项目冒充线上数据。Lite 不做项目与资源的写入、不做产品入口管理、不做密码与访问令牌维护；项目访问权限由 Provider 按身份云令牌与组织成员关系判定。
