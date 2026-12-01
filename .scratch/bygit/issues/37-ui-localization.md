# 37: 界面文案双语全覆盖

**What to build:** 兑现 spec：简体中文与英文跟随系统；消除硬编码英文界面文案。

**Blocked by:** 无

**Status:** completed

背景：`internal/app/controller.go:743-781` 的 `messagesFor` 只本地化约 18 条；`internal/desktop/source_control.go` 69 条、`shell.go` 21 条、`remotes.go` 19 条、`merge_editor.go` 15 条英文硬编码，zh-Hans 基本只是装饰。

- [x] 所有用户可见文案（菜单、按钮、对话框、通知、错误摘要、命令面板、面板标题、空状态、偏好页）都经统一消息目录，提供 zh-Hans 与 en 两份
- [x] 语言跟随系统设置；切换系统语言后重启应用生效，不要求运行中热切换
- [x] 不在 UI 层直接出现裸英文字面量；Git 原始输出、路径、分支名、提交信息保持原样
- [x] 目录键有测试：两种语言键集合一致、无空值、无未使用键；UI 冒烟测试断言 zh 环境下关键面板与危险操作对话框为中文
- [x] 菜单与快捷键文案同步本地化；命令面板条目名称也本地化
- [x] 不引入第三方 i18n 依赖，不做运行时语言切换、复数规则或 RTL
- [x] 记录未覆盖项（如 Git 诊断原文）与理由

## Comments

- 统一目录：`internal/app/messages.go` 定义 546 个 `MessageKey` 常量，`englishMessages` 与 `simplifiedChineseMessages` 各有 546 项；`Text(language, key)`、`MessagesFor(language)`、`Controller.text/textLocked` 是唯一取文案入口。缺键回退为键名，未知语言回退英文（`Text` 的既有可理解回退）。语言由 `languageForLocale` 解析系统 locale：`zh`、`zh-hans-*`、`zh-cn`、`zh-sg` 使用简体中文，其余英文；应用启动时读取，未提供语言选择器或热切换 UI。
- 死锁修复：`37226a2` 将 locale 改为 `atomic.Pointer[string]`，`localeValue()/language()` 不取 controller 锁，因此 `text()` 可安全用于已持锁路径；全量 race 测试覆盖。
- 目录测试（`internal/app/messages_test.go`）：
  - `TestMessageCatalogueHasMatchingNonEmptyKeys`：两语言键集合完全一致，每种语言的每个值非空。
  - `TestMessageCatalogueHasNoUnusedKeys`：扫描 `internal/app`、`internal/desktop` 非测试源码中的键引用，无未使用键。
  - `TestRepresentativeSimplifiedChineseUISurfacesAreCJK`：通知（`KeyFetchedAllRemotes`）、危险操作影响说明（`KeyDeleteLocalTagImpact`）、菜单标签（`KeyFile`）、命令面板名称（`KeyCheckForUpdates`）的 zh 值非空、非键名回退、与英文不同且包含 CJK 字符。
- zh-Hans 桌面冒烟（`desktopTestSystem{locale: "zh-Hans-CN"}`）：
  - `TestSimplifiedChineseGitWorkspaceSmoke`（`internal/desktop/shell_test.go`）：真实临时 Git 仓库，经 shell 打开 Source Control，断言侧栏/面板标题“源代码管理”、空状态“没有更改”，滚轮定位后点击“全部暂存”“提交消息”“提交”，用中文提交信息产生真实提交；切到 feature 分支后点击“删除 feature”，捕获未合并确认，断言标题“强制删除未合并的分支？”、消息“强制删除 feature？”、按钮“取消/强制删除”、默认与取消按钮均为取消、强制删除为破坏性按钮；命令面板输入“检查更新”后出现“检查更新…”，菜单为“文件”→“新建窗口/检查更新…”，且“新建窗口”保留 `Cmd+N`。
  - `TestChineseSmokeKeyPanelsAndDestructiveConfirmation`：关键侧栏面板、空状态、Source Control 区块及 branch-delete 确认文案为中文。
  - `TestChineseProjectChromeUsesControllerMessages`、`TestLocalizedPreferencesAndCommandPaletteShareController`：项目 chrome、偏好页和命令面板随 controller 语言为中文。
  - 菜单测试 `TestWindowMenuItemsLocalizeAndFollowPlatform`、`TestWindowMenuItemsExposeCheckForUpdates` 覆盖中英文菜单标签、平台位置与“检查更新…”命令。
- 扫尾：`internal/desktop` 的 Source Control、History/Compare/Blame、Merge Editor、Review、Remotes、Worktrees、Tags、Stash、Search、Preferences、命令面板、欢迎页、对话框和通知都已改为目录键；本轮补齐 submodule 状态（干净/已修改/冲突/未初始化/缺失/损坏）与 3 条桌面诊断摘要。剩余字面量仅为数据或诊断（见下）。
- 依赖与范围：未引入第三方 i18n；仅使用 `fmt`、`strings`、`unicode`（测试）等标准库；无复数规则、RTL、语言选择器或运行时热切换实现。
- 验证：`go test -race -count=1 -timeout 1500s ./...` 通过（`internal/app` 122.793s、`internal/desktop` 55.998s、`internal/hygiene` 1.604s、`internal/release` 25.513s；cmd 包无测试）；`go vet ./...` 无发现。既有 remotes 冒烟测试在 headless 下偶发“按下后控件被布局移动、释放落空”，提交 `90d773f` 仅在测试侧重试一次已稳定落点的点击，未改产品行为；定向 `-race -count=40` 通过。

### Uncovered（未覆盖项）

- Git 原始输出、stderr/stdout、diff 文本、路径、分支/ref 名、提交信息、远程 URL 保持原样：这是诊断与数据，翻译会破坏可搜索性和与命令行的对应关系；ticket 明确要求保留。
- `internal/app` 约 485 条 `fmt.Errorf` 与 38 条 `errors.New` 的错误 detail 仍为英文（例如“branch name is required”“save or discard unsaved changes before switching”）。其中操作结果通知的 **summary** 已走本地化目录，detail 按诊断原文保留；部分校验错误会直接显示在桌面错误条中，因此中文界面在这些场景仍会看到英文 detail。未逐条翻译的理由：这些字符串同时用于错误分类、日志和测试断言，逐条复制到目录会扩大维护面并与 Git 自身诊断重复；本次只保证固定 UI 文案和错误摘要经目录。
- 内部开发者守卫不面向用户：`internal/desktop/windows.go:68/77/88` 的 window manager/constructor 错误、`internal/desktop/history_operations.go:30/49/68` 的 unsupported operation kind 守卫，保持英文。
- 文档媒体类型标签（如“PNG image”“PDF document”）作为数据类型标签保留英文，已在数据层文档化；不随界面语言变化。
- 品牌名“bygit”、示例占位符“origin”/“v1.0.0”/路径占位符“/path/to/project”保持原样。
- 未做人工原生窗口/Windows 实机验证；语言切换通过重启生效，未实现或验证运行中热切换。桌面行为由 headless 测试覆盖。
