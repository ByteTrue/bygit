package desktop

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"bygit/internal/app"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
)

type shell struct {
	controller                      *app.Controller
	window                          *mygo.Window
	host                            WindowHost
	closed                          chan struct{}
	closeOnce                       sync.Once
	onClosed                        func()
	onFocus                         func()
	allowWindowClose                bool
	run                             func(func())
	update                          func(func())
	pickProject                     func() ([]string, error)
	confirmDelete                   func(string) (bool, error)
	confirmBranchDelete             func(app.BranchDeleteConfirmation) (bool, error)
	confirmRemoteBranchDelete       func(app.RemoteBranchDeleteConfirmation) (bool, error)
	confirmRebase                   func(app.RebaseConfirmation) (bool, error)
	confirmStashDelete              func(app.StashDeletionConfirmation) (bool, error)
	confirmStashDropAll             func(app.StashDropAllConfirmation) (bool, error)
	confirmMergeFinish              func(app.MergeFinishConfirmation) (bool, error)
	confirmTagDelete                func(app.LocalTagDeleteConfirmation) (bool, error)
	confirmRemoteTagDelete          func(app.RemoteTagDeleteConfirmation) (bool, error)
	confirmPushAllTags              func(app.PushAllTagsConfirmation) (bool, error)
	confirmOpenLarge                func(app.LargeDocumentConfirmation) (bool, error)
	confirmForcePush                func(string, string) (bool, error)
	confirmPlainForcePush           func(app.ForcePushConfirmation) (bool, error)
	confirmRemoteChange             func(app.RemoteChange) (bool, error)
	confirmWorktreeRemove           func(app.WorktreeRemoveConfirmation) (bool, error)
	confirmWorktreeForceRemove      func(app.WorktreeRemoveConfirmation) (bool, error)
	confirmWorktreeForceRemoveFinal func(app.WorktreeRemoveConfirmation) (bool, error)
	confirmWorktreeMigration        func(app.WorktreeMigrationConfirmation) (bool, error)
	confirmUndoMerge                func(app.UndoCommitConfirmation) (bool, error)
	worktrees                       []app.Worktree
	worktreePath                    string
	worktreeBranch                  string
	selectedWorktree                string
	showWorktrees                   bool
	branchName                      string
	branchStartPoint                string
	branchCreateOnly                bool
	remotesExpanded                 bool
	remoteName                      string
	remoteURL                       string
	remoteBranch                    string
	remoteForceWithLease            bool
	remoteSetUpstream               bool
	remoteFollowTags                bool
	historyPath                     string
	compareRef                      string
	tagName                         string
	tagTarget                       string
	tagMessage                      string
	showTags                        bool
	rebaseTarget                    string
	cherryPickRevision              string
	historyEditor                   *editor.State
	historyKey                      string
	historyScroll                   ui.ScrollState
	sourceControlScroll             ui.ScrollState
	sidebar                         app.Sidebar
	editor                          *editor.State
	editorPath                      string
	editorText                      string
	editorArea                      app.ChangeArea
	editorSyncPaused                bool
	expanded                        map[string]bool
	projectPath                     string
	cloneSource                     string
	cloneDestination                string
	cloneSubmodules                 bool
	projectWindowOpener             func(string)
	restoredProject                 string
	closeDialogOpen                 bool
	pathInput                       string
	quickOpenQuery                  string
	quickOpenResults                []string
	selectedPath                    string
	err                             string
	previewPath                     string
	previewAnchor                   string
	previewAnchorVersion            uint64
	markdown                        markdown.Options
	diff                            *editor.DiffState
	diffKey                         string
	announcedDiffKey                string
	announcedDiffHunk               int
	announcedDiffInside             bool
	diffStates                      map[string]*editor.DiffState
	diffTexts                       map[string]string
	mergeBase                       *editor.State
	mergeCurrent                    *editor.State
	mergeIncoming                   *editor.State
	mergeResult                     *editor.State
	mergeEditorPath                 string
	mergeEditorText                 string
	mergeEditorRunning              bool
	commitMessage                   string
	commitAmend                     bool
	commitAll                       bool
	commitEmpty                     bool
	commitNoVerify                  bool
	commitSignOff                   bool
	commitRunning                   bool
	mergeRevision                   string
	mergeVisible                    bool
	mergeFFOnly                     bool
	mergeNoFF                       bool
	mergeSquash                     bool
	mergeNoVerify                   bool
	mergeRunning                    bool
	stashMessage                    string
	stashStagedOnly                 bool
	stashIncludeUntracked           bool
	stashRunning                    bool
	batchRunning                    bool
	diagnostics                     bool
	externalDiagnostics             bool
	page                            app.CommandEffect
	query                           string
	showSearch                      bool
	searchQuery                     string
	searchReplacement               string
	searchResult                    app.ProjectSearchResult
	searchStatus                    string
	searchCancel                    func()
	searchGeneration                uint64
	fontSize                        string
	lineHeight                      string
	problem                         string
}

// branchDeleteDialog keeps the safe default and the destructive label in one
// place so merged and unmerged deletions cannot drift apart.
func branchDeleteDialog(parent *mygo.Window, messages app.Messages, confirmation app.BranchDeleteConfirmation) mygo.MessageOptions {
	title := messages.Text(app.KeyDeleteBranchTitle)
	message := fmt.Sprintf(messages.Text(app.KeyDeleteName), confirmation.Name)
	action := messages.Text(app.KeyDelete)
	if confirmation.Unmerged {
		title = messages.Text(app.KeyForceDeleteBranchTitle)
		message = fmt.Sprintf(messages.Text(app.KeyForceDeleteName), confirmation.Name)
		action = messages.Text(app.KeyForceDelete)
	}
	return mygo.MessageOptions{
		Parent: parent, Type: mygo.MessageWarning, Title: title,
		Message: message, Detail: confirmation.Impact,
		Buttons: []string{messages.Text(app.KeyCancel), action}, DefaultButton: 0, CancelButton: 0, DestructiveButtons: []int{1},
	}
}

func remoteBranchDeleteDialog(parent *mygo.Window, messages app.Messages, confirmation app.RemoteBranchDeleteConfirmation) mygo.MessageOptions {
	return mygo.MessageOptions{
		Parent: parent, Type: mygo.MessageWarning, Title: messages.Text(app.KeyDeleteRemoteBranchTitle),
		Message: fmt.Sprintf(messages.Text(app.KeyDeleteRemoteBranchMessage), confirmation.Remote, confirmation.Name, confirmation.Remote), Detail: confirmation.Impact,
		Buttons: []string{messages.Text(app.KeyCancel), messages.Text(app.KeyDelete)}, DefaultButton: 0, CancelButton: 0, DestructiveButtons: []int{1},
	}
}

