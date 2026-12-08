# qtcloud_studio

量潮云工作台（Flutter 客户端）。

**当前状态：入口列表（首项为身份云管理后台）。** CoWork 工作台功能（方案工作物、内联 diff 验收、河床自动流转、意图派活）、CoWork 模型层、journal 日志模块与 seed 数据均已移除，只余可启动的 `lib/main.dart` + `lib/theme.dart` + `lib/open_url*.dart`（入口列表里点开各云后台）。设计与评判原则见主仓 `data/intention/qtfounder/studio.md` 与仓库根 `AGENTS.md`。

## 开发

```bash
flutter pub get
flutter run -d chrome
flutter build web --release
```

## 部署

推送 `studio/*` tag 触发 `.github/workflows/deploy-studio.yml`：Flutter Web 构建 → OSS 桶 `qtcloud-studio` → CDN（`studio.cloud.quanttide.com`，单域名证书由 acme.sh DNS-01 签发，续期 reloadcmd `~/.acme.sh/deploy-cdn-cert-cloud-studio.sh` 绑回 CDN）。
