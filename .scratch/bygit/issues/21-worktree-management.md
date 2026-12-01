# 21: Worktree 管理

**What to build:** 交付 worktree 管理，同时保持每个窗口只有一个根 Project 的产品边界。

**Blocked by:** 10: 分支与基础历史

**Status:** ready-for-agent

- [ ] 可查看当前仓库的 worktree 及其分支、路径和状态
- [ ] 可添加 worktree 并将其作为独立 Project 窗口打开
- [ ] 可移除符合条件的 worktree，危险操作明确确认且默认安全
- [ ] worktree 锁定、未提交修改和路径错误有正确反馈
- [ ] 不提供把多个 worktree 聚合成一个 Source Control 的视图
- [ ] 真实 Git 测试验证 worktree 元数据、文件和删除结果
