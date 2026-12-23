# studio v0.1.1 TODO

目标：Linux 桌面正式安装渠道。第一阶段经 GitHub Releases 发布 `.deb` 与 `SHA256SUMS`，先在本机从正式安装渠道跑通，后续机器复用同一渠道。

范围边界：

- `0.1.1` 是现有功能的 Linux 桌面发行形态，不是新的产品功能版本；
- 不提前实现 `0.2.0` 入口收敛；Linux 包只改变交付渠道，不改变现有业务功能范围；
- 桌面端与 Web 端业务行为保持一致；仅允许修复 Linux 专属的窗口、外链、字体与令牌持久化问题；
- 范围与验收以 [ROADMAP](ROADMAP.md) 的 `0.1.1` 与 [Studio 开发者设计](../../docs/dev-guide/studio.md) 第 4.5 节为准。

版本序列（顺序推进；每个版本都是真实发布 tag，由 `qtcloud-devops release publish` 创建）：

- `studio/v0.1.1-alpha.1`：打通正式渠道的最小闭环（已发布；资产名与 `SHA256SUMS` 不一致，验收转入 alpha.2）
- `studio/v0.1.1-alpha.2`：修复制品资产名与 `SHA256SUMS` 一致性，完成 alpha 最小闭环验收
- `studio/v0.1.1-beta.1`：安装包可用与桌面整合
- `studio/v0.1.1-rc.1`：冻结与干净环境验收
- `studio/v0.1.1`：正式版（人类确认后发布）

通用约束：

- 正式版必须经人类确认，AI 不自行发布正式版；人类确认是发布前置条件，`release publish -y` 只是执行工具的非交互参数，不能替代人类确认；
- 发布命令的版本参数必须带 scope 前缀：`-v studio/v0.1.1-alpha.1`（裸 `0.1.1-alpha.1` 会被工具以“版本号格式错误”拒绝）；
- 不重打 `studio/v0.1.0`；不手动触发 GitHub Actions，不创建临时 tag；
- workflow 与打包脚本先合入 `main` 并推送，再打 tag；
- 发布前核对 tag、GitHub Release、CHANGELOG、制品与文档一致，发现不一致先停下与人类确认；
- 每个预发布阶段可以使用同阶段递增序号（`alpha.2`、`beta.2`、`rc.2`），不重打已推送 tag。

## 发布前置核查（alpha.1 前必须完成）

### 已核查（2026-12-23）

- [x] `qtcloud-devops release publish` 的 `-v` 在 monorepo 中必须为 `scope/vX.Y.Z[-prerelease]`：`-v studio/v0.1.1-alpha.1 --dry-run` 通过；`-v 0.1.1-alpha.1` 报“版本号格式错误”。所有发布命令统一写 `studio/v...`。
- [x] `--yes/-y` 的 help 语义是“跳过用户确认”，只是执行参数，不是人类授权。
- [x] 历史 studio 预发布：`studio/v0.1.0-alpha.3`、`studio/v0.1.0-beta.1` 的 GitHub Release 已标记 `Pre-release`；历史发布提交包含 `src/studio/pubspec.yaml` 与 `src/studio/CHANGELOG.md` 更新。**修正（2026-12-23 实测）**：当前 `qtcloud-devops 0.12.0-alpha.4` 的 `release publish` 不会自动改 `pubspec.yaml`（仅改 `Cargo.toml`/`pyproject.toml`），且会校验工作区版本与目标一致；dart scope 发布前须手动升 `pubspec.yaml` 并提交。`--dry-run` 文案“将更新 Cargo.toml/pyproject.toml 版本号”为通用文案。
- [x] 现有 Actions 触发：`deploy-studio.yml`、`build-studio-ios.yml` 均为 `on.push.tags: ['studio/**']`，无 `branches`/`paths` 过滤；预发布 tag 也会触发生产 Web 部署与 iOS 构建。
- [x] 历史发布不一致：`studio/v0.1.0` 的 GitHub Release body 与 CHANGELOG 不同步；`studio/v0.1.0-alpha.2` 无同名 Release。
- [x] 已确认包名 `qtcloud-studio`：`qtcloud` 保留给 CLI（`src/cli` 的 `qtcloud` 命令）与未来平台整合包；安装目录 `/opt/qtcloud-studio/`、命令 `/usr/bin/qtcloud-studio`、桌面入口 `qtcloud-studio.desktop`。
- [x] Linux 令牌存储已定位：`shared_preferences_linux` 经 `path_provider_linux` 取 GApplication ID（`com.quanttide.qtcloud_studio`），预期写入 `$XDG_DATA_HOME/com.quanttide.qtcloud_studio/shared_preferences.json`（默认 `~/.local/share/...`），为明文 JSON，不是系统密钥环/安全存储；运行时实际路径、权限与持久化在 beta 阶段实测确认。

