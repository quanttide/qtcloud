# studio v0.1.1 TODO

目标：Linux 桌面正式安装渠道。第一阶段经 GitHub Releases 发布 `.deb` 与 `SHA256SUMS`，先在本机从正式安装渠道跑通，后续机器复用同一渠道。范围与验收以 [ROADMAP](ROADMAP.md) 的 `0.1.1` 与 [Studio 开发者设计](../../docs/dev-guide/studio.md) 第 4.5 节为准。

版本序列（顺序推进；每个版本都是真实发布 tag，由 `qtcloud-devops release publish` 创建）：

- `studio/v0.1.1-alpha.1`：打通正式渠道的最小闭环
- `studio/v0.1.1-beta.1`：安装包可用与桌面整合
- `studio/v0.1.1-rc.1`：冻结与干净环境验收
- `studio/v0.1.1`：正式版（人类确认后发布）

通用约束：

- 正式版必须经人类确认，AI 不自行发布正式版；
- 不重打 `studio/v0.1.0`；不手动触发 GitHub Actions，不创建临时 tag；
- workflow 与打包脚本先合入 `main` 并推送，再打 tag；
- 发布前核对 tag、GitHub Release、CHANGELOG、制品与文档一致，发现不一致先停下与人类确认；
- 每个预发布阶段可以使用同阶段递增序号（`alpha.2`、`beta.2`、`rc.2`），不重打已推送 tag。

## 前置确认（打 alpha.1 tag 之前）

- [x] 已确认包名 `qtcloud-studio`：`qtcloud` 保留给 CLI（`src/cli` 的 `qtcloud` 命令）与未来平台整合包；安装目录 `/opt/qtcloud-studio/`、命令 `/usr/bin/qtcloud-studio`、桌面入口 `qtcloud-studio.desktop`。
- [ ] 人类确认：应用显示名（如“量潮云 Studio”）、第一阶段渠道（GitHub Releases `.deb` + `SHA256SUMS`，不混入 OSS/CDN Web 桶）、架构 `amd64`、支持范围（Debian/Ubuntu + GTK3）与字体策略。
- [ ] 人类确认版本序列与首发号：`studio/v0.1.1-alpha.1` → `-beta.1` → `-rc.1` → `studio/v0.1.1`。
- [ ] 确认预发布 tag 的副影响：`deploy-studio.yml`（`studio/**` 触发）会把预发布代码部署到 `studio.cloud.quanttide.com`，`build-studio-ios.yml` 也会构建 iOS；如不希望预发布影响生产 Web，先与人类确认并在 `deploy-studio.yml` 增加非正式 tag 跳过条件，改动先合入 `main`。
- [ ] 处理或确认 `qtcloud-devops release audit --scope studio` 既有不一致：`studio/v0.1.0` 的 Release body 与 CHANGELOG 不同步、`studio/v0.1.0-alpha.2` 无同名 Release。
- [ ] 确认 `studio/v0.1.0..HEAD` 的未发布提交（文档、iOS 登录持久化/外链）随 `0.1.1` 进入 CHANGELOG，且不提前引入 `0.2.0`—`0.4.0` 变更。
- [ ] 确认生产基址（`QTCLOUD_API_BASE`、`QTCLOUD_AUTH_BASE`，与 `deploy-studio.yml` 的 vars/默认值一致）；确认第一阶段只提供 `SHA256SUMS`，不做 GPG 签名。
- [ ] 确认工作区干净、`main` 已推送；所有 workflow 与打包脚本改动已进入 `main`。

## 通用发布门禁（每个 alpha / beta / rc / 正式 tag 都执行）

- [ ] 工作区干净，改动已提交并推送到 `main`；tag 指向的提交包含所需 workflow、打包脚本与桌面元数据。
- [ ] `cd src/studio && flutter analyze && flutter test`
- [ ] `flutter build linux --release`，注入生产 `QTCLOUD_API_BASE` 与 `QTCLOUD_AUTH_BASE`，不使用 `127.0.0.1` 默认值。
- [ ] 打包脚本生成 `.deb` 与 `SHA256SUMS`；`dpkg-deb -I`/`dpkg-deb -c` 检查元数据与布局；`sha256sum -c` 自检。
- [ ] 人类确认后执行 `qtcloud-devops release publish -v <version>` 完成版本号、CHANGELOG、提交、tag、push 与 GitHub Release；不手打 tag。
- [ ] Actions `build-studio-linux.yml` 成功；GitHub Release 有 `.deb` 与 `SHA256SUMS`，预发布版本标记为 Pre-release，Release body 与 CHANGELOG 一致。
- [ ] `qtcloud-devops release audit --scope studio` 与 `qtcloud-devops status` 检查；只允许已由人类确认的历史遗留项。
- [ ] 记录本次制品名、下载 URL、sha256 与验收结论。

