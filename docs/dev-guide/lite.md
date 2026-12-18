# Lite 接口参考

`qtcloud_lite`（`src/lite/`，Taro 4 + React + TypeScript）是量潮云的客户端，构建为微信小程序与 H5（`https://lite.cloud.quanttide.com`）。页面按微信底部标签栏组织为办公、项目、产品、我的四个入口；本页记录数据来源、交互与视觉约定、构建配置和代码模块，页面线框见 [Lite 页面参考](../api-references/lite.md)。

## 1. 定位与边界

Lite 面向手机端：办公页使用组织 Agent 对话，项目页只读浏览组织内的项目、类别与资源，产品页展示各产品的 Lite 入口，我的页承接身份云 Lite 的登录、注册与账号信息。需要桌面完成的管理工作留给 Studio。

Lite 不写入项目与资源，不提供产品入口管理，也不实现密码修改与访问令牌管理；这些操作在身份云 Lite 与 Studio 完成。

## 2. 数据接口

### 2.1 产品入口

`GET /products?surface=lite`

公开接口，无需鉴权。响应按 `order` 升序排列，字段为 `id`、`name`、`description`、`url` 与 `status`；`status` 取 `live` 或 `planned`，`planned` 时不返回 `url`。接口细节见 [云 API 参考](../api-references/provider.md)。

### 2.2 项目、类别与资源

项目相关请求携带 `Authorization: Bearer <access_token>` 与 `X-Qtcloud-Tenant: <组织标识>`，令牌来自身份云登录，组织标识取自 `GET /tenants` 返回的 `tenants` 列表。

- `GET /tenants`：当前账号可访问的组织与角色；
- `GET /projects?withCounts=1`：项目列表，含类别、资源数、更新时间；
- `GET /projects/{project}?withCounts=1`：项目详情；
- `GET /projects/{project}/categories?withCounts=1`：项目启用的类别与资源数；
- `GET /projects/{project}/categories/{category}/resources?limit=20&cursor=...`：分页读取资源元信息；
- `GET /projects/{project}/categories/{category}/resources/{resource}`：读取资源正文与元信息。

资源正文超过 1 MiB 时 JSON 形态返回 `413 payload_too_large`，Lite 直接展示错误提示，不在移动端继续拉取原文。

### 2.3 办公 Agent

办公页按当前组织使用租户级 Agent（不绑定项目），请求携带 `Authorization: Bearer <access_token>` 与 `X-Qtcloud-Tenant: <组织标识>`：

- `POST /agents`：创建租户级 Agent，返回 `{"id":"..."}`；
- `POST /agents/{agentId}/messages`：发送 `{"message":"...","project":"..."}`，`project` 可选，选中项目资料时携带，响应为 SSE 事件流；
- `DELETE /agents/{agentId}`：删除租户级 Agent；
- `PUT/GET/DELETE /agents/{agentId}/files?path=...`：读写 Agent 工作区文件（Lite 页面暂不直接使用）；
- `GET /agents/{agentId}/workspace/changes?project=...`：读取 Agent 工作区相对项目资源的待确认变更；
- `POST /agents/{agentId}/workspace/apply`：请求体 `{"project":"..."}`，把工作区变更写回项目资源。

办公页在组织下方提供项目资料选择器，默认“不附加项目资料”，按组织缓存已选项目；从项目详情“与 Agent 对话”进入时写入该项目。发送消息携带选中项目后，Provider 把项目资源同步到 Agent 工作区并注入项目资料清单（不含资源正文），项目无资源时不注入。选中项目时每轮回复结束后读取工作区变更并在办公页展示待确认卡片，用户点击“保存到项目”才调用写回接口；未确认前不改动项目资源。

项目级 `agent` 凭据不能访问 `/agents*`；接口细节见 [云 API 参考](../api-references/provider.md)。

### 2.4 身份云账号

身份云基址由 `TARO_APP_AUTH_BASE` 指定。公开端点包括 `POST /oauth/sms/send`（发送短信验证码）与 `POST /oauth/token`；登录态请求携带 `Authorization: Bearer <access_token>`。

- `POST /oauth/token`（`grant_type=password`）：账号密码登录，提交 `username` 与 `password`；
- `POST /oauth/token`（`grant_type=sms_code`）：手机验证码登录，提交 `phone` 与 `code`；
- 注册沿用手机验证码首登建号：未注册的手机号验证通过后自动创建账号并登录；
- `GET /userinfo`：读取昵称、用户名、手机号、邮箱等账号信息。

登录成功后 `access_token` 存入本地存储键 `quanttide-auth-jwt`，项目与资源请求复用该令牌访问 Provider；退出登录只清除本地存储。身份云接口定义见同域 `qtcloud-auth` 的 API 参考。

## 3. 交互与视觉约定

