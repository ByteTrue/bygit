# 24: macOS/Windows 发布验收

**What to build:** 交付可公开获取的 macOS 和 Windows 里程碑版本，并完成不能由交叉编译替代的真实平台、性能与可访问性验收。

**Blocked by:** 23: VS Code 内置 Git 对齐验收

**Status:** ready-for-agent

- [ ] macOS 与 Windows 均有可安装或可运行的发布产物和明确安装说明
- [ ] Windows 实机完成打开、编辑、Markdown、Diff View、提交和远程同步核心交互
- [ ] 中文 IME、Unicode 剪贴板、快捷键、选择和撤销重做在两平台实测
- [ ] 基本辅助技术在 macOS 与 Windows 上实测，已知限制明确记录
- [ ] 大文本和长 diff 记录可见帧响应、峰值内存、机器与数据规模
- [ ] 发布构建无账号、AI、遥测、后台同步或自动更新，更新仅通知
- [ ] 正式发布完成适当签名、macOS 公证与 Windows 分发验证
- [ ] 发布证据区分实机通过、构建通过和未验证，不混淆结论

## Comments

- 2026-12-01: **Groundwork available.** `cmd/bygit-release` and
  `internal/release` now produce reproducible macOS (universal/amd64/arm64)
  and Windows (amd64/arm64) ZIP archives from committed source, with injected
  version metadata, ad-hoc signing on macOS, and SHA256SUMS verification. This
  is build and packaging groundwork only: real macOS and Windows install and
  launch, Chinese IME, accessibility, performance, signing/notarization, and
  distribution validation remain open. None of the acceptance boxes above are
  checked.