## v0.1.1-alpha.1：打通正式渠道（最小闭环）

目标：打通 `flutter build linux` → `.deb` → GitHub Release → 本机 `apt install` 的最短闭环；可安装、可启动、可校验，完整验收留给 beta。

- [ ] runner 产品值：窗口标题/应用显示名、背景色、默认与最小窗口尺寸；`APPLICATION_ID` 与 `StartupWMClass` 对齐。
- [ ] 新增打包脚本：bundle 安装到 `/opt/qtcloud-studio/`；`control`（包名、版本、架构、维护者、描述、许可、Depends 初版）；wrapper 或 desktop `Exec` 正确解析 `$ORIGIN/lib`；`/usr/share/applications/qtcloud-studio.desktop`；图标（先复用 `web/icons/Icon-192.png`、`Icon-512.png`）；`/usr/share/doc/qtcloud-studio/copyright`。
- [ ] 固化 Debian 版本映射：从 `pubspec.yaml` 取版本，预发布 `0.1.1-alpha.1` → `0.1.1~alpha1`，并补脚本测试。
- [ ] 新增 `.github/workflows/build-studio-linux.yml`：`studio/**` 触发；`ubuntu-latest`；安装 `clang cmake ninja-build pkg-config libgtk-3-dev liblzma-dev`；Flutter 版本与 `deploy-studio.yml` 一致（当前 `3.44.8`，验证可用）；注入生产 `--dart-define`；执行 `flutter analyze`、`flutter test`、`flutter build linux --release`；打包生成 `.deb` 与 `SHA256SUMS`；`contents: write`；先 `gh release view || gh release create` 兜底再上传资产；确认预发布 Release 标记正确。
- [ ] 预发布 tag 的副影响已按前置确认处理（如需跳过生产 Web 部署，条件已合入 `main`）。
- [ ] 人类确认后执行 `qtcloud-devops release publish -v 0.1.1-alpha.1 -y`；盯 `build-studio-linux.yml` 到 success；从 GitHub Release 下载资产。
- [ ] 本机从 Release 资产安装：`sudo apt install ./qtcloud-studio_0.1.1~alpha1_amd64.deb`；确认桌面入口可启动、窗口标题正确、能到登录页；`dpkg -L qtcloud-studio` 检查文件布局；记录问题。
- [ ] 确认安装包不依赖本地构建路径；整理 alpha 阻塞项进入 beta。

## v0.1.1-beta.1：安装包可用与桌面整合

目标：安装包达到本机日常可用，完成桌面整合、依赖字体收口、生产连接与首轮完整验收。

- [ ] 桌面整合完善：图标补常用尺寸（48/64/128/256 等）；desktop 文件字段完整（`Name`、`Exec`、`Icon`、`Categories`、`StartupWMClass` 等）；`desktop-file-validate` 通过；安装/卸载后菜单与图标行为正确。
- [ ] 依赖收口：`Depends` 覆盖 GTK3 与运行库（以 `dpkg-shlibdeps`/`ldd` 为准）；在支持的 Debian/Ubuntu 版本验证包名（含 Ubuntu t64 包名差异）；中文字体以 `Recommends: fonts-noto-cjk` 或内嵌字体保证，并验证缺失中文字体场景。
- [ ] 生产连接验证：安装版登录走生产身份云、业务请求走生产 Provider；确认包内容与运行时不残留 `127.0.0.1` 配置。
- [ ] 安装/升级/卸载：本机干净安装；从 alpha 升级到 beta 验证 Debian 版本排序；`sudo apt remove qtcloud-studio` 清理安装文件与桌面入口，用户数据保留行为写入文档。
- [ ] 本机完整业务验收：登录、组织分流与切换、概览、项目看板、新建项目、分类启停、资源分页、Markdown 编辑与乐观锁、产品看板、设置、退出登录与 401 处理；外链走系统浏览器；中文渲染无方块；重启后令牌保持。
- [ ] 文档草稿：`README.md`、`src/studio/README.md`、`docs/dev-guide/studio.md`（0.1.1 实现说明与安装章节）补安装、校验、升级、卸载、支持范围与字体说明；`docs/CHANGELOG.md` 如有文档变更则登记。
- [ ] 人类确认后发布 `studio/v0.1.1-beta.1`；GitHub Release 标记 Pre-release；资产与校验和检查；记录问题，必要时进入 `beta.2`。