Lite 是工具型移动客户端，视觉保持简洁克制：浅灰页面背景、白色卡片、深灰主文字、中性灰次级文字与微信绿强调色，不使用渐变背景与重阴影。

```text
页面背景 #ededed    卡片背景 #ffffff    主文字 #191919
次级文字 #888888    品牌绿 #07c160     危险红 #fa5151
卡片圆角 24rpx      页面边距 32rpx     卡片内边距 32rpx
卡片间距 24rpx      列表分隔线 #f0f0f0
```

顶部使用原生导航栏：H5 的浏览器标题固定为“量潮云 Lite”；微信小程序一级页分别显示“办公”“项目”“产品”“我的”，项目详情显示项目名称，资源内容显示资源名称。返回层级固定为：办公页与项目列表无返回，项目详情返回项目列表，资源内容返回项目详情；两者都在项目页内切换并保留底部标签栏、组织、类别选择与列表滚动位置。

数据页面统一处理加载、失败与空数据：初次加载展示简洁提示，失败展示原因与重试，空数据展示引导，分页加载在列表底部提示并在没有下一页后隐藏按钮。错误按原因区分提示：登录失效引导重新登录，无权限提示没有访问权限，不存在提示内容已被移除，网络异常提示检查网络后重试。

组织以名称本身作为选择器：多个组织显示下拉箭头，点击后在卡片内原位展开列表（不使用弹层或系统 Action Sheet），选中后收起并重新读取项目；单个组织在右侧显示当前角色。可点击区域不小于 44pt（88rpx），点击有轻量反馈，禁用状态同时改变交互与透明度；状态不只靠颜色表达，文字保持足够对比度。

产品卡片不展示 URL，平台差异在页面顶部提前说明：H5 点击卡片在新标签打开入口；微信小程序点击卡片复制链接，成功提示“链接已复制，请在浏览器打开”，复制失败弹出说明并允许重试，没有地址或规划中提示暂未开放。密码框支持显示与隐藏，验证码发送后显示 60 秒倒计时，表单错误就近显示，提交期间显示加载态并防止重复提交；登录失败保留已输入内容，从项目页跳转的登录成功后回到项目页继续原访问动作，登录失效时记住原本的项目、类别与资源供登录后恢复。

资源正文默认渲染 Markdown，另提供“查看源码”切换。阅读器支持标题层级、段落、列表、引用、分隔线、表格与图片；代码块与表格横向滚动，代码块提供复制，长链接折行，图片限制最大宽度。

数据缓存与刷新：办公页按当前组织缓存 Agent 标识、会话消息与项目资料选择，项目页缓存当前组织；产品、项目列表在页面内缓存并支持下拉刷新；当前组织写入本地缓存，不在每次进入页面时重置；项目详情保留类别与资源列表状态，进入资源时记录滚动位置并在返回时恢复；我的页在回到页面时静默刷新账号信息，登录态由统一认证模块共享。

## 4. 配置

H5 使用浏览器路由（`router.mode` 为 `browser`），自定义路由为 `/pages/office/index` → `/work`、`/pages/projects/index` → `/projects`、`/pages/products/index` → `/products`、`/pages/mine/index` → `/mine`；根路径进入办公页。部署时在 OSS 桶根写入 `work`、`projects`、`products`、`mine` 四个 `index.html` 副本，使深链接直接返回 200；其余路径由 OSS 错误文档回退到 `index.html`。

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
├── models/                     # 产品、项目、账号与办公 Agent 类型
├── services/http.ts            # Taro.request 封装、错误解析与提示
├── services/product_api.ts     # 请求 /products?surface=lite
├── services/project_api.ts     # 请求组织、项目、类别与资源
├── services/agent_api.ts       # 请求租户级 /agents 创建、SSE 对话与删除
├── services/auth_api.ts        # 登录、注册、验证码与账号信息
├── utils/markdown.ts           # Markdown 解析为块、行内片段与图片
├── utils/login_return.ts       # 登录后返回项目页与恢复目标
├── utils/open_feature.ts       # 外部入口打开、复制与规划中提示
├── utils/format.ts             # 日期、大小、手机号脱敏与角色文案
├── components/FeatureCard.tsx  # 产品入口卡片
├── components/ProductMark.tsx  # 产品标识与配色
├── components/MarkdownView.tsx # Markdown 渲染组件
├── assets/tabbar/              # 四标签栏图标
└── pages/                      # 办公、项目（含详情与资源）、产品、我的
```

## 6. 不做什么

列表不内置兜底数据：接口失败就展示错误与重试，不拿写死的入口或项目冒充线上数据。Lite 不做项目与资源的写入、不做产品入口管理、不做密码与访问令牌维护；项目访问权限由 Provider 按身份云令牌与组织成员关系判定。