### 待确认 / 执行

- [x] alpha.1 前再次执行并逐项核对 `qtcloud-devops release publish -v studio/v0.1.1-alpha.1 --dry-run`（2026-12-23）：dry-run 只展示计划（不校验 `pubspec.yaml`）；实际执行时因“pubspec.yaml: 版本 0.1.0 与目标 0.1.1-alpha.1 不一致”中止；手动升 `pubspec.yaml` 后发布成功。
- [x] 已确认接受现有预发布部署行为：`0.1.1-alpha.1/beta/rc` 同样触发 `deploy-studio.yml` 生产 Web 部署与 `build-studio-ios.yml`；`0.1.1` 不修改现有两条 workflow 触发条件。
- [x] 已由人类确认：历史审计不一致作为既有遗留记录处理，不改写 `studio/v0.1.0` Release body；`studio/v0.1.0-alpha.2` 无同名 Release 保持警告。
- [x] 已确认：应用显示名“量潮云 Studio”；第一阶段渠道 GitHub Releases `.deb` + `SHA256SUMS`（不混入 OSS/CDN Web 桶）；架构 `amd64`；支持范围 Debian/Ubuntu + GTK3；字体默认通过 `Recommends: fonts-noto-cjk`，是否内嵌字体由 beta 实测决定。
- [x] 已确认生产基址：Provider `https://api.quanttide.com/qtcloud`，身份云 `https://api.quanttide.com/qtcloud-auth`；仓库级 vars 未设置时使用该默认值，Linux workflow 沿用同一 `vars.* || 默认值` 表达式；第一阶段只提供 `SHA256SUMS`，不做 GPG 签名，文档如实说明只用于完整性校验。
- [x] 已确认 `studio/v0.1.0..HEAD` 的未发布提交（文档、iOS 登录持久化/外链）随 `0.1.1` 进入 CHANGELOG，且不提前引入 `0.2.0`—`0.4.0` 变更。
- [x] 确认工作区干净、`main` 已推送；本实现的 workflow 与打包脚本随本次提交进入 `main`。

## Debian 版本映射与排序规则

| SemVer | Debian `Version` | 制品/资产文件名 |
|:-------|:-----------------|:-----------------|
| `0.1.1-alpha.1` | `0.1.1~alpha1` | `qtcloud-studio_0.1.1.alpha1_amd64.deb` |
| `0.1.1-alpha.2` | `0.1.1~alpha2` | `qtcloud-studio_0.1.1.alpha2_amd64.deb` |
| `0.1.1-beta.1` | `0.1.1~beta1` | `qtcloud-studio_0.1.1.beta1_amd64.deb` |
| `0.1.1-rc.1` | `0.1.1~rc1` | `qtcloud-studio_0.1.1.rc1_amd64.deb` |
| `0.1.1` | `0.1.1` | `qtcloud-studio_0.1.1_amd64.deb` |

- `~` 的排序语义保证预发布低于正式版；同阶段序号递增（`alpha.2` > `alpha.1`）。
- GitHub Release 资产名不允许 `~`（上传时会被替换为 `.`），所以制品文件名主动把 `~` 换成 `.`（打包脚本 `--map-asset-version`），`control` 的 `Version` 仍保留 `~`；`SHA256SUMS` 中的文件名与实际资产名一致，下载后 `sha256sum -c` 才可通过。
- 打包脚本内置映射，并用脚本测试与 `dpkg --compare-versions` 覆盖完整序列：`0.1.1~alpha1 < 0.1.1~alpha2 < 0.1.1~beta1 < 0.1.1~rc1 < 0.1.1`，以及 `beta.1 < beta.2`、`rc.1 < rc.2`；不能只测试 alpha.1。

## 通用发布门禁（每个 alpha / beta / rc / 正式 tag 都执行）

