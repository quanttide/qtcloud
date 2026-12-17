# 量潮云是什么

量潮云是职能执行仓，管两件事：**execute**（发布流水线与 DevOps CLI）与 **connect**（数据连接与成员消息推送）。价值在触发执行——跑成了才算数，讲了多少步不算。

## 边界

- 范畴与资产（工作日志、主体档案、知识库等记录与状态）住 `quanttide-tech` 的 `data/`，**不进本仓**
- 与 qtdata 的分界：整平台替代（自建平台 + 卖标准品）归本仓，可拼装的积木归 qtdata

## 现在有什么

| 组件 | 形态 | 状态 |
|:-----|:-----|:-----|
| 展示站 | React + Vite 静态站 | 入口 <https://cloud.quanttide.com> |
| 客户端（Lite） | 微信小程序（Taro 4） | 入口待注册 AppID 后上架 |
| 观测面（Studio） | Flutter Web | 多工作空间管理控制台（0.1.0-alpha.3），入口 <https://studio.cloud.quanttide.com> |
| 服务端（provider） | Go 标准库，仅 `/healthz` | 骨架，接口按需立项 |
| CLI | 发布与流水线命令 | 见 `src/cli` |

服务端目前只做健康检查：门户数据以本地 assets JSON 起步，接口按需立项后再挂载，不为空架子先造接口。
