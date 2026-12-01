# bygit

bygit 是一个本地项目文本编辑与 Git 变更管理工具，强调直接、轻量和安静。

## Language

**Project**:
作为整体打开的一个本地目录；可以是 Git 仓库，也可以只是普通文件夹。
_Avoid_: IDE workspace、solution；仅在明确指 Git 元数据时使用 repository

**Text Editor**:
查看和修改单个纯文本文件的编辑区域，始终可直接编辑，不存在单独的只读模式。
_Avoid_: IDE、只读查看器、read-only mode

**Explorer**:
展示当前 **Project** 完整目录与文件树的入口。
_Avoid_: Git changes view、文件管理器

**Source Control**:
查看和操作当前 **Project** 的 Git 状态、变更与历史的入口。
_Avoid_: Explorer、GitHub 协作视图

**External Change**:
由当前应用之外的进程对文件或 Git 状态造成的修改。
_Avoid_: local edit、未保存修改

**Markdown Preview**:
同一份 Markdown 文件的渲染视图，可与 **Text Editor** 并排显示；不是独立的文档或编辑模式。
_Avoid_: WYSIWYG、富文本副本

**Diff View**:
两个文本版本之间的并排或内联对照视图，可从中进入当前版本的 **Text Editor**。
_Avoid_: Git 状态列表、静态补丁文本
