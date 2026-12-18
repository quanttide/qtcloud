# Lite 接口参考

`qtcloud_lite`（`src/lite/`，Taro 4 + React + TypeScript）是量潮云的客户端，构建为微信小程序与 H5（`https://lite.cloud.quanttide.com`）。页面按微信底部标签栏组织为助理、应用、我的三个入口；本页记录数据来源、交互与视觉约定、构建配置和代码模块，页面线框见 [Lite 页面参考](../api-references/lite.md)。

## 1. 定位与边界

Lite 面向手机端：助理页使用组织助理对话，应用页展示各应用的 Lite 入口，我的页承接身份云 Lite 的登录、注册与账号信息。需要桌面完成的管理工作留给 Studio。

项目功能迁往 qtcloud-work 的 workspace，Lite 不再提供项目页、不读取项目与资源，也不提供应用入口管理；应用的入口管理由 Provider 管理口令完成，密码修改与访问令牌管理在身份云 Lite 完成。

## 2. 数据接口

### 2.1 应用入口

`GET /apps?surface=lite`

公开接口，无需鉴权。响应按 `order` 升序排列，字段为 `id`、`name`、`description`、`url` 与 `status`；`status` 取 `live` 或 `planned`，`planned` 时不返回 `url`。旧路径 `/products?surface=lite` 在 v0.2.0 下线，Lite 只调用 `/apps`。接口细节见 [云 API 参考](../api-references/provider.md)。

### 2.2 组织

组织相关请求携带 `Authorization: Bearer <access_token>` 与 `X-Qtcloud-Tenant: <组织标识>`，令牌来自身份云登录，组织标识取自 `GET /tenants` 返回的 `tenants` 列表。

- `GET /tenants`：当前账号可访问的组织与角色。

### 2.3 助理

助理页按当前组织使用租户级对话（不绑定项目），请求携带 `Authorization: Bearer <access_token>` 与 `X-Qtcloud-Tenant: <组织标识>`：

- `POST /chat`：创建对话，返回 `{"id":"..."}`；
- `POST /chat/{conversationId}/messages`：发送 `{"message":"..."}`，响应为 SSE 事件流；
- `DELETE /chat/{conversationId}`：删除对话与消息历史。

对话会话与消息历史由 provider 保存，推理与文件处理由 qtcloud-pi 的 Agent 完成；Lite 不直接接触 Agent 标识，也不调用工作区文件读写接口。`/chat/{conversationId}/workspace/*` 与请求体 `project` 字段随项目在 v0.2.0 下线，Lite 不再调用。

项目级 `agent` 凭据不能访问 `/chat*`；接口细节见 [云 API 参考](../api-references/provider.md)。

### 2.4 身份云账号

身份云基址由 `TARO_APP_AUTH_BASE` 指定。公开端点包括 `POST /oauth/sms/send`（发送短信验证码）与 `POST /oauth/token`；登录态请求携带 `Authorization: Bearer <access_token>`。

- `POST /oauth/token`（`grant_type=password`）：账号密码登录，提交 `username` 与 `password`；
- `POST /oauth/token`（`grant_type=sms_code`）：手机验证码登录，提交 `phone` 与 `code`；
- 注册沿用手机验证码首登建号：未注册的手机号验证通过后自动创建账号并登录；
- `GET /userinfo`：读取昵称、用户名、手机号、邮箱等账号信息。

登录成功后 `access_token` 存入本地存储键 `quanttide-auth-jwt`，组织与助理请求复用该令牌访问 Provider；退出登录只清除本地存储。身份云接口定义见同域 `qtcloud-auth` 的 API 参考。

## 3. 交互与视觉约定

Lite 是工具型移动客户端，视觉保持简洁克制：浅灰页面背景、白色卡片、深灰主文字、中性灰次级文字与微信绿强调色，不使用渐变背景与重阴影。

```text
页面背景 #ededed    卡片背景 #ffffff    主文字 #191919
次级文字 #888888    品牌绿 #07c160     危险红 #fa5151
卡片圆角 24rpx      页面边距 32rpx     卡片内边距 32rpx
卡片间距 24rpx      列表分隔线 #f0f0f0
```

