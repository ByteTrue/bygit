---
status: accepted
---

# 采用 MyGo Native UI 并保留平台验收门槛

bygit 选择 Go + MyGo Native UI，而不是直接嵌入 VS Code 组件或采用完整 IDE 框架：独立原型已经证明其编辑器、可编辑 diff 和原生 Markdown 组件覆盖核心需求，用户也实际认可基础输入、选择与滚动手感；这一选择保留了轻量、本地、macOS/Windows 的目标，同时避免为文本与 Git 客户端引入整套 IDE。

## Considered Options

- VS Code 的 Git 与 workbench 实现：有完整行为参考价值，但耦合 Node/vscode API，不能直接嵌入 Go。
- 系统原生 AppKit/Win32 控件：平台原生程度高，但双平台实现成本不符合当前个人开源项目目标。
- MyGo 系统 WebView 模式：可作为未来备选，但不是本次已验证的 Native UI 路线。

## Consequences

MyGo 是 GPU 自绘 UI，不应宣称等同于操作系统原生控件。详细中文 IME、辅助技术、大文件可见帧响应和 Windows 实机交互必须作为发布门槛；若这些核心门槛失败，需要重新评估技术栈。原型代码和探针 UI 不进入生产实现。
