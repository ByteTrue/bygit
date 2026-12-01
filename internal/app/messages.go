package app

// MessageKey identifies one user-visible string. Every key must have an
// English and a Simplified Chinese value in the catalogues below.
type MessageKey string

// Stable message keys. The constant name and the key value are identical so
// the catalogue test can detect unused entries by scanning call sites.
const (
	KeyPreferences                   MessageKey = "KeyPreferences"
	KeyCommands                      MessageKey = "KeyCommands"
	KeySearchCommands                MessageKey = "KeySearchCommands"
	KeyNoCommands                    MessageKey = "KeyNoCommands"
	KeyEditorTypography              MessageKey = "KeyEditorTypography"
	KeyEditorFontSize                MessageKey = "KeyEditorFontSize"
	KeyEditorLineHeight              MessageKey = "KeyEditorLineHeight"
	KeySave                          MessageKey = "KeySave"
	KeyCancel                        MessageKey = "KeyCancel"
	KeyClose                         MessageKey = "KeyClose"
	KeyInvalidPreferences            MessageKey = "KeyInvalidPreferences"
	KeyFile                          MessageKey = "KeyFile"
	KeyOpenProject                   MessageKey = "KeyOpenProject"
	KeyNewWindow                     MessageKey = "KeyNewWindow"
	KeyOpenProjectInNewWindow        MessageKey = "KeyOpenProjectInNewWindow"
	KeyWelcome                       MessageKey = "KeyWelcome"
	KeyExplorer                      MessageKey = "KeyExplorer"
	KeyNoFileSelected                MessageKey = "KeyNoFileSelected"
	KeySelectFile                    MessageKey = "KeySelectFile"
	KeyFileOpenHint                  MessageKey = "KeyFileOpenHint"
	KeyCheckForUpdates               MessageKey = "KeyCheckForUpdates"
	KeyCheckingForUpdates            MessageKey = "KeyCheckingForUpdates"
	KeyUpdateAvailable               MessageKey = "KeyUpdateAvailable"
	KeyUpdateUpToDate                MessageKey = "KeyUpdateUpToDate"
	KeyUpdateCheckFailed             MessageKey = "KeyUpdateCheckFailed"
	KeyUpdateFeedNotConfigured       MessageKey = "KeyUpdateFeedNotConfigured"
	KeyUpdateCheckCancelled          MessageKey = "KeyUpdateCheckCancelled"
	KeyOpenReleasePage               MessageKey = "KeyOpenReleasePage"
	KeyShowAllCommands               MessageKey = "KeyShowAllCommands"
	KeyQuit                          MessageKey = "KeyQuit"
	KeyDeleteBranchTitle             MessageKey = "KeyDeleteBranchTitle"
	KeyDeleteName                    MessageKey = "KeyDeleteName"
	KeyForceDeleteBranchTitle        MessageKey = "KeyForceDeleteBranchTitle"
	KeyForceDeleteName               MessageKey = "KeyForceDeleteName"
	KeyForceDelete                   MessageKey = "KeyForceDelete"
	KeyDeleteRemoteBranchTitle       MessageKey = "KeyDeleteRemoteBranchTitle"
	KeyDeleteRemoteBranchMessage     MessageKey = "KeyDeleteRemoteBranchMessage"
	KeyFinishMergeTitle              MessageKey = "KeyFinishMergeTitle"
	KeyFinishMergeMessage            MessageKey = "KeyFinishMergeMessage"
	KeyFinishMerge                   MessageKey = "KeyFinishMerge"
	KeyDeleteAllStashesTitle         MessageKey = "KeyDeleteAllStashesTitle"
	KeyDeleteAll                     MessageKey = "KeyDeleteAll"
	KeyForcePushLeaseTitle           MessageKey = "KeyForcePushLeaseTitle"
	KeyForcePushLeaseMessage         MessageKey = "KeyForcePushLeaseMessage"
	KeyForcePushLeaseDetail          MessageKey = "KeyForcePushLeaseDetail"
	KeyForcePushWithLease            MessageKey = "KeyForcePushWithLease"
	KeyConfiguredUpstream            MessageKey = "KeyConfiguredUpstream"
	KeyForcePushOverwriteTitle       MessageKey = "KeyForcePushOverwriteTitle"
	KeyForcePushMessage              MessageKey = "KeyForcePushMessage"
	KeyForcePush                     MessageKey = "KeyForcePush"
	KeyOpenLargeTextFile             MessageKey = "KeyOpenLargeTextFile"
	KeyOpenName                      MessageKey = "KeyOpenName"
	KeyOpen                          MessageKey = "KeyOpen"
	KeyRemoveWorktreeTitle           MessageKey = "KeyRemoveWorktreeTitle"
	KeyRemoveWorktreeMessage         MessageKey = "KeyRemoveWorktreeMessage"
	KeyRemove                        MessageKey = "KeyRemove"
	KeyForceRemoveWorktreeTitle      MessageKey = "KeyForceRemoveWorktreeTitle"
	KeyForceRemoveWorktreeMessage    MessageKey = "KeyForceRemoveWorktreeMessage"
	KeyContinue                      MessageKey = "KeyContinue"
	KeyConfirmForceRemoval           MessageKey = "KeyConfirmForceRemoval"
	KeyPermanentlyDiscardUncommitted MessageKey = "KeyPermanentlyDiscardUncommitted"
	KeyCannotBeUndoneBranchKept      MessageKey = "KeyCannotBeUndoneBranchKept"
	KeyForceRemove                   MessageKey = "KeyForceRemove"
	KeyMigrateWorktreeChangesTitle   MessageKey = "KeyMigrateWorktreeChangesTitle"
	KeyMigrateWorktreeChangesMessage MessageKey = "KeyMigrateWorktreeChangesMessage"
	KeyMigrateChanges                MessageKey = "KeyMigrateChanges"
	KeyUndoMergeCommitTitle          MessageKey = "KeyUndoMergeCommitTitle"
	KeyUndoMergeCommitMessage        MessageKey = "KeyUndoMergeCommitMessage"
	KeyUndoMergeCommit               MessageKey = "KeyUndoMergeCommit"
	KeyChangeRemoteConfiguration     MessageKey = "KeyChangeRemoteConfiguration"
	KeyRemoveRemoteTitle             MessageKey = "KeyRemoveRemoteTitle"
	KeyApply                         MessageKey = "KeyApply"
	KeyDeleteLocalTagTitle           MessageKey = "KeyDeleteLocalTagTitle"
	KeyDeleteRemoteTagTitle          MessageKey = "KeyDeleteRemoteTagTitle"
	KeyDeleteFrom                    MessageKey = "KeyDeleteFrom"
	KeyPushAllTagsTitle              MessageKey = "KeyPushAllTagsTitle"
	KeyPushTags                      MessageKey = "KeyPushTags"
	KeyPushAllTags                   MessageKey = "KeyPushAllTags"
	KeyRebaseBranchTitle             MessageKey = "KeyRebaseBranchTitle"
	KeyRebaseOntoQuestion            MessageKey = "KeyRebaseOntoQuestion"
	KeyRebase                        MessageKey = "KeyRebase"
	KeyDeleteStashTitle              MessageKey = "KeyDeleteStashTitle"
	KeyDeleteItemTitle               MessageKey = "KeyDeleteItemTitle"
	KeyDeleteItemDetail              MessageKey = "KeyDeleteItemDetail"
	KeyOpenProjectDialogTitle        MessageKey = "KeyOpenProjectDialogTitle"
	KeyDelete                        MessageKey = "KeyDelete"
	KeyRefresh                       MessageKey = "KeyRefresh"
	KeyDiagnostics                   MessageKey = "KeyDiagnostics"
	KeySearch                        MessageKey = "KeySearch"
	KeySourceControl                 MessageKey = "KeySourceControl"
	KeyFiles                         MessageKey = "KeyFiles"
	KeyQuickOpen                     MessageKey = "KeyQuickOpen"
	KeyQuickOpenPlaceholder          MessageKey = "KeyQuickOpenPlaceholder"
	KeyFileOperationPath             MessageKey = "KeyFileOperationPath"
	KeyPathOrNewName                 MessageKey = "KeyPathOrNewName"
	KeyRename                        MessageKey = "KeyRename"
	KeyMove                          MessageKey = "KeyMove"
	KeyCopyPath                      MessageKey = "KeyCopyPath"
	KeyReveal                        MessageKey = "KeyReveal"
	KeyNewFile                       MessageKey = "KeyNewFile"
	KeyNewFolder                     MessageKey = "KeyNewFolder"
	KeyProjectFolder                 MessageKey = "KeyProjectFolder"
	KeyProjectPathPlaceholder        MessageKey = "KeyProjectPathPlaceholder"
	KeyInitializeGit                 MessageKey = "KeyInitializeGit"
	KeyCloneRepository               MessageKey = "KeyCloneRepository"
	KeyCloneSource                   MessageKey = "KeyCloneSource"
	KeyRepositoryURLOrLocalPath      MessageKey = "KeyRepositoryURLOrLocalPath"
	KeyCloneDestination              MessageKey = "KeyCloneDestination"
	KeyNewProjectPathPlaceholder     MessageKey = "KeyNewProjectPathPlaceholder"
	KeyIncludeSubmodules             MessageKey = "KeyIncludeSubmodules"
	KeyCloneAndOpen                  MessageKey = "KeyCloneAndOpen"
	KeyCloseTab                      MessageKey = "KeyCloseTab"
	KeySaveAll                       MessageKey = "KeySaveAll"
	KeyUnsavedWarning                MessageKey = "KeyUnsavedWarning"
	KeyUnsavedChanges                MessageKey = "KeyUnsavedChanges"
	KeyDontSave                      MessageKey = "KeyDontSave"
	KeyRecoveryAvailable             MessageKey = "KeyRecoveryAvailable"
	KeyRecoveryDescription           MessageKey = "KeyRecoveryDescription"
	KeyOriginalOnDisk                MessageKey = "KeyOriginalOnDisk"
	KeyRecoveredChanges              MessageKey = "KeyRecoveredChanges"
	KeyRestoreToEditor               MessageKey = "KeyRestoreToEditor"
	KeyDiscardRecovery               MessageKey = "KeyDiscardRecovery"
	KeyInlineBlame                   MessageKey = "KeyInlineBlame"
	KeyHideBlame                     MessageKey = "KeyHideBlame"
	KeyFileNotText                   MessageKey = "KeyFileNotText"
	KeyOpenWithDefaultApp            MessageKey = "KeyOpenWithDefaultApp"
)