// mergeFinishDialog keeps Cancel as the default and shows what the finish
// action will create before Git runs.
func mergeFinishDialog(parent *mygo.Window, messages app.Messages, confirmation app.MergeFinishConfirmation) mygo.MessageOptions {
	return mygo.MessageOptions{
		Parent: parent, Type: mygo.MessageWarning, Title: messages.Text(app.KeyFinishMergeTitle),
		Message: messages.Text(app.KeyFinishMergeMessage), Detail: confirmation.Impact,
		Buttons: []string{messages.Text(app.KeyCancel), messages.Text(app.KeyFinishMerge)}, DefaultButton: 0, CancelButton: 0,
	}
}

// stashDropAllDialog keeps Cancel as the default and the irreversible impact
// visible for the bulk deletion.
func stashDropAllDialog(parent *mygo.Window, messages app.Messages, confirmation app.StashDropAllConfirmation) mygo.MessageOptions {
	return mygo.MessageOptions{
		Parent: parent, Type: mygo.MessageWarning, Title: messages.Text(app.KeyDeleteAllStashesTitle),
		Message: confirmation.Impact,
		Buttons: []string{messages.Text(app.KeyCancel), messages.Text(app.KeyDeleteAll)}, DefaultButton: 0, CancelButton: 0, DestructiveButtons: []int{1},
	}
}

func forcePushWithLeaseDialog(parent *mygo.Window, messages app.Messages, remote, branch string) mygo.MessageOptions {
	return mygo.MessageOptions{
		Parent: parent, Type: mygo.MessageWarning, Title: messages.Text(app.KeyForcePushLeaseTitle),
		Message: fmt.Sprintf(messages.Text(app.KeyForcePushLeaseMessage), branch, remote),
		Detail:  messages.Text(app.KeyForcePushLeaseDetail),
		Buttons: []string{messages.Text(app.KeyCancel), messages.Text(app.KeyForcePushWithLease)}, DefaultButton: 0, CancelButton: 0, DestructiveButtons: []int{1},
	}
}

func forcePushDialog(parent *mygo.Window, messages app.Messages, confirmation app.ForcePushConfirmation) mygo.MessageOptions {
	destination := confirmation.Remote
	if destination == "" {
		destination = messages.Text(app.KeyConfiguredUpstream)
	}
	return mygo.MessageOptions{
		Parent: parent, Type: mygo.MessageWarning, Title: messages.Text(app.KeyForcePushOverwriteTitle),
		Message: fmt.Sprintf(messages.Text(app.KeyForcePushMessage), confirmation.Branch, destination),
		Detail:  confirmation.Impact,
		Buttons: []string{messages.Text(app.KeyCancel), messages.Text(app.KeyForcePush)}, DefaultButton: 0, CancelButton: 0, DestructiveButtons: []int{1},
	}
}

func largeDocumentDialog(parent *mygo.Window, messages app.Messages, confirmation app.LargeDocumentConfirmation) mygo.MessageOptions {
	return mygo.MessageOptions{
		Parent: parent, Type: mygo.MessageWarning, Title: messages.Text(app.KeyOpenLargeTextFile),
		Message: fmt.Sprintf(messages.Text(app.KeyOpenName), confirmation.Path), Detail: confirmation.Impact,
		Buttons: []string{messages.Text(app.KeyCancel), messages.Text(app.KeyOpen)}, DefaultButton: 0, CancelButton: 0,
	}
}

