# 量潮云

让组织的工作有记录、有依据、可验收。

量潮云帮助组织保存和管理工作成果。组织内通过项目组织工作，使用类别管理资源。资源可以持续更新，并保留创建者、修改者、修改时间和历史版本。所有操作都会记录在审计日志中。

## 入口

- **Studio**：<https://studio.cloud.quanttide.com>，电脑端管理组织、项目、类别和资源。Linux 桌面安装包见 [GitHub Releases](https://github.com/quanttide/qtcloud/releases)（`qtcloud-studio_<version>_amd64.deb`，安装说明见 `src/studio/README.md`）。
- **Lite**：<https://lite.cloud.quanttide.com>，手机端与助理对话、查看应用入口和个人账号，另有微信小程序。
- **云 API**：<https://api.quanttide.com/qtcloud>，为 Studio、Lite 和其他客户端提供数据接口。
- **展示站**：<https://cloud.quanttide.com>
- **文档站**：<https://docs.cloud.quanttide.com>

## 仓库结构

- `src/studio/`：管理工作台（Flutter Web 与 Linux 桌面）
- `src/lite/`：手机客户端（Taro 4 + React + TypeScript）
- `src/provider/`：云 API 服务（Go）
- `src/cli/`：命令行工具（Rust）
- `src/site/`：展示站（React + Vite）
- `docs/`：文档站（MyST）
- `manifests/`：部署配置
- `scripts/`、`tests/`：辅助脚本与测试

## 文档

- [产品简介](docs/intro/index.md)
- [用户指南](docs/user-guide/index.md)
- [开发者指南](docs/dev-guide/index.md)
- [API 参考](docs/api-references/provider.md)
- [CLI 参考](docs/api-references/cli.md)

文档写作规范见 [docs/CONTRIBUTING.md](docs/CONTRIBUTING.md)。

## 本地运行

各端的环境配置、运行方法和部署流程见[开发者指南](docs/dev-guide/index.md)。

## 许可

Apache-2.0，见 [LICENSE](LICENSE)。
