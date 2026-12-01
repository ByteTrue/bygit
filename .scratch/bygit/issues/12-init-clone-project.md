# 12: 初始化与克隆 Project

**What to build:** 交付从应用内开始新仓库或获得已有仓库副本的能力，并统一进入单根 Project。

**Blocked by:** 01: 打开 Project 并编辑保存文本

**Status:** ready-for-agent

- [ ] 普通目录可初始化为 Git 仓库并立即使用 Source Control
- [ ] 可克隆用户明确指定的仓库并打开克隆后的 Project
- [ ] 打开已有 Git 根目录时正确识别仓库边界
- [ ] 克隆或初始化失败不会留下伪成功的 Project 状态
- [ ] 网络或认证错误保留完整诊断输出
- [ ] 测试使用真实本地源仓库验证 clone、init 和打开行为
