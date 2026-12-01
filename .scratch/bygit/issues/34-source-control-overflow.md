# 34: Side Control 面板溢出不可达

**What to build:** 让 Source Control 侧栏在窗口高度不足时仍可访问全部控件，消除底部操作被裁剪的问题。

**Blocked by:** 无（独立 UI 修复）

**Status:** ready-for-agent

背景（已复现）：`internal/desktop/graph_blame_tags_test.go:148` 在 `go test -race -count=20 -run 'TestSourceControlMultiDiffBlameAndTagsUseSharedController$'` 下 20 次中失败 2 次，报 `remote tag delete control missing`，而 `tt.Texts()` 同时包含 `Delete remote tag v1.0.0`。根因不是测试超时：Source Control 面板是 `ui.Column(c).Width(290).FillHeight()`（`internal/desktop/source_control.go:16`），没有外层滚动；当一条通知（`internal/desktop/shell.go:355` 的 notification row）出现时整体下移约 28px，底部标签按钮落到 1000×700 视口之外，命中测试失败，真实用户在小窗口下也无法点到这些控件。

- [ ] Source Control 面板标题与切换按钮保持固定，内容区可纵向滚动
- [ ] 1000×700 窗口、存在通知时，底部控件（例如 Delete remote tag / Delete tag / Commit / Stash）可滚动到并成功点击
- [ ] 长分支/标签/历史/工作树列表仍保持有界高度，不因外层滚动退化为无限长
- [ ] 新增 headless 回归测试固定该场景；`TestSourceControlMultiDiffBlameAndTagsUseSharedController` 在 `-count=50` 下稳定
- [ ] 不改变既有键盘快捷键与面板信息架构
