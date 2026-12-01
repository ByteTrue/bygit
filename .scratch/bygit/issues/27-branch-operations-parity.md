# 27: 分支操作补全

**What to build:** 让分支创建默认切换、支持从任意 ref 创建、未合并分支的显式强制删除，以及删除远程分支。

**Blocked by:** 10: 分支与基础历史
13: Remote 管理

**Status:** ready-for-agent

- [ ] 创建分支后默认切换到新分支，并提供仅创建的显式选项
- [ ] 支持从分支、tag 或远程跟踪 ref 创建并切换
- [ ] 删除未合并分支时显示未合并警告并要求显式 force 确认，默认不删除
- [ ] 支持删除远程分支，操作前说明对远端的影响并要求确认
- [ ] 脏编辑器、External Change、进行中的 merge/rebase/cherry-pick 阻止不安全的分支操作
- [ ] 真实 Git 与 bare remote 测试验证 ref、upstream、提交保留与失败诊断
