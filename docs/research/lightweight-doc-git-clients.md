# 轻量“本地文档浏览 + Git 管理”桌面客户端调研

> 调研日期：**2026-12-01**。发布日期均按官方 release 页面显示的 UTC 日期记录；“最近 push”是当日读取官方仓库页面所得的仓库级元数据，不等同于最近一次功能提交。  
> 目标：优先 macOS、优先开源，寻找用于**浏览任意本地项目、阅读源码、渲染 Markdown、完成日常 Git 操作**的轻量客户端，而不是再找一个重型 IDE。  
> 证据范围：只采用项目官网、官方文档、官方仓库/release/源码及官方 issue。issue 仅用于证明需求或问题被报告，不用于推断功能已经实现或问题已经修复。

## 一、先给结论

### 直接建议

1. **总体首选：先试 Geany + SourceGit，而不是立即自研。** Geany 负责任意目录、源码与官方 Markdown 实时预览插件；SourceGit 负责完整得多的 Git 工作流。两者都支持 macOS，也都比“自己维护一个编辑器和一个 Git 引擎”更接近现成答案。这里的“轻量”指功能边界较窄，**不代表已经测得低内存或快启动**。
2. **若坚持一个窗口、一个开源应用：首选 Kate，备选 Geany。** Kate 是本次调研中唯一由第一方资料同时明确证明“项目树、源码、Markdown 渲染预览、较完整日常 Git”的活跃候选；但 macOS 上 Markdown 所需 KPart 是否随包可用，以及实际资源占用，必须先实测。Geany 的一体化 Git 明显弱于 Kate。
3. **macOS 原生备选：TextMate + SourceGit；观察 CodeEdit，不建议现在押注。** TextMate 功能覆盖面好，但正式版停留在 2021 年、主仓库最近 push 为 2024 年，且 Git/Markdown 依赖另行安装的官方 bundles。CodeEdit 活跃且原生，但官方仍不推荐生产使用，已发布版的 Markdown 渲染无法确认。
4. **开源缺口真实存在：**未找到一个可不加限定就称为“活跃、macOS 原生、开源、任意项目树、优秀 Markdown 渲染、完整 Git（含选择性暂存、分支与历史）”的工具。专业 Git GUI 普遍不是文档浏览器；Markdown 笔记工具普遍不是完整 Git 客户端。
5. **自研目前不值得作为第一步。** 先用一周真实项目验证上述组合。只有当“文档优先的阅读体验 + 不打扰的 Git 上下文 + 稳定少更新”仍是组合无法解决的核心痛点时，才值得做窄范围自研；不要从“再造 VS Code”开始。

### 推荐试用顺序

| 顺序 | 方案 | 为什么 | 主要代价 |
|---|---|---|---|
| 1 | **Geany + SourceGit** | 阅读与 Git 各自有第一方明确能力；Geany 官方 macOS DMG 已包含插件包 | 两个窗口；GeanyVC 不能代替 SourceGit；WebKitGTK 预览与 SourceGit 实际占用待测 |
| 2 | **Kate 单独使用，必要时再配 SourceGit** | 最接近真正的一体化开源答案，日常 Git 比 Geany 完整 | Qt/KDE 在 macOS 的交互与 KPart 打包情况待验证；官方也提醒不要期待完整 Git GUI |
| 3 | **TextMate + SourceGit** | macOS 原生，官方 Git 与 Markdown bundles 覆盖广 | 维护节奏和 bundle 兼容性风险；不是跨平台 |
| 4 | **VNote/QOwnNotes + SourceGit** | 文档/Markdown 优先，适合笔记和文档库 | 不等同于通用项目 IDE；内置 Git 仅是同步或版本快照的子集 |

## 二、评价口径与阅读方法

### “覆盖 Git”不是“能 commit”

本报告至少区分：

- status、工作区/暂存区 diff；
- 文件、hunk、行的 stage/unstage；
- commit/amend；
- branch 创建、切换、删除及远程操作；
- history/log、文件历史、提交图；
- 更高级但不作为 MVP 必需的 rebase、stash、worktree、submodule 等。

同样，**语法高亮或能编辑 .md 不等于渲染预览**。只有官方明确写出 preview、rendered HTML 或格式化阅读视图，才记为 Markdown 渲染。

### 符号与“没有证据”的含义

- **是**：第一方资料明确证明。
- **官方插件/bundle**：项目官方维护或官方插件包提供，但需要启用或安装，不能写成核心内置。
- **部分**：只覆盖限定目录、笔记库或有限 Git 子集。
- **未见证据**：在本次检查的第一方功能页、README、release 中未找到；不等于从源码上证明永远不存在。
- **待实测**：功能依赖、已发布版行为或性能无法仅靠文档确定。

