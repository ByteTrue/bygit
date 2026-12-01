# 16: Tag 管理

**What to build:** 交付 tag 的创建和审阅，并与既有显式远程同步能力正确衔接。

**Blocked by:** 10: 分支与基础历史

**Status:** completed

- [x] 可查看 tag 及其指向提交
- [x] 支持创建约定类型的 tag 并打开对应历史或 diff
- [x] 支持删除本地 tag，危险操作确认且默认安全
- [x] 远程 tag 操作只能由用户显式发起
- [x] 重复、无效引用和远程失败有清晰诊断
- [x] 真实 Git 与本地 remote 测试验证 tag 引用和传输结果

## Comments

- 合并验证：将 `integration/bygit`（`3225eef`）合入 ticket 分支，合并提交 `d03183f`；唯一文本冲突为 `internal/desktop/shell.go` 的 shell 结构体，保留 tag/blame/multi-diff 字段并补入集成的 `cloneSubmodules` 与 `projectWindowOpener`。tag 操作统一通过 `clearNotificationLocked`/`publishNotificationLocked` 发布结果，刷新 Source Control 后显式 push 的通知仍保留。
- 验证：真实 Git 仓库与本地裸 remote 覆盖 lightweight/annotated tag 创建、列表显示目标提交短 SHA、打开 tag 指向提交的 diff、重复 tag 与非法引用诊断、取消优先的本地删除（不触碰 remote）、显式 push、远程失败诊断、取消优先且确认后删除远程 tag。`go vet ./...` 通过；`go test -race -count=1 ./...` 通过（`internal/app` 74.528s、`internal/desktop` 39.259s、`internal/release` 32.399s）。
- 集成验证：ticket 分支（`1a42386`）以合并提交 `29ea2ec` 合入 `integration/bygit`，合并无冲突；合并后 `go vet ./...` 通过，`go test -race -count=1 ./...` 通过（`internal/app` 69.415s、`internal/desktop` 35.644s、`internal/release` 28.584s）。未放宽现有测试或超时（`waitDesktopState` 仍为 10s）。
- 限制：远程 tag 操作仅在用户点击 Push/Delete 后执行，remote 输入为空时回退 `origin`；非 commit 对象上的 tag 可列出但无法打开提交历史或 diff；未做人工原生 UI 验证，桌面行为由 headless UI 测试覆盖。
