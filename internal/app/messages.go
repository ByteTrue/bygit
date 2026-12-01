package app

// MessageKey identifies one user-visible string. Every key must have an
// English and a Simplified Chinese value in the catalogues below.
type MessageKey string

// Stable message keys. The constant name and the key value are identical so
// the catalogue test can detect unused entries by scanning call sites.
const (
	KeyPreferences             MessageKey = "KeyPreferences"
	KeyCommands                MessageKey = "KeyCommands"
	KeySearchCommands          MessageKey = "KeySearchCommands"
	KeyNoCommands              MessageKey = "KeyNoCommands"
	KeyEditorTypography        MessageKey = "KeyEditorTypography"
	KeyEditorFontSize          MessageKey = "KeyEditorFontSize"
	KeyEditorLineHeight        MessageKey = "KeyEditorLineHeight"
	KeySave                    MessageKey = "KeySave"
	KeyCancel                  MessageKey = "KeyCancel"
	KeyClose                   MessageKey = "KeyClose"
	KeyInvalidPreferences      MessageKey = "KeyInvalidPreferences"
	KeyFile                    MessageKey = "KeyFile"
	KeyOpenProject             MessageKey = "KeyOpenProject"
	KeyNewWindow               MessageKey = "KeyNewWindow"
	KeyOpenProjectInNewWindow  MessageKey = "KeyOpenProjectInNewWindow"
	KeyWelcome                 MessageKey = "KeyWelcome"
	KeyExplorer                MessageKey = "KeyExplorer"
	KeyNoFileSelected          MessageKey = "KeyNoFileSelected"
	KeySelectFile              MessageKey = "KeySelectFile"
	KeyFileOpenHint            MessageKey = "KeyFileOpenHint"
	KeyCheckForUpdates         MessageKey = "KeyCheckForUpdates"
	KeyCheckingForUpdates      MessageKey = "KeyCheckingForUpdates"
	KeyUpdateAvailable         MessageKey = "KeyUpdateAvailable"
	KeyUpdateUpToDate          MessageKey = "KeyUpdateUpToDate"
	KeyUpdateCheckFailed       MessageKey = "KeyUpdateCheckFailed"
	KeyUpdateFeedNotConfigured MessageKey = "KeyUpdateFeedNotConfigured"
	KeyUpdateCheckCancelled    MessageKey = "KeyUpdateCheckCancelled"
	KeyOpenReleasePage         MessageKey = "KeyOpenReleasePage"
	KeyShowAllCommands         MessageKey = "KeyShowAllCommands"
	KeyQuit                    MessageKey = "KeyQuit"
)

var englishMessages = map[MessageKey]string{
	KeyPreferences:             "Preferences",
	KeyCommands:                "Commands",
	KeySearchCommands:          "Search commands",
	KeyNoCommands:              "No matching commands",
	KeyEditorTypography:        "Editor typography",
	KeyEditorFontSize:          "Editor font size",
	KeyEditorLineHeight:        "Editor line height",
	KeySave:                    "Save",
	KeyCancel:                  "Cancel",
	KeyClose:                   "Close",
	KeyInvalidPreferences:      "Font size must be 10–32 points; line height must be 1.2–2.0.",
	KeyFile:                    "File",
	KeyOpenProject:             "Open Project…",
	KeyNewWindow:               "New Window",
	KeyOpenProjectInNewWindow:  "Open Project in New Window…",
	KeyWelcome:                 "Open a folder to browse and edit its files.",
	KeyExplorer:                "Explorer",
	KeyNoFileSelected:          "No file selected",
	KeySelectFile:              "Select a text file in Explorer",
	KeyFileOpenHint:            "The file will open here for editing.",
	KeyCheckForUpdates:         "Check for Updates…",
	KeyCheckingForUpdates:      "Checking for updates…",
	KeyUpdateAvailable:         "ByGit %s is available (current %s).",
	KeyUpdateUpToDate:          "ByGit %s is up to date.",
	KeyUpdateCheckFailed:       "Update check failed: %s",
	KeyUpdateFeedNotConfigured: "No update feed is configured.",
	KeyUpdateCheckCancelled:    "Update check cancelled.",
	KeyOpenReleasePage:         "Open Release Page",
	KeyShowAllCommands:         "Show All Commands",
	KeyQuit:                    "Quit",
}

var simplifiedChineseMessages = map[MessageKey]string{
	KeyPreferences:             "偏好设置",
	KeyCommands:                "命令",
	KeySearchCommands:          "搜索命令",
	KeyNoCommands:              "没有匹配的命令",
	KeyEditorTypography:        "编辑器排版",
	KeyEditorFontSize:          "编辑器字体大小",
	KeyEditorLineHeight:        "编辑器行高",
	KeySave:                    "存储",
	KeyCancel:                  "取消",
	KeyClose:                   "关闭",
	KeyInvalidPreferences:      "字体大小须为 10–32 点，行高须为 1.2–2.0。",
	KeyFile:                    "文件",
	KeyOpenProject:             "打开项目…",
	KeyNewWindow:               "新建窗口",
	KeyOpenProjectInNewWindow:  "在新窗口中打开项目…",
	KeyWelcome:                 "打开文件夹以浏览和编辑文件。",
	KeyExplorer:                "资源管理器",
	KeyNoFileSelected:          "未选择文件",
	KeySelectFile:              "在资源管理器中选择文本文件",
	KeyFileOpenHint:            "文件将在这里打开以供编辑。",
	KeyCheckForUpdates:         "检查更新…",
	KeyCheckingForUpdates:      "正在检查更新…",
	KeyUpdateAvailable:         "发现新版本 %s（当前 %s）。",
	KeyUpdateUpToDate:          "已是最新版本（ByGit %s）。",
	KeyUpdateCheckFailed:       "检查更新失败：%s",
	KeyUpdateFeedNotConfigured: "未配置更新源",
	KeyUpdateCheckCancelled:    "已取消检查更新。",
	KeyOpenReleasePage:         "打开发布页",
	KeyShowAllCommands:         "显示所有命令",
	KeyQuit:                    "退出",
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