func newShell(controller *app.Controller) *shell {
	s := &shell{
		controller:      controller,
		closed:          make(chan struct{}),
		run:             func(fn func()) { go fn() },
		update:          func(fn func()) { fn() },
		cloneSubmodules: true,
		expanded:        make(map[string]bool),
		diffStates:      make(map[string]*editor.DiffState),
		diffTexts:       make(map[string]string),
	}
	s.confirmOpenLarge = func(confirmation app.LargeDocumentConfirmation) (bool, error) {
		result, err := mygo.Dialog.Message(largeDocumentDialog(s.window, s.Messages(), confirmation))
		return result.Button == 1, err
	}
	s.confirmWorktreeRemove = func(confirmation app.WorktreeRemoveConfirmation) (bool, error) {
		messages := s.Messages()
		result, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: s.window, Type: mygo.MessageWarning, Title: messages.Text(app.KeyRemoveWorktreeTitle),
			Message: messages.Text(app.KeyRemoveWorktreeMessage), Detail: confirmation.Impact,
			Buttons: []string{messages.Text(app.KeyCancel), messages.Text(app.KeyRemove)}, DefaultButton: 0, CancelButton: 0, DestructiveButtons: []int{1},
		})
		return result.Button == 1, err
	}
	s.confirmWorktreeForceRemove = func(confirmation app.WorktreeRemoveConfirmation) (bool, error) {
		messages := s.Messages()
		result, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: s.window, Type: mygo.MessageWarning, Title: messages.Text(app.KeyForceRemoveWorktreeTitle),
			Message: messages.Text(app.KeyForceRemoveWorktreeMessage), Detail: confirmation.Impact,
			Buttons: []string{messages.Text(app.KeyCancel), messages.Text(app.KeyContinue)}, DefaultButton: 0, CancelButton: 0,
		})
		return result.Button == 1, err
	}
	s.confirmWorktreeForceRemoveFinal = func(confirmation app.WorktreeRemoveConfirmation) (bool, error) {
		messages := s.Messages()
		result, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: s.window, Type: mygo.MessageWarning, Title: messages.Text(app.KeyConfirmForceRemoval),
			Message: fmt.Sprintf(messages.Text(app.KeyPermanentlyDiscardUncommitted), confirmation.Path),
			Detail:  fmt.Sprintf(messages.Text(app.KeyCannotBeUndoneBranchKept), confirmation.Impact),
			Buttons: []string{messages.Text(app.KeyCancel), messages.Text(app.KeyForceRemove)}, DefaultButton: 0, CancelButton: 0, DestructiveButtons: []int{1},
		})
		return result.Button == 1, err
	}
	s.confirmWorktreeMigration = func(confirmation app.WorktreeMigrationConfirmation) (bool, error) {
		messages := s.Messages()
		result, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: s.window, Type: mygo.MessageWarning, Title: messages.Text(app.KeyMigrateWorktreeChangesTitle),
			Message: fmt.Sprintf(messages.Text(app.KeyMigrateWorktreeChangesMessage), confirmation.Target), Detail: confirmation.Impact,
			Buttons: []string{messages.Text(app.KeyCancel), messages.Text(app.KeyMigrateChanges)}, DefaultButton: 0, CancelButton: 0, DestructiveButtons: []int{1},
		})
		return result.Button == 1, err
	}
	s.confirmUndoMerge = func(confirmation app.UndoCommitConfirmation) (bool, error) {
		messages := s.Messages()
		result, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: s.window, Type: mygo.MessageWarning, Title: messages.Text(app.KeyUndoMergeCommitTitle),
			Message: messages.Text(app.KeyUndoMergeCommitMessage), Detail: confirmation.Impact,
			Buttons: []string{messages.Text(app.KeyCancel), messages.Text(app.KeyUndoMergeCommit)}, DefaultButton: 0, CancelButton: 0, DestructiveButtons: []int{1},
		})
		return result.Button == 1, err
	}
	s.confirmForcePush = func(remote, branch string) (bool, error) {
		result, err := mygo.Dialog.Message(forcePushWithLeaseDialog(s.window, s.Messages(), remote, branch))
		return result.Button == 1, err
	}
	s.confirmPlainForcePush = func(confirmation app.ForcePushConfirmation) (bool, error) {
		result, err := mygo.Dialog.Message(forcePushDialog(s.window, s.Messages(), confirmation))
		return result.Button == 1, err
	}
	s.confirmRemoteChange = func(change app.RemoteChange) (bool, error) {
		messages := s.Messages()
		title := messages.Text(app.KeyChangeRemoteConfiguration)
		if change.Kind == app.RemoteChangeRemove {
			title = messages.Text(app.KeyRemoveRemoteTitle)
		}
		result, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: s.window, Type: mygo.MessageWarning, Title: title,
			Message: remoteChangeMessage(change, messages), Detail: change.Impact,
			Buttons: []string{messages.Text(app.KeyCancel), messages.Text(app.KeyApply)}, DefaultButton: 0, CancelButton: 0, DestructiveButtons: []int{1},
		})
		return result.Button == 1, err
	}
	s.confirmBranchDelete = func(confirmation app.BranchDeleteConfirmation) (bool, error) {
		result, err := mygo.Dialog.Message(branchDeleteDialog(s.window, s.Messages(), confirmation))
		return result.Button == 1, err
	}
	s.confirmRemoteBranchDelete = func(confirmation app.RemoteBranchDeleteConfirmation) (bool, error) {
		result, err := mygo.Dialog.Message(remoteBranchDeleteDialog(s.window, s.Messages(), confirmation))
		return result.Button == 1, err
	}
	s.confirmTagDelete = func(confirmation app.LocalTagDeleteConfirmation) (bool, error) {
		messages := s.Messages()
		result, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: s.window, Type: mygo.MessageWarning, Title: messages.Text(app.KeyDeleteLocalTagTitle),
			Message: fmt.Sprintf(messages.Text(app.KeyDeleteName), confirmation.Name), Detail: confirmation.Impact,
			Buttons: []string{messages.Text(app.KeyCancel), messages.Text(app.KeyDelete)}, DefaultButton: 0, CancelButton: 0, DestructiveButtons: []int{1},
		})
		return result.Button == 1, err
	}
	s.confirmRemoteTagDelete = func(confirmation app.RemoteTagDeleteConfirmation) (bool, error) {
		messages := s.Messages()
		result, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: s.window, Type: mygo.MessageWarning, Title: messages.Text(app.KeyDeleteRemoteTagTitle),
			Message: fmt.Sprintf(messages.Text(app.KeyDeleteFrom), confirmation.Name, confirmation.Remote), Detail: confirmation.Impact,
			Buttons: []string{messages.Text(app.KeyCancel), messages.Text(app.KeyDelete)}, DefaultButton: 0, CancelButton: 0, DestructiveButtons: []int{1},
		})
		return result.Button == 1, err
	}
	s.confirmPushAllTags = func(confirmation app.PushAllTagsConfirmation) (bool, error) {
		messages := s.Messages()
		result, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: s.window, Type: mygo.MessageWarning, Title: messages.Text(app.KeyPushAllTagsTitle),
			Message: fmt.Sprintf(messages.Text(app.KeyPushTags), len(confirmation.Tags), confirmation.Remote), Detail: confirmation.Impact,
			Buttons: []string{messages.Text(app.KeyCancel), messages.Text(app.KeyPushAllTags)}, DefaultButton: 0, CancelButton: 0,
		})
		return result.Button == 1, err
	}
	s.confirmRebase = func(confirmation app.RebaseConfirmation) (bool, error) {
		messages := s.Messages()
		result, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: s.window, Type: mygo.MessageWarning, Title: messages.Text(app.KeyRebaseBranchTitle),
			Message: fmt.Sprintf(messages.Text(app.KeyRebaseOntoQuestion), confirmation.Target), Detail: confirmation.Impact,
			Buttons: []string{messages.Text(app.KeyCancel), messages.Text(app.KeyRebase)}, DefaultButton: 0, CancelButton: 0, DestructiveButtons: []int{1},
		})
		return result.Button == 1, err
	}
	s.pickProject = func() ([]string, error) {
		return mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: s.window, Directory: true, Title: s.Messages().Text(app.KeyOpenProjectDialogTitle)})
	}
	s.confirmStashDelete = func(confirmation app.StashDeletionConfirmation) (bool, error) {
		messages := s.Messages()
		result, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: s.window, Type: mygo.MessageWarning, Title: messages.Text(app.KeyDeleteStashTitle),
			Message: confirmation.Reference, Detail: confirmation.Impact,
			Buttons: []string{messages.Text(app.KeyCancel), messages.Text(app.KeyDelete)}, DefaultButton: 0, CancelButton: 0,
			DestructiveButtons: []int{1},
		})
		return result.Button == 1, err
	}
	s.confirmStashDropAll = func(confirmation app.StashDropAllConfirmation) (bool, error) {
		result, err := mygo.Dialog.Message(stashDropAllDialog(s.window, s.Messages(), confirmation))
		return result.Button == 1, err
	}
	s.confirmMergeFinish = func(confirmation app.MergeFinishConfirmation) (bool, error) {
		result, err := mygo.Dialog.Message(mergeFinishDialog(s.window, s.Messages(), confirmation))
		return result.Button == 1, err
	}
	s.confirmDelete = func(path string) (bool, error) {
		messages := s.Messages()
		result, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent:             s.window,
			Type:               mygo.MessageWarning,
			Title:              messages.Text(app.KeyDeleteItemTitle),
			Message:            fmt.Sprintf(messages.Text(app.KeyDeleteName), path),
			Detail:             messages.Text(app.KeyDeleteItemDetail),
			Buttons:            []string{messages.Text(app.KeyCancel), messages.Text(app.KeyDelete)},
			DefaultButton:      0,
			CancelButton:       0,
			DestructiveButtons: []int{1},
		})
		return result.Button == 1, err
	}
	return s
}

