# studio ROADMAP

qtcloud studio（`src/studio/`，Flutter Web 与 Linux 桌面）。当前版本 `0.1.1`：以 Organization（组织）为第一层单位，组织下设置项目看板与产品看板；数据全部接入 Provider 云 API，登录态接入身份云账号密码登录；并交付 Linux 桌面 `.deb` 正式安装渠道（GitHub Releases + `SHA256SUMS`）。下一版本 `0.2.0`（规划中）：入口收敛。
页面描述以 [Studio 接口参考](../../docs/api-references/studio.md) 为准，开发者设计以 [Studio 开发者设计](../../docs/dev-guide/studio.md) 为准。

本 ROADMAP 中 `0.2.0`—`0.4.0` 是实施基线，已冻结；`0.1.1` 已完成，不改变上述基线的范围与内容；范围变更需先更新对应版本段落并重新评审。

`0.1.1` Linux 正式安装渠道已完成；其后按三步推进：`0.2.0` 入口收敛（P0）、`0.3.0` 模块集成机制（P1）、`0.4.0` 首个功能试点（P2），见下方。

## 0.1.1：Linux 正式安装渠道（已完成）

`0.1.1` 把 Studio Linux 桌面版从本地 `flutter build` 产物升级为通过正式安装渠道交付的可安装包：先在本机走通安装与使用，后续机器复用同一渠道。第一阶段用 GitHub Releases 发布 `.deb` 与校验和；签名 APT 仓库、自动升级留待后续版本；不改变 `0.2.0`—`0.4.0` 的功能范围。`0.1.1` 是现有功能的 Linux 桌面发行形态，不引入新产品功能；桌面端与 Web 端业务行为保持一致，仅允许修复 Linux 专属的窗口、外链、字体与令牌持久化问题。

`0.1.1` 已完成（2026-12-23，tag `studio/v0.1.1`）：GitHub Releases 发布 `.deb` 与 `SHA256SUMS`，安装渠道支持 Ubuntu 22.04+ / Debian 12+（amd64，GTK3）。已知限制：生产 Provider 已为 0.2.0（移除 `/projects*` 与旧 `/products*`），Studio 0.1.x 登录后组织内项目/产品等业务页面不可用（Web 与 Linux 相同），接口适配留待后续版本；缺少中文字体时显示方块；无签名 APT 仓库与自动更新，其他发行格式与 arm64 留待后续。

### 做

