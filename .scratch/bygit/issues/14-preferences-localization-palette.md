# 14: 偏好设置、本地化与命令面板

**What to build:** 交付轻量个性化与命令发现能力，不引入主题生态、插件或庞大设置系统。

**Blocked by:** 01: 打开 Project 并编辑保存文本

**Status:** completed

- [x] 简体中文和英文跟随系统，并提供可理解的回退行为
- [x] 浅色/深色主题跟随系统，仅提供约定的少量字体排版设置
- [x] 设置在各 Project 与窗口间按产品规则一致生效
- [x] 命令面板仅列出有限内置命令，并能执行当前可用命令
- [x] 快捷键、菜单和窗口行为遵循 macOS 与 Windows 平台习惯
- [x] 偏好和命令测试通过应用控制器验证外部行为

## Comments

- 合并验证：`go test -race -count=1 ./...` 与 `go vet ./...` 均通过；偏好、本地化、命令面板及 Markdown/Source Control 回归测试通过。未进行交互式 GUI 或 Windows 运行时验证。