- [ ] 工作区干净，改动已提交并推送到 `main`；tag 指向的提交包含所需 workflow、打包脚本与桌面元数据。
- [ ] `cd src/studio && flutter analyze && flutter test`
- [ ] `flutter build linux --release`，注入生产 `QTCLOUD_API_BASE` 与 `QTCLOUD_AUTH_BASE`，不使用 `127.0.0.1` 默认值。
- [x] 打包脚本生成 `.deb` 与 `SHA256SUMS`（仅覆盖发布制品，如 `qtcloud-studio_<Debian版本>_amd64.deb`，资产名 `~`→`.`）；`dpkg-deb -I`/`dpkg-deb -c` 检查元数据与布局；`sha256sum -c` 自检。
- [ ] 人类确认发布（记录确认人、时间与方式）；确认后执行 `qtcloud-devops release publish -v studio/<version> -y` 完成版本号、CHANGELOG、提交、tag、push 与 GitHub Release；`-y` 仅跳过交互确认，不替代人类确认。发布前先手动升 `pubspec.yaml` 版本并提交（工具不会改 pubspec，且会校验工作区版本与目标一致）。
- [ ] Actions `build-studio-linux.yml` 成功；GitHub Release 有 `.deb` 与 `SHA256SUMS`，预发布版本标记为 Pre-release，Release body 与 CHANGELOG 一致。
- [ ] `qtcloud-devops release audit --scope studio` 与 `qtcloud-devops status` 检查；只允许已由人类确认的历史遗留项。
- [ ] 记录本次制品名、下载 URL、sha256 与验收结论。

## v0.1.1-alpha.1：打通正式渠道（最小闭环）

目标：打通 `flutter build linux` → `.deb` → GitHub Release → 本机 `apt install` 的最短闭环。

验收边界：只要求可安装、可启动、可校验，安装后能到登录页；完整业务验收、升级/卸载与干净环境验收留给 beta / rc。通用发布门禁中的 analyze / test / 构建 / 打包 / 发布 / 审计仍必须通过。

- [x] runner 产品值：窗口标题/应用显示名“量潮云 Studio”、背景色 `#F7F8FA`、默认 1280×720 与最小 800×600；`APPLICATION_ID` 与 `StartupWMClass` 对齐（`src/studio/linux/runner/my_application.cc`）。
- [x] 新增打包脚本：bundle 安装到 `/opt/qtcloud-studio/`；`control`（`Package`、`Version`、`Architecture`、`Maintainer`、`Description`、`Depends` 初版；不写 `License` 字段，许可信息写入 Debian copyright 文件）；wrapper `/usr/bin/qtcloud-studio` 与 desktop `Exec` 正确解析 `$ORIGIN/lib`；`/usr/share/applications/qtcloud-studio.desktop`；图标复用 `web/icons/Icon-192.png`、`Icon-512.png`；`/usr/share/doc/qtcloud-studio/copyright`（`src/studio/linux/packaging/package_linux.sh`）。
- [x] 按上节实现并测试完整 Debian 版本映射与排序（`src/studio/linux/packaging/test_version_mapping.sh` 覆盖 alpha/beta/rc/正式与同阶段递增）。
- [x] 本地验证（2026-12-23）：版本映射测试通过；`desktop-file-validate` 通过；`flutter build linux --release` 成功；`package_linux.sh` 生成 `qtcloud-studio_0.1.0_amd64.deb` 与 `SHA256SUMS`；`dpkg-deb -I`/`-c`、`sha256sum -c`、`apt-get -s install` 依赖解析通过；Xvfb 下启动保持运行。
- [x] 新增 `.github/workflows/build-studio-linux.yml`：
  - 仅使用 `on.push.tags: ['studio/**']`（与现有两条一致；不配置 `branches` 或 `paths` 过滤；Release 创建/上传只在 tag 触发的 job 内执行；后续如需分支检查另建独立 workflow，不与 Release 逻辑混用）。
  - `ubuntu-latest`，安装 `clang cmake ninja-build pkg-config libgtk-3-dev liblzma-dev`；Flutter 版本与 `deploy-studio.yml` 一致（当前 `3.44.8`，验证可用）；注入生产 `--dart-define`；执行 `flutter analyze`、`flutter test`、`flutter build linux --release`；打包生成 `.deb` 与 `SHA256SUMS`；`contents: write`；先 `gh release view || gh release create` 兜底再上传资产；确认预发布 Release 标记正确。
  - Release 创建与资产上传具备幂等性：Release 已存在且资产不存在时允许补传；同名资产固定为覆盖（`--clobber`）；已有 Release 的版本类型/Pre-release 标记不匹配或处于 draft 时停止并报告，不自动修改已有 Release 状态；上传失败可重试，不产生重复或残缺资产；不得把正式 Release 自动改成预发布或反之。