func NewShell(controller *app.Controller) *shell {
	return newShell(controller)
}

func (s *shell) View(c *ui.Context) {
	s.view(c)
}

// AttachWindow attaches a native mygo window to the Shell.
func (s *shell) AttachWindow(window *mygo.Window) {
	s.attachHost(window)
}

func (s *shell) attachHost(host WindowHost) {
	s.host = host
	if window, ok := host.(*mygo.Window); ok {
		s.window = window
	}
	s.update = host.Update
	host.OnClose(func(event *mygo.CloseEvent) {
		if s.allowWindowClose {
			s.allowWindowClose = false
			return
		}
		event.PreventDefault()
		s.requestWindowClose()
	})
	host.OnClosed(func() {
		s.detach()
		if s.onClosed != nil {
			s.onClosed()
		}
	})
	host.OnFocus(func() {
		if s.onFocus != nil {
			s.onFocus()
		}
	})
	host.OnResize(s.recordWindowState)
	host.OnMove(s.recordWindowState)
	host.OnMaximize(s.recordWindowState)
	host.OnUnmaximize(s.recordWindowState)
	host.OnEnterFullScreen(s.recordWindowState)
	host.OnLeaveFullScreen(s.recordWindowState)
	s.restoreWindow()
	go func() {
		for {
			select {
			case <-s.closed:
				return
			case _, ok := <-s.controller.Updates():
				if !ok {
					return
				}
				host.Update(func() {})
			}
		}
	}()
}

// detach stops the Shell from updating and closing a host that is going away.
func (s *shell) detach() {
	s.closeOnce.Do(func() { close(s.closed) })
	s.host = nil
	s.window = nil
}

func (s *shell) ChooseProject() {
	s.chooseProject()
}

func (s *shell) OpenProject(path string) {
	s.openProject(path)
}

// SetProjectWindowOpener installs the host callback that creates an
// independent Project window. The shell never opens a submodule inside the
// parent Project or aggregates their Source Control changes.
func (s *shell) SetProjectWindowOpener(open func(string)) {
	s.projectWindowOpener = open
}

func (s *shell) Save() {
	s.save()
}

func (s *shell) ShowSearch() {
	s.setSidebar(app.SidebarExplorer)
	s.showSearch = true
}

// Messages exposes locale strings for native menus in a multi-window app.
func (s *shell) Messages() app.Messages { return s.controller.Snapshot().Messages }

func (s *shell) updateBanner(c *ui.Context, state app.State) {
	check := state.UpdateCheck
	if check == nil {
		return
	}
	messages := state.Messages
	t := c.Theme()
	text := ""
	color := t.Danger
	switch check.Status {
	case app.UpdateChecking:
		text = messages.Text(app.KeyCheckingForUpdates)
	case app.UpdateAvailable:
		text = fmt.Sprintf(messages.Text(app.KeyUpdateAvailable), check.LatestVersion, check.CurrentVersion)
		color = t.Success
	case app.UpdateUpToDate:
		text = fmt.Sprintf(messages.Text(app.KeyUpdateUpToDate), check.CurrentVersion)
		color = t.Success
	case app.UpdateFailed:
		text = fmt.Sprintf(messages.Text(app.KeyUpdateCheckFailed), check.Failure)
	case app.UpdateNotConfigured:
		text = messages.Text(app.KeyUpdateFeedNotConfigured)
	case app.UpdateCancelled:
		text = messages.Text(app.KeyUpdateCheckCancelled)
	default:
		return
	}
	ui.Row(c).Padding(6, 12).Gap(12).Background(t.Surface).Children(func() {
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, text).TextColor(color)
			if check.Status == app.UpdateAvailable && check.ReleaseURL != "" {
				ui.Text(c, check.ReleaseURL).FontSize(11).TextColor(t.TextMuted)
			}
		})
		switch check.Status {
		case app.UpdateChecking:
			if ui.Button(c.Key("cancel-update"), messages.Text(app.KeyCancel)).Clicked() {
				s.controller.CancelUpdateCheck()
			}
		case app.UpdateAvailable:
			if ui.Button(c.Key("open-release"), messages.Text(app.KeyOpenReleasePage)).Clicked() {
				s.openReleasePage()
			}
			if ui.Button(c.Key("dismiss-update"), messages.Text(app.KeyClose)).Clicked() {
				s.controller.DismissUpdateCheck()
			}
		default:
			if ui.Button(c.Key("dismiss-update"), messages.Text(app.KeyClose)).Clicked() {
				s.controller.DismissUpdateCheck()
			}
		}
	})
}

func (s *shell) openReleasePage() {
	s.run(func() {
		if err := s.controller.OpenReleasePage(); err != nil {
			s.setError(err)
		}
	})
}

func (s *shell) notification(c *ui.Context, notification *app.Notification, external bool) {
	if notification == nil {
		return
	}
	diagnostics := &s.diagnostics
	key := "diagnostics"
	if external {
		diagnostics = &s.externalDiagnostics
		key = "external-diagnostics"
	}
	t := c.Theme()
	notificationColor := t.Danger
	if notification.Success {
		notificationColor = t.Success
	}
	ui.Row(c).Padding(6, 12).Gap(12).Background(t.Surface).Children(func() {
		ui.Text(c, notification.Summary).Grow(1).TextColor(notificationColor)
		if external && ui.Button(c, s.Messages().Text(app.KeyRefresh)).Clicked() {
			s.controller.RefreshProject()
		}
		if ui.Button(c.Key(key), s.Messages().Text(app.KeyDiagnostics)).Clicked() {
			*diagnostics = !*diagnostics
		}
	})
	if *diagnostics {
		ui.Text(c, notification.Detail).Padding(6, 12).FontSize(11)
	}
}

