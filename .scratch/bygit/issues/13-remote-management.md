# 13: Remote 管理

**What to build:** 交付 remote 的查看和维护，使用户可以管理同步目标而不手改 Git 配置。

**Blocked by:** 11: 显式远程同步

**Status:** ready-for-agent

- [ ] 可查看 remote 名称、URL 及当前分支上游关系
- [ ] 可新增、修改和删除 remote
- [ ] remote 变化后分支和显式同步操作使用最新配置
- [ ] 无效 URL、重复名称和 Git 错误有明确反馈
- [ ] 危险配置修改有适当确认且不泄露凭据
- [ ] 真实 Git 测试验证配置结果及与 fetch/pull/push 的衔接
