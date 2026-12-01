# 21: Worktree 管理

**What to build:** 交付 worktree 管理，同时保持每个窗口只有一个根 Project 的产品边界。

**Blocked by:** 10: 分支与基础历史

**Status:** completed

- [x] 可查看当前仓库的 worktree 及其分支、路径和状态
- [x] 可添加 worktree 并将其作为独立 Project 窗口打开
- [x] 可移除符合条件的 worktree，危险操作明确确认且默认安全
- [x] worktree 锁定、未提交修改和路径错误有正确反馈
- [x] 不提供把多个 worktree 聚合成一个 Source Control 的视图
- [x] 真实 Git 测试验证 worktree 元数据、文件和删除结果

## Comments

- 合并验证：将 `integration/bygit`（`5676afa`，含 tag、graph/blame/multi-diff、submodule、rebase/merge、remote 与发布准备）合入 ticket 分支，合并提交 `b925732`；冲突仅 `cmd/bygit/main.go`、`internal/app/controller.go`、`internal/desktop/shell.go`。`main.go` 完整保留集成的多窗口生命周期、逐窗口菜单闭包和 `SetProjectWindowOpener` seam，删除 ticket 侧已被替代的 windowShell/window map 设计；controller/shell 在集成结构体上补入 worktree 移除确认与面板字段，并把 `s.openProjectWindow` 改为 `s.projectWindowOpener`。合并后与集成分支逐文件比较，差异仅为 ticket 21 新增内容，未丢失任何已合并状态模型或单窗口单根边界。
- 验证：真实临时 Git 仓库覆盖 worktree 列表的 current、main、detached、locked（含 reason）、prunable、missing、dirty、status-error 元数据与路径/分支显示；添加要求绝对路径和已存在的本地分支，拒绝缺失父目录、已存在目标、Project 内部路径、非法/已检出分支；添加和选中 worktree 通过 `SetProjectWindowOpener` seam 以独立 Project 窗口打开；移除为取消优先，并依次拒绝 current/main/locked/missing/prunable/status-error/dirty，不使用 `--force`；确认移除前会重新检查 dirty，成功后保留分支引用与提交。双控制器测试确认主仓库与 worktree 各自只显示自己的变更与文档内容，不聚合。`go vet ./...` 通过；`go test -race -count=1 ./...` 通过（`internal/app` 68.832s、`internal/desktop` 33.678s、`internal/release` 24.382s）。未放宽测试或超时。
- 集成验证：ticket 分支（`64dba93`）以合并提交 `480d9b8` 合入 `integration/bygit`；合并后 `go vet ./...` 通过，`go test -race -count=1 ./...` 通过（`internal/app` 71.822s、`internal/desktop` 33.067s、`internal/release` 24.186s）。未放宽测试或超时。
- 限制：未提供 lock/unlock 命令，只展示 Git 报告的锁定状态与原因；Worktrees 面板打开时会暂时隐藏 Source Control 的其他区块；列表需要逐个 checkout 执行 `git status`，worktree 数量多时开销线性增加；未做人工原生 UI 验证，桌面行为由 headless UI 测试覆盖。
