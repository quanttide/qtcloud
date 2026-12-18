# AGENTS.md

## 协作约定

- 每次操作完成以后及时 commit 和 push。
- 禁止 AI 未经人类允许发布正式版；正式版必须与人类确认后才能发布。
- tag 是发布事实，不是别名，也不能当作部署触发器；禁止创建临时 tag 或用版本 tag 代替部署入口，需要部署时走单独的 workflow_dispatch 入口。
- 发布前核对 git tag、GitHub Release、CHANGELOG 与部署产物（ACR、terraform state）是否一致；发现不一致先停下与人类确认。
