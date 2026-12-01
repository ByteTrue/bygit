# 09: 完整提交生命周期

**What to build:** 交付日常提交及约定的提交修正能力，让提交结果、hooks 和失败原因都可观察、可诊断。

**Blocked by:** 08: 可编辑 Diff View 与暂存操作

**Status:** ready-for-agent

- [ ] 支持从暂存内容创建提交，空提交等边界行为与系统 Git 一致
- [ ] 支持 amend、no-verify 和 undo commit 的约定行为
- [ ] 显式 Git 操作触发的 hooks 按系统 Git 规则运行
- [ ] hooks 或 Git 失败不会伪报成功，完整输出可展开查看
- [ ] 提交后 Source Control、历史和已打开 Diff View 刷新一致
- [ ] 真实临时仓库测试提交对象、索引、hooks 成功与失败路径
