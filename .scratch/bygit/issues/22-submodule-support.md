# 22: Submodule 支持

**What to build:** 交付约定范围内 submodule 识别、递归克隆和独立打开，不引入多仓库聚合工作区。

**Blocked by:** 12: 初始化与克隆 Project
10: 分支与基础历史

**Status:** ready-for-agent

- [ ] Source Control 能识别 submodule 变更并显示可理解状态
- [ ] 可将 submodule 作为独立 Project 窗口打开
- [ ] 递归克隆时 submodule 按 Git 行为正确取得
- [ ] 缺失、未初始化或损坏 submodule 有明确错误与解决提示
- [ ] 不在单窗口中聚合多个仓库的变更
- [ ] 真实嵌套仓库测试识别、打开、克隆和失败路径
