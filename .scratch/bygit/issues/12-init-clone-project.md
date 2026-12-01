# 12: 初始化与克隆 Project

**What to build:** 交付从应用内开始新仓库或获得已有仓库副本的能力，并统一进入单根 Project。

**Blocked by:** 01: 打开 Project 并编辑保存文本

**Status:** completed

- [x] 普通目录可初始化为 Git 仓库并立即使用 Source Control
- [x] 可克隆用户明确指定的仓库并打开克隆后的 Project
- [x] 打开已有 Git 根目录时正确识别仓库边界
- [x] 克隆或初始化失败不会留下伪成功的 Project 状态
- [x] 网络或认证错误保留完整诊断输出
- [x] 测试使用真实本地源仓库验证 clone、init 和打开行为

## Comments

- 合并验证：`go test -race -count=1 ./...` 与 `go vet ./...` 均通过；真实本地源仓库测试覆盖 init、clone、嵌套目录的仓库根识别、失败时不打开伪 Project，以及完整 Git 诊断输出。
- Native UI 回归测试保留生产后台 goroutine 分发，仅将 view update 排队，并以收到命令完成后的 update 作为完成屏障；delayed-clone Welcome→Explorer 证据来自 MyGo UI tester 点击、等待 update 后重新渲染。未声称锁屏状态下的字面按钮点击，未进行 Windows 实机运行验证。