| 项 | 对应文档 | 验收 |
|:---|:---------|:-----|
| 桌面元数据与整合 | 开发者设计第 4.5 节 | runner 窗口标题、背景色与默认/最小窗口尺寸改为产品值；提供 `.desktop`（名称、`Exec`、`Icon`、`Categories`、`StartupWMClass` 与 `APPLICATION_ID` 对齐）、复用/补齐图标（192/512 等）、许可与版权文件；安装后桌面菜单可启动，卸载清理安装文件 |
| 生产构建配置 | 开发者设计第 4.5、10 节 | Linux 包构建时注入生产 `QTCLOUD_API_BASE` 与 `QTCLOUD_AUTH_BASE`，不落回 `127.0.0.1` 默认值；安装版登录与 Provider 请求可用 |
| 依赖与字体 | 开发者设计第 4.5 节 | `.deb` `Depends` 覆盖 GTK3 及运行库（以 `dpkg-shlibdeps` 为准）；在最低支持版本的 Debian/Ubuntu 上验证 `apt install` 能自动解析依赖（`ldd` 只用于当前环境）；默认通过 `Recommends: fonts-noto-cjk` 提供中文字体，若要求 `--no-install-recommends` 环境也保证中文显示则必须内嵌字体或其他可靠方案，并记录最终选择、测试正常与缺字体场景；写清支持范围 Debian/Ubuntu amd64 + GTK3；实测 Linux 令牌存储路径、目录/文件权限（用户私有）、非 root 运行与跨重启持久化，不宣称为系统安全存储 |
| Debian 打包 | 开发者设计第 4.5 节 | 打包脚本生成 `qtcloud-studio_<version>_amd64.deb`：bundle 安装到 `/opt/qtcloud-studio/`，wrapper 或 desktop `Exec` 正确解析 `$ORIGIN/lib`；含 `/usr/share/applications/`、图标、`/usr/share/doc/<pkg>/copyright`（许可信息写 copyright 文件，不在 control 写 `License` 字段）；`control` 含 `Package`、`Version`、`Architecture`、`Maintainer`、`Description`、`Depends`；预发布版本按 Debian 排序规则映射（`alpha.N`→`~alphaN`、`beta.N`→`~betaN`、`rc.N`→`~rcN`，正式无 `~`），同阶段递增与跨阶段排序由脚本测试覆盖，并与 pubspec/tag 一致；制品文件名把 `~` 换成 `.`（GitHub Release 资产名不允许 `~`），`SHA256SUMS` 与实际资产名一致 |
| 发布流水线 | 开发者设计第 4.5 节、AGENTS.md | 新增 `.github/workflows/build-studio-linux.yml`，仅 `on.push.tags: ['studio/**']` 触发（不配置 `branches`/`paths` 过滤，Release 上传只在 tag job 内），`ubuntu-latest` 安装 Linux 构建依赖、锁定与 `deploy-studio.yml` 同版本 Flutter、执行 `flutter analyze`、`flutter test`、`flutter build linux --release`、打包；产出 `.deb` 与 `SHA256SUMS` 并上传对应 GitHub Release（`contents: write`）；Release 创建与资产上传具备幂等性，已有 Release 版本类型/Pre-release 标记不匹配、资产冲突或状态异常时停止并报告，不自动修改已有发布状态；workflow 先合入 `main` 再打 tag |
| 安装渠道与文档 | 开发者设计第 4.5 节 | GitHub Release 提供公开下载链接与 `SHA256SUMS`（仅覆盖发布制品，说明完整性校验不替代发布者身份签名）；README、Studio README 与开发者设计补安装、校验、升级、卸载、支持范围、字体、用户数据边界与安全说明；本机从 Release 资产执行 `sudo apt install ./qtcloud-studio_<version>_amd64.deb` 可安装 |
| 包安全与卸载边界 | 开发者设计第 4.5 节 | 应用由普通用户运行，不以 root 启动；维护脚本不做不必要的系统修改；文件权限符合预期；desktop `Exec` 不包含不可信外部命令；程序文件与系统桌面入口归包管理，用户配置与令牌位于 XDG 用户数据目录（`$XDG_DATA_HOME/com.quanttide.qtcloud_studio/`，普通卸载不清除）并写入文档 |
| 版本与发布收口 | ROADMAP、AGENTS.md | 人类确认是发布前置条件，`release publish -y` 仅跳过交互确认；发布参数使用 `studio/v...`（如 `-v studio/v0.1.1-alpha.1`）；`pubspec.yaml`、CHANGELOG、tag 与 Release 一致；发布前用 `--dry-run` 核对计划并处理或经人类确认 `studio/v0.1.0` Release body 不一致项；不重打 `studio/v0.1.0` |

### 不做

- 签名 APT 仓库、GPG 包或仓库签名与自动升级（下一阶段）；
- Flathub、Snap Store、AppImage、rpm 等其他渠道；
- arm64 等其他架构构建（后续评估）；
- Web 版本改动、`0.2.0` 入口收敛与 `0.3.0`/`0.4.0` 模块工作（不因 `0.1.1` 改变范围）；
- 把 `.deb` 混入 Web 静态站桶（`qtcloud-studio` OSS/CDN）；
- 自动更新器、崩溃上报与静默遥测；
- 为 Linux 单独分叉页面或功能行为。

### 约束

- 本机可用必须来自正式安装渠道发布的包，不以本地 `flutter build` 目录替代交付；
- 第一阶段渠道为公开 GitHub Releases 资产（公开仓库，其他机器可复用）；签名 APT 仓库在后续版本落地，不提前声明；
- 包名与命令统一使用 `qtcloud-studio`；`qtcloud` 保留给 CLI 与未来平台整合包，不用作 Studio 的包名或命令名；
- 不重打 `studio/v0.1.0`；不手动触发 Actions、不创建临时 tag；workflow 先入 `main` 再打正式 tag；正式版由人类确认；
- 生产 API 与身份云基址在构建时注入，禁止把 `127.0.0.1` 默认值带入正式包；
- 包内版本、`pubspec.yaml`、CHANGELOG、tag 一致；预发布版本按 Debian 版本排序映射；
- 只新增 Linux 分发、打包与桌面整合，不扩大 Studio 功能范围；`0.2.0`—`0.4.0` 基线不变，不提前实现 `0.2.0` 入口收敛；
- 桌面端与 Web 端业务行为保持一致；仅允许修复 Linux 专属的窗口、外链、字体与令牌持久化问题；
- 发布前与人类确认包名、应用显示名、版本号（预发布或正式）与发布渠道；

