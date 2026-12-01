# 30: Stash 全删与 Merge 收尾对齐

**What to build:** 提供 drop all stashes，并让 Merge Editor 在最后一个冲突解决后要求显式的 commit 或 continue，而不是自动收尾。

**Blocked by:** 15: Stash 管理
20: 三方 Merge Editor

**Status:** completed

- [x] 支持一次删除全部 stash，确认对话框默认取消并说明不可恢复
- [x] 部分删除失败时报告哪些 stash 保留，不谎报全部成功
- [x] 完成最后一个冲突文件后不自动提交或结束 merge，界面进入明确的 commit/continue 状态
- [x] 该收尾状态与既有 ContinueMerge、abort、脏文档保护一致
- [x] 真实 Git 测试覆盖 drop all 与 merge 收尾的完整状态转换

## Comments

- Validation: real Git temp repos, no Git mocking. Drop-all is covered by TestDeleteAllStashesRequiresDefaultSafeConfirmation, TestDeleteAllStashesReportsPartialDeletion, and TestDeleteAllStashesLeavesWorktreeAndIndexUntouched. Merge finish is covered by TestMergeEditorCompleteStagesOneFileAndContinuesOnlyAfterAllResolved, TestContinueMergeRequiresSingleUseFinishConfirmation, TestMergeEditorExplicitCommitFinishesResolvedMerge, TestMergeEditorAbortAfterAllConflictsResolvedHonorsUnsavedDocuments, and TestContinueMergeSurfacesPreCommitHookFailureAndKeepsHistory. Desktop confirmation defaults are covered by TestStashDropAllDialogUsesCancelAsDefault, TestMergeFinishDialogUsesCancelAsDefault, and TestSourceControlDeleteAllStashesUsesDefaultSafeConfirmation.
- `go test -race -count=1 -timeout 900s ./...` passed: internal/app 121.315s, internal/desktop 52.349s, internal/hygiene 1.659s, internal/release 33.585s. `go vet ./...` passed.
- Parity matrix: H11 and I22 moved to Match with executable evidence; totals are 128 Match (including 7 superset), 13 Difference, 10 Excluded, 151 total, based on branch base a4fefcb.
- Limits: Git has no deterministic hook for one stash-drop failure; the partial path uses a context cancellation between controller drop iterations after one real Git drop. Desktop dialogs were exercised headlessly, not by visually comparing native windows with VS Code.
