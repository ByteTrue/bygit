# 36: 二进制与超大文本文件的打开语义

**What to build:** 兑现 spec：独立二进制文件只显示类型和大小；超大文本提示后仍可打开。

**Blocked by:** 无

**Status:** ready-for-agent

背景：`internal/app/project.go:246-248` 对 > 8 MiB 直接返回 `TextTooLargeError`；`:254` 对非 UTF-8 返回 `open document %s: binary or non-UTF-8 file`；`internal/desktop/shell.go:857` 只 `setError`，没有提示或覆盖路径。

- [ ] 打开二进制/非 UTF-8 文件时，编辑区显示类型描述（由扩展名与探测得出，如 "PNG image · 1.2 MB"）与文件大小，不显示乱码文本，不把内容载入编辑器缓冲
- [ ] 二进制视图为只读，提供"用系统默认程序打开"入口，不执行文件内容
- [ ] 超过 8 MiB 的文本文件先弹出确认（默认取消，说明大小与限制），确认后打开；确认只对本次打开有效，不改全局限制
- [ ] 取消后不创建标签、不改变当前文档与 Git 状态
- [ ] 超大文件仍未触发 UI 阻塞；打开耗时可测量
- [ ] 真实临时文件测试覆盖：PNG/随机字节、无扩展名二进制、UTF-16、8 MiB+1 文本的确认与取消、系统打开适配器 seam
- [ ] 说明未验证项：真实 macOS/Windows 系统打开行为只经 seam 验证
