# qtcloud_studio

量潮云工作台（Flutter Web 与 Linux 桌面）：以 Organization（组织）为第一层组织单位的云管理工作台。

**当前状态：`0.1.1`（Linux 桌面正式安装渠道）。** 在 `0.1.0` 组织内项目看板与产品看板基础上，新增 Linux 桌面 `.deb` 正式安装渠道（GitHub Releases + `SHA256SUMS`，支持 Ubuntu 22.04+ / Debian 12+）。未登录时进入登录页，使用量潮账号（手机号 / 邮箱 / 用户名与密码）登录后访问工作台；根路径按可访问组织数量分流；进入组织后提供概览、项目看板、产品看板与设置页面。项目支持列表、新建、详情、分类启停、资源分页与 Markdown 编辑（乐观锁）；产品看板读取 Provider 产品入口清单（`surface=studio`）。数据全部来自 Provider 云 API，访问令牌来自身份云 OAuth 密码登录（`POST /oauth/token`）。

**已知限制（0.1.1）：** 生产 Provider 已升级到 0.2.0，移除了 `/projects*` 与旧 `/products*` 接口；Studio 0.1.x 仍调用旧接口，登录后组织内的项目/产品等业务页面不可用（Web 与 Linux 相同）。0.1.1 只交付 Linux 安装渠道与桌面整合，业务接口适配留待后续版本。

页面描述见 [Studio 接口参考](../../docs/api-references/studio.md)，开发者设计与路线见 [Studio 开发者设计](../../docs/dev-guide/studio.md) 与 [ROADMAP](ROADMAP.md)；交互评判原则见仓库根 `AGENTS.md`。

## 代码结构

```text
lib/
├── main.dart
├── app/        # QtCloudApp、AuthController、GoRouter、AppShell、路由常量与外部链接
├── models/     # Organization、Project、Category、Resource、Product
├── config/     # 构建时注入的 Provider 基址与身份云基址
├── data/       # Repository 抽象与 Provider 适配、登录接口、令牌存储、错误类型
├── pages/      # 登录、根分流、组织选择、概览、项目（列表/新建/详情/分类/资源/编辑）、产品（列表/新建/详情）、设置
├── widgets/    # 顶栏、侧边栏、组织切换器、页面容器、表格、项目页壳、提示条、徽标、状态视图
├── utils/      # 日期与文件大小格式化
└── theme/      # AppTheme、AppColors、AppDimensions
```

第一阶段使用 Hash 路由，保证 OSS 静态托管下子路由刷新不 404。

## 开发

```bash
# 先启动 Provider（本地 file 驱动）与身份云认证服务
cd ../provider && LISTEN_ADDR=:8080 QTCLOUD_ADMIN_TOKEN=dev-admin-token go run ./cmd/server

# Studio 用 --dart-define 注入 Provider 基址与身份云基址
cd src/studio && flutter pub get
flutter run -d chrome \
  --dart-define=QTCLOUD_API_BASE=http://127.0.0.1:8080 \
  --dart-define=QTCLOUD_AUTH_BASE=http://127.0.0.1:8081
flutter analyze && flutter test && flutter build web --release
```

## Linux 桌面安装（0.1.1）

支持范围：Ubuntu 22.04+ / Debian 12+，amd64，GTK3。

安装包通过 GitHub Releases 发布，资产为 `.deb` 与 `SHA256SUMS`：

```bash
# 下载本次 Release 的 .deb 与 SHA256SUMS 后（预发布版本资产名中的 `~` 写作 `.`，如 0.1.1.beta1）
sha256sum -c SHA256SUMS
sudo apt install ./qtcloud-studio_0.1.1.beta1_amd64.deb
```

- 首次安装会解析运行库依赖（GTK3 等）；中文字体通过 `Recommends: fonts-noto-cjk` 提供，若使用 `--no-install-recommends` 或系统缺少中文字体，界面中文会显示方块，请自行安装 `fonts-noto-cjk`。
- 启动：应用菜单中的「量潮云 Studio」，或命令行 `qtcloud-studio`。
- 升级：下载新版本 `.deb` 后同样执行 `sudo apt install ./<文件名>.deb`；Debian 版本排序保证 `alpha` < `beta` < `rc` < 正式版，按顺序可升级。
- 卸载：`sudo apt remove qtcloud-studio` 清理 `/opt/qtcloud-studio/`、`/usr/bin/qtcloud-studio`、桌面入口、图标与文档；用户数据 `$XDG_DATA_HOME/com.quanttide.qtcloud_studio/`（默认 `~/.local/share/com.quanttide.qtcloud_studio/`）保留，如需清除请手动删除。
- `SHA256SUMS` 仅覆盖发布制品（`.deb`），用于发现文件损坏或传输变化，不提供发布者身份签名。
- 登录令牌以明文 JSON 保存在 `~/.local/share/com.quanttide.qtcloud_studio/shared_preferences.json`（目录权限 `0700`、文件权限 `0600`），不是系统密钥环；共享设备账户时请注意本地令牌安全风险。

桌面版构建由 `.github/workflows/build-studio-linux.yml` 在 `studio/**` tag 推送时执行（生产 API 基址通过 `--dart-define` 注入），并以只读方式附加到对应 GitHub Release。

## 部署

推送 `studio/*` tag 触发 `.github/workflows/deploy-studio.yml`：Flutter Web 构建 → OSS 桶 `qtcloud-studio` → CDN（`studio.cloud.quanttide.com`，单域名证书由 acme.sh DNS-01 签发，续期 reloadcmd `~/.acme.sh/deploy-cdn-cert-cloud-studio.sh` 绑回 CDN）。

同一 tag 还会触发 `.github/workflows/build-studio-ios.yml`：在 macOS runner 上构建未签名 iOS 包并上传 artifact `qtcloud-studio-unsigned-ipa`（`qtcloud-studio-unsigned.ipa`）。该包供个人 iPhone 自用，下载到 Linux 后由 AltStore 重签安装；CI 不签名，不依赖 Apple 证书 secrets。