func (s *shell) view(c *ui.Context) {
	c.OnShortcut(ui.Cmd, ui.KeyO, s.chooseProject)
	c.OnShortcut(ui.Cmd, ui.KeyS, s.save)
	c.OnShortcut(ui.Cmd|ui.Shift, ui.KeyF, func() { s.ShowSearch() })
	c.OnShortcut(ui.Cmd, ui.KeyComma, func() { s.execute(app.CommandPreferences) })
	openCommands := func() { s.execute(app.CommandShowAll) }
	c.OnShortcut(ui.Cmd|ui.Shift, ui.KeyP, openCommands)
	c.OnShortcut(ui.Cmd, ui.KeyK, openCommands)
	c.OnShortcut(0, ui.KeyEscape, func() { s.page = "" })
	state := s.controller.Snapshot()
	// Entering a sidebar shows it from its start, so a scroll position from
	// an earlier visit in a short window does not hide its title.
	if state.Sidebar != s.sidebar {
		s.sidebar = state.Sidebar
		s.sourceControlScroll.Y = 0
	}
	if state.Diff != nil && !state.Diff.Binary {
		c.OnShortcut(0, ui.KeyF7, func() { s.navigateDiffChange(1) })
		c.OnShortcut(ui.Shift, ui.KeyF7, func() { s.navigateDiffChange(-1) })
	}
	if s.page != "" {
		ui.Column(c).Padding(24).Fill().Children(func() {
			switch s.page {
			case app.OpenPreferences:
				s.preferencesView(c, state)
			case app.ShowAllCommands:
				s.commandsView(c, state)
			}
		})
		return
	}
	if state.Project.Root == "" {
		s.welcome(c, state)
		return
	}
	s.syncEditor(state.Document, state.Preferences)
	t := c.Theme()
	ui.Column(c).Fill().Children(func() {
		s.commandButtons(c, state.Messages)
		if s.err != "" {
			ui.Row(c).Padding(6, 12).Gap(12).Background(t.Surface).Children(func() {
				ui.Text(c, s.err).Grow(1).TextColor(t.Danger)
				if ui.Button(c, state.Messages.Text(app.KeyClose)).Clicked() {
					s.err = ""
				}
			})
		}
		s.notification(c, state.Notification, false)
		s.notification(c, state.ExternalChangeNotification, true)
		s.updateBanner(c, state)
		ui.Row(c).Grow(1).FillWidth().Children(func() {
			ui.Column(c).Width(54).FillHeight().PaddingY(10).Gap(8).AlignItems(ui.Center).Background(t.Surface).Children(func() {
				if ui.Button(c, state.Messages.Text(app.KeyFiles)).Label(state.Messages.Text(app.KeyExplorer)).FontSize(11).Clicked() {
					s.showSearch = false
					s.setSidebar(app.SidebarExplorer)
				}
				if ui.Button(c, state.Messages.Text(app.KeySearch)).Label(state.Messages.Text(app.KeySearch)).FontSize(11).Clicked() {
					s.ShowSearch()
				}
				if ui.Button(c, state.Messages.Text(app.KeySourceControl)).FontSize(11).Clicked() {
					s.showSearch = false
					s.setSidebar(app.SidebarSourceControl)
					s.controller.RefreshSourceControl()
					if s.showWorktrees {
						s.refreshWorktrees()
					}
				}
			})
			if state.Sidebar == app.SidebarSourceControl && !s.showSearch {
				s.sourceControl(c, state)
				return
			}
			ui.Column(c).Width(310).FillHeight().Padding(10, 8).Gap(8).Background(t.Surface).Children(func() {
				if s.showSearch {
					s.searchPanel(c)
				} else {
					ui.Text(c, state.Messages.Text(app.KeyExplorer)).FontSize(12).Bold()
				}
				ui.Text(c, state.Project.Name).FontSize(13).TextColor(t.TextMuted)
				if !s.showSearch {
					if ui.TextInput(c.Key("quick-open"), &s.quickOpenQuery).Label(state.Messages.Text(app.KeyQuickOpen)).Placeholder(state.Messages.Text(app.KeyQuickOpenPlaceholder)).FillWidth().Changed() {
						s.quickOpen()
					}
					if strings.TrimSpace(s.quickOpenQuery) != "" {
						ui.Scroll(c).Height(160).FillWidth().Children(func() {
							ui.Column(c).Gap(2).Children(func() {
								for _, path := range s.quickOpenResults {
									if ui.Button(c.Key("quick-open-result-"+path), path).FillWidth().Clicked() {
										s.openDocument(path)
									}
								}
							})
						})
					}
					ui.TextInput(c.Key("file-operation-path"), &s.pathInput).Label(state.Messages.Text(app.KeyFileOperationPath)).Placeholder(state.Messages.Text(app.KeyPathOrNewName)).FillWidth()
					ui.Row(c).Gap(6).Children(func() {
						if ui.Button(c, state.Messages.Text(app.KeyRename)).Disabled(s.selectedPath == "").Clicked() {
							s.rename()
						}
						if ui.Button(c, state.Messages.Text(app.KeyMove)).Disabled(s.selectedPath == "").Clicked() {
							s.move()
						}
						if ui.Button(c, state.Messages.Text(app.KeyDelete)).Disabled(s.selectedPath == "").Clicked() {
							s.delete()
						}
					})
					ui.Row(c).Gap(6).Children(func() {
						if ui.Button(c, state.Messages.Text(app.KeyCopyPath)).Disabled(s.selectedPath == "").Clicked() {
							s.copyPath()
						}
						if ui.Button(c, state.Messages.Text(app.KeyReveal)).Disabled(s.selectedPath == "").Clicked() {
							s.reveal()
						}
					})
					ui.Row(c).Gap(6).Children(func() {
						if ui.Button(c, state.Messages.Text(app.KeyNewFile)).Clicked() {
							s.createFile()
						}
						if ui.Button(c, state.Messages.Text(app.KeyNewFolder)).Clicked() {
							s.createDirectory()
						}
					})
					ui.Tree(c, func() {
						for _, entry := range state.Entries {
							s.entry(c, entry, s.selectedPath)
						}
					}).Grow(1).FillWidth()
				}
			})
			ui.Column(c).Grow(1).FillHeight().Children(func() {
				s.tabs(c, state.Documents, state.Document.Path)
				s.documentHeader(c, state, state.Messages)
				if len(state.Recoveries) > 0 {
					s.recoveryComparison(c, state.Recoveries[0])
				} else if state.Document.Path != "" && !state.Document.IsText() {
					s.documentDescriptor(c, state.Document)
				} else if s.editor != nil {
					s.documentContent(c)
				} else {
					ui.Column(c).Grow(1).Center().Children(func() {
						ui.Text(c, state.Messages.Text(app.KeySelectFile)).FontSize(16)
						ui.Text(c, state.Messages.Text(app.KeyFileOpenHint)).TextColor(t.TextMuted)
					})
				}
				if s.editor != nil {
					s.inlineBlameStatus(c, state)
				}
			})
		})
		s.closeConfirmation(c, state.CloseRequest)
	})
}