- [x] 观察 tag 推送确实触发该 workflow（2026-12-23）：`studio/v0.1.1-alpha.1` 推送触发 `Build Studio Linux`（success）、`Build Studio iOS`、`Deploy Studio`（success）；未出现“提交触发但无 Release”或“tag 推送未运行”。
- [x] 预发布 tag 的副影响已按前置确认处理（已确认接受当前行为，不修改现有 workflow 触发条件）。
- [x] 人类确认（2026-12-23，对话“同意，开始发布”）后执行 `qtcloud-devops release publish -v studio/v0.1.1-alpha.1 -y` 成功；Release 为 Pre-release、body 与 CHANGELOG 一致；`build-studio-linux.yml` success。实际发布时发现 `release publish` 不会更新 `pubspec.yaml`，已手动升版并提交后完成发布。
- [ ] 本机从 Release 资产安装（转入 alpha.2：alpha.1 下载资产的 `SHA256SUMS` 与实际资产名不一致，`sha256sum -c` 失败；见下节）。
- [ ] 确认安装包不依赖本地构建路径；整理 alpha 阻塞项进入 beta。

## v0.1.1-alpha.2：修复制品资产名与 SHA256SUMS 一致性（最小闭环收尾）

问题（2026-12-23 实测，`studio/v0.1.1-alpha.1`）：GitHub Release 资产名不允许 `~`，上传时被替换为 `.`（`qtcloud-studio_0.1.1.alpha1_amd64.deb`），而 `SHA256SUMS` 仍写 `qtcloud-studio_0.1.1~alpha1_amd64.deb`，下载后 `sha256sum -c` 失败（哈希本身一致，仅文件名不匹配）。按纪律不重打 `alpha.1`，以 `alpha.2` 交付修复。

- [x] 打包脚本：`control` 的 `Version` 保留 `~` 排序（如 `0.1.1~alpha1`），制品文件名用 GitHub 安全名（`~`→`.`，`--map-asset-version`），`SHA256SUMS` 记录实际资产名（`package_linux.sh`）。
- [x] 测试：`test_version_mapping.sh` 覆盖 alpha/beta/rc/正式资产名映射，并断言不含 `~`。
- [x] workflow：`Inspect package` 拦截含 `~` 的 `.deb` 文件名，避免再次上传不一致资产。
- [x] 文档：开发者设计 4.5、ROADMAP 与 TODO 补资产名映射与 `release publish` 不自动改 `pubspec.yaml` 的约束。
- [x] 手动升 `src/studio/pubspec.yaml` 至 `0.1.1-alpha.2`、补 `src/studio/CHANGELOG.md` 段落，提交推送 `main`（commit `a8366c8`）；本地复跑 `test_version_mapping.sh`、`flutter analyze`、`flutter test`、打包自检（生成 `qtcloud-studio_0.1.1.alpha2_amd64.deb`，`sha256sum -c` OK，`Version: 0.1.1~alpha2`）。
- [x] 人类确认（2026-12-23，对话“继续”）后执行 `qtcloud-devops release publish -v studio/v0.1.1-alpha.2 -y`；`build-studio-linux.yml` success（run 51308301279）；`Deploy Studio` success；`Build Studio iOS` 仍在 macOS runner 排队（不阻塞 alpha 最小闭环）。
- [x] 从 GitHub Release 下载（`studio/v0.1.1-alpha.2`，Pre-release）：`qtcloud-studio_0.1.1.alpha2_amd64.deb`、`SHA256SUMS`；`sha256sum -c SHA256SUMS` 通过（`22a924ccac45641b38f2b251bcf50a13957c9a898ced79c403c6e3e9c83d0101`）；`dpkg-deb -f`：`Package: qtcloud-studio`、`Version: 0.1.1~alpha2`、`Architecture: amd64`；Release body 与 CHANGELOG `[0.1.1-alpha.2]` 一致。
- [x] 本机从 Release 资产安装（2026-12-23）：`sudo apt-get install -y ./qtcloud-studio_0.1.1.alpha2_amd64.deb` 成功（仅新增 qtcloud-studio，中文字体已在本机）；`dpkg -l qtcloud-studio` 为 `0.1.1~alpha2`；`desktop-file-validate` 通过；`dpkg -L` 布局符合 `/opt/qtcloud-studio/`、`/usr/bin/qtcloud-studio`、`/usr/share/applications/qtcloud-studio.desktop`、图标与 copyright；`/usr/bin/qtcloud-studio` 与 `gtk-launch qtcloud-studio`（经 .desktop `Exec`）均可启动；窗口标题为“量潮云 Studio”、WM class 为 `com.quanttide.qtcloud_studio`，窗口截图可见登录页（账号/密码/登录）与中文渲染。注：无 GL 的 Xvfb 下进程存活但窗口不显示（first-frame 未触发）；真实验收在 Wayland 会话启动（默认 Wayland 进程存活），窗口/标题/登录页以 `GDK_BACKEND=x11`（XWayland）核对。
- [x] 确认安装包不依赖本地构建路径（资产全部来自 Release 下载）：记录证据：Release `https://github.com/quanttide/qtcloud/releases/tag/studio/v0.1.1-alpha.2`、sha256 `22a924cc...`、CI run 51308301279；`release audit --scope studio` 4/5（仅历史项 `studio/v0.1.0` body 红，已由人类确认；`v0.1.0-alpha.2` 无 Release 警告）。alpha 阻塞项：无；新发现进入 beta：`~/.local/share/com.quanttide.qtcloud_studio` 目录权限实测 `0775`（umask 002）需收紧为 `0700` 并实测 `shared_preferences.json` 权限。

