# 09: 完整提交生命周期

**What to build:** 交付日常提交及约定的提交修正能力，让提交结果、hooks 和失败原因都可观察、可诊断。

**Blocked by:** 08: 可编辑 Diff View 与暂存操作

**Status:** completed

- [x] 支持从暂存内容创建提交，空提交等边界行为与系统 Git 一致
- [x] 支持 amend、no-verify 和 undo commit 的约定行为
- [x] 显式 Git 操作触发的 hooks 按系统 Git 规则运行
- [x] hooks 或 Git 失败不会伪报成功，完整输出可展开查看
- [x] 提交后 Source Control、历史和已打开 Diff View 刷新一致
- [x] 真实临时仓库测试提交对象、索引、hooks 成功与失败路径

## Comments

- 合并验证：`go test -race -count=1 ./...` 与 `go vet ./...` 均通过；真实临时 Git 仓库覆盖提交对象、amend、no-verify、soft-reset undo 及 root commit 拒绝、索引/工作区保留、hooks 成功与失败、完整诊断和空提交行为；共享 Controller 的桌面测试覆盖 Source Control 与已打开 Diff View 刷新，以及提交诊断和 External Change 提示并存。未进行手动原生窗口验证。
