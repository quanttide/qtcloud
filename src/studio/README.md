# qtcloud_studio

量潮云工作台（Flutter Web）：以 Organization（组织）为第一层组织单位的云管理工作台。

**当前状态：`0.1.0-alpha.3`（组织内的项目看板与产品看板）。** 根路径按可访问组织数量分流；进入组织后提供概览、项目看板、产品看板与设置页面。项目支持列表、新建、详情、分类启停、资源分页与 Markdown 编辑（乐观锁）；产品看板读取 Provider 产品入口清单（`surface=studio`）。数据全部来自 Provider 云 API，登录态与组织产品业务 API 待接入。

页面描述见 [Studio 页面参考](../../docs/api-references/studio.md)，开发者设计与路线见 [Studio 开发者设计](../../docs/dev-guide/studio.md) 与 [ROADMAP](ROADMAP.md)；交互评判原则见仓库根 `AGENTS.md`。

## 代码结构

```text
lib/
├── main.dart
├── app/        # QtCloudApp、GoRouter、AppShell、路由常量与外部链接
├── models/     # Organization、Project、Category、Resource、Product
├── config/     # 构建时注入的 Provider 基址与凭据
├── data/       # Repository 抽象与 Provider 适配、错误类型
├── pages/      # 根分流、组织选择、概览、项目（列表/新建/详情/分类/资源/编辑）、产品（列表/新建/详情）、设置
├── widgets/    # 顶栏、侧边栏、组织切换器、页面容器、表格、项目页壳、提示条、徽标、状态视图
├── utils/      # 日期与文件大小格式化
└── theme/      # AppTheme、AppColors、AppDimensions
```

第一阶段使用 Hash 路由，保证 OSS 静态托管下子路由刷新不 404。

## 开发

```bash
# 先启动 Provider（本地 file 驱动）
cd ../provider && LISTEN_ADDR=:8080 QTCLOUD_ADMIN_TOKEN=dev-admin-token go run ./cmd/server

# Studio 用 --dart-define 注入 Provider 基址与凭据
cd src/studio && flutter pub get
flutter run -d chrome \
  --dart-define=QTCLOUD_API_BASE=http://127.0.0.1:8080 \
  --dart-define=QTCLOUD_API_TOKEN=dev-admin-token
flutter analyze && flutter test && flutter build web --release
```

## 部署

推送 `studio/*` tag 触发 `.github/workflows/deploy-studio.yml`：Flutter Web 构建 → OSS 桶 `qtcloud-studio` → CDN（`studio.cloud.quanttide.com`，单域名证书由 acme.sh DNS-01 签发，续期 reloadcmd `~/.acme.sh/deploy-cdn-cert-cloud-studio.sh` 绑回 CDN）。