性能方面，不由 Electron、Qt、Rust、Swift、.NET 等标签直接推导快慢。除少数项目自己的特定场景声明外，本次未找到可横向比较的官方启动时间/内存数据，因此后文只列架构与待测项。

## 三、核实“JetBrains 把 Git 抽出来做客户端”的记忆

| 产品 | 第一方核实结果 | 本次定位 |
|---|---|---|
| **JetBrains Git Client** | JetBrains 确有名为 [“JetBrains Git Client — a new Git tool by JetBrains” 的 closed preview 页面](https://lp.jetbrains.com/closed-preview-for-jetbrains-git-client/)，页面称注册已关闭，early access 约两个月、until September 2025。可是截至调研日，[JetBrains 官方产品目录](https://www.jetbrains.com/products/)没有列出独立 Git 客户端。现有 [IntelliJ IDEA Git 文档](https://www.jetbrains.com/help/idea/using-git-integration.html)证明的是 IDE 内置集成，不是独立产品。 | **记忆并非完全虚构，但无法确认它已公开发布或当前仍可获取；不能作为现成推荐。** |
| **Sublime Merge** | [官网](https://www.sublimemerge.com/)明确写 “Git client from the makers of Sublime Text”；[Sublime HQ 官网](https://www.sublimehq.com/)列 Sublime Text 与 Sublime Merge，因此它不是 JetBrains 产品。[下载页](https://www.sublimemerge.com/download)显示 Build 2136、2026-11-09，支持 macOS/Windows/Linux；可无限期评估，但持续使用需要购买许可证。 | **活跃、闭源商业 Git 客户端。**官方列逐行/hunk stage、commit editing、side-by-side diff、blame、file history、submodule、search 等；未见任意项目文档树和 Markdown 渲染证据，不能补上文档缺口。 |

结论：可以确认 JetBrains 曾做独立 Git Client 的封闭预览，也可以确认 Sublime Merge 是另一家公司产品；**不要把二者混为一谈，也不要据此声称 JetBrains 产品已经正式发布或终止。**

## 四、七个最接近者的评价矩阵

深查对象为 Kate、Geany、SourceGit、TextMate、VNote、QOwnNotes、CodeEdit。其余项目在第五、六节快速淘汰或作为 TUI 对照。

### 4.1 开源、平台、维护、文件与 Markdown

| 项目 | 开源与许可证 | macOS / 其他平台 | 最近发布与活跃度 | 项目文件树 | 普通文本/源码 | Markdown 渲染预览 | 技术栈与开销待测项 |
|---|---|---|---|---|---|---|---|
| **Kate** | 开源；[源码 README](https://raw.githubusercontent.com/KDE/kate/master/README.md) 按文件 SPDX 为 LGPL-2.0-or-later 或 MIT，不能简化成单一 GPL | [官网](https://kate-editor.org/)与[应用页](https://apps.kde.org/kate/)列 Linux/BSD/Windows/macOS | **26.08.3，2026-11-05**，见[官方 Releases RSS](https://apps.kde.org/kate/)；发布节奏活跃 | **是，官方 Project 插件**；侧栏树打开文件，可由 Git 或目录递归构建，[文档](https://docs.kde.org/stable_kf6/en/kate/kate/kate-application-plugin-projects.html) | **是**，项目树和文本编辑器核心能力 | **是，官方 Document Preview 插件**，即时显示当前 Markdown；依赖 KMarkdownWebViewPart 或 OkularPart，无 KPart 则不能预览，[文档](https://docs.kde.org/stable_kf6/en/kate/kate/kate-application-plugin-preview.html) | C++20、Qt6、KDE Frameworks 6；bundled addons。KPart 是否随 macOS 包提供、框架与渲染进程占用待测 |
| **Geany** | GPL-2.0-or-later，[源码 README](https://raw.githubusercontent.com/geany/geany/master/README) | [官网](https://www.geany.org/)列 Linux/Windows/macOS | **2.1.0，2025-07-06**；[release](https://github.com/geany/geany/releases/tag/2.1.0)，主仓库最近 push **2026-11-28**，见[仓库](https://github.com/geany/geany) | **是，核心 Filebrowser**；[发布页](https://www.geany.org/download/releases/)列内置 file browser | **是**，轻量编辑器/源码查看 | **是，Geany Plugins 官方 Markdown 插件**，输入即渲染 HTML 并可放侧栏，[插件文档](https://plugins.geany.org/markdown.html)；不是核心默认。官方 macOS DMG 已包含 Geany-Plugins，降低安装成本 | C、GTK3、Scintilla；Markdown 使用 WebKitGTK API 4.0/4.1。插件启用、macOS WebKit 运行与内存待测 |
| **SourceGit** | MIT，[官方仓库](https://github.com/sourcegit-org/sourcegit) | Windows/macOS/Linux；macOS arm64/x64，需 Git ≥ 2.25.1 | **v2026.25，2026-11-30**，[release](https://github.com/sourcegit-org/sourcegit/releases/tag/v2026.25)；主仓库最近 push 同日 | **未见任意项目文件树证据**；变更列表/diff 不是项目浏览器 | diff/源码片段不是通用文件阅读器；README 反而强调 external editor | **没有，且官方当时无计划**：[issue #2171](https://github.com/sourcegit-org/sourcegit/issues/2171) 中维护者回复 “No plan” 并建议外部工具，后按 not-planned 关闭 | C#/.NET 10、Avalonia、AvaloniaEdit，调用 Git；托管运行时与 GUI 实际占用待测。官方 release 包未签名，安装分发也需考虑 |
| **TextMate** | 主程序 GPL-3.0-or-later，[源码](https://raw.githubusercontent.com/textmate/textmate/master/README.md)；官方 Git bundle 为 MIT | **仅 macOS**；[官方下载](https://macromates.com/download)为 2.0.23，Intel/ARM | **2.0.23，2021-10-12**；主仓库最近 push **2024-05-18**，见[仓库](https://github.com/textmate/textmate)，维护风险显著 | 有项目/文件浏览传统，但可访问的[多文件手册](https://macromates.com/manual/en/working_with_multiple_files)是 **1.x**；2.x 当前行为待实测 | **是**，原生 macOS 文本编辑器 | **是，官方 Markdown bundle**，需在 Preferences → Bundles 安装；[主程序 Changes](https://github.com/textmate/textmate/blob/master/Applications/TextMate/about/Changes.md)明确 HTML/Markdown “Show Preview” 随文档变更更新，[bundle](https://github.com/textmate/markdown.tmbundle) | 原生 Objective-C++；bundle 会引入脚本运行时与兼容性问题，Git bundle README 还记录其旧 Ruby 1.8.7 开发测试背景，需实测新版 macOS |
| **VNote** | LGPL-3.0，[官方仓库](https://github.com/vnotex/vnote) | Linux/macOS/Windows | **4.15.2，2026-11-26**，[release](https://github.com/vnotex/vnote/releases/tag/v4.15.2) | **部分但很强**：raw notebook 可原地浏览已有目录、不写配置/索引，任意深度树；bundled notebook 则有自己的索引与导入规则，[文档](https://docs.vnote.fun/managing-notes/notebooks-folders-notes/) | **是**，官方列 plain text/source code，并可编辑 | **是**：Read mode 为格式化渲染；Edit mode 有原地富预览和并排同步 live preview，[文档](https://docs.vnote.fun/editing/editor-basics/) | C++、Qt 6.9+；构建含 Qt WebEngine/WebChannel/PDF，另有 Rust Typst backend。渲染器与大型文档增量预览待测 |
| **QOwnNotes** | GPL-2.0，[官方仓库](https://github.com/pbek/QOwnNotes) | Linux/macOS/Windows | **26.11.17，2026-11-29**，[release](https://github.com/pbek/QOwnNotes/releases/tag/v26.11.17) | **部分**：多个 note folders、子文件夹和附件导航；不是任意源码项目树，[官网](https://www.qownnotes.org/) | 适合纯文本/Markdown 笔记，不应视为通用源码阅读器 | **是**，Markdown preview 与内嵌图片 | C++/Qt；笔记、同步及可选集成的实际资源占用待测，官网“low resource”自述不是横向基准 |
| **CodeEdit** | MIT，[官方仓库](https://github.com/CodeEditApp/CodeEdit) | **仅 macOS**，原生 Swift | **0.3.6，2025-08-26**，[What’s New](https://www.codeedit.app/whats-new)；主仓库最近 push **2026-10-17**，代码活跃但正式 release 落后 | **是**，project navigator | **是**，原生源码编辑/查看 | **已发布版无法确认，按缺口处理**：官方 [issue #567](https://github.com/CodeEditApp/CodeEdit/issues/567) 仍 open；[PR #2150](https://github.com/CodeEditApp/CodeEdit/pull/2150)只做 HTML live preview，并写“Will eventually work on markdown preview”。issue/PR 不证明功能已交付 | 原生 Swift；官方自称 lightweight/native，但无可靠对比数据。仍在开发，[README](https://github.com/CodeEditApp/CodeEdit)明确不推荐生产使用 |

### 4.2 Git 能力矩阵

| 项目 | status / diff | stage / unstage | commit | branch / 远程 | history | 判断 |
|---|---|---|---|---|---|---|
| **Kate** | **是**：Project 插件按状态分类，支持 diff | **是**：文件、多选；diff viewer 支持单行和 hunk | **是**：commit/amend/sign-off | **是**：push/pull、checkout/create/delete/compare branch，另有 stash | **是**：commit 浏览、file history | 日常 Git 很完整；[官方 Git 指南](https://kate-editor.org/post/2023/2023-02-01-using-kate-git-support/)与[早期说明](https://kate-editor.org/post/2021/2021-02-28-kate-february-2021)同时提醒不要期待“完整 Git GUI” |
| **Geany** | **部分**：官方 GeanyVC 有 status/diff/blame/log/revert | **有限**：add/remove；没有选择性 hunk/line stage 证据 | **是** | **弱**：update 等，未证明完整 branch 管理 | **有限 log**，不是完整提交图 | [GeanyVC](https://plugins.geany.org/geanyvc.html)官方明说只支持 small subset；[Git Change Bar](https://plugins.geany.org/git-changebar.html)仅显示/导航/撤销未提交 hunk。应配 SourceGit |
| **SourceGit** | **是**，工作区与多种 revision/branch/image diff | **是**，日常 stage 及丰富历史改写操作 | **是**，含 amend/reword/squash | **是**，fetch/pull/push、merge/rebase/reset/revert/cherry-pick、interactive rebase、branches/remotes/tags/stashes/submodules/worktrees | **是**，commit graph/search、file history/blame、bisect、Git LFS | **本次 Git 专用首选**，功能清单见[官方 README](https://github.com/sourcegit-org/sourcegit)。可选 AI commit message 与本需求无关；不配置是否完全不调用应在安装时确认 |
| **TextMate** | **是**：Status、Show Uncommitted Changes、blame | **文件级是**：Add files to index；hunk/line 未确认 | **是**：Commit/Amend | **是**：Create/Switch/Delete/Compare Branches、Fetch/Pull/Push、Merge/Revert、Stash | **是**：Show Log 等 | 功能来自[官方 git.tmbundle](https://github.com/textmate/git.tmbundle)及其[Commands 源码目录](https://github.com/textmate/git.tmbundle/tree/master/Commands)，需另行安装，不是核心内置；当前兼容性待测 |
| **VNote** | 未见完整 repo status/diff | 未见 | **仅同步场景 commit** | bundled notebook 有 clone/fetch/push；raw notebook 不支持内置同步 | 未见完整 Git history/graph | [同步文档](https://docs.vnote.fun/managing-notes/notebook-sync/)证明的是笔记库同步，不是通用 Git 管理；配 SourceGit |
| **QOwnNotes** | 新版有 note Git history/diff；不是完整 repo status | 未见选择性 stage | 可按 note folder 自动本地 commit | 未证明 branch/远程工作流 | note history，不等于仓库提交图 | [Git versioning](https://www.qownnotes.org/getting-started/git-versioning.html)与[changelog](https://www.qownnotes.org/changelog.html)证明自动版本记录；配 SourceGit |
| **CodeEdit** | status 同步有；**diff 完整性待实测** | 已证明 stage/unstage all，选择性/hunk 未确认 | **是**，含 init/push | **是**：branch list/add/checkout/rename/delete、remote add/delete、stash、pull/push | **是**，官方年度总结明确 history | [已合并 PR #1471](https://github.com/CodeEditApp/CodeEdit/pull/1471)和[官方 2024 总结](https://www.codeedit.app/blog/2025/01/2024-year-in-review)证明功能方向，但不能据此把 diff 能力等同于 SourceGit |

### 4.3 深查结论

#### Kate：最接近“一体化”，先做 macOS 包验收

优势不是“Qt 所以轻”，而是三类核心需求均有官方实现：Project 树、Markdown KPart 预览、可暂存行/hunk 的日常 Git。很多插件默认随应用提供，但仍要在设置中确认 Project、Documents、Git blame、Document Preview 的启用状态。

**阻断性验收项：**macOS 上打开一个普通 Git 目录，不经过 Linux 专用安装说明，直接预览含本地图片、表格和代码块的 Markdown。如果对应 KPart 没有随包提供，Kate 的一体化优势就大打折扣。其 Git 适合日常，不应期待取代所有高级 Git GUI 操作。

#### Geany：组合方案中最务实的一端

Filebrowser 是核心功能，Markdown 是官方插件，macOS DMG 又包含插件包，安装成本比“自己寻找第三方插件”低。WebKitGTK 渲染的真实效果和内存仍要测。GeanyVC 只覆盖小型 Git 子集，因此推荐它的前提就是接受 SourceGit 负责 Git，而不是把“有 commit”误判为完整覆盖。

#### SourceGit：优秀补位，不是文档客户端

它的价值恰好是 Git 深度和跨平台；它的边界也很清楚：官方 README 强调外部编辑器，Markdown 渲染请求被维护者明确标为无计划。官方 GitHub release 包未签名，若在意 Gatekeeper/分发，可评估 README 提到的第三方签名 Homebrew 分发，但那是分发渠道选择，不应误写成官方签名保证。

#### TextMate：原生体验有吸引力，维护风险不能用功能清单掩盖

Git 和 Markdown 都是 TextMate 官方组织的 bundles，可从偏好设置安装并自动更新，但不是主程序内置。官方 Changes 明确预览会随文档变化更新，符合“渲染而非高亮”。不过正式版与主仓库活动都偏旧，1.x 手册也不能无条件套用到 2.x；必须用当前 macOS、当前 Git、Apple Silicon 实测。

#### VNote 与 QOwnNotes：文档优先，不是通用 Git 客户端

VNote 的 raw notebook 很接近“原地打开已有文档目录”，阅读/预览能力也强；但 bundled/raw 的行为差异和 Qt WebEngine 等依赖需要实测。QOwnNotes 更适合 Markdown 笔记文件夹。两者的 Git 都是同步或自动版本记录子集，不应因出现 commit/history 字样就判为完整 Git GUI。

#### CodeEdit：值得观察，不值得隐瞒现状

它最符合“macOS 原生、项目树、Git”的未来形态，仓库也有持续开发；但官方明确“currently in development and not yet recommended for production use”。正式版停留于 0.3.6，而 Markdown 需求仍有 open issue、HTML preview PR 只说以后再做 Markdown。**在官方 release 明确交付前，不应把它写成已经支持 Markdown 渲染。**

## 五、宽搜后的快速淘汰表

### 5.1 专业 Git GUI：可作为补位，不能单独解决文档浏览

| 项目 | 开源/平台与维护 | 快速判断（均有第一方依据） |
|---|---|---|
| **GitButler** | **FSL-1.1-MIT，不是本报告严格口径下的常规开源**；限制 Competing Use，各版本发布两周年后转 MIT，[LICENSE](https://raw.githubusercontent.com/gitbutlerapp/gitbutler/master/LICENSE.md)。Tauri/Rust/Svelte，release/0.23.5，**2026-11-20**，[release](https://github.com/gitbutlerapp/gitbutler/releases/tag/release%2F0.23.5) | [官网](https://gitbutler.com/)当前重点是 stacked/parallel branches、undo、history editing 和 AI agents；[文档](https://docs.gitbutler.com/)定位在编辑器之后、分享之前的版本控制。未见任意项目树/源码阅读/Markdown 渲染，且 agent/AI 方向与用户偏好冲突 |
| **Gittyup** | MIT，C++/Qt6/libgit2/cmark，Win/macOS/Linux；stable 2.0.0，**2025-11-30**，[release](https://github.com/Murmele/Gittyup/releases/tag/gittyup_v2.0.0)；主仓库最近 push 2026-11-03，[仓库](https://github.com/Murmele/Gittyup) | 活跃的 GitAhead 延续，适合理解/管理 history，可作 SourceGit 备选；[官网](https://murmele.github.io/Gittyup/)未证明通用项目树和 Markdown 阅读。依赖含 cmark 也不能推导出文档预览 |
| **git-cola** | GPL-2.0，Python + QtPy/PyQt/PySide；v4.20.1，**2026-11-27**，[release](https://github.com/git-cola/git-cola/releases/latest) | [官网/README](https://git-cola.github.io/)证明 branch/diff/fetch/merge/pull/push/rebase/stash/tag、DAG、interactive rebase；macOS 需处理 Python/Qt 依赖。未见项目文档树/Markdown 渲染 |
| **GitHub Desktop** | MIT，Electron/TypeScript/React，官方 macOS/Windows；3.7.1，**2026-11-27**，[release](https://github.com/desktop/desktop/releases/latest) | [官网](https://desktop.github.com/)证明 diff、cherry-pick/squash/reorder/stash 等，适合 GitHub 中心流程；未见任意项目树或 Markdown 预览。Linux 是社区 fork，不应当作官方桌面版平台承诺 |
| **GitAhead** | MIT，Qt/C++/libgit2/cmark，Win/Linux/macOS；v2.7.1，**2023-12-20**，[release](https://github.com/gitahead/gitahead/releases/latest) | [官网](https://gitahead.github.io/gitahead.com/)明确 “no longer under active development”，只保留低层维护/bugfix；优先选择活跃延续 Gittyup |
| **GitUp** | GPL-3.0，原生 Objective-C/AppKit，仅 macOS；1.5.0，**2026-07-15**，[release](https://github.com/git-up/GitUp/releases/tag/v1.5.0)，最低 macOS 12.4 | [仓库](https://github.com/git-up/GitUp)的交互提交图、undo/redo、snapshot、reflog/diff/search 很强，是 macOS Git 专项备选；未见文档树和 Markdown 预览 |
| **ungit** | MIT，[LICENSE](https://raw.githubusercontent.com/FredrikNoren/ungit/master/LICENSE.md)；Node.js + Git、Web UI/Electron 包装；1.5.30，**2026-03-03**，[release](https://github.com/FredrikNoren/ungit/releases/tag/v1.5.30) | [官方仓库](https://github.com/FredrikNoren/ungit)要求 Node ≥20.19.0、npm ≥10.8.2、Git ≥2.34.x。图谱友好，但浏览器/本地服务模型不是本次优先形态，也未证明项目文档树与 Markdown 预览 |
| **GitX-dev** | GPL-2.0，Objective-C/macOS；0.15.1964，**2014-11-10**，[release](https://github.com/rowanj/gitx/releases/tag/builds%2F0.15%2F1964) | [官方 README](https://github.com/rowanj/gitx)仍面向 OS X Mavericks、64-bit Intel；版本过旧，直接排除 |
| **Sublime Merge** | **闭源商业**；Build 2136，2026-11-09，[官方下载](https://www.sublimemerge.com/download) | Git 专项体验可评估，但不满足开源优先，且未解决任意项目树和 Markdown 渲染 |

### 5.2 编辑器与文档工具：缺少另一端，或现成功能不足

| 项目 | 开源/平台与最近发布 | 快速判断 |
|---|---|---|
| **Lite XL** | MIT，Lua/C/SDL（2.1.8 起 SDL3），Win/Linux/macOS；2.1.8，**2025-06-08**，[release](https://github.com/lite-xl/lite-xl/releases/tag/v2.1.8) | [主仓库](https://github.com/lite-xl/lite-xl)和[官方插件仓库](https://github.com/lite-xl/lite-xl-plugins)证明轻量编辑器与插件体系；本次未核实到可直接交付的 Markdown 渲染 + 完整 Git，不能把“可写插件”当现成功能 |
| **CudaText** | MPL-2.0，Free Pascal/Lazarus，跨平台；1.240.0.6，**2026-11-23**，[release](https://github.com/Alexey-T/CudaText/releases/latest) | [官网](https://cudatext.github.io/)与[官方 wiki](https://wiki.freepascal.org/CudaText)证明文本编辑、Python 插件和插件式 Project Manager；未核实到内置 Markdown 渲染与完整 Git。官网的 Linux i3 启动示例不可外推到 macOS 或其他应用 |
| **Zettlr** | GPL-3.0，Electron/Node/Vue/CodeMirror，macOS/Win/Linux；4.11.0，**2026-11-26**，[release](https://github.com/Zettlr/Zettlr/releases/tag/v4.11.0) | [官方 README](https://github.com/Zettlr/Zettlr)定位 publication workbench，强写作、引用、Pandoc/export/search；未证明 Git status/diff/stage/branch。功能面也明显超出“轻量阅读 + Git” |
| **MiaoYan** | MIT，原生 Swift 6，macOS 12+；4.12.0，**2026-11-25**，[release](https://github.com/tw93/MiaoYan/releases/tag/V4.12.0) | [官方 README](https://github.com/tw93/MiaoYan)证明本地 Markdown 文件夹、三栏和同步 split preview；应用自身 version history 不等于 Git history，未见完整 Git 或通用源码项目树 |
| **MacDown** | MIT，Objective-C/Cocoa，仅 macOS；0.7.3，**2020-01-03**，[release](https://github.com/MacDownApp/macdown/releases/tag/v0.7.3) | [官方仓库](https://github.com/MacDownApp/macdown)证明 Markdown 编辑和 Hoedown 渲染；未见项目树/Git 管理，正式版又多年未发布，排除 |

## 六、lazygit / gitui：只作 TUI 对照

| 工具 | 第一方能力与维护 | 对照价值 |
|---|---|---|
| **lazygit** | MIT、Go、跨平台；v0.66.3，**2026-11-07**，[release](https://github.com/jesseduffield/lazygit/releases/latest)。[README](https://github.com/jesseduffield/lazygit)明确逐行/hunk stage、interactive rebase、cherry-pick、bisect、worktrees、undo、commit graph | 若终端键盘流可接受，它可替代 SourceGit 的一部分 Git 工作；仍不提供 GUI 项目文档树与 Markdown 渲染，需再配编辑器/预览器 |
| **gitui** | MIT、Rust、跨平台；v0.28.1，**2026-03-24**，[release](https://github.com/gitui-org/gitui/releases/latest)。[README](https://github.com/gitui-org/gitui)列逐行/hunk stage、commit/amend、stash、fetch/push、branches、commit log/diff、submodule，同时承认不能完全替代 git shell，并列无 Git LFS/sparse repo 等限制 | 可对照 Git 操作效率，不是文档客户端。README 的 Linux 仓库展示基准没有形成本次统一版本/机器/日期的横向测试，不用于给桌面应用排名 |

## 七、两个工具组合与自研，哪个更合理？

### 组合的现实收益

- **正确性成本更低：**Git 的 index、行/hunk 暂存、冲突、凭据、hooks、submodule、worktree、历史改写都有大量边界条件；SourceGit 等已经持续处理这些问题。
- **渲染成本更低：**Markdown 不只有标题和列表，还涉及 GFM、本地图片、相对链接、代码块、HTML、安全和增量更新。Geany/Kate/VNote 已有实现可验证。
- **可替换性更强：**Geany 不合手可以换 Kate/TextMate，SourceGit 不合手可以换 GitUp/Gittyup/lazygit；自研则把两类维护负担绑定在一起。
- **更符合用户的“少打扰”：**两个功能边界明确的程序可以只更新必要的一端，不必引入 IDE 的 LSP、调试、任务、AI 和插件生态。

### 组合的真实代价

- 两个应用的内存**可能**超过一个优化良好的单应用，必须测量，不能预设组合一定更省。
- 文件定位、当前分支变更、从 diff 跳回文档预览等跨应用操作会断裂。
- Geany/Kate 的 macOS 原生交互、WebKit/KPart 依赖、SourceGit 签名分发都可能形成摩擦。
- 高频切换工具可能正是新的“难用”，所以应给组合一周真实试用，而不是只按功能表拍板。

**判断：先用组合，投入产出明显优于立即自研。** 自研的理由不应是“Electron 都慢”或“没有工具会所有功能”，而应是一个经过试用仍无法解决、且足够窄的交互问题。

## 八、公平的本机基准测试方案

本次没有安装并运行候选，以下是建议测试，不是已测结果。

### 8.1 固定环境

1. 同一台 macOS 机器，记录芯片、内存、macOS、Git、每个应用精确版本；统一 Apple Silicon 或 Intel 原生包，避免 Rosetta 混杂。
2. 使用同一个真实仓库副本：建议约 2,000 个文件、5,000 个提交，包含 100 个未提交修改、至少一个二进制文件和嵌套目录。另准备一个超大仓库作压力测试。
3. 固定测试 Markdown：普通 1,000 行文档、含表格/代码块/本地相对图片的文档、约 1 MB 长文档各一份。所有应用关闭无关插件、AI、自动同步和恢复旧会话。
4. 每个应用使用独立测试配置；先完整退出进程。将“重启系统后的真正冷启动”和“退出后重开的温启动”分开报告。每项至少 5 次，报告中位数和范围，不只报最好一次。

### 8.2 测量项目

| 维度 | 方法 | 注意 |
|---|---|---|
| 启动到可阅读 | 从启动应用到指定 README **完成渲染且可滚动**计时；不能只测窗口出现 | 自动打开单实例会测到旧进程，必须确认没有残留进程 |
| 项目打开 | 打开固定目录到文件树可交互的时间；记录是否扫描全部文件或受 Git ignore 影响 | Kate/Geany/VNote 的项目模型不同，要记录配置差异 |
| 内存 | 稳定打开同样文件 60 秒后，用 Activity Monitor/Instruments/**footprint** 记录主进程及所有 helper/render 进程 | 不简单把共享内存重复相加；同时报告物理 footprint 与进程清单 |
| Markdown 响应 | 连续输入、跳转标题、滚动长文档，记录预览更新时间、滚动帧率/卡顿和 CPU | “实时”不代表零延迟；检查本地图片和链接是否正确 |
| Git 响应 | status 刷新、打开大 diff、stage 一个 hunk、commit、切分支、打开 history 的耗时与 UI 是否冻结 | 操作后用 **git status --porcelain=v2**、**git diff --cached** 和 refs/log 校验结果，避免只测动画速度 |
| 长时间稳定性 | 连续使用 30–60 分钟，反复切换文档和 Git 视图，再测内存与响应 | 检查是否随预览、history 或文件监听持续增长 |
| 能耗 | 相同阅读与滚动任务下比较 Activity Monitor Energy Impact/Instruments | 空闲和交互分别记录 |

最终选择应同时看**内存、响应、正确性、交互步骤数**；不能只按包体大小或技术栈排名。

## 九、若组合仍不合用：自研的差异化机会与 MVP

### 差异化机会

不是再做一个“功能更多的编辑器”，而是做一个 **documentation-first、Git-aware、默认安静的本地项目阅读器**：

1. 项目树与渲染文档是主界面，源码和 Git 是上下文，而不是反过来。
2. 当前文件的未提交状态、所在分支、最近修改和 diff 在不离开阅读视图时可见。
3. Markdown 本地图片、相对链接、标题跳转、代码块阅读可靠；优先稳定渲染，不追求 WYSIWYG。
4. macOS 交互一致、快捷键可发现、默认无 AI、无账号、无云端、无遥测、无强制高频更新。
5. 后续可做真正有差异的“渲染后的 Markdown 前后版本对照”，但不应让它拖大首个 MVP。

### 最小功能边界

**必须有：**

- 打开任意本地目录；项目树、文件搜索、只读默认模式；尊重 **.git**，明确忽略规则。
- 普通文本/源码查看；Markdown 渲染视图与源码视图切换；支持 GFM 基础、表格、代码块、本地图片、相对链接。
- Git status、工作区/暂存区 diff；文件和 hunk 的 stage/unstage；commit；branch 查看/创建/切换；简洁 log 与文件历史。
- fetch/pull/push 只覆盖常规路径，凭据交给系统 Git；冲突或高级操作明确交给外部 Git 工具。
- 与 SourceGit/GitUp 和外部编辑器一键互跳，作为安全逃生口。

**首版明确不做：**

- AI 生成、agent、聊天、云同步、账号体系、团队协作服务。
- LSP、调试器、构建任务、终端全家桶、插件市场、主题商店。
- 完整 WYSIWYG Markdown 编辑器或另一套笔记数据库。
- interactive rebase、复杂提交图编辑、submodule/worktree 全套管理、内置 merge 冲突解决器。
- 自动高频更新和强制升级；采用可检查、可跳过的稳定版本更新。

### 自研的决策门槛

只有在以下两项都成立时才启动 MVP：

1. Geany + SourceGit、Kate 单用、TextMate + SourceGit 的真实试用都因**同一个核心交互问题**失败，而非仅仅外观偏好。
2. 能把首版限定在上述功能，并接受 Git 正确性、Markdown 安全渲染、文件监听和 macOS 签名分发都是长期维护成本。

否则，把精力用于配置和少量上游贡献，比维护一个新客户端更合理。

## 十、不确定性与下一步验收清单

1. **未做本机运行测试。**本报告没有给出任何候选的实际启动时间、内存、滚动帧率或能耗排名。
2. **Kate macOS 包待验。**官方预览明确依赖 KPart；当前资料不能证明所有 macOS 分发都随附可用 Markdown KPart。
3. **Geany 插件待验。**官方 macOS DMG 包含 Geany-Plugins，但 Markdown 预览的启用、WebKitGTK 运行和长文档表现仍需实测。
4. **TextMate 版本风险。**正式版、主仓库活动和 bundle 的旧开发环境都需要当前系统兼容测试；1.x 手册细节不能当成 2.x 保证。
5. **CodeEdit 以已发布版为准。**主仓库活跃不等于 0.3.6 已含所有能力；Markdown issue/PR 只能证明需求和工作方向。
6. **“未见证据”不是源码级不存在证明。**尤其是专业 Git GUI 的文件显示能力，结论限于官方公开功能资料；若后续版本增加文档功能，应重查 release。
7. **JetBrains Git Client 当前状态不明。**能确认 closed preview，不能确认公开发布、持续维护或终止。
8. **SourceGit 安装与 AI 设置需检查。**官方 release 未签名；可选 AI 功能应确认未配置时不会联网或调用外部服务。
9. **负向 Git 结论要防止误读。**VNote/QOwnNotes 的 commit/history 是限定笔记同步或版本记录；GeanyVC 是小型子集；CodeEdit diff 和选择性暂存仍需验收。

---

**最终判断：没有“完全匹配”的单一工具。** 今天最合理的动作是先试 **Geany + SourceGit**，同时用 **Kate** 检验能否一体化；若强烈偏好 macOS 原生，再试 **TextMate + SourceGit**。只有这些方案在同一核心交互上持续失败，才启动一个无 AI、无 IDE 野心、文档优先且 Git 边界清晰的自研 MVP。
