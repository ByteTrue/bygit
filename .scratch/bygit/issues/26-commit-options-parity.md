# 26: 提交选项补全

**What to build:** 补齐 VS Code 内置 Git 的 commit all、empty commit、sign-off，以及撤销 merge commit 时的独立确认，使用户在常见提交场景无需回退到命令行。

**Blocked by:** 09: 完整提交生命周期

**Status:** ready-for-agent

- [ ] 支持 only staged 与 all tracked changes 两种提交范围，未跟踪文件语义与 VS Code 一致
- [ ] 支持创建空提交，并在无变更且未选择 empty 时给出可诊断提示
- [ ] 支持 sign-off，生成符合 Git 约定的 trailer
- [ ] 撤销 merge commit 时单独确认，说明会移除 merge 结果
- [ ] hooks 成功/失败、no-verify、amend 与上述选项可组合且顺序正确
- [ ] 真实 Git 测试验证提交对象、trailer、父提交与失败诊断
