# 31: 历史比较与内联 Blame

**What to build:** 支持把提交与任意 ref、远程分支或 merge base 比较，并在编辑器中提供内联 blame 装饰与状态栏信息。

**Blocked by:** 17: Graph、blame 与 multi-diff
10: 分支与基础历史

**Status:** ready-for-agent

- [ ] 可选择提交与分支、tag、远程 ref 或 merge base 比较并打开只读 Diff View
- [ ] 比较结果支持既有 split/inline、文件列表与 multi-diff 行为
- [ ] 编辑器内联显示每行最近提交与作者信息，可关闭，且不阻塞输入与滚动
- [ ] 状态栏显示当前行归属提交并可跳转历史
- [ ] 大文件、超大历史与工作区修改时不阻塞 UI，失败可诊断
- [ ] 真实 Git 测试验证比较基线与 blame 行归属