### 验证

```bash
cd src/studio && flutter analyze && flutter test && flutter build linux --release \
  --dart-define=QTCLOUD_API_BASE=<生产 Provider 基址> \
  --dart-define=QTCLOUD_AUTH_BASE=<生产身份云基址>
qtcloud-devops release audit --scope studio
```

本地打包检查：`dpkg-deb -I`/`dpkg-deb -c` 检查包元数据、文件布局与依赖声明；`dpkg-deb -x` 或干净容器验证 `Exec` 与 `$ORIGIN/lib` 可启动；`sha256sum -c` 校验制品。

发布前检查：`qtcloud-devops release publish -v studio/v0.1.1-alpha.1 --dry-run` 核对发布计划；Debian 版本映射与排序由脚本测试与 `dpkg --compare-versions` 覆盖完整序列（alpha/beta/rc/正式与同阶段递增）；人类确认是发布前置条件，`-y` 仅跳过交互确认。

线上验收（`studio/v0.1.1` 之后）：

- GitHub Release `studio/v0.1.1` 存在 `.deb` 与 `SHA256SUMS`，下载链接公开可直接访问，校验通过；
- 在本机从 Release 资产执行 `sudo apt install ./qtcloud-studio_<version>_amd64.deb` 安装成功，不依赖本地构建目录；其他机器使用同一链接可复现安装；
- 桌面菜单与图标出现，启动正常；窗口标题为产品名；`sudo apt remove qtcloud-studio` 后安装文件与桌面入口清理干净，用户数据按约定保留；
- 安装版连接生产 Provider 与身份云：登录、组织分流、项目/产品流程、Markdown 编辑、外链打开系统浏览器正常；中文渲染无方块；令牌跨进程重启保持；
- `Depends` 在干净 Debian/Ubuntu 环境可解析；缺失中文字体时已由依赖或内嵌字体保证；
- 发布一致性：`pubspec.yaml`、CHANGELOG、tag 与 Release body 一致；`release audit --scope studio` 红项已处理或经人类确认；包内无 `127.0.0.1` 配置残留。

## 0.2.0：入口收敛（规划中）

按 [Studio 开发者设计](../../docs/dev-guide/studio.md) 的定位，0.2.0 只完成平台原生层与入口收敛，不纳入集成模块机制。应用以 Provider `GET /apps?surface=studio` 为唯一正本，来自各子系统的概念（办公、编程等）以应用条目登记并保留领域词；不引入职能、工作类型、类型目录等额外概念；项目看板与项目/资源页面随 Provider `/projects*` 下线退出 Studio。

### 做

| 项 | 对应文档 | 验收 |
|:---|:---------|:-----|
| 入口边界与导航 | 开发者设计第 1、2、3、5 节 | 侧边栏为概览、应用、设置；移除项目看板、产品看板与产品详情；职责边界与不做清单落文档 |
| 应用目录正本 | 开发者设计第 2、8 节 | 应用入口页读取 `GET /apps?surface=studio`；办公、编程等子系统概念以应用条目登记并保留名称与说明；不新增类型目录、职能或工作类型模型 |
| 应用入口 | 开发者设计第 5.2、9.3 节 | 列表展示名称、说明与状态；单元入口地址取自 Provider App 记录；客户端按明确的协议、主机名及端口白名单校验，校验失败时禁止跳转并显示可读错误；不接受未经验证的 URL 参数作为跳转目标；`live` 在新标签打开单元入口，`planned` 提示“暂未开放”；取消产品详情页、不嵌入；组织可见性未提供前如实标注为平台清单 |
| 项目看板退出 | 开发者设计第 11 节 | 项目看板与项目/资源页面随 Provider `/projects*` 下线退出 Studio；内容能力由 qtcloud-work 的应用入口承接；不保留新旧模型 |
| 跨入口跳转与回跳 | 开发者设计第 2、5.1 节 | 跳转携带 `organization`、`return_to`、`app_id`；`app_id` 与当前打开的应用条目一致，`organization` 为当前用户可访问组织；`return_to` 仅接受 Studio 内部合法路由白名单，非法或缺失时回到应用入口页；回跳按服务端授权恢复组织上下文，不只凭 URL 参数判断权限；单元不可用给出可读失败且 Studio 核心流程可用 |
| 概览调整 | 开发者设计第 9.2 节 | 移除项目与产品看板数量统计；展示当前组织、应用快捷入口；最近活动有真实数据后再展示 |
| 文档同步 | 页面参考与开发者设计 | 同步 README、CHANGELOG 与页面参考的现行/规划标注；区分已具备与待建能力 |