func (s *shell) welcome(c *ui.Context, state app.State) {
	messages := state.Messages
	t := c.Theme()
	ui.Column(c).Fill().Center().Gap(12).Children(func() {
		ui.Text(c, "bygit").FontSize(30).Bold()
		ui.Text(c, messages.Text(app.KeyWelcome)).TextColor(t.TextMuted)
		if ui.PrimaryButton(c, messages.Text(app.KeyOpenProject)).Clicked() {
			s.chooseProject()
		}
		ui.TextInput(c.Key("project-path"), &s.projectPath).Label(messages.Text(app.KeyProjectFolder)).Placeholder(messages.Text(app.KeyProjectPathPlaceholder)).Width(420)
		if ui.Button(c, messages.Text(app.KeyInitializeGit)).Disabled(s.projectPath == "").Clicked() {
			s.initializeProject(s.projectPath)
		}
		ui.Text(c, messages.Text(app.KeyCloneRepository)).Bold()
		ui.TextInput(c.Key("clone-source"), &s.cloneSource).Label(messages.Text(app.KeyCloneSource)).Placeholder(messages.Text(app.KeyRepositoryURLOrLocalPath)).Width(420)
		ui.TextInput(c.Key("clone-destination"), &s.cloneDestination).Label(messages.Text(app.KeyCloneDestination)).Placeholder(messages.Text(app.KeyNewProjectPathPlaceholder)).Width(420)
		ui.Checkbox(c, &s.cloneSubmodules, messages.Text(app.KeyIncludeSubmodules))
		if ui.Button(c, messages.Text(app.KeyCloneAndOpen)).Disabled(s.cloneSource == "" || s.cloneDestination == "").Clicked() {
			s.cloneProject(s.cloneSource, s.cloneDestination)
		}
		s.commandButtons(c, messages)
		if s.err != "" {
			ui.Text(c, s.err).TextColor(t.Danger)
		}
		s.updateBanner(c, state)
	})
}

func (s *shell) entry(c *ui.Context, entry app.Entry, selected string) {
	var open *bool
	if entry.Directory {
		value := s.expanded[entry.Path]
		open = &value
		defer func() { s.expanded[entry.Path] = value }()
	}
	item := ui.TreeItem(c, entry.Name, open, func() {
		for _, child := range entry.Children {
			s.entry(c, child, selected)
		}
	}).Selected(entry.Path == selected)
	if item.Clicked() {
		s.selectedPath = entry.Path
		if !entry.Directory {
			s.openDocument(entry.Path)
		}
	}
}

func (s *shell) tabs(c *ui.Context, documents []app.Document, active string) {
	if len(documents) == 0 {
		return
	}
	selected := 0
	labels := make([]string, len(documents))
	for i, document := range documents {
		labels[i] = document.Name
		if document.Dirty {
			labels[i] += " •"
		}
		if document.Path == active {
			selected = i
		}
	}
	previous := selected
	ui.Row(c).Height(42).Padding(4, 8).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Tabs(c, &selected, labels...).Grow(1)
		if ui.Button(c, s.Messages().Text(app.KeyCloseTab)).Disabled(active == "").Clicked() {
			s.closeActiveDocument()
		}
	})
	if selected != previous && selected >= 0 && selected < len(documents) {
		s.selectDocument(documents[selected].Path)
	}
}

func (s *shell) closeConfirmation(c *ui.Context, request *app.CloseRequest) {
	if request == nil {
		return
	}
	open := s.closeDialogOpen
	messages := s.Messages()
	saveLabel := messages.Text(app.KeySave)
	if request.Scope == app.CloseWindowScope {
		saveLabel = messages.Text(app.KeySaveAll)
	}
	message := messages.Text(app.KeyUnsavedWarning)
	switch ui.AlertDialog(c, &open, messages.Text(app.KeyUnsavedChanges), message, messages.Text(app.KeyDontSave), saveLabel, messages.Text(app.KeyCancel)) {
	case 0:
		s.resolveClose(app.CloseDiscard)
	case 1:
		s.resolveClose(app.CloseSave)
	case 2, ui.AlertDismissed:
		s.resolveClose(app.CloseCancel)
	}
	s.closeDialogOpen = open
}

func (s *shell) recoveryComparison(c *ui.Context, recovery app.Recovery) {
	t := c.Theme()
	ui.Column(c).Grow(1).FillWidth().Padding(16).Gap(12).Children(func() {
		messages := s.Messages()
		ui.Text(c, messages.Text(app.KeyRecoveryAvailable)).FontSize(18).Bold()
		ui.Text(c, recovery.Path).TextColor(t.TextMuted)
		ui.Text(c, messages.Text(app.KeyRecoveryDescription))
		ui.Row(c).Grow(1).FillWidth().Gap(12).Children(func() {
			ui.Column(c).Grow(1).FillHeight().Gap(6).Children(func() {
				ui.Text(c, messages.Text(app.KeyOriginalOnDisk)).Bold()
				ui.Text(c, recovery.OriginalText).Grow(1).FillWidth()
			})
			ui.Column(c).Grow(1).FillHeight().Gap(6).Children(func() {
				ui.Text(c, messages.Text(app.KeyRecoveredChanges)).Bold()
				ui.Text(c, recovery.RecoveredText).Grow(1).FillWidth()
			})
		})
		ui.Row(c).Gap(8).Children(func() {
			if ui.PrimaryButton(c, messages.Text(app.KeyRestoreToEditor)).Clicked() {
				s.restoreRecovery(recovery.Path)
			}
			if ui.Button(c, messages.Text(app.KeyDiscardRecovery)).Clicked() {
				s.discardRecovery(recovery.Path)
			}
		})
	})
}

