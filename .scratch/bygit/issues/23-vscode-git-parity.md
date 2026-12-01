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

**Status:** ready-for-agent

- [ ] 对齐矩阵覆盖约定的 init/clone/open、变更、提交、diff、分支、远程、stash、历史、tag、高级操作、冲突、worktree 和 submodule
- [ ] 每个矩阵项都有可执行验收和真实 Git 证据，不以“类似 VS Code”作为通过条件
- [ ] 发现的缺失能力以窄纵向行为补齐，不留下无所有者的 catch-all 待办
- [ ] auto-fetch、多根聚合、GitHub PR/Issues、GitLens、扩展、AI 和非 Git Timeline 仍被排除
- [ ] 所有危险操作默认安全，所有 Git 失败可诊断
- [ ] 对齐结论列出 VS Code 参考版本和每项行为差异
