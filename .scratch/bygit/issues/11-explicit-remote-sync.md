# 11: 显式远程同步

**What to build:** 交付由用户显式发起的 fetch、pull、push 和 sync，并完整复用本机 Git、SSH 与凭据管理器。

**Blocked by:** 10: 分支与基础历史

**Status:** done

- [x] 用户可显式执行 fetch、pull、push 和 sync，应用绝不自动 fetch
- [x] 复用系统 Git、SSH 和凭据管理器，bygit 不保存令牌
- [x] 认证、网络、非快进和 hooks 失败均显示可诊断输出
- [x] 远程同步中的冲突或未完成状态不会被伪报为成功
- [x] 操作期间 UI 保持响应，结果通知与日志一致
- [x] 测试使用本地真实 remote 验证提交传输、失败和状态刷新

## 实现

- `internal/app/remote_operations.go` 提供显式 `Fetch`、`Pull`、`Push`、`Sync`。每次操作都通过系统 `git` 子进程执行，使用 `--no-optional-locks` 和 `GIT_TERMINAL_PROMPT=0`；没有后台 fetch，刷新 Source Control 只读取本地状态。
- `Pull` 先拒绝未保存的打开的文档，再执行 `git pull --progress --no-edit --no-rebase`；拉取成功后从磁盘重载干净的打开文档并刷新分支、remote、Source Control；失败或冲突时保留 Git 诊断并刷新真实冲突状态，不报告成功。
- `Push` 默认使用当前分支上游；没有上游时返回 `ErrUpstreamNotConfigured` 并给出选择 remote/branch 和设置上游的发布指引。`ForceWithLease` 显式映射为 `git push --force-with-lease`；`SetUpstream` 映射为 `--set-upstream`。
- `Sync` 严格按 pull 后 push 执行。pull 冲突或失败时立即停止，不会继续 push。
- 所有操作共用一个 `opMu`，通过 `RemoteOperation` 发布实时进度和取消入口；取消会终止当前系统 Git 子进程并保留已产生的 stdout/stderr 诊断。
- 系统 Git 诊断统一经过凭据脱敏；bygit 只在内存中传递 URL，没有令牌持久化。`Fetch`/`Pull`/`Push` 的命令、stdout、stderr 进入通知日志。

## 验证

- `go test -race -count=1 ./...`
- `go vet ./...`
- 真实临时仓库和本地 bare remote 覆盖：fetch 不改工作区、pull 重载文档、pull 拒绝未保存编辑、冲突 pull 不伪报成功、默认上游 push、无上游发布指引、显式发布并设置上游、非快进拒绝、`--force-with-lease` 安全默认和刷新后显式强推、hook 失败保留 stdout/stderr、流式进度、取消保留部分诊断、刷新不自动 fetch、Sync 合并双向提交后推送、rename 后 fetch/pull/push 使用新配置。
- 桌面测试使用同一个 Controller：Fetch/Pull/Push/Sync、发布指引、强制推送确认（默认拒绝、确认后才执行）、进度显示和取消。

## 诚实限制

- 网络传输、SSH 主机校验和凭据管理器完全委托给系统 Git/SSH。测试只使用本地 bare remote 和 hooks，没有连接真实网络或 SSH 服务器；认证失败的具体文案取决于本机 Git 和凭据配置。
- `GIT_TERMINAL_PROMPT=0` 有意禁止交互式终端提示，避免后台操作挂起；需要交互认证的环境应由系统凭据管理器预先提供凭据，否则会得到可诊断的认证失败。
- 取消只在本地系统 Git 子进程和桌面测试中验证，没有手工验证各平台原生窗口/进程信号行为。
- pull 明确使用 merge（`--no-rebase`），不支持选择 rebase 或其它 pull 策略。未手工验证真实桌面原生构建。
