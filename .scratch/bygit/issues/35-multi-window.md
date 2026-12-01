# 35: 多窗口与新建窗口

**What to build:** 兑现 spec 第 2 条：同时打开多个窗口，各自处理不同 Project。

**Blocked by:** 无

**Status:** ready-for-agent

背景：`cmd/bygit/main.go` 的 File 菜单只有 Open Project / Save / Preferences / Quit；`openWindow` 已能创建独立 Controller + shell（submodule 的 Open as Project 走此路径），但没有用户入口，且 `refreshShells`/`installMenus` 只增不减。

- [ ] File 菜单新增 New Window（CmdOrCtrl+N）与 Open Project in New Window…（CmdOrCtrl+Shift+O），中英菜单文案随语言
- [ ] 新窗口拥有独立 Controller、独立 Project、独立标签/侧栏/窗口状态；不引入 multi-root，单窗口仍只有一个根目录
- [ ] Open Project in New Window 允许在未打开任何项目时直接选择目录；取消选择不留空壳窗口
- [ ] 关闭窗口后从 shell 注册表移除，菜单重建不再引用已关闭 shell；退出行为仍能关闭全部窗口
- [ ] 每个窗口的 Window 菜单可聚焦自身；macOS 与 Windows 菜单结构遵循平台习惯
- [ ] headless 测试覆盖：创建第二窗口、两个窗口各自打开不同项目且状态隔离、关闭其中一个后另一个仍可操作
- [ ] 真实窗口行为（菜单、快捷键、窗口关闭）由人工冒烟验证，并在票据中写明未自动验证的范围
