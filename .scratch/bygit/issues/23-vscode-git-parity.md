# 23: VS Code 内置 Git 对齐验收

**What to build:** 按已确认的 VS Code 内置 Git 对齐矩阵逐项验收并补齐遗漏，使用户获得约定的完整 Git 能力，同时保持明确排除项。

**Blocked by:** 07: Source Control 状态与只读 Diff View
08: 可编辑 Diff View 与暂存操作
09: 完整提交生命周期
10: 分支与基础历史
11: 显式远程同步
12: 初始化与克隆 Project
13: Remote 管理
15: Stash 管理
16: Tag 管理
17: Graph、blame 与 multi-diff
18: Merge 与文本冲突处理
19: Rebase 与 cherry-pick
20: 三方 Merge Editor
21: Worktree 管理
22: Submodule 支持

**Status:** completed

- [x] 对齐矩阵覆盖约定的 init/clone/open、变更、提交、diff、分支、远程、stash、历史、tag、高级操作、冲突、worktree 和 submodule
- [x] 每个矩阵项都有可执行验收和真实 Git 证据，不以“类似 VS Code”作为通过条件
- [x] 发现的缺失能力以窄纵向行为补齐，不留下无所有者的 catch-all 待办
- [x] auto-fetch、多根聚合、GitHub PR/Issues、GitLens、扩展、AI 和非 Git Timeline 仍被排除
- [x] 所有危险操作默认安全，所有 Git 失败可诊断
- [x] 对齐结论列出 VS Code 参考版本和每项行为差异

## Comments

- 验证：对齐矩阵共 151 项（110 Match、31 Difference、10 Excluded），每行都给出可执行测试或带来源审计的证据，31 项 Difference 与 10 项 Excluded 均标注证据来源。真实临时 Git 仓库测试确认根提交撤销删除 HEAD 并执行 `reset` 清空索引，文件保留为 untracked；删除/重命名分组测试覆盖工作区删除、暂存删除与带 OldPath 的暂存重命名。`go vet ./...` 通过；`go test -race -count=1 ./...` 通过（`internal/app` 74.156s、`internal/desktop` 34.297s、`internal/release` 23.372s）。未放宽测试或超时。
- 集成验证：合并提交 4d98b5d 上 `go vet ./...` 与 `go test -race -count=1 ./...` 均通过（`internal/app` 76.822s、`internal/desktop` 35.911s、`internal/release` 24.534s）；合并树与 ticket 提交 0629ea8 完全一致。
- 限制：矩阵记录 31 项已记录差异（Difference），本次均未实现，已按 docs/vscode-git-parity.md 的 Follow-up ownership 分派给 tickets 25–33，逐一排期交付，不能视为已交付能力。机器上未安装 VS Code，参考仅为固定的 VS Code 1.148.0 源码与文档提交，未做原生窗口、可访问性或人工对照。证据仅为源码固定且仅覆盖 macOS arm64（Go 1.27.3、Git 2.54.0），不声称 Windows、Linux、其他 Git 版本或其他 macOS 版本。未做人工原生验证，也不声称任何 Windows 验证。
