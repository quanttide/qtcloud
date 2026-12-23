# CHANGELOG

## [0.1.1] - 2026-12-23

### Changed

- Linux 桌面正式安装渠道：GitHub Releases 发布 `qtcloud-studio_<version>_amd64.deb` 与 `SHA256SUMS`；应用安装于 `/opt/qtcloud-studio/`，命令 `/usr/bin/qtcloud-studio`，桌面入口与 7 个尺寸图标随包安装；支持 Ubuntu 22.04+ / Debian 12+（amd64，GTK3）
- 桌面整合与打包：窗口标题与应用名「量潮云 Studio」；`.desktop` 字段完整；`Depends` 按 `dpkg-shlibdeps` 给出最小版本约束与 Ubuntu t64 包名备选；Linux 构建限定 GLib 版本上限 2.72；runner 启动前创建用户数据目录（`0700`）与 `shared_preferences.json`（`0600`）
- 由 `0.1.1-rc.1` 晋升为正式版：安装包内容与 `0.1.1-rc.1` 一致，无新增功能

### Known limitations

- 生产 Provider 已为 0.2.0，移除了 `/projects*` 与旧 `/products*`；Studio 0.1.x 登录后组织内项目/产品等业务页面不可用（Web 与 Linux 相同），接口适配留待后续版本
- 缺少中文字体（如 `--no-install-recommends` 或系统无 CJK 字体）时界面显示方块；默认安装通过 `Recommends: fonts-noto-cjk` 提供中文字体
- 不在本版本：签名 APT 仓库与自动升级；Flathub、Snap、AppImage、rpm 与 arm64；登录令牌为明文 JSON（目录/文件权限 `0700`/`0600`，非系统密钥环）

## [0.1.1-rc.1] - 2026-12-23

### Changed

- 由 `0.1.1-beta.1` 冻结为发布候选：安装包与 beta.1 内容一致，无新增功能；明确已知限制——生产 Provider 已为 0.2.0（移除 `/projects*` 与旧 `/products*`），Studio 0.1.x 登录后组织内项目/产品等业务页面不可用（Web 与 Linux 相同），接口适配留待后续版本；文档补齐支持范围、安装/升级/卸载与令牌/字体边界

## [0.1.1-beta.1] - 2026-12-23

### Added

- 桌面整合：补齐 `hicolor` 图标尺寸（32/48/64/128/256，连同已有 192/512），完善 `.desktop` 字段（`GenericName`、`Keywords`、`Categories`、`StartupNotify`、`Version`）；安装包流水线校验 desktop 文件与全部图标尺寸

### Fixed

- Linux 登录令牌存储权限：应用启动前由 runner 创建 `$XDG_DATA_HOME/com.quanttide.qtcloud_studio`（`0700`）与 `shared_preferences.json`（`0600`），避免默认 umask 生成其他用户可读的目录与文件
- Linux 构建将 GLib 版本上限限定为 2.72，避免在新版 CI 宿主上编译出依赖 GLib 2.80 符号的二进制（在 Ubuntu 22.04 / Debian 12 上无法加载）

### Changed

- 安装包 `Depends` 按 `dpkg-shlibdeps` 补齐最小版本约束与 Ubuntu t64 包名备选；支持范围基线定为 Ubuntu 22.04+ / Debian 12+（amd64，GTK3）

## [0.1.1-alpha.2] - 2026-12-23

### Fixed

- 修复从 GitHub Release 下载后 `sha256sum -c` 失败：GitHub Release 资产名不允许 `~`（上传时被替换为 `.`），制品文件名改为 GitHub 安全形式（如 `qtcloud-studio_0.1.1.alpha2_amd64.deb`），`control` 的 `Version` 仍保留 `0.1.1~alpha2` 的 Debian 排序语义；`SHA256SUMS` 与实际资产名一致；打包脚本、版本映射测试与 workflow 包检查同步更新

## [0.1.1-alpha.1] - 2026-12-23

### Added

- **Linux 桌面正式安装渠道**：新增 `linux/packaging/`（`package_linux.sh` 与 `test_version_mapping.sh`），把 Linux release 产物打成 `qtcloud-studio_<Debian版本>_amd64.deb` 与 `SHA256SUMS`；应用安装于 `/opt/qtcloud-studio/`，命令为 `/usr/bin/qtcloud-studio`，桌面入口与图标随包安装；SemVer 预发布按 Debian 排序映射（`alpha.N`→`~alphaN` 等），并由版本映射测试覆盖
- **Linux 发布流水线**：`.github/workflows/build-studio-linux.yml` 随 `studio/**` tag 触发，执行 analyze、test、Linux release 构建、打包与包检查，创建或核对 GitHub Release（预发布标记为 Pre-release）并上传 `.deb` 与 `SHA256SUMS`
- **iOS 未签名 IPA 构建流水线**：`.github/workflows/build-studio-ios.yml` 随 `studio/**` tag 触发，在 macOS runner 构建未签名 IPA 并上传 artifact，供个人设备重签安装
- **非 Web 平台登录持久化**：iOS 与桌面端经 `shared_preferences` 保存登录令牌，启动前加载本地会话；非 Web 平台外部链接改为调用系统浏览器打开（`url_launcher`）

