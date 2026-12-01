# 25: Hunk 级暂存与批量变更操作

**What to build:** 允许按 hunk 或选中行暂存、取消暂存、丢弃，并提供 stage all / unstage all，使审阅大改动时不必整文件处理。

**Blocked by:** 08: 可编辑 Diff View 与暂存操作

**Status:** ready-for-agent

- [ ] Diff View 可对单个 hunk 或选中行执行 stage、unstage、discard
- [ ] 提供 stage all 与 unstage all，覆盖已跟踪与未跟踪文件且语义与 VS Code 内置 Git 一致
- [ ] 暂存部分行后工作区、索引、Source Control 分组和 diff 内容一致刷新
- [ ] 未保存编辑、stale 快照、二进制/超大文件、冲突路径均有明确拒绝或保护，不静默丢失内容
- [ ] discard 等危险操作明确说明影响并默认安全
- [ ] 真实 Git 测试验证索引与工作区字节内容，不 mock Git