## v0.1.1-beta.1：安装包可用与桌面整合

目标：安装包达到本机日常可用，完成桌面整合、运行库与字体收口、生产连接、升级卸载边界与首轮完整验收。

- [x] 桌面整合完善（2026-12-23）：图标由 `web/icons/Icon-512.png` 生成 32/48/64/128/256，连同 192/512 安装到 `hicolor/<size>x<size>/apps/`；desktop 补 `Version`、`GenericName`、`Keywords`、`Categories=Office;ProjectManagement;`、`StartupNotify=false` 等字段；`desktop-file-validate` 通过；CI `Inspect package` 校验 desktop 与全部图标；安装后图标路径与 `gtk-launch qtcloud-studio` 验证通过；卸载后图标/desktop 清理（见卸载项）。
- [x] 运行库依赖收口（2026-12-23）：`dpkg-shlibdeps` 给出 `Depends`（最小版本 + t64 备选）已写入 `package_linux.sh`；在 Ubuntu 22.04、Ubuntu 24.04、Debian 12 容器验证 `apt install --no-install-recommends` 成功且 `LD_BIND_NOW=1` 符号加载通过（无显示环境仅报 cannot open display）；发现新版构建宿主使二进制依赖 GLib 2.80 符号，已在 `linux/CMakeLists.txt` 限定 `GLIB_VERSION_MAX_ALLOWED=2.72`（`GLIB_VERSION_MIN_REQUIRED=2.26`）修复，Ubuntu 22.04 兼容；Debian 12 容器因源慢改用 `mirrors.aliyun.com` 验证。
- [x] 字体策略收口（2026-12-23）：默认安装通过 `Recommends: fonts-noto-cjk` 提供中文字体；0.1.1 决定不内嵌字体；正常安装中文显示正常；用 `FONTCONFIG_FILE` 仅保留 DejaVu 模拟缺字体场景，界面中文显示方块，作为已知限制写入文档（`--no-install-recommends` 环境需自行安装 `fonts-noto-cjk`）。
- [x] Linux 令牌存储实测（2026-12-23）：实际路径为 `~/.local/share/com.quanttide.qtcloud_studio/shared_preferences.json`；runner 在 Flutter 启动前创建目录（`0700`）与 `shared_preferences.json`（`0600`），实测目录 `0700`、文件 `0600`；明文 JSON；应用以普通用户运行（非 root）；写入伪造令牌启动后能读取并请求生产 API，401 后界面提示“登录状态已失效，请重新登录后再试。”且文件被清理为 `{}` 仍为 `0600`；退出登录清除与有效登录跨重启持久化依赖有效账号，在完整业务验收中确认；文档已说明明文存储限制与风险。（alpha.2 实测目录权限 0775 问题已修复）
- [x] 生产连接验证（2026-12-23）：正式包 `libapp.so` 含生产基址 `https://api.quanttide.com/qtcloud` 与 `https://api.quanttide.com/qtcloud-auth`，不含 `127.0.0.1`（Flutter 引擎库内的 `127.0.0.1` 字符串为引擎库内部代码）；安装版以伪造令牌请求生产 Provider 返回 401 并按 401 处理；两个生产基址根路径可达（HTTP 404）；有效账号登录待完整业务验收。
- [x] 安装/升级/卸载边界（2026-12-23）：
  - 程序与系统文件：`/opt/qtcloud-studio/`、`/usr/bin/qtcloud-studio`、`/usr/share/applications/qtcloud-studio.desktop`、7 个尺寸的 hicolor 图标、`/usr/share/doc/qtcloud-studio/`；
  - 用户配置与令牌：`~/.local/share/com.quanttide.qtcloud_studio/`（`0700`，文件 `0600`），`sudo apt remove qtcloud-studio` 后保留，文档已写入；
  - 本机 alpha2 → beta1 升级（本地 beta 候选包）成功，Debian 版本排序验证；卸载后上述系统文件/图标清理干净；重装成功；容器干净安装（Ubuntu 22.04/24.04、Debian 12）验证。
