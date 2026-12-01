# 04: Explorer 文件操作与快速打开

**What to build:** 交付 Explorer 的日常文件管理和按路径快速打开，使用户无需切换到 IDE 或系统文件管理器即可完成简单整理。

**Blocked by:** 01: 打开 Project 并编辑保存文本

**Status:** ready-for-agent

- [ ] 支持新建文件和目录、重命名、移动和删除
- [ ] 支持复制路径及在 Finder 或 Windows 文件资源管理器中显示
- [ ] 快速打开可按 Project 相对路径找到并打开文件
- [ ] 危险删除有明确确认，文件系统与 Git 错误完整反馈
- [ ] 目录操作后 Explorer、已打开标签和 Text Editor 状态保持一致
- [ ] 应用控制器测试使用真实目录验证操作与错误路径
