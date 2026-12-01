# 07: Source Control 状态与只读 Diff View

**What to build:** 交付 Source Control 入口和真实 Git 变更审阅。用户能查看变更分类，并以 split 或 inline Diff View 理解选中文件的修改。

**Blocked by:** 01: 打开 Project 并编辑保存文本

**Status:** ready-for-agent

- [ ] Source Control 与 Explorer 通过侧栏入口手动切换
- [ ] 真实 Git 工作区、暂存区、未跟踪和冲突状态分类正确
- [ ] 选中文件可查看 split diff，并可切换 inline diff
- [ ] 支持行内高亮、空白差异开关和上下文展开
- [ ] 长 diff 加载与滚动不阻塞 UI，切换文件不会显示错误版本
- [ ] 测试使用真实系统 Git 仓库验证状态和 Diff View 数据
- [ ] Git 失败以轻通知反馈并可展开诊断日志