### 不做

- 发现入口与平台全量产品目录（归 Site）；
- 单元页面嵌入（iframe、卡片、内嵌页面）；
- 自建账号、组织、权限求值、领域对象、搜索与通知；
- 不引入职能、工作类型、类型目录等概念，不复制领域模型；
- 集成模块机制与子系统功能页面（留给 0.3.0 / 0.4.0）；
- 应用目录写面（管理口令，属平台管理）；
- 成员管理（等 Membership API）；
- 旧 `/projects*`、`/products*` 与新旧模型并存。

### 约束

- 遵守入口原则：应用是唯一跨单元概念、界面可委托且领域不转移、契约厚于界面、权限单一求值、上下文随行、诚实可退出；以开发者设计第 2.1 节的入口反例测试（前四条）验收；
- 应用组织可见性、最近活动审计未具备前不声明、不铺假数据；文档区分已具备与待建；
- 路由沿用 Hash 策略；跨入口跳转使用新标签，深链刷新不 404；
- 版本节奏：先确认 `/apps?surface=studio` 切换与 Provider `/projects*` 下线进度，再落页面；正式版由人类确认。

### 验证

```bash
cd src/studio && flutter analyze && flutter test && flutter build web --release
qtcloud-devops release audit --scope studio
```

线上验收（`studio/v0.2.0` 之后）：

- 侧边栏为概览、应用、设置，旧项目与产品入口不再出现；
- 走通概览 → 应用 → 打开 `live` 应用并跳转与回跳 → 设置；办公、编程等应用条目在同一列表；
- 应用页 `live` 在新标签打开单元入口、`planned` 提示暂未开放，应用页不嵌入单元页面；应用入口地址取自 Provider App 记录并通过协议、主机名及端口白名单校验，校验失败禁止跳转并显示可读错误，未验证 URL 参数不能作为跳转目标；
- 跳转参数 `organization`、`return_to`、`app_id` 正确传递；`app_id` 与当前打开的应用条目一致，`organization` 为当前用户可访问组织；非法或缺省 `return_to` 不跳转外部 URL 并回到应用入口页；不得仅凭参数认为用户有权限；
- 四条反例测试通过：`apps` 新增 `live` 应用无需改客户端即出现在应用入口页；模块未编译时不显示不存在的内部页面；同一操作权限、审计与数据归属同一权威服务；应用与功能名称保留领域词、跳转后组织与 App 上下文保持。

## 0.3.0：建立模块集成机制（规划中）

按 Studio 开发者设计的分层承载模型，在 Studio Shell 内建立编译期 Feature Package 机制，让子系统贡献适合集中使用的页面模块；领域所有权仍归子系统。子系统对所属 Feature Package 的源代码负责，Studio 维护者对 Shell、平台基础设施及最终客户端组合负责（Monorepo 下以目录所有权与代码审查区分维护责任）；本版本优先把模块契约（生命周期、版本兼容性与 API Client 边界）设计扎实。

### 做

