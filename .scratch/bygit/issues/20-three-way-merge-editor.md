# 20: 三方 Merge Editor

**What to build:** 交付 base/current/incoming 三方 Merge Editor，使用户能可视化组合冲突结果并确认最终文本。

**Blocked by:** 18: Merge 与文本冲突处理

**Status:** ready-for-agent

- [ ] 同时展示 base、current 和 incoming，并明确标识各版本
- [ ] 可选择或组合输入，结果区始终可编辑
- [ ] 接受、完成和取消操作的结果与 Git 冲突状态一致
- [ ] 未解决冲突不会被静默标记为已解决
- [ ] 长冲突文件加载与编辑不阻塞 UI
- [ ] 真实冲突仓库测试最终文件、索引状态及完成/中止行为
