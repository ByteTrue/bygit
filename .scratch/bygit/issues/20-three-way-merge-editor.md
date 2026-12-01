# 20: 三方 Merge Editor

**What to build:** 交付 base/current/incoming 三方 Merge Editor，使用户能可视化组合冲突结果并确认最终文本。

**Blocked by:** 18: Merge 与文本冲突处理

**Status:** completed

- [x] 同时展示 base、current 和 incoming，并明确标识各版本
- [x] 可选择或组合输入，结果区始终可编辑
- [x] 接受、完成和取消操作的结果与 Git 冲突状态一致
- [x] 未解决冲突不会被静默标记为已解决
- [x] 长冲突文件加载与编辑不阻塞 UI
- [x] 真实冲突仓库测试最终文件、索引状态及完成/中止行为

## Comments

- 实现：Merge Editor 通过 `git show :1/:2/:3` 读取真实暂存阶段，工作区文件（含冲突标记）作为始终可编辑的 Result；Base/Current/Incoming 面板明确标注，缺失阶段（add/add、modify/delete）显示 `not present` / `deleted` 而不是空文件内容。逐冲突可 Accept Current、Incoming、Both、Base（diff3 有 base 段时）；重新扫描标记后再替换，避免陈旧偏移。
- 验证：真实临时 Git 仓库覆盖 :1/:2/:3 加载、三个标注面板与可编辑 Result、逐冲突接受四种输入、Save Result 仅写文件不改索引、Complete/Mark Resolved 拒绝残留标记与其他未保存文档、StageChange 拒绝带标记冲突、ContinueMerge 在仍有 unmerged 路径时拒绝、脏结果禁止取消/选择/中止、Discard Result 恢复磁盘标记文本、Abort 恢复 pre-merge HEAD/索引/工作区、modify/delete 双向真删除（`git rm`，工作区文件消失，unmerged 清除，合并完成）及保留存活侧（绝不写空文件）。`go vet ./...` 通过；`go test -race -count=1 ./...` 通过（`internal/app` 74.823s、`internal/desktop` 35.033s、`internal/release` 23.518s）。未放宽测试或超时。
- 合并验证：将 `integration/bygit`（`68614b7`，含通知归属、merge/rebase/cherry-pick 状态、remote 状态、submodule 与 worktree 行为）合入 ticket 分支，合并提交 `bd4004e`；无冲突，且与集成 head 比较仅 12 个文件新增、无删除，未丢失任何已合并状态模型。
- 限制：未提供全局 accept-all；只支持逐冲突接受，modify/delete 额外提供整文件保留存活侧或显式删除。Merge Editor 必须通过冲突项的 `Merge Editor` 按钮显式打开，不是自动进入。modify/delete 已修正为真正的 `git rm` 删除（此前会写空文件），两个方向均验证。未做人工原生 UI 验证，桌面行为由 headless UI 测试覆盖。
- 集成验证：ticket 分支（`8e02958`）以合并提交 `fbc1e68` 合入 `integration/bygit`；合并后 `go vet ./...` 通过，`go test -race -count=1 ./...` 通过（`internal/app` 71.791s、`internal/desktop` 33.792s、`internal/release` 23.083s）。未放宽测试或超时。