| 项 | 对应文档 | 验收 |
|:---|:---------|:-----|
| Feature Package 规范 | 开发者设计第 4 节 | 明确 Studio Shell、`studio_core`、`studio_apps` 与各子系统模块的结构；模块独立依赖所属子系统 API 契约；不跨模块访问领域模型 |
| 模块归属与依赖 | 开发者设计第 4 节 | 子系统对所属 Feature Package 的源代码负责，Studio 维护者对 Shell、平台基础设施及最终客户端组合负责；Studio 通过版本化依赖引入模块；采用 Monorepo 时通过目录所有权与代码审查规则区分维护责任；独立仓库或 Monorepo 由工程组织决定 |
| 模块注册与生命周期 | 开发者设计第 4.2 节 | 静态能力（`appId`、路由、导航）与运行时能力（`initialize`、`dispose`）分开；初始化失败该模块显示局部错误状态不影响 Studio 启动；运行异常隔离在模块页面；释放失败不影响其他模块与 Shell；支持重新进入或初始化，不要求重启 Studio；退出释放资源；不能覆盖平台级路由；只能经 `StudioContext` 访问当前组织与账号 |
| 模块隔离与生命周期状态机 | 开发者设计第 4.2 节 | 页面构建异常与异步运行异常分别处理；明确错误归属优先级：模块自身页面构建/运行异常模块局部隔离，Shell/路由/认证/组织上下文等平台错误交由 Shell 统一处理，无法可靠判断归属的错误不默认归为模块错误；模块错误状态不覆盖 Shell 全局错误状态；模块异常处理不得吞掉 Shell 级错误或系统级错误；局部错误状态保留错误上下文与诊断信息，并允许重新进入模块恢复；`dispose` 具备幂等性，释放失败记录模块局部错误与诊断并定义重试或资源隔离策略；旧实例资源状态未确认前不得创建新实例；初始化与释放有明确状态转换并可测试；重新初始化前清理上一次失败实例资源 |
| Module API 版本与兼容性 | 开发者设计第 4.3 节 | 约定 Module API 接口版本、Flutter SDK 兼容范围、模块依赖固定或受控版本范围；编译前检查兼容性，发布前运行集成测试；不兼容模块不进入正式构建 |
| 模块路由注册 | 开发者设计第 4、5 节 | 集成页面挂载在 `/#/organizations/<org>/apps/<app_id>/...`；模块未编译进当前客户端时不显示内部页面，回退外部入口或提示更新客户端 |
| 导航贡献 | 开发者设计第 5 节 | 一级入口对应 Provider 中登记的 App，名称取自 App 记录；二级导航由模块贡献；无集成模块的 App 只出现在应用入口页 |
| `app_id` 关联 | 开发者设计第 4.1 节 | Feature Module 与 Provider `apps` 的 `id` 稳定关联；不为功能新建目录，不要求 Provider 增加功能目录 |
| 统一上下文 | 开发者设计第 4、6 节 | 统一账号、当前组织与 `access_context`；模块不自建组织选择器；统一认证与错误处理 |
| 统一 API Client 边界 | 开发者设计第 4.4 节 | 只统一基础设施（HTTP 生命周期、Token 注入、组织上下文、超时重试、错误分类、日志追踪）；各子系统维护自己的领域 API Client；不演变为跨领域 SDK |
| 组织可见性与模块判断 | 开发者设计第 6 节 | 四层判断的执行位置与模块消费接口明确：应用存在（Provider App 目录）、组织开放（Provider 组织可见性）、模块已编译（Studio 构建清单）、功能访问（子系统权限服务）；0.3.0 不要求权威服务已提供组织可见性与功能权限数据，缺失能力时明确不可用/未提供，不默认放行；真实权限集成留 0.4.0 |
| 权限与审计边界 | 开发者设计第 6 节 | 明确权限能力由权威服务提供，模块消费服务端能力并展示；具体操作由 Provider 再次授权，业务审计由权威服务记录；0.3.0 建立接口与责任约束，不要求完成真实权限服务集成 |

### 不做

- 运行时微前端、iframe、跨窗口消息与动态模块加载；
- 动态插件市场；
- 将统一 API Client 做成跨领域 SDK 或第二个领域聚合层；
- 新建职能、工作类型或功能目录；
- 模块自建账号、组织或权限模型；
- 复制领域模型，或在 Studio 内实现第二套业务规则；
- 独立应用页面嵌入 Studio。

### 约束

- 采用 Flutter Web 编译期模块组合，Studio 统一构建、测试与发布；
- 子系统对所属 Feature Package 的源代码负责，Studio 维护者对 Shell、平台基础设施及最终客户端组合负责；采用 Monorepo 时，通过目录所有权与代码审查规则区分维护责任；
- 集成模块的 UI 更新需经 Studio 构建和发布，不能因子系统单独部署 Provider 而独立更新；
- 集成功能必须由所属子系统提供正式 API 契约，Studio 不通过底层接口自行拼凑；
- 模块规范形成可测试的生命周期状态机与异常隔离约定，不以方法名替代隔离实现；
- 从第一版就建立 Module API 版本契约与兼容性校验；不兼容模块不能进入正式构建；
- `0.3.0` 可在权限服务尚未完善时运行；缺失权限能力必须明确不可用而不默认放行；
- 版本节奏：先建立模块规范、生命周期与兼容性契约，再选首个试点功能；`0.2.0` 不扩大范围；正式版由人类确认。

