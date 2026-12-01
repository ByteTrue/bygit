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
	KeyNoUpstream                    MessageKey = "KeyNoUpstream"
	KeyUpstream                      MessageKey = "KeyUpstream"
	KeyRemoteName                    MessageKey = "KeyRemoteName"
	KeyRemoteURL                     MessageKey = "KeyRemoteURL"
	KeyRemoteURLPlaceholder          MessageKey = "KeyRemoteURLPlaceholder"
	KeyAddRemote                     MessageKey = "KeyAddRemote"
	KeyFetchAll                      MessageKey = "KeyFetchAll"
	KeyFetchName                     MessageKey = "KeyFetchName"
	KeySetURLName                    MessageKey = "KeySetURLName"
	KeyFetchPruneName                MessageKey = "KeyFetchPruneName"
	KeyRenameName                    MessageKey = "KeyRenameName"
	KeyRemoveName                    MessageKey = "KeyRemoveName"
	KeyRemoteBranches                MessageKey = "KeyRemoteBranches"
	KeyDeleteRemoteBranchName        MessageKey = "KeyDeleteRemoteBranchName"
	KeyRemoteBranch                  MessageKey = "KeyRemoteBranch"
	KeyCurrentBranchPlaceholder      MessageKey = "KeyCurrentBranchPlaceholder"
	KeySetUpstream                   MessageKey = "KeySetUpstream"
	KeyForceWithLease                MessageKey = "KeyForceWithLease"
	KeyFollowTags                    MessageKey = "KeyFollowTags"
	KeyAnnotatedTagsHint             MessageKey = "KeyAnnotatedTagsHint"
	KeyPull                          MessageKey = "KeyPull"
	KeyPullRebase                    MessageKey = "KeyPullRebase"
	KeyPush                          MessageKey = "KeyPush"
	KeySync                          MessageKey = "KeySync"
	KeySyncRebase                    MessageKey = "KeySyncRebase"
	KeyPublishBranch                 MessageKey = "KeyPublishBranch"
	KeyCancelRemoteOperation         MessageKey = "KeyCancelRemoteOperation"
	KeyChangeRemoteURL               MessageKey = "KeyChangeRemoteURL"
	KeyRenameRemoteTo                MessageKey = "KeyRenameRemoteTo"
	KeyRemoveRemoteName              MessageKey = "KeyRemoveRemoteName"
	KeyRefreshWorktrees              MessageKey = "KeyRefreshWorktrees"
	KeyWorktreePath                  MessageKey = "KeyWorktreePath"
	KeyWorktreePathPlaceholder       MessageKey = "KeyWorktreePathPlaceholder"
	KeyWorktreeBranch                MessageKey = "KeyWorktreeBranch"
	KeyWorktreeBranchPlaceholder     MessageKey = "KeyWorktreeBranchPlaceholder"
	KeyAddWorktree                   MessageKey = "KeyAddWorktree"
	KeyWorktreeName                  MessageKey = "KeyWorktreeName"
	KeyOpenWorktree                  MessageKey = "KeyOpenWorktree"
	KeyRemoveWorktree                MessageKey = "KeyRemoveWorktree"
	KeyForceRemoveWorktree           MessageKey = "KeyForceRemoveWorktree"
	KeyMigrateChangesToTarget        MessageKey = "KeyMigrateChangesToTarget"
	KeyDetachedWorktree              MessageKey = "KeyDetachedWorktree"
	KeyWorktreeCurrent               MessageKey = "KeyWorktreeCurrent"
	KeyWorktreeMain                  MessageKey = "KeyWorktreeMain"
	KeyWorktreeDetached              MessageKey = "KeyWorktreeDetached"
	KeyLocked                        MessageKey = "KeyLocked"
	KeyLockedReason                  MessageKey = "KeyLockedReason"
	KeyPrunable                      MessageKey = "KeyPrunable"
	KeyMissing                       MessageKey = "KeyMissing"
	KeyUncommittedChanges            MessageKey = "KeyUncommittedChanges"
	KeyStatusError                   MessageKey = "KeyStatusError"
	KeyClean                         MessageKey = "KeyClean"
	KeyOpenWorktreeUnavailable       MessageKey = "KeyOpenWorktreeUnavailable"
	KeyWorkingTreeNotCommitted       MessageKey = "KeyWorkingTreeNotCommitted"
	KeyBackToHistory                 MessageKey = "KeyBackToHistory"
	KeyReadOnlyVersion               MessageKey = "KeyReadOnlyVersion"
	KeySource                        MessageKey = "KeySource"
	KeyPreview                       MessageKey = "KeyPreview"
	KeySplit                         MessageKey = "KeySplit"
	KeyInline                        MessageKey = "KeyInline"
	KeyBlamePath                     MessageKey = "KeyBlamePath"
	KeyNoLinesToBlame                MessageKey = "KeyNoLinesToBlame"
	KeyWorkingTreeBasedOn            MessageKey = "KeyWorkingTreeBasedOn"
	KeyBlameDiff                     MessageKey = "KeyBlameDiff"
	KeyBaseDiff                      MessageKey = "KeyBaseDiff"
	KeyMultiDiff                     MessageKey = "KeyMultiDiff"
	KeyNoChanges                     MessageKey = "KeyNoChanges"
	KeyOpenPath                      MessageKey = "KeyOpenPath"
	KeyCommitDiff                    MessageKey = "KeyCommitDiff"
	KeyCompareWithMergeBase          MessageKey = "KeyCompareWithMergeBase"
	KeyCompareWithBase               MessageKey = "KeyCompareWithBase"
	KeyNoChangesForPath              MessageKey = "KeyNoChangesForPath"
	KeyBinaryNoTextDiff              MessageKey = "KeyBinaryNoTextDiff"
	KeyStatusAdded                   MessageKey = "KeyStatusAdded"
	KeyStatusModified                MessageKey = "KeyStatusModified"
	KeyStatusDeleted                 MessageKey = "KeyStatusDeleted"
	KeyStatusRenamed                 MessageKey = "KeyStatusRenamed"
	KeyStatusCopied                  MessageKey = "KeyStatusCopied"
	KeyStatusTypeChanged             MessageKey = "KeyStatusTypeChanged"
	KeyStatusConflict                MessageKey = "KeyStatusConflict"
	KeyStatusChanged                 MessageKey = "KeyStatusChanged"
	KeyProjectSearch                 MessageKey = "KeyProjectSearch"
	KeySearchMenu                    MessageKey = "KeySearchMenu"
	KeyFindInProject                 MessageKey = "KeyFindInProject"
	KeySearchQuery                   MessageKey = "KeySearchQuery"
	KeySearchInProjectPlaceholder    MessageKey = "KeySearchInProjectPlaceholder"
	KeyReplacement                   MessageKey = "KeyReplacement"
	KeyReplacementPlaceholder        MessageKey = "KeyReplacementPlaceholder"
	KeyFind                          MessageKey = "KeyFind"
	KeyFindInFile                    MessageKey = "KeyFindInFile"
	KeyReplaceNext                   MessageKey = "KeyReplaceNext"
	KeyReplaceAllInFile              MessageKey = "KeyReplaceAllInFile"
	KeyReplaceAllInProject           MessageKey = "KeyReplaceAllInProject"
	KeySkipped                       MessageKey = "KeySkipped"
	KeyEnterSearchQuery              MessageKey = "KeyEnterSearchQuery"
	KeySearching                     MessageKey = "KeySearching"
	KeySearchFailed                  MessageKey = "KeySearchFailed"
	KeySearchMatchesFiles            MessageKey = "KeySearchMatchesFiles"
	KeySearchMatchesFile             MessageKey = "KeySearchMatchesFile"
	KeyReplacedNextMatch             MessageKey = "KeyReplacedNextMatch"
	KeyNoFurtherMatch                MessageKey = "KeyNoFurtherMatch"
	KeyReplacedMatchesFile           MessageKey = "KeyReplacedMatchesFile"
	KeyReplacedMatchesFiles          MessageKey = "KeyReplacedMatchesFiles"
	KeyMergeEditorResultClosed       MessageKey = "KeyMergeEditorResultClosed"
	KeyMergeEditor                   MessageKey = "KeyMergeEditor"
	KeyMergeUnresolved               MessageKey = "KeyMergeUnresolved"
	KeyNoConflictMarkers             MessageKey = "KeyNoConflictMarkers"
	KeyUnresolvedMarkersRemain       MessageKey = "KeyUnresolvedMarkersRemain"
	KeySaveResult                    MessageKey = "KeySaveResult"
	KeyDiscardResult                 MessageKey = "KeyDiscardResult"
	KeyMarkResolved                  MessageKey = "KeyMarkResolved"
	KeyBaseCommonAncestor            MessageKey = "KeyBaseCommonAncestor"
	KeyNotPresentSuffix              MessageKey = "KeyNotPresentSuffix"
	KeyNoCommonBase                  MessageKey = "KeyNoCommonBase"
	KeyCurrentOurs                   MessageKey = "KeyCurrentOurs"
	KeyIncomingTheirs                MessageKey = "KeyIncomingTheirs"
	KeyDeletedInVersion              MessageKey = "KeyDeletedInVersion"
	KeyResultEditable                MessageKey = "KeyResultEditable"
	KeyConflicts                     MessageKey = "KeyConflicts"
	KeyDeletionResolutionHint        MessageKey = "KeyDeletionResolutionHint"
	KeyResolveDeletedCurrent         MessageKey = "KeyResolveDeletedCurrent"
	KeyResolveDeletedIncoming        MessageKey = "KeyResolveDeletedIncoming"
	KeyKeepCurrentVersion            MessageKey = "KeyKeepCurrentVersion"
	KeyKeepIncomingVersion           MessageKey = "KeyKeepIncomingVersion"
	KeyNoMarkerRegions               MessageKey = "KeyNoMarkerRegions"
	KeyConflictHeader                MessageKey = "KeyConflictHeader"
	KeyAcceptCurrent                 MessageKey = "KeyAcceptCurrent"
	KeyAcceptIncoming                MessageKey = "KeyAcceptIncoming"
	KeyAcceptBoth                    MessageKey = "KeyAcceptBoth"
	KeyAcceptBase                    MessageKey = "KeyAcceptBase"
	KeyUpdatingConflictState         MessageKey = "KeyUpdatingConflictState"
	KeyDeletedSuffix                 MessageKey = "KeyDeletedSuffix"
	KeyWorktrees                     MessageKey = "KeyWorktrees"
	KeyMultiDiffPlain                MessageKey = "KeyMultiDiffPlain"
	KeyRemotes                       MessageKey = "KeyRemotes"
	KeyCurrentBranchLabel            MessageKey = "KeyCurrentBranchLabel"
	KeySubmodules                    MessageKey = "KeySubmodules"
	KeySubmoduleLabel                MessageKey = "KeySubmoduleLabel"
	KeyOpenAsProject                 MessageKey = "KeyOpenAsProject"
	KeyBranchName                    MessageKey = "KeyBranchName"
	KeyNewOrRenamedBranch            MessageKey = "KeyNewOrRenamedBranch"
	KeyStartPoint                    MessageKey = "KeyStartPoint"
	KeyBranchTagOrRemote             MessageKey = "KeyBranchTagOrRemote"
	KeyCreateOnly                    MessageKey = "KeyCreateOnly"
	KeyNewBranch                     MessageKey = "KeyNewBranch"
	KeyRenameCurrent                 MessageKey = "KeyRenameCurrent"
	KeyContinueMerge                 MessageKey = "KeyContinueMerge"
	KeyAbortMerge                    MessageKey = "KeyAbortMerge"
	KeyMergeInProgress               MessageKey = "KeyMergeInProgress"
	KeyAllConflictsResolved          MessageKey = "KeyAllConflictsResolved"
	KeyMergeRevision                 MessageKey = "KeyMergeRevision"
	KeyBranchTagOrCommit             MessageKey = "KeyBranchTagOrCommit"
	KeyFastForwardOnly               MessageKey = "KeyFastForwardOnly"
	KeyNoFastForward                 MessageKey = "KeyNoFastForward"
	KeySquash                        MessageKey = "KeySquash"
	KeyMergeNoVerify                 MessageKey = "KeyMergeNoVerify"
	KeyMerge                         MessageKey = "KeyMerge"
	KeyCancelMerge                   MessageKey = "KeyCancelMerge"
	KeyDeleteBranchButton            MessageKey = "KeyDeleteBranchButton"
	KeyHistory                       MessageKey = "KeyHistory"
	KeyTags                          MessageKey = "KeyTags"
	KeyFileHistory                   MessageKey = "KeyFileHistory"
	KeyBlame                         MessageKey = "KeyBlame"
	KeyMergeEllipsis                 MessageKey = "KeyMergeEllipsis"
	KeyRebaseOnto                    MessageKey = "KeyRebaseOnto"
	KeyTargetBranchOrCommit          MessageKey = "KeyTargetBranchOrCommit"
	KeyHeadOrCommit                  MessageKey = "KeyHeadOrCommit"
	KeyCherryPickCommit              MessageKey = "KeyCherryPickCommit"
	KeyCommitToApply                 MessageKey = "KeyCommitToApply"
	KeyCherryPick                    MessageKey = "KeyCherryPick"
	KeyCherryPickName                MessageKey = "KeyCherryPickName"
	KeyPausedOperation               MessageKey = "KeyPausedOperation"
	KeyContinueOperation             MessageKey = "KeyContinueOperation"
	KeySkipOperation                 MessageKey = "KeySkipOperation"
	KeyAbortOperation                MessageKey = "KeyAbortOperation"
	KeyHistoryPath                   MessageKey = "KeyHistoryPath"
	KeyProjectRelativeFile           MessageKey = "KeyProjectRelativeFile"
	KeyNoHistoryForFile              MessageKey = "KeyNoHistoryForFile"
	KeyCommitGraph                   MessageKey = "KeyCommitGraph"
	KeySelectedRevision              MessageKey = "KeySelectedRevision"
	KeyCompareWith                   MessageKey = "KeyCompareWith"
	KeyBranchTagOrRef                MessageKey = "KeyBranchTagOrRef"
	KeyCompare                       MessageKey = "KeyCompare"
	KeyMergeBase                     MessageKey = "KeyMergeBase"
	KeyRoot                          MessageKey = "KeyRoot"
	KeyParents                       MessageKey = "KeyParents"
	KeyRefs                          MessageKey = "KeyRefs"
	KeyDiffRevision                  MessageKey = "KeyDiffRevision"
	KeyVersionRevision               MessageKey = "KeyVersionRevision"
	KeyTagName                       MessageKey = "KeyTagName"
	KeyTagTarget                     MessageKey = "KeyTagTarget"
	KeyTagMessage                    MessageKey = "KeyTagMessage"
	KeyEmptyLightweight              MessageKey = "KeyEmptyLightweight"
	KeyRemote                        MessageKey = "KeyRemote"
	KeyCreateTag                     MessageKey = "KeyCreateTag"
	KeyPushAllTagsTo                 MessageKey = "KeyPushAllTagsTo"
	KeyLightweight                   MessageKey = "KeyLightweight"
	KeyAnnotated                     MessageKey = "KeyAnnotated"
	KeyTagDiff                       MessageKey = "KeyTagDiff"
	KeyDeleteTagName                 MessageKey = "KeyDeleteTagName"
	KeyPushTagName                   MessageKey = "KeyPushTagName"
	KeyDeleteRemoteTagName           MessageKey = "KeyDeleteRemoteTagName"
	KeyNotGitRepository              MessageKey = "KeyNotGitRepository"
	KeyCommitMessage                 MessageKey = "KeyCommitMessage"
	KeyMessage                       MessageKey = "KeyMessage"
	KeyCommitAll                     MessageKey = "KeyCommitAll"
	KeyAmend                         MessageKey = "KeyAmend"
	KeyEmpty                         MessageKey = "KeyEmpty"
	KeyNoVerify                      MessageKey = "KeyNoVerify"
	KeySignOff                       MessageKey = "KeySignOff"
	KeyCommit                        MessageKey = "KeyCommit"
	KeyUndoCommit                    MessageKey = "KeyUndoCommit"
	KeyStashMessage                  MessageKey = "KeyStashMessage"
	KeyOptionalMessage               MessageKey = "KeyOptionalMessage"
	KeyStagedChangesOnly             MessageKey = "KeyStagedChangesOnly"
	KeyIncludeUntracked              MessageKey = "KeyIncludeUntracked"
	KeyStash                         MessageKey = "KeyStash"
	KeyStageAll                      MessageKey = "KeyStageAll"
	KeyUnstageAll                    MessageKey = "KeyUnstageAll"
	KeyReadingGitStatus              MessageKey = "KeyReadingGitStatus"
	KeyStashes                       MessageKey = "KeyStashes"
	KeyDeleteAllStashes              MessageKey = "KeyDeleteAllStashes"
	KeyLoadingStashDiff              MessageKey = "KeyLoadingStashDiff"
	KeySelectChangeToReview          MessageKey = "KeySelectChangeToReview"
	KeyApplyStash                    MessageKey = "KeyApplyStash"
	KeyPopStash                      MessageKey = "KeyPopStash"
	KeyDeleteStash                   MessageKey = "KeyDeleteStash"
	KeyExpandUnchanged               MessageKey = "KeyExpandUnchanged"
	KeyCollapseUnchanged             MessageKey = "KeyCollapseUnchanged"
	KeyIgnoreWhitespace              MessageKey = "KeyIgnoreWhitespace"
	KeyExpandContext                 MessageKey = "KeyExpandContext"
	KeySaveDiff                      MessageKey = "KeySaveDiff"
	KeyStage                         MessageKey = "KeyStage"
	KeyUnstage                       MessageKey = "KeyUnstage"
	KeyDiscard                       MessageKey = "KeyDiscard"
	KeyLoadingMergeEditor            MessageKey = "KeyLoadingMergeEditor"
	KeyLoadingDiff                   MessageKey = "KeyLoadingDiff"
	KeyStageHunk                     MessageKey = "KeyStageHunk"
	KeyStageLines                    MessageKey = "KeyStageLines"
	KeyUnstageHunk                   MessageKey = "KeyUnstageHunk"
	KeyUnstageLines                  MessageKey = "KeyUnstageLines"
	KeyDiscardHunk                   MessageKey = "KeyDiscardHunk"
	KeyDiscardLines                  MessageKey = "KeyDiscardLines"
	KeyDiscardChangesTitle           MessageKey = "KeyDiscardChangesTitle"
	KeyDiscardSelectedLinesTitle     MessageKey = "KeyDiscardSelectedLinesTitle"
	KeyWorkingTreeArea               MessageKey = "KeyWorkingTreeArea"
	KeyStagedArea                    MessageKey = "KeyStagedArea"
	KeyUntrackedArea                 MessageKey = "KeyUntrackedArea"
	KeyStashedArea                   MessageKey = "KeyStashedArea"
	KeyChangesArea                   MessageKey = "KeyChangesArea"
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
	KeyNoUpstream:                    "No upstream for %s; choose a remote and branch, then Publish Branch.",
	KeyUpstream:                      "Upstream: %s",
	KeyRemoteName:                    "Remote name",
	KeyRemoteURL:                     "Remote URL",
	KeyRemoteURLPlaceholder:          "https://… or ../remote.git",
	KeyAddRemote:                     "Add Remote",
	KeyFetchAll:                      "Fetch All",
	KeyFetchName:                     "Fetch %s",
	KeySetURLName:                    "Set URL %s",
	KeyFetchPruneName:                "Fetch (Prune) %s",
	KeyRenameName:                    "Rename %s",
	KeyRemoveName:                    "Remove %s",
	KeyRemoteBranches:                "Remote branches",
	KeyDeleteRemoteBranchName:        "Delete %s/%s",
	KeyRemoteBranch:                  "Remote branch",
	KeyCurrentBranchPlaceholder:      "Current branch",
	KeySetUpstream:                   "Set upstream",
	KeyForceWithLease:                "Force with lease",
	KeyFollowTags:                    "Follow tags",
	KeyAnnotatedTagsHint:             "Branches push only annotated tags reachable from the pushed branch.",
	KeyPull:                          "Pull",
	KeyPullRebase:                    "Pull (Rebase)",
	KeyPush:                          "Push",
	KeySync:                          "Sync",
	KeySyncRebase:                    "Sync (Rebase)",
	KeyPublishBranch:                 "Publish Branch",
	KeyCancelRemoteOperation:         "Cancel Remote Operation",
	KeyChangeRemoteURL:               "Change %s URL?",
	KeyRenameRemoteTo:                "Rename %s to %s?",
	KeyRemoveRemoteName:              "Remove %s?",
	KeyRefreshWorktrees:              "Refresh Worktrees",
	KeyWorktreePath:                  "Worktree path",
	KeyWorktreePathPlaceholder:       "Absolute path outside this Project",
	KeyWorktreeBranch:                "Worktree branch",
	KeyWorktreeBranchPlaceholder:     "Existing local branch",
	KeyAddWorktree:                   "Add Worktree",
	KeyWorktreeName:                  "Worktree %s",
	KeyOpenWorktree:                  "Open Worktree",
	KeyRemoveWorktree:                "Remove Worktree",
	KeyForceRemoveWorktree:           "Force Remove Worktree",
	KeyMigrateChangesToTarget:        "Migrate Changes to Target",
	KeyDetachedWorktree:              "(detached %s)",
	KeyWorktreeCurrent:               "current",
	KeyWorktreeMain:                  "main",
	KeyWorktreeDetached:              "detached",
	KeyLocked:                        "locked",
	KeyLockedReason:                  "locked: %s",
	KeyPrunable:                      "prunable",
	KeyMissing:                       "missing",
	KeyUncommittedChanges:            "uncommitted changes",
	KeyStatusError:                   "status error",
	KeyClean:                         "clean",
	KeyOpenWorktreeUnavailable:       "Open worktree: Project window support is unavailable",
	KeyWorkingTreeNotCommitted:       "Working tree · not committed",
	KeyBackToHistory:                 "Back to History",
	KeyReadOnlyVersion:               "Read-only version %s at %s",
	KeySource:                        "Source",
	KeyPreview:                       "Preview",
	KeySplit:                         "Split",
	KeyInline:                        "Inline",
	KeyBlamePath:                     "Blame %s",
	KeyNoLinesToBlame:                "No lines to blame",
	KeyWorkingTreeBasedOn:            "Working tree · based on %s",
	KeyBlameDiff:                     "Blame diff %s",
	KeyBaseDiff:                      "Base diff %s",
	KeyMultiDiff:                     "Multi-Diff · %d files",
	KeyNoChanges:                     "No changes",
	KeyOpenPath:                      "Open %s",
	KeyCommitDiff:                    "Commit diff %s · first-parent comparison",
	KeyCompareWithMergeBase:          "Compare %s with merge base of %s · base %s",
	KeyCompareWithBase:               "Compare %s with %s · base %s",
	KeyNoChangesForPath:              "No changes for this path",
	KeyBinaryNoTextDiff:              "Binary file; no text diff is available.",
	KeyStatusAdded:                   "added",
	KeyStatusModified:                "modified",
	KeyStatusDeleted:                 "deleted",
	KeyStatusRenamed:                 "renamed",
	KeyStatusCopied:                  "copied",
	KeyStatusTypeChanged:             "type changed",
	KeyStatusConflict:                "conflict",
	KeyStatusChanged:                 "changed",
	KeyProjectSearch:                 "Project Search",
	KeySearchMenu:                    "Search",
	KeyFindInProject:                 "Find in Project…",
	KeySearchQuery:                   "Search query",
	KeySearchInProjectPlaceholder:    "Search in Project",
	KeyReplacement:                   "Replacement",
	KeyReplacementPlaceholder:        "Replacement text",
	KeyFind:                          "Find",
	KeyFindInFile:                    "Find in File",
	KeyReplaceNext:                   "Replace Next",
	KeyReplaceAllInFile:              "Replace All in File",
	KeyReplaceAllInProject:           "Replace All in Project",
	KeySkipped:                       "Skipped %s: %s",
	KeyEnterSearchQuery:              "Enter a search query.",
	KeySearching:                     "Searching…",
	KeySearchFailed:                  "Search failed.",
	KeySearchMatchesFiles:            "%d matches in %d files; %d skipped",
	KeySearchMatchesFile:             "%d matches in this file",
	KeyReplacedNextMatch:             "Replaced next match; Save to write the file.",
	KeyNoFurtherMatch:                "No further match in this file.",
	KeyReplacedMatchesFile:           "Replaced %d matches in this file; Save to write it.",
	KeyReplacedMatchesFiles:          "Replaced %d matches in %d files; %d unsaved; %d failed; %d skipped",
	KeyMergeEditorResultClosed:       "The Merge Editor result is no longer open.",
	KeyMergeEditor:                   "Merge Editor",
	KeyMergeUnresolved:               "%d unresolved",
	KeyNoConflictMarkers:             "No conflict markers",
	KeyUnresolvedMarkersRemain:       "Unresolved markers remain",
	KeySaveResult:                    "Save Result",
	KeyDiscardResult:                 "Discard Result",
	KeyMarkResolved:                  "Mark Resolved",
	KeyBaseCommonAncestor:            "Base (common ancestor)",
	KeyNotPresentSuffix:              " — not present",
	KeyNoCommonBase:                  "No common base version.",
	KeyCurrentOurs:                   "Current (ours)",
	KeyIncomingTheirs:                "Incoming (theirs)",
	KeyDeletedInVersion:              "Deleted in this version.",
	KeyResultEditable:                "Result — editable",
	KeyConflicts:                     "Conflicts",
	KeyDeletionResolutionHint:        "One version deleted this file. Resolve the deletion explicitly; completing an empty result is refused.",
	KeyResolveDeletedCurrent:         "Resolve as Deleted (current)",
	KeyResolveDeletedIncoming:        "Resolve as Deleted (incoming)",
	KeyKeepCurrentVersion:            "Keep Current Version",
	KeyKeepIncomingVersion:           "Keep Incoming Version",
	KeyNoMarkerRegions:               "No marker-delimited regions remain. Review the Result, then save or complete.",
	KeyConflictHeader:                "#%d · lines %d–%d",
	KeyAcceptCurrent:                 "Accept Current #%d",
	KeyAcceptIncoming:                "Accept Incoming #%d",
	KeyAcceptBoth:                    "Accept Both #%d",
	KeyAcceptBase:                    "Accept Base #%d",
	KeyUpdatingConflictState:         "Updating Git conflict state…",
	KeyDeletedSuffix:                 " — deleted",
	KeyWorktrees:                     "Worktrees",
	KeyMultiDiffPlain:                "Multi-Diff",
	KeyRemotes:                       "Remotes",
	KeyCurrentBranchLabel:            "Current: %s",
	KeySubmodules:                    "Submodules",
	KeySubmoduleLabel:                "Submodule: %s",
	KeyOpenAsProject:                 "Open as Project",
	KeyBranchName:                    "Branch name",
	KeyNewOrRenamedBranch:            "New or renamed branch",
	KeyStartPoint:                    "Start point",
	KeyBranchTagOrRemote:             "Branch, tag, or remote",
	KeyCreateOnly:                    "Create only",
	KeyNewBranch:                     "New Branch",
	KeyRenameCurrent:                 "Rename Current",
	KeyContinueMerge:                 "Continue Merge",
	KeyAbortMerge:                    "Abort Merge",
	KeyMergeInProgress:               "Merge in progress: %s",
	KeyAllConflictsResolved:          "All conflicts resolved. Commit the merge or choose Continue Merge to finish.",
	KeyMergeRevision:                 "Merge revision",
	KeyBranchTagOrCommit:             "Branch, tag, or commit",
	KeyFastForwardOnly:               "Fast-forward only",
	KeyNoFastForward:                 "No fast-forward",
	KeySquash:                        "Squash",
	KeyMergeNoVerify:                 "Merge No Verify",
	KeyMerge:                         "Merge",
	KeyCancelMerge:                   "Cancel Merge",
	KeyDeleteBranchButton:            "Delete %s",
	KeyHistory:                       "History",
	KeyTags:                          "Tags",
	KeyFileHistory:                   "File History",
	KeyBlame:                         "Blame",
	KeyMergeEllipsis:                 "Merge…",
	KeyRebaseOnto:                    "Rebase onto",
	KeyTargetBranchOrCommit:          "Target branch or commit",
	KeyHeadOrCommit:                  "HEAD or commit",
	KeyCherryPickCommit:              "Cherry-pick commit",
	KeyCommitToApply:                 "Commit to apply",
	KeyCherryPick:                    "Cherry Pick",
	KeyCherryPickName:                "Cherry-pick",
	KeyPausedOperation:               "%s paused: %s",
	KeyContinueOperation:             "Continue %s",
	KeySkipOperation:                 "Skip %s",
	KeyAbortOperation:                "Abort %s",
	KeyHistoryPath:                   "History path",
	KeyProjectRelativeFile:           "Project-relative file",
	KeyNoHistoryForFile:              "No history for this file",
	KeyCommitGraph:                   "Commit Graph",
	KeySelectedRevision:              "Selected %s",
	KeyCompareWith:                   "Compare with",
	KeyBranchTagOrRef:                "Branch, tag, or ref",
	KeyCompare:                       "Compare",
	KeyMergeBase:                     "Merge Base",
	KeyRoot:                          "root",
	KeyParents:                       "%s · Parents: %s",
	KeyRefs:                          "Refs: %s",
	KeyDiffRevision:                  "Diff %s",
	KeyVersionRevision:               "Version %s",
	KeyTagName:                       "Tag name",
	KeyTagTarget:                     "Tag target",
	KeyTagMessage:                    "Tag message",
	KeyEmptyLightweight:              "Empty = lightweight",
	KeyRemote:                        "Remote",
	KeyCreateTag:                     "Create Tag",
	KeyPushAllTagsTo:                 "Push all tags to %s",
	KeyLightweight:                   "lightweight",
	KeyAnnotated:                     "annotated",
	KeyTagDiff:                       "Tag diff %s",
	KeyDeleteTagName:                 "Delete tag %s",
	KeyPushTagName:                   "Push tag %s",
	KeyDeleteRemoteTagName:           "Delete remote tag %s",
	KeyNotGitRepository:              "This Project is not a Git repository.",
	KeyCommitMessage:                 "Commit message",
	KeyMessage:                       "Message",
	KeyCommitAll:                     "Commit All",
	KeyAmend:                         "Amend",
	KeyEmpty:                         "Empty",
	KeyNoVerify:                      "No Verify",
	KeySignOff:                       "Sign-off",
	KeyCommit:                        "Commit",
	KeyUndoCommit:                    "Undo Commit",
	KeyStashMessage:                  "Stash message",
	KeyOptionalMessage:               "Optional message",
	KeyStagedChangesOnly:             "Staged changes only",
	KeyIncludeUntracked:              "Include untracked",
	KeyStash:                         "Stash",
	KeyStageAll:                      "Stage All",
	KeyUnstageAll:                    "Unstage All",
	KeyReadingGitStatus:              "Reading Git status…",
	KeyStashes:                       "Stashes",
	KeyDeleteAllStashes:              "Delete All Stashes",
	KeyLoadingStashDiff:              "Loading stash diff…",
	KeySelectChangeToReview:          "Select a change to review",
	KeyApplyStash:                    "Apply Stash",
	KeyPopStash:                      "Pop Stash",
	KeyDeleteStash:                   "Delete Stash",
	KeyExpandUnchanged:               "Expand unchanged",
	KeyCollapseUnchanged:             "Collapse unchanged",
	KeyIgnoreWhitespace:              "Ignore whitespace",
	KeyExpandContext:                 "Expand context",
	KeySaveDiff:                      "Save Diff",
	KeyStage:                         "Stage",
	KeyUnstage:                       "Unstage",
	KeyDiscard:                       "Discard",
	KeyLoadingMergeEditor:            "Loading Merge Editor…",
	KeyLoadingDiff:                   "Loading diff…",
	KeyStageHunk:                     "Stage Hunk",
	KeyStageLines:                    "Stage Lines",
	KeyUnstageHunk:                   "Unstage Hunk",
	KeyUnstageLines:                  "Unstage Lines",
	KeyDiscardHunk:                   "Discard Hunk",
	KeyDiscardLines:                  "Discard Lines",
	KeyDiscardChangesTitle:           "Discard changes?",
	KeyDiscardSelectedLinesTitle:     "Discard selected lines?",
	KeyWorkingTreeArea:               "Working Tree",
	KeyStagedArea:                    "Staged",
	KeyUntrackedArea:                 "Untracked",
	KeyStashedArea:                   "Stashed",
	KeyChangesArea:                   "Changes",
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
	KeyNoUpstream:                    "当前分支 %s 没有上游；请选择远程和分支，然后发布分支。",
	KeyUpstream:                      "上游：%s",
	KeyRemoteName:                    "远程名称",
	KeyRemoteURL:                     "远程 URL",
	KeyRemoteURLPlaceholder:          "https://… 或 ../remote.git",
	KeyAddRemote:                     "添加远程",
	KeyFetchAll:                      "获取全部",
	KeyFetchName:                     "获取 %s",
	KeySetURLName:                    "设置 %s 的 URL",
	KeyFetchPruneName:                "获取（修剪）%s",
	KeyRenameName:                    "重命名 %s",
	KeyRemoveName:                    "移除 %s",
	KeyRemoteBranches:                "远程分支",
	KeyDeleteRemoteBranchName:        "删除 %s/%s",
	KeyRemoteBranch:                  "远程分支",
	KeyCurrentBranchPlaceholder:      "当前分支",
	KeySetUpstream:                   "设置上游",
	KeyForceWithLease:                "使用租约强制",
	KeyFollowTags:                    "跟随标签",
	KeyAnnotatedTagsHint:             "分支推送仅会推送从被推送分支可达的附注标签。",
	KeyPull:                          "拉取",
	KeyPullRebase:                    "拉取（变基）",
	KeyPush:                          "推送",
	KeySync:                          "同步",
	KeySyncRebase:                    "同步（变基）",
	KeyPublishBranch:                 "发布分支",
	KeyCancelRemoteOperation:         "取消远程操作",
	KeyChangeRemoteURL:               "更改 %s 的 URL？",
	KeyRenameRemoteTo:                "将 %s 重命名为 %s？",
	KeyRemoveRemoteName:              "移除 %s？",
	KeyRefreshWorktrees:              "刷新工作树",
	KeyWorktreePath:                  "工作树路径",
	KeyWorktreePathPlaceholder:       "此项目外的绝对路径",
	KeyWorktreeBranch:                "工作树分支",
	KeyWorktreeBranchPlaceholder:     "现有本地分支",
	KeyAddWorktree:                   "添加工作树",
	KeyWorktreeName:                  "工作树 %s",
	KeyOpenWorktree:                  "打开工作树",
	KeyRemoveWorktree:                "移除工作树",
	KeyForceRemoveWorktree:           "强制移除工作树",
	KeyMigrateChangesToTarget:        "将更改迁移到目标",
	KeyDetachedWorktree:              "（分离头指针 %s）",
	KeyWorktreeCurrent:               "当前",
	KeyWorktreeMain:                  "主",
	KeyWorktreeDetached:              "分离头指针",
	KeyLocked:                        "已锁定",
	KeyLockedReason:                  "已锁定：%s",
	KeyPrunable:                      "可修剪",
	KeyMissing:                       "缺失",
	KeyUncommittedChanges:            "未提交的更改",
	KeyStatusError:                   "状态错误",
	KeyClean:                         "干净",
	KeyOpenWorktreeUnavailable:       "打开工作树：项目窗口支持不可用",
	KeyWorkingTreeNotCommitted:       "工作树 · 未提交",
	KeyBackToHistory:                 "返回历史",
	KeyReadOnlyVersion:               "只读版本 %s（%s）",
	KeySource:                        "源码",
	KeyPreview:                       "预览",
	KeySplit:                         "拆分",
	KeyInline:                        "内联",
	KeyBlamePath:                     "追溯 %s",
	KeyNoLinesToBlame:                "没有可追溯的行",
	KeyWorkingTreeBasedOn:            "工作树 · 基于 %s",
	KeyBlameDiff:                     "追溯差异 %s",
	KeyBaseDiff:                      "基础差异 %s",
	KeyMultiDiff:                     "多重差异 · %d 个文件",
	KeyNoChanges:                     "没有更改",
	KeyOpenPath:                      "打开 %s",
	KeyCommitDiff:                    "提交差异 %s · 第一父提交比较",
	KeyCompareWithMergeBase:          "比较 %s 与 %s 的合并基础 · 基础 %s",
	KeyCompareWithBase:               "比较 %s 与 %s · 基础 %s",
	KeyNoChangesForPath:              "此路径没有更改",
	KeyBinaryNoTextDiff:              "二进制文件；没有可用的文本差异。",
	KeyStatusAdded:                   "已添加",
	KeyStatusModified:                "已修改",
	KeyStatusDeleted:                 "已删除",
	KeyStatusRenamed:                 "已重命名",
	KeyStatusCopied:                  "已复制",
	KeyStatusTypeChanged:             "类型已更改",
	KeyStatusConflict:                "冲突",
	KeyStatusChanged:                 "已更改",
	KeyProjectSearch:                 "项目搜索",
	KeySearchMenu:                    "搜索",
	KeyFindInProject:                 "在项目中查找…",
	KeySearchQuery:                   "搜索查询",
	KeySearchInProjectPlaceholder:    "在项目中搜索",
	KeyReplacement:                   "替换",
	KeyReplacementPlaceholder:        "替换文本",
	KeyFind:                          "查找",
	KeyFindInFile:                    "在文件中查找",
	KeyReplaceNext:                   "替换下一个",
	KeyReplaceAllInFile:              "在文件中全部替换",
	KeyReplaceAllInProject:           "在项目中全部替换",
	KeySkipped:                       "已跳过 %s：%s",
	KeyEnterSearchQuery:              "请输入搜索查询。",
	KeySearching:                     "正在搜索…",
	KeySearchFailed:                  "搜索失败。",
	KeySearchMatchesFiles:            "在 %d 个文件中有 %d 处匹配；已跳过 %d 处",
	KeySearchMatchesFile:             "此文件中有 %d 处匹配",
	KeyReplacedNextMatch:             "已替换下一个匹配；保存以写入文件。",
	KeyNoFurtherMatch:                "此文件中没有更多匹配。",
	KeyReplacedMatchesFile:           "已替换此文件中的 %d 处匹配；保存以写入。",
	KeyReplacedMatchesFiles:          "已在 %d 个文件中替换 %d 处匹配；%d 个未保存；%d 个失败；%d 个已跳过",
	KeyMergeEditorResultClosed:       "合并编辑器结果已不再打开。",
	KeyMergeEditor:                   "合并编辑器",
	KeyMergeUnresolved:               "%d 处未解决",
	KeyNoConflictMarkers:             "没有冲突标记",
	KeyUnresolvedMarkersRemain:       "仍有未解决的标记",
	KeySaveResult:                    "保存结果",
	KeyDiscardResult:                 "放弃结果",
	KeyMarkResolved:                  "标记为已解决",
	KeyBaseCommonAncestor:            "基线（共同祖先）",
	KeyNotPresentSuffix:              " — 不存在",
	KeyNoCommonBase:                  "没有共同基线版本。",
	KeyCurrentOurs:                   "当前（我方）",
	KeyIncomingTheirs:                "传入（对方）",
	KeyDeletedInVersion:              "此版本中已删除。",
	KeyResultEditable:                "结果 — 可编辑",
	KeyConflicts:                     "冲突",
	KeyDeletionResolutionHint:        "某个版本删除了此文件。请显式解决删除；空结果无法完成。",
	KeyResolveDeletedCurrent:         "按删除解决（当前）",
	KeyResolveDeletedIncoming:        "按删除解决（传入）",
	KeyKeepCurrentVersion:            "保留当前版本",
	KeyKeepIncomingVersion:           "保留传入版本",
	KeyNoMarkerRegions:               "不再有标记分隔的区域。请检查结果，然后保存或完成。",
	KeyConflictHeader:                "#%d · 第 %d–%d 行",
	KeyAcceptCurrent:                 "采用当前 #%d",
	KeyAcceptIncoming:                "采用传入 #%d",
	KeyAcceptBoth:                    "两者都采用 #%d",
	KeyAcceptBase:                    "采用基线 #%d",
	KeyUpdatingConflictState:         "正在更新 Git 冲突状态…",
	KeyDeletedSuffix:                 " — 已删除",
	KeyWorktrees:                     "工作树",
	KeyMultiDiffPlain:                "多重差异",
	KeyRemotes:                       "远程",
	KeyCurrentBranchLabel:            "当前：%s",
	KeySubmodules:                    "子模块",
	KeySubmoduleLabel:                "子模块：%s",
	KeyOpenAsProject:                 "作为项目打开",
	KeyBranchName:                    "分支名称",
	KeyNewOrRenamedBranch:            "新建或重命名的分支",
	KeyStartPoint:                    "起点",
	KeyBranchTagOrRemote:             "分支、标签或远程",
	KeyCreateOnly:                    "仅创建",
	KeyNewBranch:                     "新建分支",
	KeyRenameCurrent:                 "重命名当前分支",
	KeyContinueMerge:                 "继续合并",
	KeyAbortMerge:                    "中止合并",
	KeyMergeInProgress:               "合并进行中：%s",
	KeyAllConflictsResolved:          "所有冲突已解决。提交合并或选择“继续合并”以完成。",
	KeyMergeRevision:                 "合并修订",
	KeyBranchTagOrCommit:             "分支、标签或提交",
	KeyFastForwardOnly:               "仅快进",
	KeyNoFastForward:                 "禁止快进",
	KeySquash:                        "压缩",
	KeyMergeNoVerify:                 "合并时不校验",
	KeyMerge:                         "合并",
	KeyCancelMerge:                   "取消合并",
	KeyDeleteBranchButton:            "删除 %s",
	KeyHistory:                       "历史",
	KeyTags:                          "标签",
	KeyFileHistory:                   "文件历史",
	KeyBlame:                         "追溯",
	KeyMergeEllipsis:                 "合并…",
	KeyRebaseOnto:                    "变基到",
	KeyTargetBranchOrCommit:          "目标分支或提交",
	KeyHeadOrCommit:                  "HEAD 或提交",
	KeyCherryPickCommit:              "拣选提交",
	KeyCommitToApply:                 "要应用的提交",
	KeyCherryPick:                    "拣选",
	KeyCherryPickName:                "拣选",
	KeyPausedOperation:               "%s 已暂停：%s",
	KeyContinueOperation:             "继续 %s",
	KeySkipOperation:                 "跳过 %s",
	KeyAbortOperation:                "中止 %s",
	KeyHistoryPath:                   "历史路径",
	KeyProjectRelativeFile:           "项目相对文件",
	KeyNoHistoryForFile:              "此文件没有历史",
	KeyCommitGraph:                   "提交图",
	KeySelectedRevision:              "已选择 %s",
	KeyCompareWith:                   "比较对象",
	KeyBranchTagOrRef:                "分支、标签或引用",
	KeyCompare:                       "比较",
	KeyMergeBase:                     "合并基础",
	KeyRoot:                          "根",
	KeyParents:                       "%s · 父提交：%s",
	KeyRefs:                          "引用：%s",
	KeyDiffRevision:                  "差异 %s",
	KeyVersionRevision:               "版本 %s",
	KeyTagName:                       "标签名称",
	KeyTagTarget:                     "标签目标",
	KeyTagMessage:                    "标签消息",
	KeyEmptyLightweight:              "留空 = 轻量标签",
	KeyRemote:                        "远程",
	KeyCreateTag:                     "创建标签",
	KeyPushAllTagsTo:                 "将所有标签推送到 %s",
	KeyLightweight:                   "轻量",
	KeyAnnotated:                     "附注",
	KeyTagDiff:                       "标签差异 %s",
	KeyDeleteTagName:                 "删除标签 %s",
	KeyPushTagName:                   "推送标签 %s",
	KeyDeleteRemoteTagName:           "删除远程标签 %s",
	KeyNotGitRepository:              "此项目不是 Git 仓库。",
	KeyCommitMessage:                 "提交消息",
	KeyMessage:                       "消息",
	KeyCommitAll:                     "提交全部",
	KeyAmend:                         "修补",
	KeyEmpty:                         "空提交",
	KeyNoVerify:                      "不校验",
	KeySignOff:                       "签署",
	KeyCommit:                        "提交",
	KeyUndoCommit:                    "撤销提交",
	KeyStashMessage:                  "贮藏消息",
	KeyOptionalMessage:               "可选消息",
	KeyStagedChangesOnly:             "仅已暂存的更改",
	KeyIncludeUntracked:              "包含未跟踪",
	KeyStash:                         "贮藏",
	KeyStageAll:                      "全部暂存",
	KeyUnstageAll:                    "全部取消暂存",
	KeyReadingGitStatus:              "正在读取 Git 状态…",
	KeyStashes:                       "贮藏",
	KeyDeleteAllStashes:              "删除所有贮藏",
	KeyLoadingStashDiff:              "正在加载贮藏差异…",
	KeySelectChangeToReview:          "选择要审查的更改",
	KeyApplyStash:                    "应用贮藏",
	KeyPopStash:                      "弹出贮藏",
	KeyDeleteStash:                   "删除贮藏",
	KeyExpandUnchanged:               "展开未更改",
	KeyCollapseUnchanged:             "折叠未更改",
	KeyIgnoreWhitespace:              "忽略空白",
	KeyExpandContext:                 "扩展上下文",
	KeySaveDiff:                      "保存差异",
	KeyStage:                         "暂存",
	KeyUnstage:                       "取消暂存",
	KeyDiscard:                       "放弃",
	KeyLoadingMergeEditor:            "正在加载合并编辑器…",
	KeyLoadingDiff:                   "正在加载差异…",
	KeyStageHunk:                     "暂存块",
	KeyStageLines:                    "暂存行",
	KeyUnstageHunk:                   "取消暂存块",
	KeyUnstageLines:                  "取消暂存行",
	KeyDiscardHunk:                   "放弃块",
	KeyDiscardLines:                  "放弃行",
	KeyDiscardChangesTitle:           "放弃更改？",
	KeyDiscardSelectedLinesTitle:     "放弃选中的行？",
	KeyWorkingTreeArea:               "工作树",
	KeyStagedArea:                    "已暂存",
	KeyUntrackedArea:                 "未跟踪",
	KeyStashedArea:                   "已贮藏",
	KeyChangesArea:                   "更改",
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
