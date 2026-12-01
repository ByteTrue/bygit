# 16: Tag 管理

**What to build:** 交付 tag 的创建和审阅，并与既有显式远程同步能力正确衔接。

**Blocked by:** 10: 分支与基础历史

**Status:** ready-for-agent

- [ ] 可查看 tag 及其指向提交
- [ ] 支持创建约定类型的 tag 并打开对应历史或 diff
- [ ] 支持删除本地 tag，危险操作确认且默认安全
- [ ] 远程 tag 操作只能由用户显式发起
- [ ] 重复、无效引用和远程失败有清晰诊断
- [ ] 真实 Git 与本地 remote 测试验证 tag 引用和传输结果
