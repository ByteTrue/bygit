# 31: 历史比较与内联 Blame

**What to build:** 支持把提交与任意 ref、远程分支或 merge base 比较，并在编辑器中提供内联 blame 装饰与状态栏信息。

**Blocked by:** 17: Graph、blame 与 multi-diff
10: 分支与基础历史

**Status:** completed

- [x] 可选择提交与分支、tag、远程 ref 或 merge base 比较并打开只读 Diff View
- [x] 比较结果支持既有 split/inline、文件列表与 multi-diff 行为
- [x] 编辑器内联显示每行最近提交与作者信息，可关闭，且不阻塞输入与滚动
- [x] 状态栏显示当前行归属提交并可跳转历史
- [x] 大文件、超大历史与工作区修改时不阻塞 UI，失败可诊断
- [x] 真实 Git 测试验证比较基线与 blame 行归属

## Comments

- 实现：`internal/app/compare.go` 新增 `CompareHistoryCommitWithRef` 与 `CompareHistoryCommitWithMergeBase`，分别把选中提交与分支、tag、远程跟踪 ref、任意提交或 merge base 比较；两边都用 `git rev-parse --verify --end-of-options <rev>^{commit}` 解析，再复用 `readDiffBetween` 的只读文件列表、逐文件 patch 与 hunk 解析。`internal/app/commit_diff.go` 把原有 `readCommitDiff` 拆成“解析提交/父提交 + `readDiffBetween`”，新增 `BaseLabel`/`MergeBase` 元数据；比较结果的所有 `DiffView.Editable` 均为 false，并沿用既有 split/inline 布局。
- 实现：`internal/app/blame.go` 新增 `ShowInlineBlame`/`HideInlineBlame`，使用独立于 `ShowBlame` 的 `State.InlineBlame` 快照，避免破坏专用 Blame 视图。`internal/desktop/inline_blame.go` 只对可见行加固定余量生成 MyGo trailing inlay；编辑器文本与 blame 快照不一致时隐藏归属。状态栏显示当前行作者、摘要、短提交，并提供返回 Commit Graph 的按钮；开关、加载、比较和跳转都通过 `shell.run` 后台派发并在 `Window.Update` 回 UI。`docs/vscode-git-parity.md` 的 K9/K10/K11 已改为 Match，汇总更新为 126 Match / 15 Difference / 10 Excluded / 151 Total，并移除已过时的 Follow-up ownership 行，剩余行数与 15 条 Difference 一致。
- 验证：`go vet ./...` 无发现；`go test -race -count=1 ./...` 通过（internal/app 178.593s、internal/desktop 70.081s、internal/release 39.252s）。定向验证：`go test -race -count=1 ./internal/app -run 'TestCompare|TestInlineBlame|TestShowCommitInHistory'` 通过（4.843s）；`go test -race -count=1 ./internal/desktop -run 'TestHistoryCompare|TestInlineBlame|TestLongHistoryLoad'` 通过（41.573s），包含既有 5000 commit 异步历史测试。真实临时 Git 仓库覆盖分支、tag、远程 ref、任意提交、merge base、失败诊断与通知刷新、blame 行归属、状态栏跟随光标、历史跳转以及关闭；5000 行 blame 只构造请求范围内的 inlay，并验证编辑后旧归属不再显示。
- 限制：未进行人工原生窗口、像素布局、键盘或屏幕阅读器/可访问性验证，桌面行为仅由 headless UI 测试覆盖。仅验证 macOS 27.0.1 arm64、Go 1.27.3、Git 2.54.0；未测 Windows、Linux 或其他版本。内联 blame 是快照，外部历史变化不会自动重绘，编辑行在重新加载前隐藏归属；固定余量之外的滚动需要下一帧重建装饰，未做帧耗时基准。5000 行测试证明 inlay 构造有界，不证明大仓库帧率；未进行大仓库性能或内存测量。
- 首次全量 `go test -race -count=1 ./...` 曾出现既有 `TestProjectSearchShowsRealMatchesAndSelectsTheClickedMatch` 瞬时失败（搜索状态未稳定）；该测试定向 `-count=5` 及 desktop 包级 race 重跑均通过，最终全量运行通过。未放宽任何超时或断言。