var englishMessages = map[MessageKey]string{
	KeyPreferences:                   "Preferences",
	KeyCommands:                      "Commands",
	KeySearchCommands:                "Search commands",
	KeyNoCommands:                    "No matching commands",
	KeyEditorTypography:              "Editor typography",
	KeyEditorFontSize:                "Editor font size",
	KeyEditorLineHeight:              "Editor line height",
	KeySave:                          "Save",
	KeyCancel:                        "Cancel",
	KeyClose:                         "Close",
	KeyInvalidPreferences:            "Font size must be 10–32 points; line height must be 1.2–2.0.",
	KeyFile:                          "File",
	KeyOpenProject:                   "Open Project…",
	KeyNewWindow:                     "New Window",
	KeyOpenProjectInNewWindow:        "Open Project in New Window…",
	KeyWelcome:                       "Open a folder to browse and edit its files.",
	KeyExplorer:                      "Explorer",
	KeyNoFileSelected:                "No file selected",
	KeySelectFile:                    "Select a text file in Explorer",
	KeyFileOpenHint:                  "The file will open here for editing.",
	KeyCheckForUpdates:               "Check for Updates…",
	KeyCheckingForUpdates:            "Checking for updates…",
	KeyUpdateAvailable:               "ByGit %s is available (current %s).",
	KeyUpdateUpToDate:                "ByGit %s is up to date.",
	KeyUpdateCheckFailed:             "Update check failed: %s",
	KeyUpdateFeedNotConfigured:       "No update feed is configured.",
	KeyUpdateCheckCancelled:          "Update check cancelled.",
	KeyOpenReleasePage:               "Open Release Page",
	KeyShowAllCommands:               "Show All Commands",
	KeyQuit:                          "Quit",
	KeyDeleteBranchTitle:             "Delete branch?",
	KeyDeleteName:                    "Delete %s?",
	KeyForceDeleteBranchTitle:        "Force delete unmerged branch?",
	KeyForceDeleteName:               "Force delete %s?",
	KeyForceDelete:                   "Force Delete",
	KeyDeleteRemoteBranchTitle:       "Delete remote branch?",
	KeyDeleteRemoteBranchMessage:     "Delete %s/%s from %s?",
	KeyFinishMergeTitle:              "Finish merge?",
	KeyFinishMergeMessage:            "Commit the resolved merge?",
	KeyFinishMerge:                   "Finish Merge",
	KeyDeleteAllStashesTitle:         "Delete all stashes?",
	KeyDeleteAll:                     "Delete All",
	KeyForcePushLeaseTitle:           "Force push with lease?",
	KeyForcePushLeaseMessage:         "Force push %s to %s with lease?",
	KeyForcePushLeaseDetail:          "This can replace remote commits. The lease rejects the push if the remote changed since your last fetch.",
	KeyForcePushWithLease:            "Force Push with Lease",
	KeyConfiguredUpstream:            "the configured upstream",
	KeyForcePushOverwriteTitle:       "Force push and overwrite remote history?",
	KeyForcePushMessage:              "Force push %s to %s?",
	KeyForcePush:                     "Force Push",
	KeyOpenLargeTextFile:             "Open large text file?",
	KeyOpenName:                      "Open %s?",
	KeyOpen:                          "Open",
	KeyRemoveWorktreeTitle:           "Remove worktree?",
	KeyRemoveWorktreeMessage:         "Remove this worktree?",
	KeyRemove:                        "Remove",
	KeyForceRemoveWorktreeTitle:      "Force remove worktree?",
	KeyForceRemoveWorktreeMessage:    "Discard the worktree and its uncommitted changes?",
	KeyContinue:                      "Continue",
	KeyConfirmForceRemoval:           "Confirm force removal",
	KeyPermanentlyDiscardUncommitted: "Permanently discard uncommitted changes in %s?",
	KeyCannotBeUndoneBranchKept:      "This cannot be undone. The branch and its commits are kept.\n\n%s",
	KeyForceRemove:                   "Force Remove",
	KeyMigrateWorktreeChangesTitle:   "Migrate worktree changes?",
	KeyMigrateWorktreeChangesMessage: "Move uncommitted changes to %s?",
	KeyMigrateChanges:                "Migrate Changes",
	KeyUndoMergeCommitTitle:          "Undo merge commit?",
	KeyUndoMergeCommitMessage:        "Remove the merge result from the branch?",
	KeyUndoMergeCommit:               "Undo Merge Commit",
	KeyChangeRemoteConfiguration:     "Change remote configuration?",
	KeyRemoveRemoteTitle:             "Remove remote?",
	KeyApply:                         "Apply",
	KeyDeleteLocalTagTitle:           "Delete local tag?",
	KeyDeleteRemoteTagTitle:          "Delete remote tag?",
	KeyDeleteFrom:                    "Delete %s from %s?",
	KeyPushAllTagsTitle:              "Push all tags?",
	KeyPushTags:                      "Push %d tag(s) to %s?",
	KeyPushAllTags:                   "Push All Tags",
	KeyRebaseBranchTitle:             "Rebase branch?",
	KeyRebaseOntoQuestion:            "Rebase onto %s?",
	KeyRebase:                        "Rebase",
	KeyDeleteStashTitle:              "Delete stash?",
	KeyDeleteItemTitle:               "Delete item?",
	KeyDeleteItemDetail:              "This cannot be undone.",
	KeyOpenProjectDialogTitle:        "Open Project",
	KeyDelete:                        "Delete",
	KeyRefresh:                       "Refresh",
	KeyDiagnostics:                   "Diagnostics",
	KeySearch:                        "Search",
	KeySourceControl:                 "Source Control",
	KeyFiles:                         "Files",
	KeyQuickOpen:                     "Quick open",
	KeyQuickOpenPlaceholder:          "Search by Project-relative path",
	KeyFileOperationPath:             "File operation path",
	KeyPathOrNewName:                 "Path or new name",
	KeyRename:                        "Rename",
	KeyMove:                          "Move",
	KeyCopyPath:                      "Copy Path",
	KeyReveal:                        "Reveal",
	KeyNewFile:                       "New File",
	KeyNewFolder:                     "New Folder",
	KeyProjectFolder:                 "Project folder",
	KeyProjectPathPlaceholder:        "/path/to/project",
	KeyInitializeGit:                 "Initialize Git",
	KeyCloneRepository:               "Clone a repository",
	KeyCloneSource:                   "Clone source",
	KeyRepositoryURLOrLocalPath:      "Repository URL or local path",
	KeyCloneDestination:              "Clone destination",
	KeyNewProjectPathPlaceholder:     "/path/to/new-project",
	KeyIncludeSubmodules:             "Include submodules",
	KeyCloneAndOpen:                  "Clone and Open",
	KeyCloseTab:                      "Close Tab",
	KeySaveAll:                       "Save All",
	KeyUnsavedWarning:                "Your changes will be lost if you don't save them.",
	KeyUnsavedChanges:                "Unsaved Changes",
	KeyDontSave:                      "Don't Save",
	KeyRecoveryAvailable:             "Recovery Available",
	KeyRecoveryDescription:           "Compare the recovered changes with the original on disk. Nothing is written until you Save.",
	KeyOriginalOnDisk:                "Original on Disk",
	KeyRecoveredChanges:              "Recovered Changes",
	KeyRestoreToEditor:               "Restore to Editor",
	KeyDiscardRecovery:               "Discard Recovery",
	KeyInlineBlame:                   "Inline Blame",
	KeyHideBlame:                     "Hide Blame",
	KeyFileNotText:                   "This file is not text, so it is not loaded into the editor.",
	KeyOpenWithDefaultApp:            "Open with Default App",
}

