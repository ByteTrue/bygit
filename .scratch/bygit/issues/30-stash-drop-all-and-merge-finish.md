# 30: Stash 全删与 Merge 收尾对齐

**What to build:** 提供 drop all stashes，并让 Merge Editor 在最后一个冲突解决后要求显式的 commit 或 continue，而不是自动收尾。

**Blocked by:** 15: Stash 管理
20: 三方 Merge Editor

**Status:** ready-for-agent

- [ ] 支持一次删除全部 stash，确认对话框默认取消并说明不可恢复
- [ ] 部分删除失败时报告哪些 stash 保留，不谎报全部成功
- [ ] 完成最后一个冲突文件后不自动提交或结束 merge，界面进入明确的 commit/continue 状态
- [ ] 该收尾状态与既有 ContinueMerge、abort、脏文档保护一致
- [ ] 真实 Git 测试覆盖 drop all 与 merge 收尾的完整状态转换
