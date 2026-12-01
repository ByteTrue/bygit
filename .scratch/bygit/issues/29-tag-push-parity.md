# 29: Tag 推送补全

**What to build:** 支持推送全部 tag，以及分支推送时 follow tags，使 tag 发布不需要逐个操作。

**Blocked by:** 16: Tag 管理
11: 显式远程同步

**Status:** completed

- [x] 支持将全部 tag 推送到指定 remote，并在无 tag 时给出明确结果
- [x] 支持分支推送时 follow tags，仅推送可达的 annotated tag
- [x] 单个 tag 推送、删除与远端冲突的既有行为保持不变
- [x] 推送前说明目标 remote 与影响范围，失败输出可展开诊断
- [x] 真实 bare remote 测试验证远端 refs 与失败路径

## Comments

- 实现：internal/app/tags.go 新增 RequestPushAllTags、CancelPushAllTags、ConfirmPushAllTags 与 ErrNoTagsToPush。请求阶段读取本地 tag，确认信息包含目标 remote、tag 数量与名称及影响范围；确认阶段校验 nonce、remote 和 tag 集合，并重新读取本地 tag 以拒绝请求后发生变化的范围，执行 git push --progress --tags -- REMOTE，不强制覆盖。无本地 tag 时不联系远端，发布成功类通知并返回可识别的 ErrNoTagsToPush。internal/app/remote_operations.go 的 PushOptions 新增 FollowTags，分支推送追加 --follow-tags。桌面端在 Tags 面板提供 Push all tags to REMOTE 的默认取消确认，在 Remotes 面板提供 Follow tags 选项；所有调用仍经 app.Controller，后台执行并通过 Window.Update 刷新。
- 测试：internal/app/tags_test.go:208 TestPushAllTagsPushesEveryLocalTagAndKeepsResultThroughRefresh 使用真实 bare remote，验证 lightweight 与 annotated tag 均到达远端、远端对象类型分别为 commit 与 tag、peeled target 正确、本地 tag 保留、通知在刷新后仍存在；internal/app/tags_test.go:293 TestPushAllTagsReportsNoTagsWithoutContactingRemote 验证无 tag 时给出明确成功结果且无需远端；internal/app/tags_test.go:326 TestPushAllTagsReportsRemoteTagConflictWithoutMovingLocalTag 验证远端 tag 已分叉时推送失败、远端与本地 ref 均不被移动，通知保留可展开的 Git 诊断；internal/app/tags_test.go:380 TestPushAllTagsTargetsOnlyTheConfirmedRemote 验证非 origin 的指定 remote 收到全部 tag 而 origin 不受影响；internal/app/tags_test.go:426 TestPushAllTagsRejectsScopeChangedAfterRequest 验证请求确认后 tag 集合变化时拒绝推送且远端不变，避免 --tags 扩大已确认范围。internal/app/remote_operations_test.go:590 TestPushFollowTagsPublishesOnlyReachableAnnotatedTags 验证仅可达 annotated tag 被 follow，lightweight 与不可达 annotated tag 不推送；internal/app/remote_operations_test.go:622 验证未启用该选项时行为不变。internal/desktop/tags_push_test.go:14、:93、:139 通过 headless UI 验证确认/取消、无 tag 信息结果和 Follow tags 勾选后的真实推送。
- 既有行为：原有 single-tag push、local/remote tag delete 与 remote tag conflict 测试未修改并继续通过。
- 验证命令与结果：go test ./internal/app -run 'PushAllTags|FollowTags' -count=1 -v 通过；go test ./internal/desktop -run 'TestTagsPanel|TestRemotesFollowTags' -count=1 -v 通过；新增测试以 -count=3 -timeout=300s 重复运行通过（app 18.829s、desktop 10.099s）；go vet ./... 无输出。最终 go test -race -count=1 ./... 通过（internal/app 187.140s、internal/desktop 112.985s、internal/release 88.910s）。此前一次全量运行中 internal/desktop 曾失败于既有的 TestSourceControlMultiDiffBlameAndTagsUseSharedController（internal/desktop/graph_blame_tags_test.go:148 报 remote tag delete control missing，但失败信息列出的 texts 已包含 Delete remote tag v1.0.0）；该测试单独以 -count=10 -timeout=300s 通过（24.249s），其后两次全量运行均通过。未放宽任何超时或断言；该间歇性现象已如实记录，未能稳定复现。
- 文档：docs/vscode-git-parity.md 的 G18、J4、J7 由 Difference 改为 Match，加入上述测试的 file:line 证据；汇总更新为 Match（含 superset）126、Difference 15、Excluded 10、Total 151。Follow-up ownership 移除已完成的 29，并移除已由 ticket 26、27 完成却仍残留的 26、27 行，保持与 D8-D11、F2/F3/F6/F8 已是 Match 的事实一致。
- 限制：未进行人工原生窗口点击，确认框默认按钮与取消按钮仅由 headless 测试及源码中的 DefaultButton: 0 / CancelButton: 0 验证，不声称 accessibility 或真实窗口布局。证据仅覆盖 macOS arm64（Go 1.27.3、Git 2.54.0）；未测试 Windows、Linux、其他 Git 版本或其他 macOS 版本。远端测试使用本地 bare repository 与 file remote，不证明 GitHub、GitLab、SSH、credential helper、代理或托管方保护行为。未实现 plain force tag update；远端冲突按 Git 语义失败并保留诊断。