var simplifiedChineseMessages = map[MessageKey]string{
	KeyPreferences:                   "偏好设置",
	KeyCommands:                      "命令",
	KeySearchCommands:                "搜索命令",
	KeyNoCommands:                    "没有匹配的命令",
	KeyEditorTypography:              "编辑器排版",
	KeyEditorFontSize:                "编辑器字体大小",
	KeyEditorLineHeight:              "编辑器行高",
	KeySave:                          "存储",
	KeyCancel:                        "取消",
	KeyClose:                         "关闭",
	KeyInvalidPreferences:            "字体大小须为 10–32 点，行高须为 1.2–2.0。",
	KeyFile:                          "文件",
	KeyOpenProject:                   "打开项目…",
	KeyNewWindow:                     "新建窗口",
	KeyOpenProjectInNewWindow:        "在新窗口中打开项目…",
	KeyWelcome:                       "打开文件夹以浏览和编辑文件。",
	KeyExplorer:                      "资源管理器",
	KeyNoFileSelected:                "未选择文件",
	KeySelectFile:                    "在资源管理器中选择文本文件",
	KeyFileOpenHint:                  "文件将在这里打开以供编辑。",
	KeyCheckForUpdates:               "检查更新…",
	KeyCheckingForUpdates:            "正在检查更新…",
	KeyUpdateAvailable:               "发现新版本 %s（当前 %s）。",
	KeyUpdateUpToDate:                "已是最新版本（ByGit %s）。",
	KeyUpdateCheckFailed:             "检查更新失败：%s",
	KeyUpdateFeedNotConfigured:       "未配置更新源",
	KeyUpdateCheckCancelled:          "已取消检查更新。",
	KeyOpenReleasePage:               "打开发布页",
	KeyShowAllCommands:               "显示所有命令",
	KeyQuit:                          "退出",
	KeyDeleteBranchTitle:             "删除分支？",
	KeyDeleteName:                    "删除 %s？",
	KeyForceDeleteBranchTitle:        "强制删除未合并的分支？",
	KeyForceDeleteName:               "强制删除 %s？",
	KeyForceDelete:                   "强制删除",
	KeyDeleteRemoteBranchTitle:       "删除远程分支？",
	KeyDeleteRemoteBranchMessage:     "从 %[3]s 删除 %[1]s/%[2]s？",
	KeyFinishMergeTitle:              "完成合并？",
	KeyFinishMergeMessage:            "提交已解决的合并？",
	KeyFinishMerge:                   "完成合并",
	KeyDeleteAllStashesTitle:         "删除所有贮藏？",
	KeyDeleteAll:                     "全部删除",
	KeyForcePushLeaseTitle:           "使用租约强制推送？",
	KeyForcePushLeaseMessage:         "使用租约强制推送 %s 到 %s？",
	KeyForcePushLeaseDetail:          "这可能替换远程提交。如果自上次获取以来远程已更改，租约会拒绝此次推送。",
	KeyForcePushWithLease:            "使用租约强制推送",
	KeyConfiguredUpstream:            "已配置的上游",
	KeyForcePushOverwriteTitle:       "强制推送并覆盖远程历史？",
	KeyForcePushMessage:              "强制推送 %s 到 %s？",
	KeyForcePush:                     "强制推送",
	KeyOpenLargeTextFile:             "打开大型文本文件？",
	KeyOpenName:                      "打开 %s？",
	KeyOpen:                          "打开",
	KeyRemoveWorktreeTitle:           "移除工作树？",
	KeyRemoveWorktreeMessage:         "移除此工作树？",
	KeyRemove:                        "移除",
	KeyForceRemoveWorktreeTitle:      "强制移除工作树？",
	KeyForceRemoveWorktreeMessage:    "丢弃此工作树及其未提交的更改？",
	KeyContinue:                      "继续",
	KeyConfirmForceRemoval:           "确认强制移除",
	KeyPermanentlyDiscardUncommitted: "永久丢弃 %s 中未提交的更改？",
	KeyCannotBeUndoneBranchKept:      "此操作无法撤销。分支及其提交将保留。\n\n%s",
	KeyForceRemove:                   "强制移除",
	KeyMigrateWorktreeChangesTitle:   "迁移工作树更改？",
	KeyMigrateWorktreeChangesMessage: "将未提交的更改移动到 %s？",
	KeyMigrateChanges:                "迁移更改",
	KeyUndoMergeCommitTitle:          "撤销合并提交？",
	KeyUndoMergeCommitMessage:        "从分支中移除合并结果？",
	KeyUndoMergeCommit:               "撤销合并提交",
	KeyChangeRemoteConfiguration:     "更改远程配置？",
	KeyRemoveRemoteTitle:             "移除远程？",
	KeyApply:                         "应用",
	KeyDeleteLocalTagTitle:           "删除本地标签？",
	KeyDeleteRemoteTagTitle:          "删除远程标签？",
	KeyDeleteFrom:                    "从 %[2]s 删除 %[1]s？",
	KeyPushAllTagsTitle:              "推送所有标签？",
	KeyPushTags:                      "将 %d 个标签推送到 %s？",
	KeyPushAllTags:                   "推送所有标签",
	KeyRebaseBranchTitle:             "变基分支？",
	KeyRebaseOntoQuestion:            "变基到 %s？",
	KeyRebase:                        "变基",
	KeyDeleteStashTitle:              "删除贮藏？",
	KeyDeleteItemTitle:               "删除项目？",
	KeyDeleteItemDetail:              "此操作无法撤销。",
	KeyOpenProjectDialogTitle:        "打开项目",
	KeyDelete:                        "删除",
	KeyRefresh:                       "刷新",
	KeyDiagnostics:                   "诊断",
	KeySearch:                        "搜索",
	KeySourceControl:                 "源代码管理",
	KeyFiles:                         "文件",
	KeyQuickOpen:                     "快速打开",
	KeyQuickOpenPlaceholder:          "按项目相对路径搜索",
	KeyFileOperationPath:             "文件操作路径",
	KeyPathOrNewName:                 "路径或新名称",
	KeyRename:                        "重命名",
	KeyMove:                          "移动",
	KeyCopyPath:                      "复制路径",
	KeyReveal:                        "显示",
	KeyNewFile:                       "新建文件",
	KeyNewFolder:                     "新建文件夹",
	KeyProjectFolder:                 "项目文件夹",
	KeyProjectPathPlaceholder:        "/path/to/project",
	KeyInitializeGit:                 "初始化 Git",
	KeyCloneRepository:               "克隆仓库",
	KeyCloneSource:                   "克隆源",
	KeyRepositoryURLOrLocalPath:      "仓库 URL 或本地路径",
	KeyCloneDestination:              "克隆目标",
	KeyNewProjectPathPlaceholder:     "/path/to/new-project",
	KeyIncludeSubmodules:             "包含子模块",
	KeyCloneAndOpen:                  "克隆并打开",
	KeyCloseTab:                      "关闭标签页",
	KeySaveAll:                       "全部保存",
	KeyUnsavedWarning:                "如果不保存，你的更改将会丢失。",
	KeyUnsavedChanges:                "未保存的更改",
	KeyDontSave:                      "不保存",
	KeyRecoveryAvailable:             "可恢复内容",
	KeyRecoveryDescription:           "将恢复的更改与磁盘上的原始文件进行比较。在保存之前不会写入任何内容。",
	KeyOriginalOnDisk:                "磁盘上的原始文件",
	KeyRecoveredChanges:              "恢复的更改",
	KeyRestoreToEditor:               "恢复到编辑器",
	KeyDiscardRecovery:               "丢弃恢复内容",
	KeyInlineBlame:                   "内联追溯",
	KeyHideBlame:                     "隐藏追溯",
	KeyFileNotText:                   "此文件不是文本，因此未加载到编辑器中。",
	KeyOpenWithDefaultApp:            "用默认应用打开",
}

// Text returns the localized value for key. A missing or empty value is
// returned as the key itself so a defect is visible rather than blank.
func Text(language Language, key MessageKey) string {
	catalogue := englishMessages
	if language == SimplifiedChinese {
		catalogue = simplifiedChineseMessages
	}
	if value := catalogue[key]; value != "" {
		return value
	}
	return string(key)
}

// Messages exposes the catalogue to the desktop shell. Its zero value uses
// English, which keeps dialog constructors and tests simple.
type Messages struct {
	language Language
}

func messagesFor(language Language) Messages {
	return Messages{language: language}
}

// MessagesFor returns the localized catalogue accessor for a language.
func MessagesFor(language Language) Messages {
	return messagesFor(language)
}

// Text localizes one key in this catalogue's language.
func (m Messages) Text(key MessageKey) string {
	return Text(m.language, key)
}