- [x] 包安全审查（2026-12-23）：`dpkg-deb -c` 全部 root/root，目录 755、普通文件 644、仅 `qtcloud_studio` 与 `/usr/bin/qtcloud-studio` 为 755，无 setuid/setgid、无路径穿越；`dpkg-deb -e` 只有 `control`，无维护脚本；应用以普通用户运行（非 root）；desktop `Exec=/usr/bin/qtcloud-studio` 无变量/不可信命令。
- [x] 本机完整业务验收（2026-12-23 人类决定：不处理，作为已知限制继续 0.1.1 发布）：已完成登录页显示、中文渲染（正常字体）、窗口标题、401 提示与令牌清除、缺字体 tofu 场景；生产 Provider 已为 0.2.0（`/projects*`、旧 `/products*` 已移除；实测 `GET /tenants` 200、`GET /projects?withCounts=1` 404、`GET /products?surface=studio` 404、`GET /apps?surface=studio` 200），Studio 0.1.x 登录后组织内项目/产品等业务页面不可用（Web 与 Linux 相同），列入已知限制；登录后的业务流程、退出登录清除、重启令牌保持待后续 Studio 接口适配后验收；不阻塞 0.1.1。
- [x] 文档草稿（2026-12-23）：`README.md`、`src/studio/README.md`、`docs/dev-guide/studio.md` 4.5 已补安装、校验、升级、卸载、支持范围（Ubuntu 22.04+ / Debian 12+）、字体与用户数据/令牌说明，写明 `SHA256SUMS` 仅用于完整性校验不替代签名；`docs/CHANGELOG.md` 已登记。
- [x] 人类确认（2026-12-23，对话“同意”）后发布 `studio/v0.1.1-beta.1`（`qtcloud-devops release publish -v studio/v0.1.1-beta.1 -y`）；GitHub Release 为 Pre-release、body 与 `CHANGELOG [0.1.1-beta.1]` 一致；`build-studio-linux.yml` success（run 51319844923），`Deploy Studio` success，`Build Studio iOS` 在 macOS runner 排队；从 Release 下载 `qtcloud-studio_0.1.1.beta1_amd64.deb` 与 `SHA256SUMS`，`sha256sum -c` 通过（`8ca21d864d271af2abef0f7fcd04275b72972dea79dc0b61843c955bf18afc7a`），`dpkg-deb -f` 为 `0.1.1~beta1`；CI 产物在 Ubuntu 22.04 容器安装 + `LD_BIND_NOW` 加载通过；本机卸载本地候选包后从 Release 资产安装成功、启动为普通用户 `iguo`、窗口标题“量潮云 Studio”与登录页正常、数据目录 `0700`/文件 `0600` 保持；`release audit --scope studio` 4/5（仅历史项 `studio/v0.1.0` body 红，另有 `v0.1.0-alpha.2` 无 Release 警告）；本机完整业务验收（需有效账号）留给发布后人工/凭据验收，必要时进入 `beta.2`。

