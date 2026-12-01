# 03: External Change 保护

**What to build:** 交付 Project 文件与 Git 状态的外部变化处理，使用户审阅 agent 修改时看到最新内容，同时不丢失自己的未保存编辑。

**Blocked by:** 02: 多标签、Project 状态与崩溃恢复

**Status:** ready-for-agent

- [ ] 已打开文件无本地未保存修改时自动加载 External Change
- [ ] 有本地未保存修改时保留用户内容并明确提示，不静默覆盖
- [ ] 外部 Git 状态变化后 Source Control 可刷新到一致的新状态
- [ ] 文件与 Git 状态刷新不得把短暂部分写入误报为稳定最终状态
- [ ] 目录监视不可用时提供手动刷新和可理解反馈
- [ ] 使用真实文件系统和 Git 进程测试外部修改、冲突提示与刷新
