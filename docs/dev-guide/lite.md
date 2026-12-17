# Lite 接口参考

`qtcloud_lite`（`src/lite/`，Taro 4 + React + TypeScript）是量潮云的客户端，构建为微信小程序与 H5（`https://lite.cloud.quanttide.com`）。首页功能列表不再内嵌固定条目，统一从 Provider 的产品入口清单读取。

## 1. 定位与边界

Lite 面向手机端，承载个人自己的小操作与只读入口；需要桌面完成的管理工作留给 Studio。Lite 只读 Provider 的公开产品入口接口，不写入数据，不携带登录凭据。

## 2. 数据接口

### 2.1 获取 Lite 端产品入口

`GET /products?surface=lite`

权限：公开，无需鉴权。

查询参数：`surface` 必填且固定为 `lite`，只取 Lite 端入口；省略或取值非法返回 `404 not_found`。

响应头：`Cache-Control: public, max-age=60`。

响应 `200`：按 `order` 升序排列的条目数组。

```json
[
  {
    "id": "auth",
    "name": "身份云 Lite",
    "description": "自己的账号：登录后看昵称、用户名、手机号、邮箱，改昵称改密码",
    "url": "https://lite.auth.cloud.quanttide.com/",
    "status": "live"
  }
]
```

字段含义：

- `id` 为产品标识；
- `name` 为 Lite 端展示名称；
- `description` 为一句话说明；
- `url` 为入口地址，`planned` 时不返回；
- `status` 取 `live` 表示已上线，取 `planned` 表示规划中。

错误：`404 not_found` 表示 `surface` 缺失或非法；`500 internal_error` 表示 Provider 读取清单失败。

## 3. 首页

```text
┌──────────────────────────────────────┐
│  量潮云 Lite                         │
│  功能列表                            │
├──────────────────────────────────────┤
│  ┌────────────────────────────────┐  │
│  │ 身份云 Lite           [已上线] │  │
│  │ 自己的账号：登录后看昵称、…    │  │
│  │ https://lite.auth.cloud…       │  │
│  └────────────────────────────────┘  │
│  ┌────────────────────────────────┐  │
│  │ 课程云 Lite           [已上线] │  │
│  │ 课程清单：通识课程与领域课程   │  │
│  │ https://lite.course.cloud…     │  │
│  └────────────────────────────────┘  │
└──────────────────────────────────────┘
```

首页打开后先展示“正在加载功能列表…”，加载失败展示失败原因与“重试”按钮（重试重新请求 `/products?surface=lite`），空列表展示“暂无可用的功能入口”与“重新加载”按钮；有数据时按名称、状态、说明与入口地址展示，`planned` 条目弱化展示。

用户点击入口卡片时，按入口状态决定动作：

- `live` 且有 `url`：H5 新标签打开目标地址；微信小程序复制链接并提示“链接已复制，浏览器打开”；
- `planned` 或无地址：提示“该功能规划中，暂未开放”，不放无响应控件。

## 4. 配置

Provider 基址由构建环境变量 `TARO_APP_API_BASE` 注入，代码中保留生产地址作为缺省值。

| 环境 | 变量 | 值 |
|:-----|:-----|:---|
| 开发 | `TARO_APP_API_BASE` | `http://127.0.0.1:8080` |
| 生产 | `TARO_APP_API_BASE` | `https://api.quanttide.com/qtcloud` |

微信小程序需在公众平台“开发设置 → 服务器域名”把 Provider 域名加入 `request` 合法域名，否则真机请求会被拦截。H5 请求受 Provider 的 CORS 白名单约束（`https://lite.cloud.quanttide.com`）。

## 5. 代码模块

```text
src/lite/src/
├── config/api.ts              # Provider 基址与 /products?surface=lite 地址
├── models/product.ts          # LiteProduct 类型与状态展示
├── services/product_api.ts    # Taro.request 请求产品入口清单并校验响应
├── utils/open_feature.ts      # H5 新标签打开 / 小程序复制链接 / 规划中提示
├── components/FeatureCard.tsx # 功能入口卡片
└── pages/index/               # 首页：加载、错误、空状态与列表
```

## 6. 不做什么

列表不内置兜底数据：接口失败就展示错误与重试，不拿写死的入口冒充线上清单。Lite 不提供新建、修改、删除操作，也不承载租户或项目管理；这些能力留在 Studio 与 Provider。
