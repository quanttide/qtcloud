# AGENTS.md

## 协作约定

- 每次操作完成以后及时 commit 和 push。
- 禁止 AI 未经人类允许发布正式版；正式版必须与人类确认后才能发布。
- tag 是发布事实，不是别名；禁止创建临时 tag 触发流水线，也禁止手动触发 GitHub Actions 流水线；部署只能由正式发布 tag 触发。
- 发布前核对 git tag、GitHub Release、CHANGELOG 与部署产物（ACR、terraform state）是否一致；发现不一致先停下与人类确认。
