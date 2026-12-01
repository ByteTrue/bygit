# 28: 远程同步补全

**What to build:** 补齐 fetch all、fetch prune、pull/sync rebase 与显式 force push，使远程工作流与 VS Code 内置 Git 对齐，同时保持危险操作默认安全。

**Blocked by:** 11: 显式远程同步
13: Remote 管理

**Status:** ready-for-agent

- [ ] 支持一次 fetch 全部 remote，并在单个 remote 上支持 prune
- [ ] 支持 pull --rebase 与 sync rebase，冲突时进入既有 rebase 冲突流程且可 continue/abort/skip
- [ ] 支持显式 force push，必须二次确认、明确说明会覆盖远端历史，且默认选项为取消
- [ ] 保留 force-with-lease 作为更安全的默认强制方式
- [ ] 进度、取消、凭据失败与网络失败均可诊断，凭据不落盘
- [ ] 真实本地 bare remote 测试覆盖成功、拒绝、冲突与取消路径
