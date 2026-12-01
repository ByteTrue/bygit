# 29: Tag 推送补全

**What to build:** 支持推送全部 tag，以及分支推送时 follow tags，使 tag 发布不需要逐个操作。

**Blocked by:** 16: Tag 管理
11: 显式远程同步

**Status:** ready-for-agent

- [ ] 支持将全部 tag 推送到指定 remote，并在无 tag 时给出明确结果
- [ ] 支持分支推送时 follow tags，仅推送可达的 annotated tag
- [ ] 单个 tag 推送、删除与远端冲突的既有行为保持不变
- [ ] 推送前说明目标 remote 与影响范围，失败输出可展开诊断
- [ ] 真实 bare remote 测试验证远端 refs 与失败路径