### Changed

- Linux 窗口标题与应用名改为「量潮云 Studio」，默认尺寸 1280×720、最小 800×600，窗口背景对齐页面底色 `#F7F8FA`
- iOS 显示名改为「量潮云 Studio」
- 开发者设计补充统一桌面工作平台与顶层架构、`0.1.1` 安装渠道与 `0.2.0`—`0.4.0` 规划；ROADMAP 与 TODO 增补 `0.1.1` Linux 正式安装渠道目标与预发布待办

## [0.1.0] - 2026-12-17

### Changed

- 由 `0.1.0-beta.3` 晋升为正式版：组织内项目看板与产品看板、量潮账号登录、统一用户可读错误提示与项目分类词表接入进入稳定版

## [0.1.0-beta.3] - 2026-12-17

### Fixed

- 修复登录后进入项目分类页报“加载分类失败”：类别词表改读 `GET /projects/{project}/categories/available`，不再以身份云令牌访问仅管理口令可读的 `/metadata`

### Changed

- README、ROADMAP 与开发者设计的当前版本同步为 `0.1.0-beta.3`

## [0.1.0-beta.2] - 2026-12-17

### Added

- **接入量潮账号登录**：未登录时展示登录页，提交账号密码调用身份云 `POST /oauth/token`（`grant_type=password`），成功后令牌写入浏览器本地存储，Provider 请求携带 `Authorization: Bearer <token>`；个人菜单提供“退出登录”
- 401 统一视为登录失效：数据层清除本地令牌并回到登录页，提示“登录状态已失效，请重新登录后再试。”，不再展示原始错误

### Changed

- 构建参数由过渡用的 `QTCLOUD_API_TOKEN` 改为 `QTCLOUD_AUTH_BASE`（身份云基址），部署工作流同步更新
- README、ROADMAP 与开发者设计的当前版本同步为 `0.1.0-beta.2`

## [0.1.0-beta.1] - 2026-12-17

### Fixed

- **错误展示不再泄露原始信息**：组织、项目/类别/资源、产品仓库统一把 401、403、404、409、400/422、429、5xx、超时、断网与响应格式异常映射为用户可读文案，不再展示接口路径、HTTP 状态码、响应原文或未知异常对象
- 资源保存乐观锁冲突单独提示“资源已被其他人修改，请重新加载后再保存。”；创建项目重名提示“项目名称已存在，请更换后重试。”
- 数据解析与模型反序列化失败折叠为“返回的数据格式异常，请稍后重试。”，不向页面抛出底层异常文本

### Changed

- README、ROADMAP 与开发者设计的当前版本同步为 `0.1.0-beta.1`

## [0.1.0-alpha.3] - 2026-12-17

### Added

- **以组织为第一层的项目看板与产品看板**：侧边栏为概览、项目看板、产品看板、设置，移除成员管理与平台管理系统导航
- **组织级分流**：根路径按可访问 Organization 数量分流——单组织直入概览、多组织进选择页、无组织展示空状态；顶栏可切换组织
- **项目看板**：项目列表、新建项目（名称校验与重名提示）、项目详情（概览、分类、资源三个选项卡）
- **分类管理**：按结构清单词表启用分类、停用空分类；非空分类不可停用
- **资源管理**：按名称排序分页（上一页/下一页游标栈）、Markdown 编辑、新建资源、保存后更新 ETag 与更新时间
- **乐观锁**：资源保存携带 `If-Match`，冲突时提示重新加载；Mock 与 Provider 适配均实现冲突异常
- **产品看板**：产品列表与产品详情，只读展示 Provider 产品入口清单
- **Provider 接入**：移除所有页面 Mock 数据与演示标注，默认使用 Provider 云 API——组织读 `/tenants`、项目/类别/资源读 `/projects*`、产品看板读 `/products?surface=studio`；构建参数 `QTCLOUD_API_BASE` 与 `QTCLOUD_API_TOKEN` 注入基址与凭据
- **数据层**：`OrganizationRepository`、`ProjectRepository`、`ProductRepository` 全部为 Provider 适配，租户映射为组织
- **界面组件与响应式布局**：56px 顶栏、224px 侧边栏、最大 1440px 主内容容器、页面标题、列表表格、项目页壳；窄屏隐藏侧边栏改为抽屉导航
- **交互反馈**：加载态、错误态与重试、空状态、创建/保存 SnackBar 提示；设置页只读展示并标注边界
- **Flutter 测试套件**：模型解析、Mock 与 Provider 仓库、主题字号约束、分流与组织切换、项目/分类/资源/产品流程与乐观锁

