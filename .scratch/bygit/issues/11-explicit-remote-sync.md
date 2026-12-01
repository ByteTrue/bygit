# 11: 显式远程同步

**What to build:** 交付由用户显式发起的 fetch、pull、push 和 sync，并完整复用本机 Git、SSH 与凭据管理器。

**Blocked by:** 10: 分支与基础历史

**Status:** ready-for-agent

- [ ] 用户可显式执行 fetch、pull、push 和 sync，应用绝不自动 fetch
- [ ] 复用系统 Git、SSH 和凭据管理器，bygit 不保存令牌
- [ ] 认证、网络、非快进和 hooks 失败均显示可诊断输出
- [ ] 远程同步中的冲突或未完成状态不会被伪报为成功
- [ ] 操作期间 UI 保持响应，结果通知与日志一致
- [ ] 测试使用本地真实 remote 验证提交传输、失败和状态刷新
