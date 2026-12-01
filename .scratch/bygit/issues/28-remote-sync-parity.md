# 28: 远程同步补全

**What to build:** 补齐 fetch all、fetch prune、pull/sync rebase 与显式 force push，使远程工作流与 VS Code 内置 Git 对齐，同时保持危险操作默认安全。

**Blocked by:** 11: 显式远程同步
13: Remote 管理

**Status:** completed

- [x] 支持一次 fetch 全部 remote，并在单个 remote 上支持 prune
- [x] 支持 pull --rebase 与 sync rebase，冲突时进入既有 rebase 冲突流程且可 continue/abort/skip
- [x] 支持显式 force push，必须二次确认、明确说明会覆盖远端历史，且默认选项为取消
- [x] 保留 force-with-lease 作为更安全的默认强制方式
- [x] 进度、取消、凭据失败与网络失败均可诊断，凭据不落盘
- [x] 真实本地 bare remote 测试覆盖成功、拒绝、冲突与取消路径

## Comments

- 验证：在真实临时 Git 仓库与 bare remote 上覆盖 G6、G7、G9、G13、G15。FetchAll 逐个 remote 执行 fetch，某个 remote 失败时健康 remote 仍更新且失败诊断包含该 remote 的错误；FetchPrune 删除远端已删除的 tracking ref，同时保留仍存在的 ref；PullRebase 验证线性重放、未保存编辑器拒绝、以及 note.txt 冲突进入既有 History Operation（rebase），Continue、Skip、Abort 均由现有流程完成；SyncRebase 验证线性重放后推送，以及 pull 冲突时在 push 前停止；普通 Push 不会覆盖远端，只有 RequestForcePush 后的 ConfirmForcePush 会执行 --force，确认前远端不变，取消、过期、篡改或重放的确认、无 upstream、远端 hook 拒绝和取消 push 都有诊断；凭据测试用本地 HTTP 401 服务确认 GIT_TERMINAL_PROMPT=0 生效且不写 ~/.git-credentials。测试位于 internal/app/remote_sync_parity_test.go（TestFetchAllUpdatesEveryRemote、TestFetchAllReportsFailingRemoteAndStillFetchesHealthyRemotes、TestFetchAllWithoutRemotesIsDiagnosed、TestFetchPruneRemovesDeletedRemoteBranches、TestFetchPruneCancelReportsPartialProgress、TestFetchAllCancelReportsRemainingWork、TestRemoteCredentialFailureIsDiagnosedWithoutPrompting、TestPullRebaseReplaysLocalCommitsOnUpstream、TestPullRebaseRejectsUnsavedEditorsBeforeContactingRemote、TestPullRebaseConflictContinuesThroughExistingFlow、TestPullRebaseConflictSkipsThroughExistingFlow、TestPullRebaseConflictAbortsThroughExistingFlow、TestSyncRebaseRebasesThenPushes、TestSyncRebaseConflictStopsBeforePush、TestForcePushRequiresExplicitConfirmationAndOverwritesRemoteHistory、TestForcePushRejectsStaleOrCanceledConfirmations、TestForcePushWithoutUpstreamReturnsGuidanceWithoutPublishing、TestForcePushCancelKeepsRemoteAndReportsPartialDiagnostics、TestForcePushHookRejectionKeepsDiagnostics），internal/desktop/remotes_test.go:269、:406、:497 以及 internal/desktop/shell_test.go:51。测试使用真实系统 Git，没有 mock；取消测试用阻塞 upload-pack 或 pre-receive hook 观察状态，并用有界 deadline 等待，没有用 sleep 作为同步手段。
- 全量验证：go vet ./... 通过；最终树 go test -race -count=1 -timeout 900s ./... 通过（internal/app 127.717s、internal/desktop 56.961s、internal/release 30.832s，均 ok）。此前全量运行中既有 desktop 测试曾两次偶发，均不在本 ticket 修改范围，且未放宽任何断言或超时：TestSourceControlMultiDiffBlameAndTagsUseSharedController 一次报 graph_blame_tags_test.go:148 "remote tag delete control missing"（输出文本实际包含目标标签），该测试单独重跑、desktop 包全量重跑及 -count=20 -timeout=15m 压力重跑均通过；TestSourceControlMergeConflictControlsContinueAndAbort/continue 一次报 merge_test.go:145 "UI continued merge blob = \"ours\\n\""，该测试以 -count=20 -timeout=15m 单独压力重跑通过。随后最终全量运行通过。上述 focused app 与 desktop 命令也分别通过。
- 限制：未进行人工原生 GUI 点击；Force Push 确认框的取消默认值由 headless 测试和 DefaultButton: 0 / CancelButton: 0 源码断言验证，不是实际鼠标点击。远程测试只使用本机 bare remote、file remote 和本地 HTTP 401，不覆盖真实 GitHub、GitLab、SSH 服务器、凭据管理器或代理，因此不对这些环境作声明。仅在 macOS arm64（Go 1.27.3、Git 2.54.0）验证，不声称 Windows、Linux、其他 Git 版本或其他 macOS 版本。FetchAll 有意不使用 git fetch --all：逐个 remote 执行可给出逐 remote 的进度、取消与失败归属清单；本地 Git 2.54.0 实验显示 git fetch --all 在单个 remote 失败时也返回 1 并继续更新健康 remote，因此循环的目的是诊断归属与操作控制，而非退出码。
