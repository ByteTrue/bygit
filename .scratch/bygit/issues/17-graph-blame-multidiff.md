# 17: Graph、blame 与 multi-diff

**What to build:** 交付提交 Graph、文件 blame 和多文件变更审阅，帮助用户理解 agent 或团队修改的来源与范围。

**Blocked by:** 10: 分支与基础历史

**Status:** completed

- [x] 提交 Graph 正确展示分支、合并和提交关系
- [x] blame 能定位文本行的提交来源并跳转到对应历史
- [x] multi-diff 可集中审阅多个文件并进入单个 Diff View
- [x] 长历史和大型 multi-diff 加载不阻塞 UI
- [x] 重命名、合并提交和无历史文件有可理解行为
- [x] 真实 Git 测试覆盖分支图、blame 归属和多文件内容

## Comments

- 合并验证：将 `integration/bygit`（`3225eef`）合入 ticket 分支，合并提交 `d03183f`；唯一文本冲突为 `internal/desktop/shell.go` 的 shell 结构体，保留 graph/blame/multi-diff 字段并补入集成的 `cloneSubmodules` 与 `projectWindowOpener`。其余文件由 Git 自动合并，通知写入改走 `clearNotificationLocked`/`publishNotificationLocked`。
- 验证：真实 Git 仓库覆盖分支、合并和收敛的 lane graph，以及 references 渲染、选择/滚动保留；`git fast-import` 构造 5,000 提交历史，验证异步调度（UI 门控前 History 为空）、5,000 行图和一帧渲染；blame 覆盖已提交行与工作区行，并可跳转到归属提交 diff 或工作区基线；100 文件 multi-diff 验证门控式异步加载后集中显示，并可进入单个可编辑 diff；重命名、merge first-parent diff 和无历史文件均有测试。`go vet ./...` 通过；`go test -race -count=1 ./...` 通过（`internal/app` 74.528s、`internal/desktop` 39.259s、`internal/release` 32.399s）。
- 集成验证：ticket 分支（`1a42386`）以合并提交 `29ea2ec` 合入 `integration/bygit`，合并无冲突；合并后 `go vet ./...` 通过，`go test -race -count=1 ./...` 通过（`internal/app` 69.415s、`internal/desktop` 35.644s、`internal/release` 28.584s）。未放宽现有测试或超时（`waitDesktopState` 仍为 10s）。
- 限制：lane graph 使用 ASCII 字符近似拓扑，不追求矢量/图形等价；未做人工原生 UI 验证，桌面行为由 headless UI 测试覆盖；5,000 提交测试验证异步调度、行数和一帧渲染，不测量逐帧滚动性能；大型 multi-diff 异步测试规模为 100 文件；blame 基于 `--line-porcelain` 的逐行归属，不提供图形化 blame 列。