func (s *shell) documentHeader(c *ui.Context, state app.State, messages app.Messages) {
	document := state.Document
	t := c.Theme()
	ui.Row(c).Height(46).Padding(6, 12).Gap(10).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		name := messages.Text(app.KeyNoFileSelected)
		if document.Path != "" {
			name = document.Name
			if document.Dirty {
				name += " •"
			}
		}
		ui.Text(c, name).Grow(1)
		ui.Text(c, document.Path).FontSize(12).TextColor(t.TextMuted)
		if document.IsText() {
			s.markdownModeControls(c)
		}
		if document.IsText() && document.Path != "" {
			label := messages.Text(app.KeyInlineBlame)
			if state.InlineBlame != nil && state.InlineBlame.Path == document.Path {
				label = messages.Text(app.KeyHideBlame)
			}
			if ui.Button(c.Key("inline-blame-toggle"), label).Clicked() {
				s.toggleInlineBlame(document.Path)
			}
		}
		if ui.Button(c, messages.Text(app.KeySave)).Disabled(document.Path == "" || !document.IsText() || !document.Dirty).Clicked() {
			s.save()
		}
	})
}

func (s *shell) syncEditor(document app.Document, preferences app.Preferences) {
	if document.Path == "" || !document.IsText() {
		s.editor = nil
		s.editorPath = ""
		s.editorText = ""
		s.editorArea = 0
		return
	}
	if s.editor != nil && s.editorPath == document.Path && s.editorArea == document.Area {
		bufferText := s.editor.Buffer.String()
		if bufferText == document.Text {
			s.editorText = document.Text
		} else if !document.Dirty && bufferText == s.editorText {
			s.editor.Buffer.Reset(document.Text)
			s.editorText = document.Text
		}
		s.editor.Font.Size = float32(preferences.EditorFontSize)
		s.editor.LineHeight = float32(preferences.EditorLineHeight)
		return
	}
	buffer := editor.NewBuffer(document.Text)
	buffer.SetLanguage(editor.LanguageFor(document.Path))
	s.editor = &editor.State{
		Buffer: buffer, SoftWrap: true,
		Font: ui.Font{Size: float32(preferences.EditorFontSize)}, LineHeight: float32(preferences.EditorLineHeight),
	}
	if !document.Dirty {
		buffer.MarkSaved()
	}
	s.editorPath = document.Path
	s.editorText = document.Text
	s.editorArea = document.Area
}

func (s *shell) chooseProject() {
	s.run(func() {
		paths, err := s.pickProject()
		if err != nil {
			s.setError(err)
			return
		}
		if len(paths) == 0 {
			return
		}
		if err := s.controller.OpenProject(context.Background(), paths[0]); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {
			s.resetSearchView()
			s.resetWorktrees()
			s.restoreWindow()
		})
	})
}

func (s *shell) openProject(path string) {
	s.run(func() {
		if err := s.controller.OpenProject(context.Background(), path); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {
			s.resetSearchView()
			s.resetWorktrees()
			s.restoreWindow()
		})
	})
}

func (s *shell) initializeProject(path string) {
	s.run(func() {
		if err := s.controller.InitializeProject(context.Background(), path); err != nil {
			s.setError(err)
			return
		}
		s.update(func() { s.resetWorktrees() })
	})
}

func (s *shell) cloneProject(source, destination string) {
	s.run(func() {
		err := s.controller.CloneProjectWithOptions(context.Background(), app.CloneOptions{
			Source:            source,
			Destination:       destination,
			RecurseSubmodules: s.cloneSubmodules,
		})
		if err != nil {
			s.setError(err)
			return
		}
		s.update(func() { s.resetWorktrees() })
	})
}

func (s *shell) openSubmoduleProject(relative string) {
	s.run(func() {
		root, err := s.controller.SubmoduleProjectRoot(context.Background(), relative)
		if err != nil {
			s.setError(err)
			return
		}
		s.update(func() {
			if s.projectWindowOpener == nil {
				s.err = fmt.Sprint(fmt.Errorf("opening %s in a new window is unavailable", relative))
				return
			}
			s.projectWindowOpener(root)
		})
	})
}

func (s *shell) openDocument(path string) {
	s.run(func() {
		if err := s.controller.OpenDocument(context.Background(), path); err != nil {
			var tooLarge *app.TextTooLargeError
			if errors.As(err, &tooLarge) {
				s.confirmOpenLargeDocument(path)
				return
			}
			s.setError(err)
			return
		}
		s.update(func() { s.selectedPath = path })
	})
}

func (s *shell) confirmOpenLargeDocument(path string) {
	confirmation, err := s.controller.RequestOpenLargeDocument(path)
	if err != nil {
		s.setError(err)
		return
	}
	if s.confirmOpenLarge == nil {
		s.controller.CancelOpenLargeDocument()
		s.setError(fmt.Errorf("open document %s: large-file confirmation is unavailable", path))
		return
	}
	confirmed, err := s.confirmOpenLarge(confirmation)
	if err != nil {
		s.controller.CancelOpenLargeDocument()
		s.setError(err)
		return
	}
	if !confirmed {
		s.controller.CancelOpenLargeDocument()
		return
	}
	if err := s.controller.ConfirmOpenLargeDocument(context.Background(), confirmation); err != nil {
		s.setError(err)
		return
	}
	s.update(func() { s.selectedPath = path })
}

func (s *shell) documentDescriptor(c *ui.Context, document app.Document) {
	t := c.Theme()
	ui.Column(c).Grow(1).FillWidth().Center().Padding(24).Gap(8).Children(func() {
		ui.Text(c, document.MediaLabel()).FontSize(22).Bold()
		ui.Text(c, document.SizeLabel()).FontSize(15).TextColor(t.TextMuted)
		ui.Text(c, s.Messages().Text(app.KeyFileNotText)).TextColor(t.TextMuted)
		ui.Text(c, document.Path).FontSize(12).TextColor(t.TextMuted)
		if ui.Button(c, s.Messages().Text(app.KeyOpenWithDefaultApp)).Clicked() {
			s.run(func() {
				if err := s.controller.OpenDocumentExternally(context.Background(), document.Path); err != nil {
					s.setError(err)
				}
			})
		}
	})
}

