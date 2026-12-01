# 03: External Change 保护

**What to build:** 交付 Project 文件与 Git 状态的外部变化处理，使用户审阅 agent 修改时看到最新内容，同时不丢失自己的未保存编辑。

**Blocked by:** 02: 多标签、Project 状态与崩溃恢复

**Status:** completed

- [x] 已打开文件无本地未保存修改时自动加载 External Change
- [x] 有本地未保存修改时保留用户内容并明确提示，不静默覆盖
- [x] 外部 Git 状态变化后 Source Control 可刷新到一致的新状态
- [x] 文件与 Git 状态刷新不得把短暂部分写入误报为稳定最终状态
- [x] 目录监视不可用时提供手动刷新和可理解反馈
- [x] 使用真实文件系统和 Git 进程测试外部修改、冲突提示与刷新

## Comments

- 合并验证：`go test -race -count=1 ./...` 与 `go vet ./...` 均通过；真实文件系统及 Git 测试覆盖干净文件自动/手动重载、未保存内容与 MyGo 原生编辑器按键输入保护及冲突提示、Git 状态与可编辑 diff 刷新、60ms 合并及过期刷新保护、监视器启动/运行失败后的手动刷新，以及显式保存解除冲突。External Change 定向 race 测试重复 5 次通过，并回归 ticket 08 的可编辑 diff/暂存行为；保留 `SaveDocument`/`SaveDiff` 提交生命周期调用链。未进行手动原生窗口或跨平台监视器验证。
