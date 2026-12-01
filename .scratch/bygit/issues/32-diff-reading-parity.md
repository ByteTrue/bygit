# 32: Diff 阅读增强

**What to build:** 补齐自动布局、折叠未变更区域与可访问 Diff 查看器，使阅读大 diff 时与 VS Code 内置 Git 的体验对齐。

**Blocked by:** 07: Source Control 状态与只读 Diff View
08: 可编辑 Diff View 与暂存操作

**Status:** completed

- [x] 提供按可用宽度自动选择 split 或 inline 的布局，并可与显式选择共存
- [x] 支持折叠/展开未变更区域，且不影响上下文展开、编辑与暂存操作
- [x] 提供可访问 diff 查看器，可用键盘逐处导航变更并朗读语义
- [x] 折叠与自动布局在大 diff、文件切换、刷新后保持正确状态
- [x] 真实 Git 测试覆盖折叠边界与自动布局决策；可访问性人工验证作为发布门槛单独记录

## Comments

- 实现：`DiffLayout` 增加 `Automatic`，Controller 默认自动布局；渲染出的 Diff View 宽度回传给 `SetDiffViewportWidth`，窄于 `DiffAutoSplitMinWidth`（720 DIP）用 Inline，否则用 Split。显式 Split/Inline 覆盖自动决策，并在文件切换与重新加载后保留。`SetDiffExpandUnchanged` 只切换呈现，不重新读取 Git；`ExpandDiffContext` 仍加载整文件并默认展开。桌面工具栏提供 Auto/Split/Inline 与 Expand/Collapse unchanged。MyGo Diff View 的折叠分隔符负责只呈现三步上下文之外的未变更行。`DiffView.ChangeSummary` 按连续变更行（change run）而非上下文描述语义文本，因此同一 Git hunk 内的多个独立变更也能逐个朗读；桌面注册 F7/Shift+F7 逐处导航并聚焦变更，通过 `Context.Announce` 朗读；行级可访问节点由 MyGo Diff View 提供。
- 验证（真实临时 Git 仓库，不 mock Git）：自动布局边界、显式选择跨文件切换、宽度变化不改变 Snapshot/hunks：`internal/app/diff_reading_test.go:65 TestAutomaticDiffLayoutFollowsViewportWidth`；1000 行大 diff 重新加载后保持自动 Inline 与展开状态：`internal/app/diff_reading_test.go:247 TestAutomaticLayoutAndCollapseSurviveLargeDiffReload`；折叠/展开不改变 Snapshot、ContextLines、hunks 且折叠时仍可编辑保存：`internal/app/diff_reading_test.go:124 TestCollapseUnchangedRegionsKeepsContextAndEditing`；整文件上下文与呈现折叠相互独立：`internal/app/diff_reading_test.go:168 TestExpandDiffContextAndPresentationCollapseAreIndependent`；语义摘要真实 hunk 与增删改文案：`internal/app/diff_reading_test.go:195 TestDiffChangeSummaryDescribesRealGitHunks`、`internal/app/diff_reading_test.go:217 TestDiffChangeSummarySplitsMergedGitHunkIntoChanges`、`internal/app/diff_reading_test.go:307 TestDiffChangeSummarySplitsRunsInsideOneHunk`、`internal/app/diff_reading_test.go:329 TestDiffChangeSummaryWordsAdditionsAndDeletions`。桌面 headless 证据：1200→Split、900→Inline、显式选择覆盖与文件切换：`internal/desktop/diff_reading_test.go:88 TestDiffLayoutAutomaticFollowsRenderedWidthAndExplicitChoiceWins`；折叠边界 LineTop、工具栏展开/折叠、折叠状态 GoToHunk 后 Stage Hunk 只写真实索引中的第一个 hunk：`internal/desktop/diff_reading_test.go:164 TestDiffUnchangedRegionsCollapseExpandAndStageFromCollapsedView`；F7/Shift+F7 改变 CurrentHunk 并产生语义公告：`internal/desktop/diff_reading_test.go:223 TestDiffChangeNavigationAnnouncesSemanticChange`、`internal/desktop/diff_reading_test.go:257 TestDiffChangeNavigationSplitsOneGitHunkIntoChanges`。
- 最终验证命令：`go test -race -count=1 -timeout 900s ./...` 通过（bygit/internal/app 129.872s，bygit/internal/desktop 59.521s，bygit/internal/release 30.850s）；`go vet ./...` 通过；未放宽超时、重试或断言。聚焦命令 `go test -race -count=1 -timeout 300s ./internal/app -run 'Diff|Reading'` 通过（12.077s）；对应的 desktop 聚焦命令通过（10.619s）。桌面聚焦命令首次运行时，既有无关测试 `TestSourceControlMultiDiffBlameAndTagsUseSharedController` 在 `internal/desktop/graph_blame_tags_test.go:148` 偶发失败（remote tag delete control missing，UI 文本已包含该控件）；单独重跑通过（1.92s），随后完整聚焦命令重跑通过。该测试不涉及本 ticket 的 diff 代码，未修改其断言或超时。未修改 ticket 25 的可编辑 diff/hunk/行暂存路径，相关既有测试继续通过。
- 对齐矩阵：E12、E13、E14 从 Difference 改为 Match；按结果列逐行统计（awk 以第 2 列为 ID、第 7 列为 Result，Match 含 Match 与 Match (superset)）得到 Match 126 / Difference 15 / Excluded 10 / Total 151；Follow-up ownership 删除 ticket 32 行。
- 限制：未进行人工原生 GUI、VoiceOver 或其他辅助技术实测，F7/Shift+F7 与公告仅由 headless `ui.Tester` 的 screen-reader 模式验证；人工可访问性验证仍按 ticket 要求作为发布门槛。未在 Windows/Linux 或其他 Git 版本验证。720 DIP 阈值为固定常量，未按字号、缩放或具体字体调优。折叠/展开由工具栏控制并有测试；MyGo 分隔符点击展开未单独测试。未做真实大型仓库性能测量；1000 行文件用于大 diff 回归。ticket 分支尚未合入 `integration/bygit`，由独立 merger 处理。
