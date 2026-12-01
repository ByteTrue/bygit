# 22: Submodule 支持

**What to build:** 交付约定范围内 submodule 识别、递归克隆和独立打开，不引入多仓库聚合工作区。

**Blocked by:** 12: 初始化与克隆 Project
10: 分支与基础历史

**Status:** completed

- [x] Source Control 能识别 submodule 变更并显示可理解状态
- [x] 可将 submodule 作为独立 Project 窗口打开
- [x] 递归克隆时 submodule 按 Git 行为正确取得
- [x] 缺失、未初始化或损坏 submodule 有明确错误与解决提示
- [x] 不在单窗口中聚合多个仓库的变更
- [x] 真实嵌套仓库测试识别、打开、克隆和失败路径

## Comments

- 合并验证：将 `integration/bygit`（334f8ab，含 ticket 11、13、18、19、发布准备和通知归属修复）合入分支，合并提交 `1db080e`；冲突仅 `internal/app/source_control.go` 与 `internal/desktop/source_control.go`。解决时保留 submodule 状态分类和通知归属，同时保留集成分支的远程操作、rebase/cherry-pick 历史操作状态、merge 状态和 watcher 刷新语义；Source Control 同时显示 Remotes 与 Submodules 面板。
- 验证：`go vet ./...` 通过；`go test -race -count=1 ./...` 通过（`internal/app` 58.909s、`internal/desktop` 19.667s、`internal/release` 22.900s）。
- 真实嵌套仓库测试覆盖 clean、modified（工作区脏与 submodule commit 前进）、conflicted、uninitialized、missing、broken 六种状态；损坏 submodule 时 Git status 回退到 `--ignore-submodules=all`，父 Project 仍可用且其他变更不被隐藏。递归克隆成功取得 submodule 内容，递归克隆失败返回 clone 错误且不留下 Project；普通 `CloneProject` 保持非递归，子模块目录未检出并显示未初始化及 `git submodule update --init` 修复提示。
- 独立窗口与聚合：`SubmoduleProjectRoot` 返回规范化子模块路径，打开后子控制器/窗口以子模块为独立 Project root；父 Project root、Changes（仅 `sub` gitlink）和 Submodule 状态不变；子 Project 只显示自身 `content.txt` 变更。未初始化和损坏 submodule 不提供打开入口。桌面端通过 `SetProjectWindowOpener` seam 验证打开路径，欢迎页默认勾选递归子模块克隆。
- 集成验证：ticket 分支（fa87590）以合并提交 `7efec48` 合入 `integration/bygit`；合并后 `go vet ./...` 通过，`go test -race -count=1 ./...` 通过（`internal/app` 61.907s、`internal/desktop` 20.669s、`internal/release` 24.371s）。未放宽测试或超时。
- 限制：未手动验证真实原生 OS 窗口；独立窗口打开通过 `SetProjectWindowOpener` seam 测试，未启动第二个实际 TUI 窗口。没有为 submodule 增加多仓库聚合工作区；窗口只绑定一个 Project。
