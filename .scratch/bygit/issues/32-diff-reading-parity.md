# 32: Diff 阅读增强

**What to build:** 补齐自动布局、折叠未变更区域与可访问 Diff 查看器，使阅读大 diff 时与 VS Code 内置 Git 的体验对齐。

**Blocked by:** 07: Source Control 状态与只读 Diff View
08: 可编辑 Diff View 与暂存操作

**Status:** ready-for-agent

- [ ] 提供按可用宽度自动选择 split 或 inline 的布局，并可与显式选择共存
- [ ] 支持折叠/展开未变更区域，且不影响上下文展开、编辑与暂存操作
- [ ] 提供可访问 diff 查看器，可用键盘逐处导航变更并朗读语义
- [ ] 折叠与自动布局在大 diff、文件切换、刷新后保持正确状态
- [ ] 真实 Git 测试覆盖折叠边界与自动布局决策；可访问性人工验证作为发布门槛单独记录
