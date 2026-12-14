# 上架新的 Lite 或 Studio

量潮云里 Lite 与 Studio 都是入口清单：Lite 是手机端功能列表（`src/lite`），Studio 是工作台入口列表（`src/studio`），对外的产品矩阵在门户 `src/site`。所谓上架一个新的 Lite 或 Studio，是把该云的地址挂进这三处并发布出去；该云自己的站点先在归属仓按同一套模式上线，本仓不承载它的业务代码。

## 前置：站点先可访问

新入口的地址沿用现有惯例，Lite 为 `lite.<云>.cloud.quanttide.com`，Studio 为 `studio.<云>.cloud.quanttide.com`。首次建一条站点链路，按本仓已有三件套复制：

1. OSS 桶进 Terraform（`manifests/terraform/`，参照 `lite.tf` 与 `studio.tf`）。注意新桶默认开启阻止公共访问，须显式关闭并让 ACL 依赖它，否则公共读会静默失效返回 403。
2. CDN、HTTPS 证书与 DNS 走脚本，参照 `scripts/configure-lite-cdn.sh`：桶进 Terraform，CDN 与证书走脚本是本仓惯例。证书用 acme.sh 单域名签发（泛域名不覆盖二级子域），续期 reloadcmd 自动重绑。
3. 部署工作流参照 `.github/workflows/deploy-lite.yml` 与 `deploy-studio.yml`：tag 触发，构建后 ossutil 上传，最后刷新 CDN；入口文件 no-cache，哈希资源长缓存，缓存策略别改回全量缓存。

所需 GitHub Secrets：`ALIYUN_ACCESS_KEY_ID` 与 `ALIYUN_ACCESS_KEY_SECRET` 全站通用；Lite 小程序另需 `MINIPROGRAM_PRIVATE_KEY`、`MINIPROGRAM_APPID`、`MINIPROGRAM_ROBOT`，且公众平台的 IP 白名单要关闭，因为 Actions 出口 IP 不固定。

若要新开一个完整 scope（新仓或新端），可用 `qtcloud-devops deploy init --scope <scope> --domain <domain>` 生成工作流与 Terraform；默认契约只登记了 qtdata、qttech、qtconsult、qtadmin 四个 scope，不含 lite 与 studio，生成结果需人工核对。

## 上架一个新的 Lite

1. 在 `src/lite/src/pages/index/index.tsx` 的 `features` 数组新增一条，填 `name`、`description`、`url`、`status`，顺序按现有语义排列（身份云排最前，账号是进任何云的入口）。
2. 在 `src/lite/CHANGELOG.md` 写 `## [X.Y.Z]` 条目并提交推送；根目录 `CHANGELOG.md` 也补一条，GitHub Release 正文取自根 CHANGELOG，缺了则 Release notes 为空。
3. 手动把 `src/lite/package.json` 的 `version` 对齐目标版本，CLI 只自动同步 Cargo.toml 与 pyproject.toml。
4. 预检查：`qtcloud-devops release audit --scope lite`，七项全过才继续。
5. 发布：`qtcloud-devops release publish -v lite/vX.Y.Z`，创建并推送 tag。
6. tag 触发 `deploy-lite.yml`，并行做三件事：构建 Taro 并上传小程序体验版、Terraform 只 apply lite 桶、构建 H5 上传 OSS 桶 `qtcloud-lite` 并刷新 `lite.cloud.quanttide.com`。
7. 验收：微信公众平台的版本管理里确认体验版已上传；浏览器打开 `lite.cloud.quanttide.com` 点新入口；最后 `git push` 同步 CLI 自动产生的版本提交，CLI 只推 tag 不推分支。

小程序里点入口是复制链接并提示用浏览器打开（`openFeature`），H5 里才是新窗口跳转，这是小程序对外部域名的限制，不是缺陷。

体验版不等于上架。要让用户搜到并使用，需在微信公众平台提交审核，通过后发布；首次上架还要先完成真实 AppID 替换、request 合法域名配置、服务类目选择与《用户隐私保护指引》，清单见 `src/lite/README.md` 的上架准备。

## 上架一个新的 Studio

1. 在 `src/studio/lib/main.dart` 的 `entries` 常量新增一条 `Entry`，填 `name`、`description`、`url`。
2. 在 `src/studio/CHANGELOG.md` 写条目并提交推送，根 CHANGELOG 同步一条。
3. 手动把 `src/studio/pubspec.yaml` 的 `version` 对齐目标版本。
4. 预检查 `qtcloud-devops release audit --scope studio`，通过后 `qtcloud-devops release publish -v studio/vX.Y.Z`。
5. tag 触发 `deploy-studio.yml`：`flutter build web --release`（锁 3.44.8）→ 上传 OSS 桶 `qtcloud-studio` → 刷新 `studio.cloud.quanttide.com`。
6. 验收：本地先跑一次构建确认能出包，线上打开工作台点新入口，再同步分支。

Studio 是纯 Web 静态站，没有审核环节，发布即上架。

## 同步门户产品矩阵

入口上架后通常同步改门户：在 `src/site/src/App.tsx` 的 `clouds` 数组新增或修改卡片，`live` 控制显示已上线还是规划中；工作台卡片在 `workspace` 常量。改动提交后打 `site/vX.Y.Z` tag，`deploy-site.yml` 构建并发布到 `cloud.quanttide.com`。发布前同样先写 `src/site/CHANGELOG.md` 条目。

## 边界与易错点

- 审计报配置文件版本不一致，多是 `package.json` 或 `pubspec.yaml` 没手动对齐，改完提交再审。
- 发布后本地出现 `chore: prepare release` 提交，需另行 `git push`，否则下次拉取会分叉。
- `qtcloud-devops deploy status --scope lite` 目前对本仓报 MISSING，默认契约未登记这两个 scope，判断部署能力以 workflow 与 Terraform 文件实际存在为准。
- 新站点的域名、证书、DNS 属于基础设施操作，不进本仓代码，操作记录写在对应脚本头部注释里。
