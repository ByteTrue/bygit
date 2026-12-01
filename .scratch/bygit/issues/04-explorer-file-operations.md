# 04: Explorer 文件操作与快速打开

**What to build:** 交付 Explorer 的日常文件管理和按路径快速打开，使用户无需切换到 IDE 或系统文件管理器即可完成简单整理。

**Blocked by:** 01: 打开 Project 并编辑保存文本

**Status:** completed

- [x] 支持新建文件和目录、重命名、移动和删除
- [x] 支持复制路径及在 Finder 或 Windows 文件资源管理器中显示
- [x] 快速打开可按 Project 相对路径找到并打开文件
- [x] 危险删除有明确确认，文件系统与 Git 错误完整反馈
- [x] 目录操作后 Explorer、已打开标签和 Text Editor 状态保持一致
- [x] 应用控制器测试使用真实目录验证操作与错误路径

## Comments

- 合并验证：`go test -race -count=1 ./...` 与 `go vet ./...` 均通过；真实目录上的新建、移动、重命名、确认删除、脏编辑器重定向与保存、路径及符号链接约束、快速打开和既有功能回归测试通过。复制路径与文件管理器显示仅验证 Platform 调用参数，未进行实际 OS 剪贴板、Finder 或 Windows 运行时验证；多标签仍属 ticket 02 范围。
