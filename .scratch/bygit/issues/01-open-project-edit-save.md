# 01: 打开 Project 并编辑保存文本

**What to build:** 交付正式 bygit 应用外壳。用户能打开一个本地目录作为单根 Project，通过 Explorer 选择文本文件，在 Text Editor 中直接编辑并手动保存。正式 UI 与测试共用应用控制器，不复制业务路径。

**Blocked by:** None (can start immediately)

**Status:** completed

- [x] 首次打开 Project 时显示 Explorer，而不是 Source Control
- [x] 一个窗口只管理一个根 Project；普通目录无需 Git 即可打开
- [x] 文本点击后可直接编辑，手动保存后磁盘内容正确更新
- [x] 目录扫描和文件读取不阻塞 UI 事件循环
- [x] 正式界面不沿用原型探针布局、内部状态文本或视觉样式
- [x] 行为测试通过应用控制器使用真实临时目录和文件
- [x] macOS 构建可运行，Windows 至少完成构建验证

## Comments

- 合并验证：`go test -race -count=1 ./...`、`go vet ./...`、macOS 构建及 Windows amd64 交叉构建均通过。未进行交互式 UI 验证或 Windows 运行时验证。
