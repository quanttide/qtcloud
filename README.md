# 量潮云

让组织的工作有记录、有依据、可验收。

量潮云帮助组织保存和管理工作中产生的内容。组织内按项目组织工作，用类别管理不同类型的资源；文档、记录和其他工作成果都保存在组织内，可以持续更新并查看历史版本。每份资源保留创建者、修改者、修改时间和变更历史，所有操作记录在审计日志中。

## 入口

- Studio：<https://studio.cloud.quanttide.com>，电脑端管理组织、项目、分类与资源
- Lite：<https://lite.cloud.quanttide.com>（另有微信小程序），手机端查看产品入口、项目资源与个人账号
- 云 API：<https://api.quanttide.com/qtcloud>，Studio 与 Lite 的数据接口
- 展示站：<https://cloud.quanttide.com>
- 文档站：<https://docs.cloud.quanttide.com>

## 仓库结构

- `src/studio/`：管理工作台（Flutter Web）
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

各端的运行方法与部署流水线见[开发者指南](docs/dev-guide/index.md)。

## 许可

Apache-2.0，见 [LICENSE](LICENSE)。
