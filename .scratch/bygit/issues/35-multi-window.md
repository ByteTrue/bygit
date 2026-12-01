# 35: 多窗口与新建窗口

**What to build:** 兑现 spec 第 2 条：同时打开多个窗口，各自处理不同 Project。

**Blocked by:** 无

**Status:** completed

背景：`cmd/bygit/main.go` 的 File 菜单只有 Open Project / Save / Preferences / Quit；`openWindow` 已能创建独立 Controller + shell（submodule 的 Open as Project 走此路径），但没有用户入口，且 `refreshShells`/`installMenus` 只增不减。

- [x] File 菜单新增 New Window（CmdOrCtrl+N）与 Open Project in New Window…（CmdOrCtrl+Shift+O），中英菜单文案随语言（`internal/desktop/windows.go:251-299`；文案来自 `app.Messages`，新增字段与中英文值见 `internal/app/controller.go:757-758,772,781`；`TestWindowMenuItemsLocalizeAndFollowPlatform` `internal/desktop/windows_test.go:139` 验证中英文标签、快捷键与平台菜单位置，`TestMenuMessagesAreLocalized` `internal/app/controller_test.go:1120` 验证语言刷新）
- [x] 新窗口拥有独立 Controller、独立 Project、独立标签/侧栏/窗口状态；不引入 multi-root，单窗口仍只有一个根目录（`Windows.Open` `internal/desktop/windows.go:66-106` 每个窗口创建自己的 `app.Controller` 与 `shell`；`TestTwoWindowsKeepProjectsAndDocumentsIndependent` `internal/desktop/windows_test.go:267` 用两个真实临时目录与系统 Git 验证控制器、根目录、活动文档、dirty 标记互不影响；每窗口菜单绑定自己的 shell）
- [x] Open Project in New Window 允许在未打开任何项目时直接选择目录；取消选择不留空壳窗口（`openInNewWindow` `internal/desktop/windows.go:212-229` 先 `pickProject`，只有选到路径后才 `Windows.Open`；`TestOpenProjectInNewWindowMenuFromEmptyWindow` `internal/desktop/windows_test.go:394` 从空窗口点击真实 File 菜单项建窗，再取消选择确认窗口数不变；`TestOpenProjectInNewWindowCancelCreatesNothing` `internal/desktop/windows_test.go:361` 覆盖取消与 picker 报错）
- [x] 关闭窗口后从 shell 注册表移除，菜单重建不再引用已关闭 shell；退出行为仍能关闭全部窗口（`shell.onClosed` 调 `Windows.remove` `internal/desktop/windows.go:96`；`remove` 按 entry 身份摘除并 `shell.detach()` `internal/desktop/windows.go:122-141`；`RefreshAll`/`InstallMenus` 先剔除 `host.IsDestroyed()` 的 entry `internal/desktop/windows.go:154-176`；`TestTwoWindowsKeepProjectsAndDocumentsIndependent` 关闭第一个后断言注册数为 1、已关闭 host 的菜单计数不再增加、第二个窗口继续打开文件；`TestManagerPrunesDestroyedWindowsAndReportsOpenErrors` `internal/desktop/windows_test.go:460` 覆盖未触发 OnClosed 的销毁 host；退出沿用既有 `mygo.App.Quit`/RoleQuit，未改动）
- [x] 每个窗口的 Window 菜单可聚焦自身；macOS 与 Windows 菜单结构遵循平台习惯（每个窗口模板都包含 `mygo.RoleWindowMenu` `internal/desktop/windows.go:298`；macOS 使用应用菜单放 Preferences/Quit、File 用 RoleClose，其他平台 File 放 Preferences/Quit 且不出现 macOS-only role `internal/desktop/windows.go:259-287`；`TestWindowMenuItemsLocalizeAndFollowPlatform` 断言两种平台结构）
- [x] headless 测试覆盖：创建第二窗口、两个窗口各自打开不同项目且状态隔离、关闭其中一个后另一个仍可操作（上述两个测试；另 `TestNewWindowMenuActionOpensWindow` `internal/desktop/windows_test.go:434` 从 File 菜单点击 New Window 建出空项目窗口。命令：`go test ./... -count=1` 通过，app 140.268s、desktop 54.365s、hygiene 0.543s、release 24.072s；`go test -race ./internal/desktop -run 'Test(TwoWindows|OpenProjectInNewWindow|NewWindowMenu|ManagerPrunes|WindowMenu)' -count=1` 通过 1.755s）
- [ ] 真实窗口行为（菜单、快捷键、窗口关闭）由人工冒烟验证，并在票据中写明未自动验证的范围（**未验证**：本执行环境无原生窗口/IME，未做人工冒烟；未验证 Windows 菜单与快捷键、真实网络及多显示器/窗口状态恢复。headless 测试只使用内存 fake host，未驱动原生 mygo 窗口）

## Comments

- 实现方式：新增 `internal/desktop/windows.go` 管理窗口注册表与每窗口菜单；`shell` 增加 host 抽象与 `detach`，关闭时停止 controller 更新 goroutine 并解除对已销毁窗口的引用；`cmd/bygit/main.go` 改为通过 `desktop.NewWindows` 创建首个窗口及后续窗口。
- 所有 headless 测试使用真实临时目录与真实系统 Git，没有 mock Git；`gofmt -l cmd/bygit internal/app internal/desktop` 无输出，`go vet ./...` 通过。
- 唯一未完成项是原生窗口人工冒烟；合并后建议在 macOS/Windows 各验证 Cmd+N、CmdOrCtrl+Shift+O、关闭窗口/退出与菜单切换。
