# 25: Hunk 级暂存与批量变更操作

**What to build:** 允许按 hunk 或选中行暂存、取消暂存、丢弃，并提供 stage all / unstage all，使审阅大改动时不必整文件处理。

**Blocked by:** 08: 可编辑 Diff View 与暂存操作

**Status:** completed

- [x] Diff View 可对单个 hunk 或选中行执行 stage、unstage、discard
- [x] 提供 stage all 与 unstage all，覆盖已跟踪与未跟踪文件且语义与 VS Code 内置 Git 一致
- [x] 暂存部分行后工作区、索引、Source Control 分组和 diff 内容一致刷新
- [x] 未保存编辑、stale 快照、二进制/超大文件、冲突路径均有明确拒绝或保护，不静默丢失内容
- [x] discard 等危险操作明确说明影响并默认安全
- [x] 真实 Git 测试验证索引与工作区字节内容，不 mock Git

## Comments

- 验证：在 ticket 工作树内新增临时独立测试（package app_test，使用 t.TempDir 创建真实 Git 仓库，验证后删除），逐字节断言索引与工作区：两个 hunk 的修改文件只暂存第二个 hunk；新文件只暂存 6-6 行的部分插入；对已全量暂存的文件取消暂存第一个 hunk；丢弃两个 hunk 中的第一个而保留第二个；StageAll 对 modified a.txt/b.txt、deleted del.txt、untracked c.txt 产生 git diff --cached --name-status 依次 M/M/A/D，索引字节精确且工作区不变；UnstageAll 清空索引、恢复已跟踪文件的基线 blob、不移除未跟踪文件且不重建已删除文件。拒绝路径全部确认索引未变：二进制暂存/取消暂存报 "binary"；未保存编辑报 "unsaved edits" 且草稿保留，StageAll 同样整体拒绝；stale 快照报 "changed in Git since the diff was loaded"；冲突路径 StageAll 报 "conflict markers"、UnstageAll 报 "conflict path" 且 git ls-files -u 不变；混合删除+新增块拒绝拆分选择并提示选择该块全部变更行。6 个独立验证测试 go test -race -count=1 -run 'TestVerify' ./internal/app 通过（6.244s）；仓库内 TestStageHunkStagesOnlyThatHunk、TestStageSelectedLinesStagesOnlyThoseAddedLines、TestStageSelectedLinesRejectsSplittingAReplacementBlock、TestUnstageHunkRestoresOnlyThatHunkInTheIndex、TestUnstageSelectedLineKeepsOtherLinesStagedForNewFile、TestUnstageEveryLineRemovesTheIndexEntryForANewFile、TestDiscardHunkRequiresConfirmationAndRestoresOnlyThatHunk、TestPartialDiscardRejectsStaleDiffSnapshot、TestStageAllStagesTrackedAndUntrackedChanges、TestStageAllRejectsTheWholeBatchWhenAnyPathHasUnsavedEdits、TestPartialOperationsRejectConflictPaths、TestUnstageAllRestoresTheIndexAndKeepsWorkingTreeBytes、TestUnstageAllWorksBeforeTheFirstCommit、TestUnstageAllRejectsConflictPathsWithoutResettingThem 以及 desktop 的 TestSourceControlStagesHunkThenAllAndUnstagesAll、TestSourceControlStagesAndUnstagesSelectedLines 覆盖相同语义。go vet ./... 通过；go test -race -count=1 ./... 在 ticket HEAD d6cec55 上通过（internal/app 109.136s、internal/desktop 42.995s、internal/release 31.114s）。诚实记录：该全量运行之前有一次 ./... 中 TestSourceControlMergeConflictControlsContinueAndAbort/continue 报 "UI continued merge blob = \"ours\n\""（internal/desktop/merge_test.go:145）；该测试单独重跑、./internal/desktop 两次全量重跑以及最终 ./... 均通过，判定为并行负载下的资源竞争抖动而非本 ticket 引入的回归；未放宽断言或超时。
- 集成验证：合并提交 f22baba（parents ddc1405、d6cec55）上 go vet ./... 与 go test -race -count=1 ./... 均通过（internal/app 107.387s、internal/desktop 53.943s、internal/release 39.664s）。docs/vscode-git-parity.md 合并两侧更新后重数为 123 Match / 18 Difference / 10 Excluded / 151 total；C5-C9 证据均指向实际存在的测试与行号，179 处 path:line 引用逐条校验，仅修正了先前合并遗留的 K2/K3 两个陈旧行号（branches_test.go 271→280、317→326）。合并树干净。在最终 HEAD 416e724 上再次运行 go test -race -count=1 ./... 与 go vet ./... 仍通过（internal/app 101.937s、internal/desktop 41.716s、internal/release 23.111s）。同一次验收期间另有一次 ./... 中 TestSourceControlMultiDiffBlameAndTagsUseSharedController 报 "remote tag delete control missing"（Tags 视图，非本 ticket 改动路径）；该测试隔离重跑 5/5 通过，随后整套 ./... 再次通过，同样按并行负载下的既有时序抖动处理，未修改或放宽该测试。
- 限制：未进行人工原生 GUI 点击，确认对话框的默认安全按钮仅由 headless 测试与 DefaultButton/CancelButton 源码断言验证，不声称像素、键盘或无障碍行为。证据仅覆盖 macOS arm64（Go 1.27.3、Git 2.54.0），不声称 Windows、Linux、其他 Git 版本或其他 macOS 版本。二进制与超大文件仅验证为明确拒绝，不支持按 hunk 暂存；未做大型仓库性能测试。