### Changed

- 路由使用 GoRouter 与 Hash 策略（`/#/organizations/:organization/...`），保证阿里云 OSS 静态托管下子路由刷新不 404
- 依赖包含 `go_router`、`http` 与 `web`，SDK 约束提升至 `^3.12.0`
- 概览页改为展示当前组织的业务概览：当前组织、项目看板与产品看板数量及最近更新对象，最近活动诚实标注待接入
- 设置页收缩为组织基本信息（名称、标识、角色与状态），保留只读与权限说明
- 文档、README、ROADMAP 与页面参考同步到组织与看板语义

### Removed

- 旧的成员管理页、最近访问控制器、管理系统卡片、`TenantMember` 模型与平台管理系统入口
- 静态 `entries` 常量与旧入口列表页，页面统一经 Repository 注入数据；`theme.dart` 迁至 `theme/app_theme.dart`

## [0.1.0-alpha.2] - 2026-12-08

### Added

- **工作台从空壳变成入口列表，首项为身份云管理后台**：每个入口一张卡，列出名称、一句话说明与地址，点开新标签进入 `studio.auth.cloud.quanttide.com`；Web 走 `window.open`，非 Web 只记录地址（部署目标只有 Web）
- 定位写清：工作台放「需要坐在电脑前做的管理操作」，Lite 放「自己手机端的小事」

### Removed

- **`cowork.cloud.quanttide.com` 全仓撤除**：该域名在 CDN 与 DNS 里都不存在
- **工作台域名定为 `studio.cloud.quanttide.com` 并上线**：对齐各云惯例 `studio.<云>.quanttide.com`——CDN 新增域名回源 `qtcloud-studio` 桶、acme.sh DNS-01 单域名证书绑定、DNS 加 CNAME；工作流的 `CDN_DOMAIN` 与刷新步骤随之恢复

### Removed

- studio 功能全部移除，仅保留入口壳：工作台首屏（WorkspaceScreen）、CoWork 模型层（lib/models/：Doc/Change/Task/Workflow/Workspace）、journal 日志模块（lib/journal/：红线自检、分流合并、写回序列化）、workspace_seed.json 资产与 11 例 journal 单测；main.dart 收敛为占位入口

### Added

- studio 日志更新平台化首批模块（lib/journal/）：红线自检（oc_/ou_ ID、飞书链接、真实姓名平台侧注入、经营敏感词）、来源群分流与同日合并、Doc→Markdown 写回序列化，附 11 例单测；飞书连接器与派活接线待落位决策
- CoWork 工作台占位骨架：核心对象定为 Workspace——流程 DAG 编排工作流程 + 单上下文；Workspace 间保持独立，先跑通量潮自己的工作流，跨 Workspace 委派为远期形态
- 工作台首屏：从 examples/studio v3 移植 CoWork 交互——方案工作物居中、内联 diff 验收、版本记录、河床自动流转与意图派活
- 模型层 lib/models.dart：Doc / Change / Task / WorkspaceState（概念契约最小 schema，含 seed 数据）

### Changed

- WorkspaceScreen 由占位骨架替换为可交互首屏（内存态，持久化待接）

### Removed

- 门户首页（产品矩阵导航）转移至 Site（React 门户，cloud.quanttide.com）；移除 url_launcher 依赖

## [0.1.0-alpha.1] - 2026-08-08

**Added**
- 新增量潮云系列产品定义与 PRD，涵盖知识云、写作云、沟通云、量潮云、智能体云、执行云和财务云
- 新增协作目录相关文档（PRD、交互设计、架构设计）及产品组合与边界说明
- 新增量潮云工作室 Flutter 客户端（qtcloud_studio）及编辑器示例
- 新增 qtcloud-cli 命令行工具基础工程、依赖锁文件与 gitignore 配置
- 新增 Apache 2.0 协议、README 及 devops-release 技能

**Changed**
- 将 studio 库迁移至 qtcloud-meta，并更新应用名为量潮云
- 重构量潮云工作台为门户化，协作目录代码与数据迁移至 qtcloud-meta
- 重写产品介绍和协作目录 PRD，采用面向场景的叙述方式
- 简化交互设计页面，围绕事件-契约-工作流概念重新组织
- 对齐 qtclass/qtdata 模式，新增 IaC 与部署 CI 配置

**Fixed**
- 重新设计页面，修复 GoRouter、TabBar、EventCard 溢出、ContractScreen 模型与导航问题
- 恢复之前误删的协作目录 ADD 文档

**Removed**
- 移除重复的 devops-release 技能
