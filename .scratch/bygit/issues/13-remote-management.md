# 13: Remote 管理

**What to build:** 交付 remote 的查看和维护，使用户可以管理同步目标而不手改 Git 配置。

**Blocked by:** 11: 显式远程同步

**Status:** done

- [x] 可查看 remote 名称、URL 及当前分支上游关系
- [x] 可新增、修改和删除 remote
- [x] remote 变化后分支和显式同步操作使用最新配置
- [x] 无效 URL、重复名称和 Git 错误有明确反馈
- [x] 危险配置修改有适当确认且不泄露凭据
- [x] 真实 Git 测试验证配置结果及与 fetch/pull/push 的衔接

## 实现

- `internal/app/remotes.go` 通过系统 `git remote -v` 读取名称、fetch/push URL；`Branch` 额外读取 `%(upstream:remotename)`，因此含 `/` 的 remote 名也能正确显示上游关系。
- Source Control 的 Remotes 面板显示每个 remote 的名称和 URL、当前分支 `Upstream: <remote>/<branch>`；没有上游时显示选择 remote/branch 并 Publish Branch 的指引。
- 新增 remote 使用 `git remote add`。名称通过 `git check-ref-format refs/heads/<name>` 校验；URL 拒绝空值、前后空白、内部空白、以 `-` 开头以及缺少 host 的 http/https/ssh/git URL。重复名称、非法名称和 Git 错误都会显示明确通知。
- 修改 URL、重命名和删除属于危险配置修改：先由 `RequestRemoteChange` 生成带 nonce 和影响说明的待确认变更，桌面弹出确认框；用户取消、确认内容不匹配或 nonce 过期时不会改动 Git 配置。确认后分别执行 `git remote set-url`、`git remote rename`、`git remote remove` 并刷新 remotes 和 branches。
- 所有 remote URL 和系统 Git 诊断都经过凭据脱敏：URL 中的 userinfo 变为 `redacted@`，敏感查询参数值变为 `redacted`；bygit 不写令牌或凭据配置。
- remote 变更后，后续显式 fetch/pull/push 直接使用 Git 的最新配置；重命名会同步更新上游关系。

## 验证

- `go test -race -count=1 ./...`
- `go vet ./...`
- 真实 Git 配置测试覆盖 add/remove/set-url/rename、重复名称、非法名称、缺少 host 的 URL、凭据脱敏、危险修改确认 nonce 匹配、取消不生效、刷新读取已有 remotes。
- 衔接测试覆盖 rename 后 `Fetch("backup")` 更新 `refs/remotes/backup/main`、`Pull` 使用 `backup/main`、本地提交后默认 `Push` 推到重命名后的 remote；remove 后上游被清除。
- 桌面测试覆盖名称/URL 查看、Add Remote、Set URL、Rename、Remove（先拒绝确认再确认）、上游指引、Publish Branch 和上游关系显示。

## 诚实限制

- remote URL 支持系统 Git 支持的形式，包括本地路径和 scp 风格；UI 只对包含 `://` 的形式做强校验，其余交给系统 Git，因此错误反馈仍以 Git 输出为准。
- SSH 主机校验、凭据管理器和网络行为完全委托给系统 Git/SSH；没有真实 SSH 服务器或网络认证测试。
- 确认框是 bygit 应用内确认，不是操作系统级授权；只有桌面测试中的模拟确认，没有手工原生窗口验证。
- 重命名/删除会由 Git 更新 remote-tracking refs 和上游配置；测试在本地 bare remote 上验证，未覆盖所有 Git 版本和平台差异。
