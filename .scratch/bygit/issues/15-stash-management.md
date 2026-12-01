# 15: Stash 管理

**What to build:** 交付 stash 的保存、审阅和恢复，使用户能临时搁置工作并安全取回。

**Blocked by:** 09: 完整提交生命周期

**Status:** done

- [x] 可创建 stash 并清楚选择纳入的变更范围
- [x] 可查看 stash 列表及对应 Diff View
- [x] 支持应用、弹出和删除 stash，并处理恢复冲突
- [x] 删除 stash 等危险操作明确确认且默认安全
- [x] stash 操作后工作区、索引和 Source Control 状态一致
- [x] 真实 Git 测试覆盖 stash 创建、恢复、冲突和删除
