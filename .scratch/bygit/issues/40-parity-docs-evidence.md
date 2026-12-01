# 40: 对齐矩阵与发布证据一致性

**What to build:** 让 docs/vscode-git-parity.md 与 docs/release-status.md 的证据等级一致，避免把 headless 测试读成平台验收。

**Blocked by:** 39（矩阵改动）

**Status:** ready-for-agent

- [ ] parity 矩阵每行区分"代码行为已验证"与"人工/平台验收"；Match 不隐含原生窗口、IME、Windows 实机证据
- [ ] release-status.md 的未验证项与矩阵描述互不矛盾，并链接到具体缺口
- [ ] 在矩阵顶部写明证据口径与最后核对日期/commit
- [ ] 不改变任何功能代码；hygiene 测试仍通过
