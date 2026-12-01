# 18: Merge 与文本冲突处理

**What to build:** 交付 merge 及文本冲突工作流，使用户能够理解冲突、编辑结果并安全完成或中止操作。

**Blocked by:** 10: 分支与基础历史

**Status:** completed

- [x] 可显式执行 merge 并正确呈现无冲突、快进和冲突结果
- [x] 冲突文件在 Source Control 中明确分类并可打开编辑
- [x] 文本冲突标记、当前/对方版本和保存结果保持一致
- [x] 支持完成冲突解决和中止 merge，中止不得意外丢弃其他工作
- [x] hooks、不可合并状态和 Git 错误保留诊断输出
- [x] 真实 Git 测试覆盖 merge 提交、冲突、完成与 abort

## Comments

- 合并验证：先将 `integration/bygit`（e89a498）合入分支（合并提交 79701b6），无冲突；`go test -race -count=1 ./...` 与 `go vet ./...` 通过。真实临时 Git 仓库覆盖显式 merge、快进、`--no-ff`、`--squash`、`--ff-only`、`--no-verify` 与 pre-merge-commit hook 诊断、真实 `MERGE_HEAD`、冲突标记及当前/对方版本、继续（以 `GIT_EDITOR=false` 验证不启动交互式编辑器）、abort、modify/delete、未保存编辑与脏工作区/索引保护、无关工作保留、异步刷新保留诊断；桌面测试覆盖共享 Controller 的 merge、继续和中止。
- 限制：Git 2.54.0 不提供 `git merge --skip`（实测报 ``unknown option `skip'``），因此未实现 skip 语义；未进行手动原生窗口验证。全量 race 测试曾命中一个在集成基线 e89a498 上同样可复现的 desktop 搜索点击用例偶发失败，重跑通过，与本次改动无关。
