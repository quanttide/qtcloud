# Changelog

## [Unreleased]

### Changed

- Lite 一级入口与页面文案由“办公”改为“助理”，定位为组织内的初级 AI 助理

## [0.1.1-alpha.3] - 2026-12-18

### Added

- 办公页展示 Agent 对项目资源的待确认变更：每轮回复后读取 `GET /agents/{agentId}/workspace/changes`，在消息下方列出新增、更新、删除项，点击“保存到项目”调用 `POST /agents/{agentId}/workspace/apply` 写回

### Changed

- 办公页项目资料说明补充 Agent 会把项目资源同步到工作区并在回复后给出可确认写回的变更

## [0.1.1-alpha.2] - 2026-12-18

### Added

- 办公页新增项目资料选择器：可选“不附加项目资料”或当前组织的项目，选择按组织缓存；发送消息时带上项目，Provider 注入该项目资源上下文；项目详情“与 Agent 对话”会预先选中当前项目

### Changed

- 办公页 H5 路径由 `/office` 改为 `/work`，OSS 深链接对象同步改为 `work`

## [0.1.1-alpha.1] - 2026-12-18

### Added

- 新增“办公”页：按组织使用租户级 Agent（`/agents`）创建会话、SSE 对话与新建对话，支持组织选择、消息与 Agent 标识本地缓存
- 底部标签栏改为“办公、项目、产品、我的”四个入口，新增办公图标与 H5 `/office` 路由，根路径进入办公页
- 项目详情增加“与 Agent 对话”入口，切到办公页并沿用项目所属组织
- 登录后返回目标支持办公页

### Changed

- 项目页组织选择器文案由“工作空间”改为“组织”，与 Studio 和 Provider 术语一致

## [0.1.0] - 2026-12-17

### Changed

- 由 `0.1.0-rc.1` 晋升为正式版：产品 / 项目 / 我的三标签栏、Provider 项目资源浏览、身份云登录注册、H5 REST 路由与页内工作空间选择进入稳定版

## [0.1.0-rc.1] - 2026-12-17

### Changed

- **H5 路由改为 REST 路径**：移除 `#/pages/...` 哈希前缀，使用 `/products`、`/projects`、`/mine`，根路径进入产品页
- **浏览器标题统一为“量潮云 Lite”**：H5 页面标题与浏览器标签标题不再随标签页切换

### Fixed

- 工作空间切换从底部 Action Sheet 改为页内原位展开的选择器，桌面与手机交互一致

## [0.1.0-beta.1] - 2026-12-17

### Added

- **按微信标签栏重构为产品、项目、我的三个页面**：产品保持卡片式入口；项目接入 Provider 只读展示组织、项目、类别与资源；我的接入身份云 Lite，支持密码登录、验证码登录、手机号注册与账号信息，并可跳转身份云 Lite 管理账号
- **三标签栏图标与 H5 图标复制**：`src/assets/tabbar/` 提供产品、项目、我的选中与未选中图标，H5 构建同步复制到 `dist-h5/assets/tabbar/`
- **按评审优化视觉与阅读体验**：产品卡片增加产品标识、移除 URL 并提前说明小程序复制链接行为；项目页以“当前工作空间”选择器呈现在组织之上，项目详情与资源内容在项目标签内切换并保留底部标签栏；资源正文默认渲染 Markdown 并支持查看源码；我的页增加密码显示切换、拆分身份概览与账号资料并移除更新时间显示
- **补齐评审细节**：工作空间名称本身成为选择器；项目详情与资源内容明确返回层级并保留工作空间、类别与滚动位置；资源元信息分行并将查看源码独立成行；Markdown 代码块支持复制、图片限宽；登录后返回项目页并恢复目标、登录失效记住原本访问对象；产品复制链接区分成功、失败重试与未开放；产品与项目列表支持下拉刷新和缓存

### Fixed

- 重新生成三标签栏图标，修复图标空白导致的底部导航显示异常
- 移除可选链与空值合并语法，修复微信小程序上传的语法校验失败
- H5 桌面端限制根字号并将内容与底部标签栏居中，修复电脑端界面过大

## [0.1.0-alpha.8] - 2026-12-08

### Added

- **功能列表最前加入身份云 Lite（第十个入口）**：账号是进任何云的入口，故排在课程云之前 → `lite.auth.cloud.quanttide.com`

## [0.1.0-alpha.7] - 2026-12-07

### Added

- **功能列表补三个入口，六入口变九个**：执行云 Lite（各业务线按周推进的任务与目标）、支付云 Lite（当前在售商品，价格取自支付契约）、客服云 Lite（解决方案检索，找不到再发给支持同事）

## [0.1.0-alpha.6] - 2026-12-05

### Added

- 功能列表增第六个入口——产品云 Lite（手机上的只读镜像，不放任何会改变状态的操作）→ `lite.product.cloud.quanttide.com`，与课程云、众包云、营销云、组织云、学习云并列

## [0.1.0-alpha.5] - 2026-12-04

### Added

- 功能列表增第五个入口——学习云 Lite（学员作品合集，每位作者一个入口，列出全部作品与学习记录）→ `lite.learn.cloud.quanttide.com`，与课程云、众包云、营销云、组织云并列

## [0.1.0-alpha.4] - 2026-12-02

### Added

- 功能列表增第四个入口——组织云 Lite（组织与职务查表，谁在什么位子上首屏即查）→ `lite.org.cloud.quanttide.com`，与课程云、众包云、营销云并列

## [0.1.0-alpha.3] - 2026-11-30

### Added

- 功能列表增第三个入口——营销云 Lite（画像、内容、渠道与活动的营销清单）→ `lite.market.cloud.quanttide.com`，与课程云、众包云并列

## [0.1.0-alpha.2] - 2026-11-29

### Added

- 功能列表增第二个入口——众包云 Lite（可接任务清单与任务模板，两把尺标注）→ `lite.crowd.cloud.quanttide.com`，与课程云 Lite 并列

## [0.1.0-alpha.1] - 2026-11-21

### Added

- 功能列表：首页列出可用功能，当前只放一个入口——课程云 Lite（课程清单，通识与领域课程的上线状态）→ `lite.course.cloud.quanttide.com`
- h5 构建：`npm run build:h5`（`@tarojs/plugin-platform-h5`，产物 `dist-h5/`，hash 路由），小程序构建不受影响
- 部署链路：`lite/*` tag → `.github/workflows/deploy-lite.yml` 的 `deploy-web` job（Terraform 建桶 → h5 构建 → 上传 OSS → 刷 CDN），域名 `lite.cloud.quanttide.com`
- IaC：`manifests/terraform/lite.tf`（桶 `qtcloud-lite`，静态网站托管 + 关闭阻止公共访问 + 公共读）
- CDN 脚本：`scripts/configure-lite-cdn.sh`（CDN 域名 + acme.sh 单域名证书 + DNS CNAME，对齐 `configure-cloud-cdn.sh` 惯例）
