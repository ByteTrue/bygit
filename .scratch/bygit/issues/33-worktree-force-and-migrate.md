# 33: Worktree 强制删除与变更迁移

**What to build:** 补齐脏 worktree 的显式强制删除，以及把未提交变更迁移到另一 worktree 的能力。

**Blocked by:** 21: Worktree 管理

**Status:** ready-for-agent

- [ ] 删除含修改或未跟踪文件的 worktree 时默认拒绝，提供需二次确认的强制删除并说明丢失内容
- [ ] 强制删除后分支与提交保留，缺失/锁定/prunable 的既有拒绝规则不变
- [ ] 支持把当前 worktree 的未提交变更迁移到目标 worktree，冲突时不覆盖目标内容
- [ ] 迁移失败保持源 worktree 内容不变并可诊断
- [ ] 真实 Git 测试覆盖强制删除、迁移成功与冲突路径