## v0.1.1-rc.1：冻结与干净环境验收

目标：功能与打包形态冻结，只修阻断问题；在干净环境完成全量验收并收口文档与发布一致性。

- [x] 范围冻结：只修复阻断问题，不加入新功能，不提前实现 `0.2.0` 入口收敛，不动 `0.2.0`—`0.4.0` 基线与现有业务行为（0.1.1 仅改 Linux 安装渠道与桌面整合；生产 Provider 0.2.0 接口不兼容按人类决定列入已知限制，不处理）。
- [x] 干净环境验证（2026-12-23，以正式版 Release 资产补充完成；rc.1 资产下载网络阻塞未完成）：在 Ubuntu 22.04、Ubuntu 24.04、Debian 12 容器（apt 源临时改用 `mirrors.aliyun.com`）安装正式版 Release 资产 `qtcloud-studio_0.1.1_amd64.deb`：`apt-get install --no-install-recommends` 成功、`dpkg -l` 为 `0.1.1`、`LD_BIND_NOW=1` 符号加载通过（无显示环境仅报 cannot open display）；启动到登录页的桌面验证见正式版条目；完整业务验收因生产 Provider 0.2.0 与 Studio 0.1.x 不兼容（已知限制）无法完成；无中文字体场景已记录（推荐安装 `fonts-noto-cjk`，`--no-install-recommends` 下显示方块）。
- [x] 包审计（2026-12-23，以正式版 Release 资产完成）：`dpkg-deb -e` 仅 `control`（无维护脚本）；`dpkg-deb -c` 58 项全部 root/root、目录 755、普通文件 644、仅 `qtcloud_studio` 与 `/usr/bin/qtcloud-studio` 为 755，无 setuid/setgid；路径/图标/desktop/copyright 检查通过；`libapp.so` 仅含生产基址、无 `127.0.0.1`；版本排序 `0.1.1~alpha2 < 0.1.1~beta1 < 0.1.1~rc1 < 0.1.1` 通过。
- [x] 升级/重装（2026-12-23）：本机 `0.1.1~beta1` → `0.1.1` 升级成功（rc.1 安装因资产下载阻塞跳过）；用户数据目录 `0700`、`shared_preferences.json` `0600` 与 `flutter.qtcloud_studio_token` 键保持；`sudo apt remove qtcloud-studio` 清理 `/opt/qtcloud-studio/`、`/usr/bin/qtcloud-studio`、desktop、7 个图标与 doc，用户数据保留；从 Release 资产干净重装成功。
- [x] 校验和范围（2026-12-23）：正式版 Release 下载 `qtcloud-studio_0.1.1_amd64.deb` 与 `SHA256SUMS`，`sha256sum -c` 通过（`e8b3f20fc5a04ddb731cf84c06e2f78b0168a2797fe58f4ddaed42c048dcb4f6`）；文档已说明仅完整性校验，不提供发布者身份验证。
- [x] 发布一致性（2026-12-23）：`qtcloud-devops release audit --scope studio` 4/5（仅历史遗留 `studio/v0.1.0` body 红项 + `v0.1.0-alpha.2` 无 Release 警告）；`qtcloud-devops status` 正常；CHANGELOG 覆盖 0.1.1 全部变更（alpha.1、alpha.2、beta.1、rc.1、0.1.1）；文档与实现一致。
- [x] 人类确认（2026-12-23 对话“yes”）后发布 `studio/v0.1.1-rc.1`（命令 `-v studio/v0.1.1-rc.1`）；CI success（run 51326873545）、`Deploy Studio` success；Release 为 Pre-release、body 与 `CHANGELOG [0.1.1-rc.1]` 一致；资产 `qtcloud-studio_0.1.1.rc1_amd64.deb` 与 `SHA256SUMS` 已挂 Release（`SHA256SUMS` 已下载：`a1068974d248d9c320f73d1dd2c57b9d35b0fe7f860d984b23e5aea79a08a2af`）；因 GitHub Release 资产下载网络持续超时（deb 仅下载到 6762305/8431314 字节），rc.1 的 beta→rc 升级、卸载重装、干净容器安装与包审计未能基于 Release 资产完成；人类决定直接发正式版，验收缺口记入本文件；已知限制：无 APT 仓库、无自动更新、仅 amd64、未签名仅校验和、令牌明文存储、生产 Provider 0.2.0 接口不兼容导致组织内业务页面不可用（Web/Linux 相同）、缺少中文字体时显示方块。
- [x] 无阻断问题需要 `rc.2`；生产 Provider 0.2.0 接口不兼容按人类决定列入已知限制、不计入阻断。

