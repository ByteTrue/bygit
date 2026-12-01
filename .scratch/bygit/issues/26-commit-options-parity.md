# 26: 提交选项补全

**What to build:** 补齐 VS Code 内置 Git 的 commit all、empty commit、sign-off，以及撤销 merge commit 时的独立确认，使用户在常见提交场景无需回退到命令行。

**Blocked by:** 09: 完整提交生命周期

**Status:** completed

- [x] 支持 only staged 与 all tracked changes 两种提交范围，未跟踪文件语义与 VS Code 一致
- [x] 支持创建空提交，并在无变更且未选择 empty 时给出可诊断提示
- [x] 支持 sign-off，生成符合 Git 约定的 trailer
- [x] 撤销 merge commit 时单独确认，说明会移除 merge 结果
- [x] hooks 成功/失败、no-verify、amend 与上述选项可组合且顺序正确
- [x] 真实 Git 测试验证提交对象、trailer、父提交与失败诊断

## Comments

- 验证：真实临时 Git 仓库与独立 shell 脚本确认 commit-all 提交未暂存的已跟踪修改并保留未跟踪文件；未启用 empty 时无变更提交失败并给出可诊断输出，启用后新提交树与父提交一致；sign-off 在提交消息末尾追加 Signed-off-by trailer；merge 提交的撤销由 RequestUndoCommit/ConfirmUndoCommit 两步完成，缺少 nonce、HEAD 已变化或未确认时拒绝执行，确认后 soft reset 到第一父提交并把 merge 结果保留在暂存区；amend、--no-verify、hooks 成功/失败与上述选项可组合，hook 失败时索引保持原状。新增 TestUndoMergeCommitRejectsStaleAndTamperedConfirmations、TestConfirmUndoCommitIsClearedOnProjectChange 和 TestCommitOptionsComposeWithSuccessfulHooks，覆盖 D8 声称的 nonce/HEAD 校验与成功 hook 组合；同时修复切换 Project 时未清除 pending merge-undo 确认的问题。go vet ./... 通过；go test -race -count=1 ./... 通过（internal/app 103.583s、internal/desktop 63.315s、internal/release 49.872s）。未放宽测试或超时。
- 集成验证：合并提交 7f46e48 上 go vet ./... 与 go test -race -count=1 ./... 均通过（internal/app 74.610s、internal/desktop 34.961s、internal/release 26.776s）；合并树与 ticket 提交 7d5a577 完全一致。
- 限制：未进行人工原生确认点击；取消为默认按钮仅由 headless 测试及对话框 DefaultButton: 0/CancelButton: 0 源码断言验证。证据仅覆盖 macOS arm64（Go 1.27.3、Git 2.54.0），不声称 Windows、Linux、其他 Git 版本或其他 macOS 版本。
