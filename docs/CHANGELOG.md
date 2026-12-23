# CHANGELOG

文档站的版本记录。每次 `docs/*` tag 对应一次发布，条目按站点内容写。首版走预发布（alpha），稳定后再转正式。

## [Unreleased]

### Added

- provider 决策新增「服务间凭据统一走身份云」：应用层调领域云改用 qtcloud-auth 服务账号（`client_credentials`）换取的短期 RS256 服务 JWT，每个云一个 audience 与 scope（`qtcloud-work` / `work:provider`、`qtcloud-agent` / `agent:provider`、`qtcloud-pay` / `pay:provider`）；领域云本地验签后按 scope 分支，服务主体按调用方声明的目标租户处理；静态共享令牌仅作过渡
- Studio 开发者设计重写为「统一桌面工作平台」定位：采用平台原生功能、集成子系统功能、独立应用入口三层承载模型；明确界面承载权可委托、领域所有权不转移；采用 Flutter 编译期 Feature Package 模块组合（Studio Shell + `studio_core` + `studio_apps` + 子系统模块）与 App / Feature Module 双注册（`app_id` 关联），子系统对所属 Feature Package 源代码负责、Studio 维护 Shell 与最终客户端组合发布（Monorepo 以目录所有权与代码审查区分）；补充模块生命周期（静态路由与导航、`initialize` / `dispose`、初始化失败局部错误与恢复）、Module API 版本与兼容性契约、统一 API Client 只统一基础设施的边界、权限四层判断的执行位置（Provider App 目录 / 组织可见性 / Studio 构建清单 / 子系统权限服务）、集成准入标准与七条反例测试；应用为唯一跨单元概念，允许有集成模块的 App 拥有展开的一级导航；进一步明确 `0.2.0` 跳转回跳协议（`organization`、`return_to`、`app_id`，`return_to` 仅限 Studio 内部合法路由）、`0.3.0` 模块失败隔离恢复与缺失权限不默认放行、`0.4.0` 试点仅覆盖身份云用户名单与审计归属验收（不含组织成员与统一审计列表）；补充 `app_id` 与组织参数校验及回跳服务端授权、Feature Package 生命周期状态机与 Flutter 页面构建/异步异常隔离、`0.3.0` 权限与审计边界（只建接口与责任约束）、`0.4.0` 分页契约语义，并修正 `0.1.0-alpha.3` 产品看板验收；收尾统一 0.4.0 分页总数返回策略（必返/可选/不提供），补充 0.3.0 模块异常不吞 Shell/系统级错误并保留诊断与恢复、0.2.0 应用入口地址受信任策略校验；最终收尾明确 0.2.0 入口地址信任策略（仅 HTTPS、主机名标签边界白名单、443 端口、重定向与失败处理）、0.3.0 错误归属优先级与 `dispose` 幂等/释放失败策略、0.4.0 分页数据变化一致性与游标失效语义；Studio 页面参考与 Studio ROADMAP 增补 `0.2.0` 入口收敛、`0.3.0` 模块集成机制、`0.4.0` 身份云用户名单试点

### Changed

- Studio ROADMAP、README 与开发者设计 4.5 标注 `0.1.1` 已完成（Linux 桌面正式安装渠道）；记录已知限制（生产 Provider 0.2.0 接口不兼容、缺中文字体显示方块、无签名 APT 仓库/自动更新、明文令牌存储）
- Studio README 与开发者设计 4.5 记录 0.1.1 已知限制：生产 Provider 0.2.0 移除 `/projects*` 与旧 `/products*`，Studio 0.1.x 组织内业务页面不可用（Web/Linux 相同）；0.1.1 仅交付 Linux 安装渠道与桌面整合
- Studio README、根 README 与 Studio 开发者设计 4.5 补 Linux 桌面版安装、校验、升级、卸载与支持范围（Ubuntu 22.04+ / Debian 12+，amd64，GTK3）、中文字体（默认 `Recommends: fonts-noto-cjk`，缺字体显示方块为已知限制）、用户数据与令牌（`~/.local/share/com.quanttide.qtcloud_studio/`，`0700`/`0600` 明文 JSON）说明；开发者设计同步 0.1.1 实现决策（GLib 版本上限 2.72、依赖与图标、desktop 字段、包安全与校验和范围）
- Studio 开发者设计、ROADMAP 与 TODO 修正 Linux 制品命名：GitHub Release 资产名不允许 `~`，制品文件名把 `~` 换成 `.`（`control` 的 `Version` 保留 `~` 排序语义），`SHA256SUMS` 与实际资产名一致；补充 `qtcloud-devops release publish` 不自动更新 `pubspec.yaml`、发布前需手动升版并提交的约束
- Studio 开发者设计与 Studio ROADMAP 增补 `0.1.1` 目标：Linux 桌面正式安装渠道——第一阶段经 GitHub Releases 发布 `.deb` 与 `SHA256SUMS`、补齐桌面整合与打包流水线，签名 APT 仓库留待后续；明确包名与命令使用 `qtcloud-studio`，`qtcloud` 保留给 CLI 与未来平台整合包；补充发布触发与 `release publish` 参数核查、完整 Debian 版本映射、安装/卸载与用户数据/令牌边界（含明文存储安全限制与目录/文件权限）、包安全与校验和范围、Debian copyright 与字体依赖语义、Release 发布幂等性；`0.2.0`—`0.4.0` 基线不变
- 云 API 参考与 provider 决策同步到 provider 0.2.0：删除项目、类别、资源与 Agent 章节，对话改为委托 qtcloud-work assistant 会话接口；应用入口移除旧 `/products*` 路径说明
- provider 决策新增「智能体是组织资产，清单只读接入」：开发者指南与 provider 决策的上下文表均补上智能体上下文（前者五类、后者四类领域上下文），写清按租户登记、个人配置是投影、应用层只读清单且不改配置、不装技能、不归档会话
- 开发者指南与 provider 决策按「AI 原生上下文范围」主题重写：先划定内容、时间、现实三类上下文与权威侧，再落到分层、会话归属、候选写回、存储结构与兼容退出的设计决策，不再罗列接口与环境变量实现细节