### 验证

```bash
cd src/studio && flutter analyze && flutter test && flutter build web --release
qtcloud-devops release audit --scope studio
```

线上验收（`studio/v0.3.0` 之后）：

- 存在集成模块且已编译的 App 在侧边栏展开一级入口并显示二级功能；无模块的 App 只出现在应用入口页；
- 模块未编译进当前客户端时回退外部入口或提示更新，不展示不存在的内部页面；
- 各模块共用统一账号、当前组织与 `access_context`，没有自建组织选择器；
- 集成页面通过所属子系统正式 API 契约读写，权限与审计由权威服务执行；
- 模拟模块初始化失败、运行异常与释放失败：仅该模块显示局部错误状态，Shell 与其他模块正常；重新进入或初始化可恢复，不要求重启 Studio；
- 页面构建异常与异步运行异常分别由模块范围处理，模块错误状态不覆盖 Shell 全局错误状态；错误归属按平台/模块边界处理，无法判断归属的错误不默认归模块；模块异常处理不吞掉 Shell 级错误或系统级错误，局部错误保留错误上下文并允许重新进入恢复；dispose 幂等，释放失败记录局部错误并定义重试或资源隔离策略，旧实例资源未确认前不创建新实例；生命周期状态转换与失败实例资源清理可测试；
- 组织可见性或功能权限接口缺失时显示明确的不可用/未提供状态，不默认放行；权限服务未落地时可运行；
- 架构反例通过：模块初始化失败或运行异常不影响 Studio 登录、组织切换与应用入口；子系统升级 Provider 不需修改 Studio 代码（API 契约不兼容除外）；Module API 升级时不兼容模块不能进入正式构建。

## 0.4.0：首个功能集成试点——身份云用户名单（规划中）

选择身份云用户名单作为首个集成模块试点，验证模块机制、组织上下文、权限、审计与发布流程。

### 做

| 项 | 对应文档 | 验收 |
|:---|:---------|:-----|
| 身份云正式契约 | 开发者设计第 4、7 节 | 身份云提供用户名单查询、搜索、筛选、分页的接口语义（排序字段与方向、页码或游标机制、总数返回策略（必返、可选或不提供），查询条件与分页条件的组合方式，以及分页期间数据变化时的一致性语义与游标稳定性、失效处理），修改资料、禁用账号的业务校验、权限判定与审计的正式 API 契约 |
| 身份云页面模块 | 开发者设计第 4、5 节 | 身份云维护 `identity_module` Flutter Package，注册 `app_id: identity-cloud` 与用户名单页面；组织成员页面不在本次试点范围 |
| Studio 统一承载 | 开发者设计第 5、9.4 节 | Studio Shell 提供统一布局、路由与导航，模块页面在集成区渲染 |
| 权限与组织上下文 | 开发者设计第 6 节 | 使用权威服务的组织可见性与功能权限能力；查看用户、修改资料、禁用账号按服务端能力分别控制；Provider 再次授权；共用组织上下文；真实权限集成在此验证 |
| 审计归属 | 开发者设计第 6 节 | 用户名单操作由身份云 Provider 记录审计，Studio 不重复实现审计；统一审计列表不在本版本范围 |
| 专业入口保留 | 开发者设计第 1 节 | 认证策略、OAuth 客户端管理等专业功能继续使用身份云自己的入口，从“更多功能”跳转 |
| 发布验证 | 开发者设计第 4 节 | 模块随 Studio 统一构建、测试与发布；验证模块 UI 更新需经 Studio 发布 |

### 不做

- 在 Studio 内复刻用户管理业务规则、数据存储或权限判定；
- 模块直接依赖身份云 Provider 的内部实现或底层接口；
- 把认证策略设计等专业工作流搬进 Studio；
- 组织成员页面（另立试点范围）；
- 统一审计列表或审计平台建设（本版本只验证审计归属）；
- 为集成功能新增功能目录或跨单元分类。

### 约束

- 上述身份云功能为架构示例，不代表身份云当前已经提供；以身份云正式契约为准；
- 试点范围只覆盖用户名单（查询/搜索/筛选、修改资料/禁用账号）；组织成员与统一审计列表不在范围；
- 分页契约需明确排序字段与方向、页码或游标机制、总数返回策略（必返、可选或不提供），以及查询条件与分页条件的组合方式；明确分页期间数据变化时的一致性语义与游标稳定性、失效处理（不要求快照分页，但须明确接口保证与不保证的内容）；只验收页面分页表现不算完成；
- 权限区分“应用是否登记、是否向组织开放、是否有权访问功能、是否有权执行操作”四层；
- 模块不自建组织选择器或保存独立的当前组织状态；
- 版本节奏：身份云先提供正式契约与模块，再发 Studio 试点版；正式版由人类确认。

