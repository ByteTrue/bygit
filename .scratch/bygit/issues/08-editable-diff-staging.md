# 08: 可编辑 Diff View 与暂存操作

**What to build:** 交付从审阅到准备提交的完整操作。用户可直接修正当前版本，并精确暂存、取消暂存或丢弃变更。

**Blocked by:** 07: Source Control 状态与只读 Diff View

**Status:** completed

- [x] Diff View 当前侧可编辑，保存后 Text Editor、Git 状态和 diff 一致
- [x] 支持 stage、unstage 和 discard，操作后分类与内容正确刷新
- [x] discard 等危险操作明确说明影响，确认默认选择安全选项
- [x] 未保存编辑与 Git 操作交错时不会静默丢失用户内容
- [x] 长 diff 编辑、文件切换和布局切换保持正确状态
- [x] 真实 Git 测试验证索引、工作区和文件内容，不只检查 UI 文本

## Comments

- 合并验证：`go test -race -count=1 ./...` 与 `go vet ./...` 均通过；真实 Git 测试覆盖工作区、未跟踪及暂存 diff 编辑保存、仅更新索引 blob、stage/unstage/discard 的内容与分类、未保存编辑保护及文件切换状态保留，并回归 init/clone 和标签/会话恢复。未进行手动原生 discard 对话框验证。