## [0.1.1] - 2026-12-18

### Changed

- 0.1.1 正式版，内容与 `0.1.1-rc.1` 一致

## [0.1.1-rc.1] - 2026-12-18

### Changed

- 随 provider、CLI 进入发布候选：`chat` 工作区读写链路已线上验证，本版无新增内容

## [0.1.1-beta.3] - 2026-12-18

### Added

- 对话工作区操作：CLI 参考新增 `--workspace` / `QTCLOUD_WORKSPACE` 与 `--apply` 写回说明；provider API 参考与开发指南说明工作区产物同步到 Agent 沙箱、资料清单注入、变更查看与 `workspace` 写回（审计 `artifact.put` / `artifact.delete`）

## [0.1.1-beta.2] - 2026-12-18

### Added

- API 参考与开发指南补身份云个人访问令牌（`qtpat_*`）鉴权：provider 带令牌调 `/userinfo` 取 `sub`（`QTCLOUD_AUTH_BASE_URL`），JWT 仍本地验签；CLI 参考说明 `chat` 自动读 `qtcloud-auth login` 本地凭据

## [0.1.1-beta.1] - 2026-12-18

### Added

- 对话发送消息支持可选 `workspace`（工作区名）：provider 调 qtcloud-work provider 的 `workspaces/{workspace}/categories/{category}/artifacts/{artifact}` 接口读取工作区与类别/产物摘要作为上下文；新增 `QTCLOUD_WORK_BASE_URL` 与 `QTCLOUD_WORK_TOKEN` 配置
- provider 开发指南补“provider 存储边界重划”与工作区接口（去掉工作台，`workspaces/{workspace}/categories/{category}/artifacts/{artifact}`，共享令牌）说明；API 参考的 `workspace` 字段改为工作区名

### Changed

- 云 API 参考：产品入口改为应用入口（`/apps*`，旧 `/products*` 兼容到 v0.2.0）；项目、类别、资源与项目级 Agent 标注为过渡接口，v0.2.0 下线
- Lite 页面参考与接口参考按新导航重写：底部标签为助理、应用、我的，项目页与项目资料选择器下线，应用入口改为 `/apps`，H5 路由为 `/work`、`/apps`、`/mine`
- provider 开发指南补“应用概念取代产品”与“项目下线，内容迁往 qtcloud-work workspace”两条决策；CLI 参考标注 `--project` / `--apply` 已弃用
- 用户指南、根目录 README 与 Lite README 同步应用概念与 Lite 三标签
- 对话工作区上下文与项目资源接口改为经 qtcloud-work 工作区 API 访问；qtcloud provider 只读写自己的桶

## [0.1.1-alpha.1] - 2026-12-18

### Added
- API 参考新增 provider Agent 与 `/chat` 对话接口章节（会话、消息历史、工作区变更与写回、数据模型）
- API 参考 Lite 增加助理页说明，CLI 参考增加 `chat` 命令与选项说明

### Changed
- provider 开发指南补充 qtcloud-pi 接入、Agent 项目资源上下文、工作区同步与写回、对话由 provider 维护的决策
- Lite 页面参考与开发指南同步助理入口与 `/chat*` 对话接口

## [0.1.0] - 2026-12-18

### Added
- 文档写作规范 `docs/CONTRIBUTING.md`
- 用户指南按实际使用流程重写：登录、管理项目、查看产品与组织信息、手机端查看与账号管理、常见问题

### Changed
- 首页定位改为“让组织的工作有记录、有依据、可验收”
- 文档中的“工作空间”统一改为“组织”，与 Studio 和 Lite 的界面术语一致

## [0.1.0-beta.1] - 2026-12-18

### Added
- API参考补齐 Studio 与 Lite 页面参考，按 ASCII 线框描述页面结构与交互；provider 参考补项目可用类别词表接口（`GET /projects/{project}/categories/available`）
- 开发者指南补 Lite 接口与配置（Provider 入口、身份云登录、H5 路由与 OSS 入口对象）与 Studio 登录和统一错误提示约定

### Changed
- 介绍页重写为组织记忆：量潮云是什么、组织与项目的层级、各端如何共用同一份记忆
- API参考与开发者指南随 Studio、Lite 0.1.0 正式版同步：组织优先、项目与产品看板、Markdown 阅读

## [0.1.0-alpha.2] - 2026-12-10

### Changed
- 开发者指南排在 API参考之前：先看仓库结构与本地跑法，再查端点

## [0.1.0-alpha.1] - 2026-12-10

### Added
- 文档站首版：介绍（execute / connect 两件事、与 qtdata 的边界、组件现状）、用户指南（三个入口现在能做什么、还不能做什么）、API参考（仅健康检查与后续接口的约定）、开发者指南（仓库结构、本地跑法、边界）。
