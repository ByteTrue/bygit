# 39: Diff 默认布局与空白开关状态

**What to build:** 让 Diff View 默认 split（spec.md:161），并修掉空白开关的过期状态。

**Blocked by:** 无

**Status:** ready-for-agent

背景：`internal/app/project.go:104` 设 `c.diffLayout = Automatic`；`internal/app/source_control.go:504-510` 在宽度 < `DiffAutoSplitMinWidth` 时解析为 Inline，与 spec "Diff View 默认 split，可切换 inline" 冲突。用户已确认以 spec 为准，取消窄窗自动内联降级。`ToggleIgnoreWhitespace`（`internal/app/source_control.go:479-488`）基于可能过期的 `c.state.Diff.IgnoreWhitespace` 取反。

- [ ] 新打开/切换 Diff 时默认 Split；窄窗不再自动降级为 Inline
- [ ] 删除 Automatic 布局及其 720 DIP 阈值逻辑、`LayoutAutomatic` 字段与宽度跟踪，除非仍被非默认路径使用；删除后不得留下死代码
- [ ] 用户手动切 Inline 后保持该选择（按项目/会话的既有语义），无隐藏自动回切
- [ ] ToggleIgnoreWhitespace 以控制器自己的权威状态为准；连续快速切换两次必须与真实 git diff 输出（--ignore-all-space）一致
- [ ] 更新 `docs/vscode-git-parity.md`：E12 由 Match 改为按 spec 的显式偏差（Excluded 或 Difference 并注明 spec.md:161），Follow-up ownership 表同步；不得留下无主差异
- [ ] 真实 Git 测试覆盖：窄视图宽度下默认仍 Split、显式 Inline 保持、空白开关连切两次后 diff 与 git 输出一致