## studio/v0.1.1：正式版

目标：发布 `studio/v0.1.1` 正式版，本机从正式安装渠道安装并完成验收，后续机器复用同一 Release 链接。

- [x] 人类确认转正式（2026-12-23 对话“发正式版”）；确认最终版本号 `0.1.1`、发布说明与已知限制（写入 `CHANGELOG [0.1.1]`）。
- [x] 人类确认（2026-12-23 对话“发正式版”）后执行 `qtcloud-devops release publish -v studio/v0.1.1 -y` 成功：`pubspec.yaml` 为 `0.1.1`、`src/studio/CHANGELOG.md` 含 `[0.1.1]`（含 Known limitations）、tag `studio/v0.1.1`（commit `c07a429`）、GitHub Release 非 Pre-release 且 body 与 `CHANGELOG [0.1.1]` 一致（https://github.com/quanttide/qtcloud/releases/tag/studio/v0.1.1）。
- [x] CI success（2026-12-23）：`Build Studio Linux`（run 51331858123）、`Deploy Studio`、`Build Studio iOS` 均 success；Release 资产 `qtcloud-studio_0.1.1_amd64.deb`（8431142 字节）与 `SHA256SUMS`；公开 URL 下载成功，`sha256sum -c` 通过（`e8b3f20fc5a04ddb731cf84c06e2f78b0168a2797fe58f4ddaed42c048dcb4f6`），`dpkg-deb -f` 为 `Version: 0.1.1`；Release 非 Pre-release。
- [x] 本机验收（2026-12-23）：从正式 Release 资产升级 `0.1.1~beta1` → `0.1.1` 成功；启动为普通用户 `iguo`，窗口标题“量潮云 Studio”，登录页正常（截图确认）；用户数据目录 `0700`、`shared_preferences.json` `0600` 且登录令牌键保留；`sudo apt remove qtcloud-studio` 清理程序/桌面入口/7 尺寸图标/文档并保留用户数据；从 Release 资产干净重装成功；Ubuntu 22.04/24.04、Debian 12 容器干净安装 + `LD_BIND_NOW` 加载通过。
- [x] 正式包验收（2026-12-23）：桌面图标（7 尺寸）、desktop 入口（`gtk-launch`）、窗口标题、登录页、中文渲染（正常字体）、401 提示与令牌清除、缺字体 tofu 场景已验证；**组织内完整业务流程、退出登录清除、重启令牌保持与系统浏览器外链实测因生产 Provider 0.2.0 接口不兼容按人类决定不处理，列入 Known limitations（Web/Linux 相同）**。
- [x] 文档收口（2026-12-23，commit `c07a429`）：ROADMAP 标注 `0.1.1` 已完成与当前版本 `0.1.1`；`README.md`、`src/studio/README.md`、`docs/dev-guide/studio.md` 4.5 已更新为已实现并写清支持范围/安装/升级/卸载/用户数据/校验和/安全边界/已知限制；`docs/CHANGELOG.md` 已登记；本文件已勾选并标注日期（最终 TODO 提交见收尾提交）。
- [x] 发布后审计（2026-12-23）：`qtcloud-devops release audit --scope studio` 4/5（仅历史遗留 `studio/v0.1.0` body 红项与 `v0.1.0-alpha.2` 无 Release 警告）；tag、GitHub Release、CHANGELOG、制品与文档一致；证据：Release URL 见上、sha256 `e8b3f20f...`、本机安装/卸载/重装输出、验收人 `iguo`。
- [x] 发布说明含未包含项与已知限制（`CHANGELOG [0.1.1]` → Known limitations：生产 Provider 0.2.0 接口不兼容、缺中文字体方块、无签名 APT 仓库/自动更新、其他发行格式与 arm64、明文令牌存储）；未重写已发布 tag/Release。
- [x] 收尾文档提交并推送（见收尾提交）。