func (s *shell) quickOpen() {
	query := s.quickOpenQuery
	if strings.TrimSpace(query) == "" {
		s.quickOpenResults = nil
		return
	}
	s.run(func() {
		matches, err := s.controller.QuickOpen(context.Background(), query)
		if err != nil {
			s.setError(err)
			return
		}
		s.update(func() {
			if s.quickOpenQuery == query {
				s.quickOpenResults = matches
			}
		})
	})
}

func (s *shell) reveal() {
	path := s.selectedPath
	s.run(func() {
		if err := s.controller.Reveal(context.Background(), path); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) restoreWindow() {
	if s.window == nil {
		return
	}
	state := s.controller.Snapshot()
	if state.Project.Root == "" || s.restoredProject == state.Project.Root {
		return
	}
	s.restoredProject = state.Project.Root
	window := state.Window
	if window.Width > 0 && window.Height > 0 {
		s.window.SetBounds(mygo.Rectangle{X: window.X, Y: window.Y, Width: window.Width, Height: window.Height})
	}
	if window.Maximized {
		s.window.Maximize()
	}
	if window.FullScreen {
		s.window.SetFullScreen(true)
	}
}

func (s *shell) recordWindowState() {
	if s.window == nil || s.controller.Snapshot().Project.Root == "" {
		return
	}
	bounds := s.window.Bounds()
	state := app.WindowState{
		X: bounds.X, Y: bounds.Y, Width: bounds.Width, Height: bounds.Height,
		Maximized: s.window.IsMaximized(), FullScreen: s.window.IsFullScreen(),
	}
	s.run(func() {
		if err := s.controller.UpdateWindowState(state); err != nil {
			s.setError(err)
		}
	})
}

func (s *shell) requestWindowClose() {
	document := s.controller.Snapshot().Document
	text := ""
	flushEditor := s.editor != nil && s.editorPath == document.Path
	if flushEditor {
		text = s.editor.Buffer.String()
	}
	s.run(func() {
		if flushEditor {
			if err := s.controller.EditDocument(text); err != nil {
				s.setError(err)
				return
			}
		}
		closed, err := s.controller.RequestCloseWindow()
		if err != nil {
			s.setError(err)
			return
		}
		s.update(func() {
			if closed {
				s.allowWindowClose = true
				if s.host != nil {
					s.host.Close()
				}
			} else {
				s.closeDialogOpen = true
			}
		})
	})
}

func (s *shell) setSidebar(sidebar app.Sidebar) {
	s.run(func() {
		if err := s.controller.SetSidebar(sidebar); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) selectDocument(path string) {
	s.run(func() {
		if err := s.controller.SelectDocument(path); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) closeActiveDocument() {
	path := s.controller.Snapshot().Document.Path
	if path == "" {
		return
	}
	s.run(func() {
		closed, err := s.controller.RequestCloseDocument(path)
		if err != nil {
			s.setError(err)
			return
		}
		s.update(func() {
			if !closed {
				s.closeDialogOpen = true
			}
		})
	})
}

func (s *shell) resolveClose(action app.CloseAction) {
	scope := app.CloseTabScope
	if request := s.controller.Snapshot().CloseRequest; request != nil {
		scope = request.Scope
	}
	s.run(func() {
		if err := s.controller.ResolveClose(action); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {
			s.closeDialogOpen = false
			if scope == app.CloseWindowScope && action != app.CloseCancel && s.host != nil {
				s.allowWindowClose = true
				s.host.Close()
			}
		})
	})
}

func (s *shell) discardRecovery(path string) {
	s.run(func() {
		if err := s.controller.DiscardRecovery(path); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) restoreRecovery(path string) {
	s.run(func() {
		if err := s.controller.RestoreRecovery(path); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {
			s.editor = nil
			s.editorPath = ""
		})
	})
}

func (s *shell) copyPath() {
	path := s.selectedPath
	s.run(func() {
		if _, err := s.controller.CopyPath(context.Background(), path); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) delete() {
	path := s.selectedPath
	s.run(func() {
		confirmed, err := s.confirmDelete(path)
		if err != nil {
			s.setError(err)
			return
		}
		if !confirmed {
			return
		}
		if err := s.controller.Delete(context.Background(), path, true); err != nil {
			s.setError(err)
			return
		}
		s.update(func() { s.selectedPath = "" })
	})
}

func (s *shell) move() {
	path, destination := s.selectedPath, s.pathInput
	s.run(func() {
		if err := s.controller.Move(context.Background(), path, destination); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {
			s.pathInput = ""
			s.selectedPath = ""
		})
	})
}

func (s *shell) rename() {
	path, newName := s.selectedPath, s.pathInput
	s.run(func() {
		if err := s.controller.Rename(context.Background(), path, newName); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {
			s.pathInput = ""
			s.selectedPath = ""
		})
	})
}

func (s *shell) createDirectory() {
	path := s.pathInput
	s.run(func() {
		if err := s.controller.CreateDirectory(context.Background(), path); err != nil {
			s.setError(err)
			return
		}
		s.update(func() { s.pathInput = "" })
	})
}

func (s *shell) createFile() {
	path := s.pathInput
	s.run(func() {
		if err := s.controller.CreateFile(context.Background(), path); err != nil {
			s.setError(err)
			return
		}
		s.update(func() { s.pathInput = "" })
	})
}

func (s *shell) save() {
	state := s.controller.Snapshot()
	if state.Version != nil || state.CommitDiff != nil {
		return
	}
	if state.Sidebar == app.SidebarSourceControl && s.diff != nil {
		s.saveDiff()
		return
	}
	if s.editor == nil {
		return
	}
	s.flushEditor()
	s.run(func() {
		if err := s.controller.SaveDocument(context.Background()); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {
			if s.editor != nil && !s.controller.Snapshot().Document.Dirty {
				s.editor.Buffer.MarkSaved()
			}
		})
	})
}

func (s *shell) saveDiff() {
	if s.diff == nil || s.diff.New == nil || !s.diff.Editable {
		return
	}
	_ = s.controller.EditDiff(s.diff.New.String())
	s.run(func() {
		if err := s.controller.SaveDiff(context.Background()); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {
			if s.diff != nil && s.diff.New != nil && !s.controller.Snapshot().Document.Dirty {
				s.diff.New.MarkSaved()
			}
		})
	})
}

func (s *shell) setError(err error) {
	s.update(func() { s.err = fmt.Sprint(err) })
}