顶部使用原生导航栏：H5 的浏览器标题固定为“量潮云 Lite”；微信小程序一级页分别显示“助理”“应用”“我的”，三个一级页面均无返回。

数据页面统一处理加载、失败与空数据：初次加载展示简洁提示，失败展示原因与重试，空数据展示引导。错误按原因区分提示：登录失效引导重新登录，无权限提示没有访问权限，不存在提示内容已被移除，网络异常提示检查网络后重试。

组织以名称本身作为选择器：多个组织显示下拉箭头，点击后在卡片内原位展开列表（不使用弹层或系统 Action Sheet），选中后收起并在助理页重新读取对话；单个组织在右侧显示当前角色。可点击区域不小于 44pt（88rpx），点击有轻量反馈，禁用状态同时改变交互与透明度；状态不只靠颜色表达，文字保持足够对比度。

应用卡片不展示 URL，平台差异在页面顶部提前说明：H5 点击卡片在新标签打开入口；微信小程序点击卡片复制链接，成功提示“链接已复制，请在浏览器打开”，复制失败弹出说明并允许重试，没有地址或规划中提示暂未开放。密码框支持显示与隐藏，验证码发送后显示 60 秒倒计时，表单错误就近显示，提交期间显示加载态并防止重复提交；登录失败保留已输入内容，从助理页跳转的登录成功后回到助理页继续原访问动作。

数据缓存与刷新：助理页按当前组织缓存 Agent 标识与会话消息，当前组织写入本地缓存，不在每次进入页面时重置；应用列表在页面内缓存并支持下拉刷新；我的页在回到页面时静默刷新账号信息，登录态由统一认证模块共享。

## 4. 配置

H5 使用浏览器路由（`router.mode` 为 `browser`），自定义路由为 `/pages/office/index` → `/work`、`/pages/apps/index` → `/apps`、`/pages/mine/index` → `/mine`；根路径进入助理页。部署时在 OSS 桶根写入 `work`、`apps`、`mine` 三个 `index.html` 副本，使深链接直接返回 200；其余路径由 OSS 错误文档回退到 `index.html`。

Provider 与身份云的基址由构建环境变量注入，代码中保留生产地址作为缺省值。

| 环境 | `TARO_APP_API_BASE` | `TARO_APP_AUTH_BASE` |
|:-----|:--------------------|:---------------------|
| 开发 | `http://127.0.0.1:8080` | `http://127.0.0.1:8081` |
| 生产 | `https://api.quanttide.com/qtcloud` | `https://api.quanttide.com/qtcloud-auth` |

微信小程序需在公众平台“开发设置 → 服务器域名”把 Provider 与身份云的域名加入 `request` 合法域名，否则真机请求会被拦截。H5 请求受两侧的 CORS 约束：Provider 需把 `https://lite.cloud.quanttide.com` 列入白名单，身份云回显请求来源。

## 5. 代码模块

```text
src/lite/src/
├── config/api.ts               # Provider 与身份云基址、接口地址
├── config/links.ts             # 身份云 Lite 网页地址
├── models/                     # 应用、组织、账号与助理类型
├── services/http.ts            # Taro.request 封装、错误解析与提示
├── services/app_api.ts         # 请求 /apps?surface=lite
├── services/tenant_api.ts      # 请求组织（GET /tenants）与本地组织缓存
├── services/agent_api.ts       # 请求 /chat 创建对话、SSE 消息与删除
├── services/auth_api.ts        # 登录、注册、验证码与账号信息
├── utils/login_return.ts       # 登录后返回助理页与恢复目标
├── utils/open_feature.ts       # 外部入口打开、复制与规划中提示
├── utils/format.ts             # 手机号脱敏与角色文案
├── components/FeatureCard.tsx  # 应用入口卡片
├── components/AppMark.tsx      # 应用标识与配色
├── assets/tabbar/              # 三标签栏图标
└── pages/                      # 助理、应用、我的
```

## 6. 不做什么

列表不内置兜底数据：接口失败就展示错误与重试，不拿写死的入口冒充线上数据。Lite 不做项目与资源读写、不做应用入口管理、不做密码与访问令牌维护；组织访问权限由 Provider 按身份云令牌与组织成员关系判定。