### 验证

```bash
cd src/studio && flutter analyze && flutter test && flutter build web --release
qtcloud-devops release audit --scope studio
```

线上验收（`studio/v0.4.0` 之后）：

- 在 Studio 侧边栏进入身份云用户名单，完成查询、搜索、筛选与分页，依据正式 API 契约验证（含分页期间数据变化时的一致性语义与游标失效处理）；
- 在正式契约提供的前提下，完成修改资料、禁用账号操作；查看、修改、禁用分别按服务端能力控制与授权；
- 无权限操作由 Provider 拒绝并给出可读错误，界面按服务端能力展示；
- 认证策略等专业功能从“更多功能”进入身份云自己的界面；
- 组织切换后各集成页面使用同一当前组织；
- 审计归属验证：用户名单相关操作由身份云 Provider 记录审计，Studio 不重复实现（统一审计列表不在本版本范围）。

## 0.1.0-alpha.3：以组织为第一层的项目看板与产品看板

按新信息架构重构 Studio：以 Organization（组织）为第一层组织单位，组织下设置项目看板与产品看板；Provider 当前以租户作为隔离单位，Studio 暂将租户映射为组织。

### 做

| 项 | 对应文档 | 验收 |
|:---|:---------|:-----|
| 导航与组织壳 | 开发者设计第 1、2 节 | 侧边栏为概览、项目看板、产品看板、设置；顶栏保留组织切换与个人菜单；224px 侧边栏与窄屏抽屉 |
| 概览页 | 开发者设计第 3.1 节 | 展示当前组织、项目看板与产品看板数量及最近更新对象；最近活动诚实标注待接入 |
| 项目看板与新建 | 开发者设计第 3.2 节 | 列表展示名称、说明、分类数、更新时间；新建表单校验项目名并处理重名 |
| 项目详情与分类 | 开发者设计第 3.2 节 | 概览、分类、资源选项卡；分类按词表启用、空分类可停用、非空分类不可停用 |
| 资源分页与编辑 | 开发者设计第 3.2 节 | 按名称排序分页、上一页/下一页、Markdown 编辑器、乐观锁冲突提示与重新加载 |
| 产品看板 | 开发者设计第 3.3 节 | 产品列表与详情，只读展示 Provider 产品入口清单（`surface=studio`） |
| 设置页 | 开发者设计第 3.4 节 | 只读展示组织名称、标识、角色与状态 |
| Repository 层 | 开发者设计第 5 节 | `OrganizationRepository`、`ProjectRepository`、`ProductRepository` 全部接入 Provider，页面无 Mock 数据 |
| 测试与文档 | 页面参考与开发者设计 | 覆盖分流、导航、项目/分类/资源/产品流程、乐观锁与 Provider 端点；同步 README、CHANGELOG 与路线图 |

### 不做（留给后续）

组织产品写接口与详情字段（等领域模型确定）；Membership API 与成员管理页面；真实登录态与 `qtcloud-auth` 令牌接入；操作记录（Recent Activity）真实数据；重型状态管理库。

### 约束

- 遵守 `AGENTS.md` 交互设计原则：正文 `≥ 14px`、辅助文字 `≥ 12px`；主行动唯一；动作有回应；不演戏（Mock 数据诚实标注）；
- 路由使用 Hash 策略，保证阿里云 OSS 静态托管下任意子路由刷新不 404；
- 页面不直接依赖硬编码常量，统一经 Repository 注入，便于切到 Provider API。

## 验证

```bash
cd src/studio && flutter analyze && flutter test && flutter build web --release
qtcloud-devops release audit --scope studio
```

线上验收（`studio/v0.1.0-alpha.3` 之后）：

- 打开 `studio.cloud.quanttide.com` 按单/多/无组织场景走通分流、切换组织、刷新子路由不 404；
- 以示例组织走通概览 → 项目看板 → 新建项目 → 详情 → 分类启停 → 资源分页与编辑 → 产品看板 → 设置；
- 按 `AGENTS.md` 十二条原则完成整屏走查与自评分。
