# 08: 可编辑 Diff View 与暂存操作

**What to build:** 交付从审阅到准备提交的完整操作。用户可直接修正当前版本，并精确暂存、取消暂存或丢弃变更。

**Blocked by:** 07: Source Control 状态与只读 Diff View

**Status:** ready-for-agent

- [ ] Diff View 当前侧可编辑，保存后 Text Editor、Git 状态和 diff 一致
- [ ] 支持 stage、unstage 和 discard，操作后分类与内容正确刷新
- [ ] discard 等危险操作明确说明影响，确认默认选择安全选项
- [ ] 未保存编辑与 Git 操作交错时不会静默丢失用户内容
- [ ] 长 diff 编辑、文件切换和布局切换保持正确状态
- [ ] 真实 Git 测试验证索引、工作区和文件内容，不只检查 UI 文本
