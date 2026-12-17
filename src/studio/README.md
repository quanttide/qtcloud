# qtcloud_studio

量潮云工作台（Flutter Web）：以 Tenant（工作空间）为第一层组织单位的云管理工作台。

**当前状态：`0.1.0-alpha.3`（多工作空间管理控制台 MVP）。** 根路径按可访问工作空间数量分流；进入工作空间后提供总览、管理系统、成员管理与工作空间设置页面，支持工作空间切换与会话内最近访问。当前数据来自本地 Mock Repository（界面诚实标注演示数据），未接入 Provider 真实接口与登录态。

页面描述见 [Studio 页面参考](../../docs/api-references/studio.md)，开发者设计与路线见 [Studio 开发者设计](../../docs/dev-guide/studio.md) 与 [ROADMAP](ROADMAP.md)；交互评判原则见仓库根 `AGENTS.md`。

## 代码结构

```text
lib/
├── main.dart
├── app/        # QtCloudApp、GoRouter、AppShell、路由常量与外部链接
├── models/     # Organization、Tenant、TenantMember、Product
├── data/       # Repository 抽象与 Mock/Provider 适配、最近访问、错误类型
├── pages/      # 根分流、工作空间选择、总览、管理系统、成员管理、设置
├── widgets/    # 顶栏、侧边栏、切换器、产品卡片、徽标、提示条、状态视图
└── theme/      # AppTheme、AppColors、AppDimensions
```

第一阶段使用 Hash 路由，保证 OSS 静态托管下子路由刷新不 404。

## 开发

```bash
flutter pub get
flutter run -d chrome
flutter analyze
flutter test
flutter build web --release
```

## 部署

推送 `studio/*` tag 触发 `.github/workflows/deploy-studio.yml`：Flutter Web 构建 → OSS 桶 `qtcloud-studio` → CDN（`studio.cloud.quanttide.com`，单域名证书由 acme.sh DNS-01 签发，续期 reloadcmd `~/.acme.sh/deploy-cdn-cert-cloud-studio.sh` 绑回 CDN）。
