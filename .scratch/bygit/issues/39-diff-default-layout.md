# 39: Diff 默认布局与空白开关状态

**What to build:** 让 Diff View 默认 split（spec.md:161），并修掉空白开关的过期状态。

**Blocked by:** 无

**Status:** completed

背景：`internal/app/project.go:104` 设 `c.diffLayout = Automatic`；`internal/app/source_control.go:504-510` 在宽度 < `DiffAutoSplitMinWidth` 时解析为 Inline，与 spec "Diff View 默认 split，可切换 inline" 冲突。用户已确认以 spec 为准，取消窄窗自动内联降级。`ToggleIgnoreWhitespace`（`internal/app/source_control.go:479-488`）基于可能过期的 `c.state.Diff.IgnoreWhitespace` 取反。

- [x] 新打开/切换 Diff 时默认 Split；窄窗不再自动降级为 Inline
  - `internal/app/project.go:104` 初始化为 Split；`internal/app/diff.go:19-20` 只保留 Split/Inline。`internal/app/diff_reading_test.go:65 TestDiffLayoutDefaultsToSplitAndExplicitInlinePersists` 与 `internal/desktop/diff_reading_test.go:86 TestDiffLayoutDefaultsToSplitOnNarrowViewportAndExplicitInlinePersists` 覆盖默认值及 600 DIP 窄窗仍为 Split。
- [x] 删除 Automatic 布局及其 720 DIP 阈值逻辑、`LayoutAutomatic` 字段与宽度跟踪，除非仍被非默认路径使用；删除后不得留下死代码
  - 删除 `Automatic`、`DiffAutoSplitMinWidth`、`DiffView.LayoutAutomatic`、`Controller.diffViewportWidth`、`SetDiffViewportWidth`、桌面 Auto 按钮与 `reportDiffWidth`。`grep -rn 'Automatic\|LayoutAutomatic\|DiffAutoSplitMinWidth\|diffViewportWidth\|reportDiffWidth\|SetDiffViewportWidth' --include='*.go' internal` 仅剩无关的 "Automatic merge failed" 与 Automatic External Change 测试文案。
- [x] 用户手动切 Inline 后保持该选择（按项目/会话的既有语义），无隐藏自动回切
  - `internal/app/source_control.go:544 SetDiffLayout` 只接受 Split/Inline 并写入 `c.diffLayout`；上述 app/desktop 测试验证切换文件、刷新 Source Control、重载和多次 resize 后仍为 Inline。
- [x] ToggleIgnoreWhitespace 以控制器自己的权威状态为准；连续快速切换两次必须与真实 git diff 输出（--ignore-all-space）一致
  - `internal/app/source_control.go:479 ToggleIgnoreWhitespace` 改为翻转 `c.diffIgnoreWhitespace`，不再读取可能过期的 `c.state.Diff.IgnoreWhitespace`；加载中（`DiffLoading`）也允许切换。`internal/app/controller_test.go:529 TestIgnoreWhitespaceDoubleToggleMatchesGitDiff` 用真实 Git 仓库逐行比较普通 `git diff` 与 `--ignore-all-space` 输出，覆盖双向连续两次切换。
- [x] 更新 `docs/vscode-git-parity.md`：E12 由 Match 改为按 spec 的显式偏差（Excluded 或 Difference 并注明 spec.md:161），Follow-up ownership 表同步；不得留下无主差异
  - E12 位于 `docs/vscode-git-parity.md:142`，结果为 Difference 并引用 spec.md:161；汇总为 Match 140 / Difference 1 / Excluded 10 / Total 151。Follow-up ownership 表新增 `| 39 (closed: accepted spec deviation, spec.md:161) | E12 |`（`docs/vscode-git-parity.md:493`），E6 证据补充双切换测试。
- [x] 真实 Git 测试覆盖：窄视图宽度下默认仍 Split、显式 Inline 保持、空白开关连切两次后 diff 与 git 输出一致
  - 测试使用 `t.TempDir()` 与系统 Git，无 mock；`internal/desktop/diff_reading_test.go:86` 设置 600×800 窄视口；`internal/app/controller_test.go:529` 使用 `git diff --ignore-all-space` 的真实输出。


## Verification

- gofmt -l internal produced no output.
- go vet ./... passed.
- go test ./... -count=1 passed: internal/app 165.680s, internal/desktop 55.593s, internal/hygiene 0.553s, internal/release 26.810s.
- Targeted: go test ./internal/app ./internal/desktop -run 'TestDiffLayoutDefaultsToSplit|TestDiffLayoutAndCollapseSurviveLargeDiffReload|TestIgnoreWhitespaceDoubleToggleMatchesGitDiff|TestDiffLayoutCanSwitchBetweenSplitAndInline|TestIgnoreWhitespaceReloadsTheSelectedDiff' -count=1 passed.
- Parity counts re-derived from the table: Match 140, Difference 1, Excluded 10, Total 151.

## Not verified

- No native macOS window inspection, screenshot, pixel layout, or manual interaction was performed; desktop evidence is headless native-shell testing only.
- No IME, input-method, or accessibility (VoiceOver) interaction was tested.
- No Windows or Linux build, rendering, or Git behavior was tested.
- No real network remote was used; this ticket did not change network behavior.
