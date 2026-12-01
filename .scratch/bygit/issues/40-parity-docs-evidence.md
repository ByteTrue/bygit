# 40: 对齐矩阵与发布证据一致性

**What to build:** 让 docs/vscode-git-parity.md 与 docs/release-status.md 的证据等级一致，避免把 headless 测试读成平台验收。

**Blocked by:** 39（矩阵改动）

**Status:** completed

- [x] parity 矩阵每行区分"代码行为已验证"与"人工/平台验收"；Match 不隐含原生窗口、IME、Windows 实机证据
  - 每张表第 5 列由 `Executable evidence` 改名为 `Code/headless evidence`；新增 "Evidence scale and what Match means"，明确 Level 1（internal/app 真实临时 Git 仓库 + internal/desktop headless shell）与 Level 2（真机安装、原生窗口、IME、辅助技术、Gatekeeper/签名、Windows 安装、帧时间/内存），并声明 A-N 无一行是 Level 2。Result 词汇表里的 Match 定义同步改为"仅 Level 1"。
- [x] release-status.md 的未验证项与矩阵描述互不矛盾，并链接到具体缺口
  - 表新增 `Parity-matrix link` 列，8 个缺口逐项指向矩阵：Windows 与 Windows core workflow 指向 A-N 全部为 macOS 执行证据；Shared controller 指向矩阵 Level 1 / 140 Match；Accessibility 指向 E14（仅 headless 行节点与播报，无 VoiceOver）；Large text 指向 E13/E14（正确性断言，无帧时间/内存）；macOS archives 与 Signing 明确为 A-N 之外。新增 "How the two documents fit together" 小节。
- [x] 在矩阵顶部写明证据口径与最后核对日期/commit
  - `docs/vscode-git-parity.md:3-7` 写明 Acceptance date 2026-12-01 (UTC)、Code evidence pin `integration/bygit cd181c0`（ticket 39 merge）、ticket 40 仅改文档；新增 "Counting rule" 小节。
- [x] 不改变任何功能代码；hygiene 测试仍通过
  - 仅修改 `docs/vscode-git-parity.md`、`docs/release-status.md` 和本 issue 文件；`go test ./internal/hygiene/ -count=1` 通过。

## Verification

- 依据计数规则重新统计 14 张表（ID 为 A1-N7 表行，Result 取首词，Match 含 Match (superset)）：Match 140 / Difference 1（E12）/ Excluded 10（I8、L7、L8、N1-N7）/ Total 151。
- 脚本核对每行 6 列、14 个表头均为 `Code/headless evidence`、无残留 `Executable evidence` 表头。
- `go test ./internal/hygiene/ -count=1` 通过。
- Git diff 只包含文档与本 issue 文件，无功能代码改动。

## Not verified

- 未做任何真机验收：原生窗口、像素布局、中文 IME、Unicode 剪贴板、VoiceOver/辅助技术、大文件帧时间与内存均未验证。
- 未在 Windows 上执行、安装或观察任何行为。
- 未运行完整 `go test -race ./...`；本次改动仅为 Markdown 文档，功能代码与测试未变，验证以 hygiene 测试和计数脚本为准。

## Left inconsistent

- README 仍只链接 release-status，不直接链接矩阵；其 "Development status" 已覆盖同类限制，未改动以避免扩大 scope。
- 矩阵各数据行未新增独立的 "Level" 列；每行的等级由第 5 列 `Code/headless evidence` 表头和顶部 evidence-scale 约定统一表达，避免 151 行重复噪音。
