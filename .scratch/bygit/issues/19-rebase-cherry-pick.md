# 19: Rebase 与 cherry-pick

**What to build:** 交付 rebase 和 cherry-pick，并复用统一冲突状态，使用户能完成或中止高级历史操作。

**Blocked by:** 18: Merge 与文本冲突处理

**Status:** completed

- [x] 支持约定的 rebase 和 cherry-pick 入口及参数
- [x] 操作中的提交、冲突和暂停状态在 Source Control 中清晰可见
- [x] 冲突解决复用已有文本冲突工作流，不形成另一套状态语义
- [x] 支持安全中止 rebase 或 cherry-pick，并恢复到可理解状态
- [x] 未保存编辑和危险历史改写得到明确保护与确认
- [x] 真实 Git 测试覆盖成功、冲突、继续和中止路径

## Comments

- 合并验证：先将 `integration/bygit`（d77bab4）合入分支（合并提交 a9bb411），保留远程操作、通知归属和 watcher 刷新语义；`go vet ./...` 与 `go test -race -count=1 ./...` 通过（`internal/app` 51.099s、`internal/desktop` 16.979s、`internal/release` 24.605s）。真实临时 Git 仓库覆盖 cherry-pick 与 rebase 的成功、冲突、继续、skip、abort，冲突文档复用 merge 的标记与 StageChange 工作流，Source Control 展示暂停操作、提交、步骤进度与操作按钮；覆盖脏工作区/索引、未保存编辑器草稿保护、rebase 影响确认、hook 失败诊断、外部暂停操作刷新，以及桌面端 cherry-pick/rebase 流程。继续操作以 `GIT_EDITOR=true` 运行，新增测试确认即使用户设置 `GIT_EDITOR=false` 也不会启动交互式编辑器。
- 限制：未进行手动原生窗口验证。合并后的 Source Control 面板在测试窗口高度下曾超出边界，已将 Remotes 开关移入标题行修复，未调整测试超时或断言。
- 集成验证：合并后首次 `go test -race -count=1 ./...` 命中既有 desktop 搜索点击用例偶发失败（`TestProjectSearchShowsRealMatchesAndSelectsTheClickedMatch` 在 `waitDesktopState` 10 秒超时，当时 Source Control 通知显示临时目录不是 Git 仓库），该用例在 ticket 18 备注中已有基线可复现记录；未修改超时或断言，重跑通过（`internal/app` 53.175s、`internal/desktop` 17.649s、`internal/release` 23.283s）。
