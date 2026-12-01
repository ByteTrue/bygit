# 34: Side Control 面板溢出不可达

**What to build:** 让 Source Control 侧栏在窗口高度不足时仍可访问全部控件，消除底部操作被裁剪的问题。

**Blocked by:** 无（独立 UI 修复）

**Status:** completed

背景（已复现）：`internal/desktop/graph_blame_tags_test.go:148` 在 `go test -race -count=20 -run 'TestSourceControlMultiDiffBlameAndTagsUseSharedController$'` 下 20 次中失败 2 次，报 `remote tag delete control missing`，而 `tt.Texts()` 同时包含 `Delete remote tag v1.0.0`。根因不是测试超时：Source Control 面板是 `ui.Column(c).Width(290).FillHeight()`（`internal/desktop/source_control.go:16`），没有外层滚动；当一条通知（`internal/desktop/shell.go:355` 的 notification row）出现时整体下移约 28px，底部标签按钮落到 1000×700 视口之外，命中测试失败，真实用户在小窗口下也无法点到这些控件。

- [x] Source Control 面板标题与切换按钮保持固定，内容区可纵向滚动（`internal/desktop/source_control.go:16-34`：标题与 Worktrees/Remotes/Refresh 在滚动容器外，内容区为 `ui.Scroll(...).Grow(1).TrackScroll(&s.sourceControlScroll)`；`internal/desktop/shell.go:396-401` 在切换侧栏时归零滚动位置）
- [x] 1000×700 窗口、存在通知时，底部控件可滚动到并成功点击（`TestSourceControlScrollsBottomControlsIntoView` 在 1000×700、`Pushed tag v1.0.0 to origin` 通知存在时滚轮滚动后点击 `Delete remote tag v1.0.0`、`Delete tag v1.0.0`、`Stash`；`go test -race -count=20` ok 35.500s）
- [x] 长分支/标签/历史/工作树列表仍保持有界高度（`source_control.go:109` 分支/标签 Height(100)、`:215` 历史 Height(120)、`:286` 标签 Height(96)、`internal/desktop/worktrees.go:31` 工作树 Height(150)）
- [x] 新增 headless 回归测试固定该场景；`TestSourceControlMultiDiffBlameAndTagsUseSharedController` 在 `-count=50` 下稳定（`go test -race -count=50 -timeout 1800s ./internal/desktop -run 'TestSourceControlMultiDiffBlameAndTagsUseSharedController$'` ok 129.229s；既有断言未删除、未放宽，仅点击前用滚轮将控件带入视口）
- [x] 不改变既有键盘快捷键与面板信息架构（仅重排外层容器；`go test -race -count=1 -timeout 900s ./...` 通过：app 141.904s、desktop 65.811s、hygiene 1.403s、release 32.123s；`go vet ./...` 通过）

## Comments

- 旧布局下新增回归测试在 `wheel-scroll to "Push tag v1.0.0"` 失败，修复后通过；本次改动还让 `stash_test.go` 的 1200×800 场景暴露自然布局（stash 条目位于 y=868），该测试改为滚动后点击左侧下方控件，产品行为以滚动到达为准。
- 全量 `gofmt -l internal/desktop` 无输出。未进行真实窗口/人机交互验证；未验证触控板惯性滚动。
