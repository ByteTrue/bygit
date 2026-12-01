# 18: Merge 与文本冲突处理

**What to build:** 交付 merge 及文本冲突工作流，使用户能够理解冲突、编辑结果并安全完成或中止操作。

**Blocked by:** 10: 分支与基础历史

**Status:** ready-for-agent

- [ ] 可显式执行 merge 并正确呈现无冲突、快进和冲突结果
- [ ] 冲突文件在 Source Control 中明确分类并可打开编辑
- [ ] 文本冲突标记、当前/对方版本和保存结果保持一致
- [ ] 支持完成冲突解决和中止 merge，中止不得意外丢弃其他工作
- [ ] hooks、不可合并状态和 Git 错误保留诊断输出
- [ ] 真实 Git 测试覆盖 merge 提交、冲突、完成与 abort
