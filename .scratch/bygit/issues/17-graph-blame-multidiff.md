# 17: Graph、blame 与 multi-diff

**What to build:** 交付提交 Graph、文件 blame 和多文件变更审阅，帮助用户理解 agent 或团队修改的来源与范围。

**Blocked by:** 10: 分支与基础历史

**Status:** ready-for-agent

- [ ] 提交 Graph 正确展示分支、合并和提交关系
- [ ] blame 能定位文本行的提交来源并跳转到对应历史
- [ ] multi-diff 可集中审阅多个文件并进入单个 Diff View
- [ ] 长历史和大型 multi-diff 加载不阻塞 UI
- [ ] 重命名、合并提交和无历史文件有可理解行为
- [ ] 真实 Git 测试覆盖分支图、blame 归属和多文件内容
