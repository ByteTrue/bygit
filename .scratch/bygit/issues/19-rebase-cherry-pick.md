# 19: Rebase 与 cherry-pick

**What to build:** 交付 rebase 和 cherry-pick，并复用统一冲突状态，使用户能完成或中止高级历史操作。

**Blocked by:** 18: Merge 与文本冲突处理

**Status:** ready-for-agent

- [ ] 支持约定的 rebase 和 cherry-pick 入口及参数
- [ ] 操作中的提交、冲突和暂停状态在 Source Control 中清晰可见
- [ ] 冲突解决复用已有文本冲突工作流，不形成另一套状态语义
- [ ] 支持安全中止 rebase 或 cherry-pick，并恢复到可理解状态
- [ ] 未保存编辑和危险历史改写得到明确保护与确认
- [ ] 真实 Git 测试覆盖成功、冲突、继续和中止路径
