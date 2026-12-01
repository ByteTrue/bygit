# 06: 安全 Markdown Preview

**What to build:** 交付与 Text Editor 同源的可编辑 Markdown 预览，支持阅读常见项目文档，同时保证浏览不可信 Project 时不执行代码或主动加载远程内容。

**Blocked by:** 01: 打开 Project 并编辑保存文本

**Status:** completed

- [x] Markdown 默认可编辑源码，可切换渲染和并排预览
- [x] CommonMark/GFM 标题、列表、任务、表格、代码块和本地图片正确显示
- [x] 脚本、表单和项目代码不会执行，原始 HTML 按安全规则处理
- [x] 远程图片和其他主动内容不会被加载
- [x] 图片与本地链接限制在允许的 Project 根内，路径逃逸必须提示
- [x] 外部链接仅由用户显式打开并交给系统浏览器
- [x] 安全测试包含 beacon、绝对路径、父目录跳转和危险链接

## Comments

- 合并验证：`go test -race -count=1 ./...` 与 `go vet ./...` 均通过；零网络请求、绝对路径、父目录跳转及符号链接逃逸测试通过。未进行交互式 GUI、手动浏览器或 Windows 运行时验证。
