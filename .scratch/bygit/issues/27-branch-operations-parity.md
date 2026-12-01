# 27: 分支操作补全

**What to build:** 让分支创建默认切换、支持从任意 ref 创建、未合并分支的显式强制删除，以及删除远程分支。

**Blocked by:** 10: 分支与基础历史
13: Remote 管理

**Status:** completed

- [x] 创建分支后默认切换到新分支，并提供仅创建的显式选项
- [x] 支持从分支、tag 或远程跟踪 ref 创建并切换
- [x] 删除未合并分支时显示未合并警告并要求显式 force 确认，默认不删除
- [x] 支持删除远程分支，操作前说明对远端的影响并要求确认
- [x] 脏编辑器、External Change、进行中的 merge/rebase/cherry-pick 阻止不安全的分支操作
- [x] 真实 Git 与 bare remote 测试验证 ref、upstream、提交保留与失败诊断

## Comments

- 验证：真实临时 Git 仓库与 bare remote 确认 CreateBranch 默认切换当前分支，Create only 保持 HEAD；从分支、tag、remote-tracking ref 创建均指向正确提交，remote 起点在创建并切换和仅创建两种模式下都配置 upstream；非法起点失败且不移动 HEAD、不产生 ref。未合并分支删除返回 Unmerged 与影响说明；确认单次使用：拒绝 force 后同一确认再带 force 仍失败，取消后旧确认失效；不带 force 拒绝删除；显式 force 使用 -D 删除 ref，提交对象仍可读取；已合并分支可安全删除；当前分支即使 force 也拒绝。远程分支删除的影响说明包含协作者、本地分支与取消，取消不执行；确认执行 git push --delete，远端 ref 消失，本地分支与提交保留。脏编辑器、External Change 以及进行中的 merge/rebase/cherry-pick 阻止创建、切换、重命名与删除，并保持 refs 和草稿。新增或更新 branch_operations_test.go、branches_test.go、desktop branches_test.go 与 shell_test.go 覆盖上述路径，未放宽断言或超时。
- 全量验证：go vet ./... 通过；go test -race -count=1 ./... 通过（internal/app 80.287s、internal/desktop 36.095s、internal/release 25.199s）。全量验证在待合并工作树上运行，提交后的合并树与该树内容一致。
- 限制：未进行人工原生确认点击；取消为默认按钮仅由 headless 测试与 DefaultButton: 0/CancelButton: 0 源码断言验证。证据仅覆盖 macOS arm64（Go 1.27.3、Git 2.54.0），不声称 Windows、Linux、其他 Git 版本或其他 macOS 版本。