## v0.1.1-rc.1：冻结与干净环境验收

目标：功能与打包形态冻结，只修阻断问题；在干净环境完成全量验收并收口文档与发布一致性。

- [ ] 范围冻结：只修复阻断问题，不加入新功能，不动 `0.2.0`—`0.4.0`。
- [ ] 干净环境验证（新容器或另一台机器/新用户）：从公开 Release URL 下载 `.deb` 与 `SHA256SUMS`，校验后 `sudo apt install ./qtcloud-studio_0.1.1~rc1_amd64.deb`，依赖自动解析，启动并走完整业务验收；无中文字体场景已通过依赖或内嵌字体处理。
- [ ] 包审计：`dpkg-deb -I`/`dpkg-deb -c`；权限、路径、图标、desktop、copyright、license；包内无 `127.0.0.1`；Debian 版本排序确认为 alpha < beta < rc < 正式。
- [ ] 升级/重装：beta → rc 升级；卸载后重装；确认用户数据与登录令牌兼容。
- [ ] 发布一致性：`qtcloud-devops release audit --scope studio` 无新增红项（历史遗留项已由人类确认）；`qtcloud-devops status` 检查；CHANGELOG 覆盖 0.1.1 全部变更；文档与实现对得上。
- [ ] 人类确认后发布 `studio/v0.1.1-rc.1`；CI success；确认资产、`SHA256SUMS` 与 Release Pre-release 标记；记录 rc 验收证据与已知限制（无 APT 仓库、无自动更新、仅 amd64、未签名仅校验和）。
- [ ] 如发现阻断问题：用 `rc.2` 继续，不重打 `rc.1`；所有阻断清零后整理正式发布确认清单。

## studio/v0.1.1：正式版

目标：发布 `studio/v0.1.1` 正式版，本机从正式安装渠道安装并完成验收，后续机器复用同一 Release 链接。

- [ ] 人类确认转正式（AI 不自行发布正式版）；确认最终版本号 `0.1.1`、发布说明与已知限制。
- [ ] 通过 `qtcloud-devops release publish -v 0.1.1` 发布：`pubspec.yaml` 为 `0.1.1`、`src/studio/CHANGELOG.md` 汇总 0.1.1 变更、tag `studio/v0.1.1`、GitHub Release 非 Pre-release 且 body 与 CHANGELOG 一致。
- [ ] CI success；`.deb`（Debian 版本 `0.1.1`）与 `SHA256SUMS` 已挂 Release；公开 URL 可访问；`sha256sum -c` 通过；确认 Release 非 Pre-release。
- [ ] 本机从正式 Release 资产安装或从 rc 升级；再做一次干净安装复测；`sudo apt remove qtcloud-studio` 清理检查。
- [ ] 正式包重复完整业务验收：桌面图标与菜单、窗口标题、登录、组织切换、项目/分类/资源/Markdown/乐观锁、产品看板、设置、退出、401、外链、中文字体、重启令牌保持。
- [ ] 文档收口：ROADMAP 标注 `0.1.1` 完成与当前版本；`README.md`、`src/studio/README.md`、`docs/dev-guide/studio.md` 第 4.5 节更新为已实现并写清支持范围、安装/升级/卸载与校验；`docs/CHANGELOG.md` 如有文档改动则登记；本文件勾选并标注完成日期与 commit。
- [ ] 发布后审计：`qtcloud-devops release audit --scope studio` 无新增红项；tag、GitHub Release、CHANGELOG、制品与文档一致；记录证据（Release URL、sha256、安装输出、验收人）。
- [ ] 发布说明写明未包含项与后续计划（签名 APT 仓库与自动升级、其他发行格式、arm64）；不重写已发布 tag/Release；缺陷通过后续版本处理。
- [ ] 收尾文档提交并推送。
