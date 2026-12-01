# 36: 二进制与超大文本文件的打开语义

**What to build:** 兑现 spec：独立二进制文件只显示类型和大小；超大文本提示后仍可打开。

**Blocked by:** 无

**Status:** completed

背景：`internal/app/project.go:246-248` 对 > 8 MiB 直接返回 `TextTooLargeError`；`:254` 对非 UTF-8 返回 `open document %s: binary or non-UTF-8 file`；`internal/desktop/shell.go:857` 只 `setError`，没有提示或覆盖路径。

- [x] 打开二进制/非 UTF-8 文件时，编辑区显示类型描述（由扩展名与探测得出，如 "PNG image · 1.2 MB"）与文件大小，不显示乱码文本，不把内容载入编辑器缓冲 — `Document` 显式携带 `Kind`、`MediaType`、`Size`；`internal/app/document.go` 用 `net/http.DetectContentType`、扩展名与 UTF-16 BOM 分类，非文本只读 512 字节前缀。`TestOpenDocumentDescribesNonTextDocuments` 覆盖 PNG、随机字节无扩展名、UTF-16LE/BE，断言 `Kind=non-text`、`Text` 为空、类型/大小标签精确；`TestOpenDocumentDescribesOversizedBinaryWithoutReadingIt` 对 64 MiB 稀疏 PNG 断言只生成描述符；`TestSessionRestoresNonTextDescriptorWithoutContent` 验证会话恢复仍不载入内容。
- [x] 二进制视图为只读，提供"用系统默认程序打开"入口，不执行文件内容 — 桌面端 `documentDescriptor` 只渲染类型、大小、说明与路径，`syncEditor` 清空编辑器缓冲；`TestNonTextDocumentRendersDescriptorAndOpensWithSystemAdapter` 断言无 editor、界面出现 `PNG image`/`2.0 KB`/`Open with Default App`，点击后只经 `Platform.OpenFile` seam 记录绝对路径；`TestNonTextDocumentRejectsEditingAndSaving` 断言编辑/保存均被拒绝且磁盘字节不变；`TestOpenDocumentExternallyUsesPlatformSeam` 验证控制器 seam。
- [x] 超过 8 MiB 的文本文件先弹出确认（默认取消，说明大小与限制），确认后打开；确认只对本次打开有效，不改全局限制 — `OpenDocument` 仍返回 `TextTooLargeError`，`RequestOpenLargeDocument` 生成含精确字节数/上限与人类可读大小的 `Impact`，`ConfirmOpenLargeDocument` 校验 nonce+路径+大小并在读取前消费确认；`TestOversizedTextDocumentRequiresOneShotConfirmation` 验证 8 MiB+1 提示文本、确认后逐字节打开、第二次确认被拒；`TestLargeTextConfirmationRejectsAChangedFile` 验证文件变化后拒绝；`TestLargeTextDocumentDialogDefaultsToCancel` 断言按钮顺序 `Cancel, Open` 且 Default/Cancel 均为 0。`maxTextBytes` 未修改。
- [x] 取消后不创建标签、不改变当前文档与 Git 状态 — `CancelOpenLargeDocument` 只清除待确认项。`TestCancelLargeTextOpenLeavesDocumentTabsAndGitUntouched` 在真实临时 Git 仓库中保留未保存草稿，比较取消前后标签数、当前文档路径/文本/脏状态与 `git status --porcelain`，全部一致；`TestOversizeDocumentOpenCancelAndConfirmKeepTabsCorrect` 在桌面层验证取消仍停留 `note.txt`、无错误，确认后才增加标签。
- [x] 超大文件仍未触发 UI 阻塞；打开耗时可测量 — 桌面打开经 `shell.run` 的后台 goroutine，原生确认不占 UI 线程；headless 定向测试记录 64 MiB 二进制描述符 `247.334µs`、8 MiB+1 文本确认后打开 `2.541875ms`（macOS arm64），并对打开各设 5s 上限断言。确认对话框本身为原生模态，未做原生线程/像素级验证。
- [x] 真实临时文件测试覆盖：PNG/随机字节、无扩展名二进制、UTF-16、8 MiB+1 文本的确认与取消、系统打开适配器 seam — `internal/app/document_test.go` 与 `internal/desktop/document_test.go` 均使用 `t.TempDir()` 真实文件；取消场景使用真实 `git init`/`commit`/`status`，未 mock Git；系统打开只调用 recording platform，不启动真实应用。
- [x] 说明未验证项：真实 macOS/Windows 系统打开行为只经 seam 验证 — 见下方限制。

## Comments

- 实现：新增 `internal/app/document.go`（类型/大小描述、前缀探测、UTF-16 识别、非文本不保留字节）；`Document` 增加 `Kind`/`MediaType`/`Size`，`OpenDocument` 复用 `readDocument`，`OpenProject`/分支切换/会话恢复均保留描述符；`internal/app/platform.go` 的 `Platform` 增加 `OpenFile`（darwin `open`、Windows `rundll32 url.dll,FileProtocolHandler`、Linux `xdg-open`）。桌面端新增只读描述符视图和大文件确认对话框。外部变更、stash 重载、Markdown 激活、编辑与保存均跳过/拒绝非文本文档。
- 验证：`go vet ./...` 通过；`go test ./...` 通过（internal/app 135.176s、internal/desktop 46.394s、internal/hygiene 0.579s、internal/release 20.625s）。定向 `go test -v` 通过（app 0.672s、desktop 0.475s），记录描述符 247.334µs、确认打开 2.541875ms。`go test -race -count=1` 定向新增测试通过（app 2.160s、desktop 1.864s）。环境：macOS arm64、Go 1.27.3、Git 2.54.0。
- 限制：未验证真实 macOS/Windows 系统默认程序行为，未点击原生窗口、未验证原生对话框键盘/默认焦点、IME、无障碍与像素布局；系统打开命令只经 recording platform seam 断言。未测 Windows/Linux、其他 Go/Git 版本。超大文本仍会一次性读入内存（按一次打开确认授权），大文件打开耗时只测到 8 MiB+1/64 MiB 描述符，不声称大仓库或极慢磁盘性能。
