package app

import "fmt"

// MessageKey identifies one user-visible string. Every key must have an
// English and a Simplified Chinese value in the catalogues below.
type MessageKey string

// Stable message keys. The constant name and the key value are identical so
// the catalogue test can detect unused entries by scanning call sites.
const (
	KeyPreferences                      MessageKey = "KeyPreferences"
	KeyCommands                         MessageKey = "KeyCommands"
	KeySearchCommands                   MessageKey = "KeySearchCommands"
	KeyNoCommands                       MessageKey = "KeyNoCommands"
	KeyEditorTypography                 MessageKey = "KeyEditorTypography"
	KeyEditorFontSize                   MessageKey = "KeyEditorFontSize"
	KeyEditorLineHeight                 MessageKey = "KeyEditorLineHeight"
	KeySave                             MessageKey = "KeySave"
	KeyCancel                           MessageKey = "KeyCancel"
	KeyClose                            MessageKey = "KeyClose"
	KeyInvalidPreferences               MessageKey = "KeyInvalidPreferences"
	KeyFile                             MessageKey = "KeyFile"
	KeyOpenProject                      MessageKey = "KeyOpenProject"
	KeyNewWindow                        MessageKey = "KeyNewWindow"
	KeyOpenProjectInNewWindow           MessageKey = "KeyOpenProjectInNewWindow"
	KeyNewWindowUnavailable             MessageKey = "KeyNewWindowUnavailable"
	KeyWelcome                          MessageKey = "KeyWelcome"
	KeyExplorer                         MessageKey = "KeyExplorer"
	KeyNoFileSelected                   MessageKey = "KeyNoFileSelected"
	KeySelectFile                       MessageKey = "KeySelectFile"
	KeyFileOpenHint                     MessageKey = "KeyFileOpenHint"
	KeyCheckForUpdates                  MessageKey = "KeyCheckForUpdates"
	KeyCheckingForUpdates               MessageKey = "KeyCheckingForUpdates"
	KeyUpdateAvailable                  MessageKey = "KeyUpdateAvailable"
	KeyUpdateUpToDate                   MessageKey = "KeyUpdateUpToDate"
	KeyUpdateCheckFailed                MessageKey = "KeyUpdateCheckFailed"
	KeyUpdateFeedNotConfigured          MessageKey = "KeyUpdateFeedNotConfigured"
	KeyUpdateCheckCancelled             MessageKey = "KeyUpdateCheckCancelled"
	KeyOpenReleasePage                  MessageKey = "KeyOpenReleasePage"
	KeyShowAllCommands                  MessageKey = "KeyShowAllCommands"
	KeyQuit                             MessageKey = "KeyQuit"
	KeyDeleteBranchTitle                MessageKey = "KeyDeleteBranchTitle"
	KeyDeleteName                       MessageKey = "KeyDeleteName"
	KeyForceDeleteBranchTitle           MessageKey = "KeyForceDeleteBranchTitle"
	KeyForceDeleteName                  MessageKey = "KeyForceDeleteName"
	KeyForceDelete                      MessageKey = "KeyForceDelete"
	KeyDeleteRemoteBranchTitle          MessageKey = "KeyDeleteRemoteBranchTitle"
	KeyDeleteRemoteBranchMessage        MessageKey = "KeyDeleteRemoteBranchMessage"
	KeyFinishMergeTitle                 MessageKey = "KeyFinishMergeTitle"
	KeyFinishMergeMessage               MessageKey = "KeyFinishMergeMessage"
	KeyFinishMerge                      MessageKey = "KeyFinishMerge"
	KeyDeleteAllStashesTitle            MessageKey = "KeyDeleteAllStashesTitle"
	KeyDeleteAll                        MessageKey = "KeyDeleteAll"
	KeyForcePushLeaseTitle              MessageKey = "KeyForcePushLeaseTitle"
	KeyForcePushLeaseMessage            MessageKey = "KeyForcePushLeaseMessage"
	KeyForcePushLeaseDetail             MessageKey = "KeyForcePushLeaseDetail"
	KeyForcePushWithLease               MessageKey = "KeyForcePushWithLease"
	KeyConfiguredUpstream               MessageKey = "KeyConfiguredUpstream"
	KeyForcePushOverwriteTitle          MessageKey = "KeyForcePushOverwriteTitle"
	KeyForcePushMessage                 MessageKey = "KeyForcePushMessage"
	KeyForcePush                        MessageKey = "KeyForcePush"
	KeyOpenLargeTextFile                MessageKey = "KeyOpenLargeTextFile"
	KeyOpenName                         MessageKey = "KeyOpenName"
	KeyOpen                             MessageKey = "KeyOpen"
	KeyRemoveWorktreeTitle              MessageKey = "KeyRemoveWorktreeTitle"
	KeyRemoveWorktreeMessage            MessageKey = "KeyRemoveWorktreeMessage"
	KeyRemove                           MessageKey = "KeyRemove"
	KeyForceRemoveWorktreeTitle         MessageKey = "KeyForceRemoveWorktreeTitle"
	KeyForceRemoveWorktreeMessage       MessageKey = "KeyForceRemoveWorktreeMessage"
	KeyContinue                         MessageKey = "KeyContinue"
	KeyConfirmForceRemoval              MessageKey = "KeyConfirmForceRemoval"
	KeyPermanentlyDiscardUncommitted    MessageKey = "KeyPermanentlyDiscardUncommitted"
	KeyCannotBeUndoneBranchKept         MessageKey = "KeyCannotBeUndoneBranchKept"
	KeyForceRemove                      MessageKey = "KeyForceRemove"
	KeyMigrateWorktreeChangesTitle      MessageKey = "KeyMigrateWorktreeChangesTitle"
	KeyMigrateWorktreeChangesMessage    MessageKey = "KeyMigrateWorktreeChangesMessage"
	KeyMigrateChanges                   MessageKey = "KeyMigrateChanges"
	KeyUndoMergeCommitTitle             MessageKey = "KeyUndoMergeCommitTitle"
	KeyUndoMergeCommitMessage           MessageKey = "KeyUndoMergeCommitMessage"
	KeyUndoMergeCommit                  MessageKey = "KeyUndoMergeCommit"
	KeyChangeRemoteConfiguration        MessageKey = "KeyChangeRemoteConfiguration"
	KeyRemoveRemoteTitle                MessageKey = "KeyRemoveRemoteTitle"
	KeyApply                            MessageKey = "KeyApply"
	KeyDeleteLocalTagTitle              MessageKey = "KeyDeleteLocalTagTitle"
	KeyDeleteRemoteTagTitle             MessageKey = "KeyDeleteRemoteTagTitle"
	KeyDeleteFrom                       MessageKey = "KeyDeleteFrom"
	KeyPushAllTagsTitle                 MessageKey = "KeyPushAllTagsTitle"
	KeyPushTags                         MessageKey = "KeyPushTags"
	KeyPushAllTags                      MessageKey = "KeyPushAllTags"
	KeyRebaseBranchTitle                MessageKey = "KeyRebaseBranchTitle"
	KeyRebaseOntoQuestion               MessageKey = "KeyRebaseOntoQuestion"
	KeyRebase                           MessageKey = "KeyRebase"
	KeyDeleteStashTitle                 MessageKey = "KeyDeleteStashTitle"
	KeyDeleteItemTitle                  MessageKey = "KeyDeleteItemTitle"
	KeyDeleteItemDetail                 MessageKey = "KeyDeleteItemDetail"
	KeyOpenProjectDialogTitle           MessageKey = "KeyOpenProjectDialogTitle"
	KeyDelete                           MessageKey = "KeyDelete"
	KeyRefresh                          MessageKey = "KeyRefresh"
	KeyDiagnostics                      MessageKey = "KeyDiagnostics"
	KeySearch                           MessageKey = "KeySearch"
	KeySourceControl                    MessageKey = "KeySourceControl"
	KeyFiles                            MessageKey = "KeyFiles"
	KeyQuickOpen                        MessageKey = "KeyQuickOpen"
	KeyQuickOpenPlaceholder             MessageKey = "KeyQuickOpenPlaceholder"
	KeyFileOperationPath                MessageKey = "KeyFileOperationPath"
	KeyPathOrNewName                    MessageKey = "KeyPathOrNewName"
	KeyRename                           MessageKey = "KeyRename"
	KeyMove                             MessageKey = "KeyMove"
	KeyCopyPath                         MessageKey = "KeyCopyPath"
	KeyReveal                           MessageKey = "KeyReveal"
	KeyNewFile                          MessageKey = "KeyNewFile"
	KeyNewFolder                        MessageKey = "KeyNewFolder"
	KeyProjectFolder                    MessageKey = "KeyProjectFolder"
	KeyProjectPathPlaceholder           MessageKey = "KeyProjectPathPlaceholder"
	KeyInitializeGit                    MessageKey = "KeyInitializeGit"
	KeyCloneRepository                  MessageKey = "KeyCloneRepository"
	KeyCloneSource                      MessageKey = "KeyCloneSource"
	KeyRepositoryURLOrLocalPath         MessageKey = "KeyRepositoryURLOrLocalPath"
	KeyCloneDestination                 MessageKey = "KeyCloneDestination"
	KeyNewProjectPathPlaceholder        MessageKey = "KeyNewProjectPathPlaceholder"
	KeyIncludeSubmodules                MessageKey = "KeyIncludeSubmodules"
	KeyCloneAndOpen                     MessageKey = "KeyCloneAndOpen"
	KeyCloseTab                         MessageKey = "KeyCloseTab"
	KeySaveAll                          MessageKey = "KeySaveAll"
	KeyUnsavedWarning                   MessageKey = "KeyUnsavedWarning"
	KeyUnsavedChanges                   MessageKey = "KeyUnsavedChanges"
	KeyDontSave                         MessageKey = "KeyDontSave"
	KeyRecoveryAvailable                MessageKey = "KeyRecoveryAvailable"
	KeyRecoveryDescription              MessageKey = "KeyRecoveryDescription"
	KeyOriginalOnDisk                   MessageKey = "KeyOriginalOnDisk"
	KeyRecoveredChanges                 MessageKey = "KeyRecoveredChanges"
	KeyRestoreToEditor                  MessageKey = "KeyRestoreToEditor"
	KeyDiscardRecovery                  MessageKey = "KeyDiscardRecovery"
	KeyInlineBlame                      MessageKey = "KeyInlineBlame"
	KeyHideBlame                        MessageKey = "KeyHideBlame"
	KeyFileNotText                      MessageKey = "KeyFileNotText"
	KeyOpenWithDefaultApp               MessageKey = "KeyOpenWithDefaultApp"
	KeyNoUpstream                       MessageKey = "KeyNoUpstream"
	KeyUpstream                         MessageKey = "KeyUpstream"
	KeyRemoteName                       MessageKey = "KeyRemoteName"
	KeyRemoteURL                        MessageKey = "KeyRemoteURL"
	KeyRemoteURLPlaceholder             MessageKey = "KeyRemoteURLPlaceholder"
	KeyAddRemote                        MessageKey = "KeyAddRemote"
	KeyFetchAll                         MessageKey = "KeyFetchAll"
	KeyFetchName                        MessageKey = "KeyFetchName"
	KeySetURLName                       MessageKey = "KeySetURLName"
	KeyFetchPruneName                   MessageKey = "KeyFetchPruneName"
	KeyRenameName                       MessageKey = "KeyRenameName"
	KeyRemoveName                       MessageKey = "KeyRemoveName"
	KeyRemoteBranches                   MessageKey = "KeyRemoteBranches"
	KeyDeleteRemoteBranchName           MessageKey = "KeyDeleteRemoteBranchName"
	KeyRemoteBranch                     MessageKey = "KeyRemoteBranch"
	KeyCurrentBranchPlaceholder         MessageKey = "KeyCurrentBranchPlaceholder"
	KeySetUpstream                      MessageKey = "KeySetUpstream"
	KeyForceWithLease                   MessageKey = "KeyForceWithLease"
	KeyFollowTags                       MessageKey = "KeyFollowTags"
	KeyAnnotatedTagsHint                MessageKey = "KeyAnnotatedTagsHint"
	KeyPull                             MessageKey = "KeyPull"
	KeyPullRebase                       MessageKey = "KeyPullRebase"
	KeyPush                             MessageKey = "KeyPush"
	KeySync                             MessageKey = "KeySync"
	KeySyncRebase                       MessageKey = "KeySyncRebase"
	KeyPublishBranch                    MessageKey = "KeyPublishBranch"
	KeyCancelRemoteOperation            MessageKey = "KeyCancelRemoteOperation"
	KeyChangeRemoteURL                  MessageKey = "KeyChangeRemoteURL"
	KeyRenameRemoteTo                   MessageKey = "KeyRenameRemoteTo"
	KeyRemoveRemoteName                 MessageKey = "KeyRemoveRemoteName"
	KeyRefreshWorktrees                 MessageKey = "KeyRefreshWorktrees"
	KeyWorktreePath                     MessageKey = "KeyWorktreePath"
	KeyWorktreePathPlaceholder          MessageKey = "KeyWorktreePathPlaceholder"
	KeyWorktreeBranch                   MessageKey = "KeyWorktreeBranch"
	KeyWorktreeBranchPlaceholder        MessageKey = "KeyWorktreeBranchPlaceholder"
	KeyAddWorktree                      MessageKey = "KeyAddWorktree"
	KeyWorktreeName                     MessageKey = "KeyWorktreeName"
	KeyOpenWorktree                     MessageKey = "KeyOpenWorktree"
	KeyRemoveWorktree                   MessageKey = "KeyRemoveWorktree"
	KeyForceRemoveWorktree              MessageKey = "KeyForceRemoveWorktree"
	KeyMigrateChangesToTarget           MessageKey = "KeyMigrateChangesToTarget"
	KeyDetachedWorktree                 MessageKey = "KeyDetachedWorktree"
	KeyWorktreeCurrent                  MessageKey = "KeyWorktreeCurrent"
	KeyWorktreeMain                     MessageKey = "KeyWorktreeMain"
	KeyWorktreeDetached                 MessageKey = "KeyWorktreeDetached"
	KeyLocked                           MessageKey = "KeyLocked"
	KeyLockedReason                     MessageKey = "KeyLockedReason"
	KeyPrunable                         MessageKey = "KeyPrunable"
	KeyMissing                          MessageKey = "KeyMissing"
	KeyUncommittedChanges               MessageKey = "KeyUncommittedChanges"
	KeyStatusError                      MessageKey = "KeyStatusError"
	KeyClean                            MessageKey = "KeyClean"
	KeyOpenWorktreeUnavailable          MessageKey = "KeyOpenWorktreeUnavailable"
	KeyWorkingTreeNotCommitted          MessageKey = "KeyWorkingTreeNotCommitted"
	KeyBackToHistory                    MessageKey = "KeyBackToHistory"
	KeyReadOnlyVersion                  MessageKey = "KeyReadOnlyVersion"
	KeySource                           MessageKey = "KeySource"
	KeyPreview                          MessageKey = "KeyPreview"
	KeySplit                            MessageKey = "KeySplit"
	KeyInline                           MessageKey = "KeyInline"
	KeyBlamePath                        MessageKey = "KeyBlamePath"
	KeyNoLinesToBlame                   MessageKey = "KeyNoLinesToBlame"
	KeyWorkingTreeBasedOn               MessageKey = "KeyWorkingTreeBasedOn"
	KeyBlameDiff                        MessageKey = "KeyBlameDiff"
	KeyBaseDiff                         MessageKey = "KeyBaseDiff"
	KeyMultiDiff                        MessageKey = "KeyMultiDiff"
	KeyNoChanges                        MessageKey = "KeyNoChanges"
	KeyOpenPath                         MessageKey = "KeyOpenPath"
	KeyCommitDiff                       MessageKey = "KeyCommitDiff"
	KeyCompareWithMergeBase             MessageKey = "KeyCompareWithMergeBase"
	KeyCompareWithBase                  MessageKey = "KeyCompareWithBase"
	KeyNoChangesForPath                 MessageKey = "KeyNoChangesForPath"
	KeyBinaryNoTextDiff                 MessageKey = "KeyBinaryNoTextDiff"
	KeyStatusAdded                      MessageKey = "KeyStatusAdded"
	KeyStatusModified                   MessageKey = "KeyStatusModified"
	KeyStatusDeleted                    MessageKey = "KeyStatusDeleted"
	KeyStatusRenamed                    MessageKey = "KeyStatusRenamed"
	KeyStatusCopied                     MessageKey = "KeyStatusCopied"
	KeyStatusTypeChanged                MessageKey = "KeyStatusTypeChanged"
	KeyStatusConflict                   MessageKey = "KeyStatusConflict"
	KeyStatusChanged                    MessageKey = "KeyStatusChanged"
	KeyProjectSearch                    MessageKey = "KeyProjectSearch"
	KeySearchMenu                       MessageKey = "KeySearchMenu"
	KeyFindInProject                    MessageKey = "KeyFindInProject"
	KeySearchQuery                      MessageKey = "KeySearchQuery"
	KeySearchInProjectPlaceholder       MessageKey = "KeySearchInProjectPlaceholder"
	KeyReplacement                      MessageKey = "KeyReplacement"
	KeyReplacementPlaceholder           MessageKey = "KeyReplacementPlaceholder"
	KeyFind                             MessageKey = "KeyFind"
	KeyFindInFile                       MessageKey = "KeyFindInFile"
	KeyReplaceNext                      MessageKey = "KeyReplaceNext"
	KeyReplaceAllInFile                 MessageKey = "KeyReplaceAllInFile"
	KeyReplaceAllInProject              MessageKey = "KeyReplaceAllInProject"
	KeySkipped                          MessageKey = "KeySkipped"
	KeyEnterSearchQuery                 MessageKey = "KeyEnterSearchQuery"
	KeySearching                        MessageKey = "KeySearching"
	KeySearchFailed                     MessageKey = "KeySearchFailed"
	KeySearchMatchesFiles               MessageKey = "KeySearchMatchesFiles"
	KeySearchMatchesFile                MessageKey = "KeySearchMatchesFile"
	KeyReplacedNextMatch                MessageKey = "KeyReplacedNextMatch"
	KeyNoFurtherMatch                   MessageKey = "KeyNoFurtherMatch"
	KeyReplacedMatchesFile              MessageKey = "KeyReplacedMatchesFile"
	KeyReplacedMatchesFiles             MessageKey = "KeyReplacedMatchesFiles"
	KeyMergeEditorResultClosed          MessageKey = "KeyMergeEditorResultClosed"
	KeyMergeEditor                      MessageKey = "KeyMergeEditor"
	KeyMergeUnresolved                  MessageKey = "KeyMergeUnresolved"
	KeyNoConflictMarkers                MessageKey = "KeyNoConflictMarkers"
	KeyUnresolvedMarkersRemain          MessageKey = "KeyUnresolvedMarkersRemain"
	KeySaveResult                       MessageKey = "KeySaveResult"
	KeyDiscardResult                    MessageKey = "KeyDiscardResult"
	KeyMarkResolved                     MessageKey = "KeyMarkResolved"
	KeyBaseCommonAncestor               MessageKey = "KeyBaseCommonAncestor"
	KeyNotPresentSuffix                 MessageKey = "KeyNotPresentSuffix"
	KeyNoCommonBase                     MessageKey = "KeyNoCommonBase"
	KeyCurrentOurs                      MessageKey = "KeyCurrentOurs"
	KeyIncomingTheirs                   MessageKey = "KeyIncomingTheirs"
	KeyDeletedInVersion                 MessageKey = "KeyDeletedInVersion"
	KeyResultEditable                   MessageKey = "KeyResultEditable"
	KeyConflicts                        MessageKey = "KeyConflicts"
	KeyDeletionResolutionHint           MessageKey = "KeyDeletionResolutionHint"
	KeyResolveDeletedCurrent            MessageKey = "KeyResolveDeletedCurrent"
	KeyResolveDeletedIncoming           MessageKey = "KeyResolveDeletedIncoming"
	KeyKeepCurrentVersion               MessageKey = "KeyKeepCurrentVersion"
	KeyKeepIncomingVersion              MessageKey = "KeyKeepIncomingVersion"
	KeyNoMarkerRegions                  MessageKey = "KeyNoMarkerRegions"
	KeyConflictHeader                   MessageKey = "KeyConflictHeader"
	KeyAcceptCurrent                    MessageKey = "KeyAcceptCurrent"
	KeyAcceptIncoming                   MessageKey = "KeyAcceptIncoming"
	KeyAcceptBoth                       MessageKey = "KeyAcceptBoth"
	KeyAcceptBase                       MessageKey = "KeyAcceptBase"
	KeyUpdatingConflictState            MessageKey = "KeyUpdatingConflictState"
	KeyDeletedSuffix                    MessageKey = "KeyDeletedSuffix"
	KeyWorktrees                        MessageKey = "KeyWorktrees"
	KeyMultiDiffPlain                   MessageKey = "KeyMultiDiffPlain"
	KeyRemotes                          MessageKey = "KeyRemotes"
	KeyCurrentBranchLabel               MessageKey = "KeyCurrentBranchLabel"
	KeySubmodules                       MessageKey = "KeySubmodules"
	KeySubmoduleLabel                   MessageKey = "KeySubmoduleLabel"
	KeySubmoduleStateClean              MessageKey = "KeySubmoduleStateClean"
	KeySubmoduleStateModified           MessageKey = "KeySubmoduleStateModified"
	KeySubmoduleStateConflicted         MessageKey = "KeySubmoduleStateConflicted"
	KeySubmoduleStateNotInitialized     MessageKey = "KeySubmoduleStateNotInitialized"
	KeySubmoduleStateMissing            MessageKey = "KeySubmoduleStateMissing"
	KeySubmoduleStateBroken             MessageKey = "KeySubmoduleStateBroken"
	KeyOpenAsProject                    MessageKey = "KeyOpenAsProject"
	KeyBranchName                       MessageKey = "KeyBranchName"
	KeyNewOrRenamedBranch               MessageKey = "KeyNewOrRenamedBranch"
	KeyStartPoint                       MessageKey = "KeyStartPoint"
	KeyBranchTagOrRemote                MessageKey = "KeyBranchTagOrRemote"
	KeyCreateOnly                       MessageKey = "KeyCreateOnly"
	KeyNewBranch                        MessageKey = "KeyNewBranch"
	KeyRenameCurrent                    MessageKey = "KeyRenameCurrent"
	KeyContinueMerge                    MessageKey = "KeyContinueMerge"
	KeyAbortMerge                       MessageKey = "KeyAbortMerge"
	KeyMergeInProgress                  MessageKey = "KeyMergeInProgress"
	KeyAllConflictsResolved             MessageKey = "KeyAllConflictsResolved"
	KeyMergeRevision                    MessageKey = "KeyMergeRevision"
	KeyBranchTagOrCommit                MessageKey = "KeyBranchTagOrCommit"
	KeyFastForwardOnly                  MessageKey = "KeyFastForwardOnly"
	KeyNoFastForward                    MessageKey = "KeyNoFastForward"
	KeySquash                           MessageKey = "KeySquash"
	KeyMergeNoVerify                    MessageKey = "KeyMergeNoVerify"
	KeyMerge                            MessageKey = "KeyMerge"
	KeyCancelMerge                      MessageKey = "KeyCancelMerge"
	KeyDeleteBranchButton               MessageKey = "KeyDeleteBranchButton"
	KeyHistory                          MessageKey = "KeyHistory"
	KeyTags                             MessageKey = "KeyTags"
	KeyFileHistory                      MessageKey = "KeyFileHistory"
	KeyBlame                            MessageKey = "KeyBlame"
	KeyMergeEllipsis                    MessageKey = "KeyMergeEllipsis"
	KeyRebaseOnto                       MessageKey = "KeyRebaseOnto"
	KeyTargetBranchOrCommit             MessageKey = "KeyTargetBranchOrCommit"
	KeyHeadOrCommit                     MessageKey = "KeyHeadOrCommit"
	KeyCherryPickCommit                 MessageKey = "KeyCherryPickCommit"
	KeyCommitToApply                    MessageKey = "KeyCommitToApply"
	KeyCherryPick                       MessageKey = "KeyCherryPick"
	KeyCherryPickName                   MessageKey = "KeyCherryPickName"
	KeyPausedOperation                  MessageKey = "KeyPausedOperation"
	KeyContinueOperation                MessageKey = "KeyContinueOperation"
	KeySkipOperation                    MessageKey = "KeySkipOperation"
	KeyAbortOperation                   MessageKey = "KeyAbortOperation"
	KeyHistoryPath                      MessageKey = "KeyHistoryPath"
	KeyProjectRelativeFile              MessageKey = "KeyProjectRelativeFile"
	KeyNoHistoryForFile                 MessageKey = "KeyNoHistoryForFile"
	KeyCommitGraph                      MessageKey = "KeyCommitGraph"
	KeySelectedRevision                 MessageKey = "KeySelectedRevision"
	KeyCompareWith                      MessageKey = "KeyCompareWith"
	KeyBranchTagOrRef                   MessageKey = "KeyBranchTagOrRef"
	KeyCompare                          MessageKey = "KeyCompare"
	KeyMergeBase                        MessageKey = "KeyMergeBase"
	KeyRoot                             MessageKey = "KeyRoot"
	KeyParents                          MessageKey = "KeyParents"
	KeyRefs                             MessageKey = "KeyRefs"
	KeyDiffRevision                     MessageKey = "KeyDiffRevision"
	KeyPrepareDiffFailed                MessageKey = "KeyPrepareDiffFailed"
	KeyVersionRevision                  MessageKey = "KeyVersionRevision"
	KeyTagName                          MessageKey = "KeyTagName"
	KeyTagTarget                        MessageKey = "KeyTagTarget"
	KeyTagMessage                       MessageKey = "KeyTagMessage"
	KeyEmptyLightweight                 MessageKey = "KeyEmptyLightweight"
	KeyRemote                           MessageKey = "KeyRemote"
	KeyCreateTag                        MessageKey = "KeyCreateTag"
	KeyPushAllTagsTo                    MessageKey = "KeyPushAllTagsTo"
	KeyLightweight                      MessageKey = "KeyLightweight"
	KeyAnnotated                        MessageKey = "KeyAnnotated"
	KeyTagDiff                          MessageKey = "KeyTagDiff"
	KeyDeleteTagName                    MessageKey = "KeyDeleteTagName"
	KeyPushTagName                      MessageKey = "KeyPushTagName"
	KeyDeleteRemoteTagName              MessageKey = "KeyDeleteRemoteTagName"
	KeyNotGitRepository                 MessageKey = "KeyNotGitRepository"
	KeyCommitMessage                    MessageKey = "KeyCommitMessage"
	KeyMessage                          MessageKey = "KeyMessage"
	KeyCommitAll                        MessageKey = "KeyCommitAll"
	KeyAmend                            MessageKey = "KeyAmend"
	KeyEmpty                            MessageKey = "KeyEmpty"
	KeyNoVerify                         MessageKey = "KeyNoVerify"
	KeySignOff                          MessageKey = "KeySignOff"
	KeyCommit                           MessageKey = "KeyCommit"
	KeyUndoCommit                       MessageKey = "KeyUndoCommit"
	KeyStashMessage                     MessageKey = "KeyStashMessage"
	KeyOptionalMessage                  MessageKey = "KeyOptionalMessage"
	KeyStagedChangesOnly                MessageKey = "KeyStagedChangesOnly"
	KeyIncludeUntracked                 MessageKey = "KeyIncludeUntracked"
	KeyStash                            MessageKey = "KeyStash"
	KeyStageAll                         MessageKey = "KeyStageAll"
	KeyUnstageAll                       MessageKey = "KeyUnstageAll"
	KeyReadingGitStatus                 MessageKey = "KeyReadingGitStatus"
	KeyStashes                          MessageKey = "KeyStashes"
	KeyDeleteAllStashes                 MessageKey = "KeyDeleteAllStashes"
	KeyLoadingStashDiff                 MessageKey = "KeyLoadingStashDiff"
	KeySelectChangeToReview             MessageKey = "KeySelectChangeToReview"
	KeyApplyStash                       MessageKey = "KeyApplyStash"
	KeyPopStash                         MessageKey = "KeyPopStash"
	KeyDeleteStash                      MessageKey = "KeyDeleteStash"
	KeyExpandUnchanged                  MessageKey = "KeyExpandUnchanged"
	KeyCollapseUnchanged                MessageKey = "KeyCollapseUnchanged"
	KeyIgnoreWhitespace                 MessageKey = "KeyIgnoreWhitespace"
	KeyExpandContext                    MessageKey = "KeyExpandContext"
	KeySaveDiff                         MessageKey = "KeySaveDiff"
	KeyStage                            MessageKey = "KeyStage"
	KeyUnstage                          MessageKey = "KeyUnstage"
	KeyDiscard                          MessageKey = "KeyDiscard"
	KeyLoadingMergeEditor               MessageKey = "KeyLoadingMergeEditor"
	KeyLoadingDiff                      MessageKey = "KeyLoadingDiff"
	KeyStageHunk                        MessageKey = "KeyStageHunk"
	KeyStageLines                       MessageKey = "KeyStageLines"
	KeyUnstageHunk                      MessageKey = "KeyUnstageHunk"
	KeyUnstageLines                     MessageKey = "KeyUnstageLines"
	KeyDiscardHunk                      MessageKey = "KeyDiscardHunk"
	KeyDiscardLines                     MessageKey = "KeyDiscardLines"
	KeyDiscardChangesTitle              MessageKey = "KeyDiscardChangesTitle"
	KeyDiscardSelectedLinesTitle        MessageKey = "KeyDiscardSelectedLinesTitle"
	KeyWorkingTreeArea                  MessageKey = "KeyWorkingTreeArea"
	KeyStagedArea                       MessageKey = "KeyStagedArea"
	KeyUntrackedArea                    MessageKey = "KeyUntrackedArea"
	KeyStashedArea                      MessageKey = "KeyStashedArea"
	KeyChangesArea                      MessageKey = "KeyChangesArea"
	KeyReloadDocumentsFailed            MessageKey = "KeyReloadDocumentsFailed"
	KeyBranchDeleteMergedImpact         MessageKey = "KeyBranchDeleteMergedImpact"
	KeyBranchDeleteUnmergedImpact       MessageKey = "KeyBranchDeleteUnmergedImpact"
	KeyRemoteChangeURLImpact            MessageKey = "KeyRemoteChangeURLImpact"
	KeyRemoteRenameImpact               MessageKey = "KeyRemoteRenameImpact"
	KeyRemoteRemoveImpact               MessageKey = "KeyRemoteRemoveImpact"
	KeyCouldNotAddRemote                MessageKey = "KeyCouldNotAddRemote"
	KeyRemoteAdded                      MessageKey = "KeyRemoteAdded"
	KeyCouldNotRemoveRemote             MessageKey = "KeyCouldNotRemoveRemote"
	KeyRemoteRemoved                    MessageKey = "KeyRemoteRemoved"
	KeyCouldNotUpdateRemote             MessageKey = "KeyCouldNotUpdateRemote"
	KeyRemoteURLUpdated                 MessageKey = "KeyRemoteURLUpdated"
	KeyCouldNotRenameRemote             MessageKey = "KeyCouldNotRenameRemote"
	KeyRemoteRenamed                    MessageKey = "KeyRemoteRenamed"
	KeyRebaseImpact                     MessageKey = "KeyRebaseImpact"
	KeyCouldNotCherryPick               MessageKey = "KeyCouldNotCherryPick"
	KeyCouldNotContinueCherryPick       MessageKey = "KeyCouldNotContinueCherryPick"
	KeyCouldNotSkipCherryPick           MessageKey = "KeyCouldNotSkipCherryPick"
	KeyCouldNotAbortCherryPick          MessageKey = "KeyCouldNotAbortCherryPick"
	KeyCouldNotRebaseOnto               MessageKey = "KeyCouldNotRebaseOnto"
	KeyCouldNotContinueRebase           MessageKey = "KeyCouldNotContinueRebase"
	KeyCouldNotSkipRebase               MessageKey = "KeyCouldNotSkipRebase"
	KeyCouldNotAbortRebase              MessageKey = "KeyCouldNotAbortRebase"
	KeyNoRemotesConfigured              MessageKey = "KeyNoRemotesConfigured"
	KeyCouldNotFetchAllRemotes          MessageKey = "KeyCouldNotFetchAllRemotes"
	KeyFetchingAllRemotes               MessageKey = "KeyFetchingAllRemotes"
	KeyFetchingRemote                   MessageKey = "KeyFetchingRemote"
	KeyFetchAllCanceled                 MessageKey = "KeyFetchAllCanceled"
	KeyFetchedAllRemotes                MessageKey = "KeyFetchedAllRemotes"
	KeyFetchedRemote                    MessageKey = "KeyFetchedRemote"
	KeyPrunedRemote                     MessageKey = "KeyPrunedRemote"
	KeyFetchCanceled                    MessageKey = "KeyFetchCanceled"
	KeyCouldNotFetchRemote              MessageKey = "KeyCouldNotFetchRemote"
	KeyPullingUpstream                  MessageKey = "KeyPullingUpstream"
	KeyPullCanceled                     MessageKey = "KeyPullCanceled"
	KeyCouldNotPullUpstream             MessageKey = "KeyCouldNotPullUpstream"
	KeyPulledUpstream                   MessageKey = "KeyPulledUpstream"
	KeyRebasedUpstream                  MessageKey = "KeyRebasedUpstream"
	KeySyncedUpstream                   MessageKey = "KeySyncedUpstream"
	KeyPushNeedsUpstream                MessageKey = "KeyPushNeedsUpstream"
	KeyPushingBranch                    MessageKey = "KeyPushingBranch"
	KeyPushCanceled                     MessageKey = "KeyPushCanceled"
	KeyCouldNotPushBranch               MessageKey = "KeyCouldNotPushBranch"
	KeyPushedBranch                     MessageKey = "KeyPushedBranch"
	KeyForcePushedBranch                MessageKey = "KeyForcePushedBranch"
	KeyPushedTo                         MessageKey = "KeyPushedTo"
	KeyForcePushedTo                    MessageKey = "KeyForcePushedTo"
	KeyForcePushImpact                  MessageKey = "KeyForcePushImpact"
	KeyDeleteLocalTagImpact             MessageKey = "KeyDeleteLocalTagImpact"
	KeyDeleteRemoteTagImpact            MessageKey = "KeyDeleteRemoteTagImpact"
	KeyPushAllTagsImpact                MessageKey = "KeyPushAllTagsImpact"
	KeyPushedTag                        MessageKey = "KeyPushedTag"
	KeyNoTagsToPush                     MessageKey = "KeyNoTagsToPush"
	KeyNoLocalTagsDetail                MessageKey = "KeyNoLocalTagsDetail"
	KeyDeletedTag                       MessageKey = "KeyDeletedTag"
	KeyPushingTagsTo                    MessageKey = "KeyPushingTagsTo"
	KeyTagPushCanceled                  MessageKey = "KeyTagPushCanceled"
	KeyPushedAllTagsTo                  MessageKey = "KeyPushedAllTagsTo"
	KeyCouldNotDeleteTagFrom            MessageKey = "KeyCouldNotDeleteTagFrom"
	KeyCouldNotPushTagsTo               MessageKey = "KeyCouldNotPushTagsTo"
	KeyCouldNotPushTag                  MessageKey = "KeyCouldNotPushTag"
	KeyCouldNotPushTagTo                MessageKey = "KeyCouldNotPushTagTo"
	KeyCouldNotOpenTag                  MessageKey = "KeyCouldNotOpenTag"
	KeyCouldNotDeleteLocalTag           MessageKey = "KeyCouldNotDeleteLocalTag"
	KeyCouldNotListTags                 MessageKey = "KeyCouldNotListTags"
	KeyTagCreatedRefreshFailed          MessageKey = "KeyTagCreatedRefreshFailed"
	KeyTagDeletedRefreshFailed          MessageKey = "KeyTagDeletedRefreshFailed"
	KeyCouldNotCreateTag                MessageKey = "KeyCouldNotCreateTag"
	KeyMergeCompleted                   MessageKey = "KeyMergeCompleted"
	KeyMergeAborted                     MessageKey = "KeyMergeAborted"
	KeyMergeFinishImpact                MessageKey = "KeyMergeFinishImpact"
	KeyCouldNotMerge                    MessageKey = "KeyCouldNotMerge"
	KeyCouldNotContinueMerge            MessageKey = "KeyCouldNotContinueMerge"
	KeyCouldNotAbortMerge               MessageKey = "KeyCouldNotAbortMerge"
	KeyStashCreated                     MessageKey = "KeyStashCreated"
	KeyStashApplied                     MessageKey = "KeyStashApplied"
	KeyStashPopped                      MessageKey = "KeyStashPopped"
	KeyCouldNotApplyStash               MessageKey = "KeyCouldNotApplyStash"
	KeyCouldNotPopStash                 MessageKey = "KeyCouldNotPopStash"
	KeyCouldNotLoadStash                MessageKey = "KeyCouldNotLoadStash"
	KeyCouldNotLoadStashDiff            MessageKey = "KeyCouldNotLoadStashDiff"
	KeyDeleteStashImpact                MessageKey = "KeyDeleteStashImpact"
	KeyDeleteAllStashesImpactOne        MessageKey = "KeyDeleteAllStashesImpactOne"
	KeyDeleteAllStashesImpactMany       MessageKey = "KeyDeleteAllStashesImpactMany"
	KeyStashDeleted                     MessageKey = "KeyStashDeleted"
	KeyAllStashesDeleted                MessageKey = "KeyAllStashesDeleted"
	KeyDeletedAllStashEntries           MessageKey = "KeyDeletedAllStashEntries"
	KeyCouldNotDeleteAllStashes         MessageKey = "KeyCouldNotDeleteAllStashes"
	KeyStashDropAllProgress             MessageKey = "KeyStashDropAllProgress"
	KeyStashListUnavailable             MessageKey = "KeyStashListUnavailable"
	KeyRemainingStashes                 MessageKey = "KeyRemainingStashes"
	KeyRefreshSourceControlError        MessageKey = "KeyRefreshSourceControlError"
	KeyCouldNotCreateStash              MessageKey = "KeyCouldNotCreateStash"
	KeyCouldNotDeleteStash              MessageKey = "KeyCouldNotDeleteStash"
	KeySourceControlStatusError         MessageKey = "KeySourceControlStatusError"
	KeySourceControlSubmodulesError     MessageKey = "KeySourceControlSubmodulesError"
	KeySubmodulesNeedAttention          MessageKey = "KeySubmodulesNeedAttention"
	KeyMergeEditorUnsavedSummary        MessageKey = "KeyMergeEditorUnsavedSummary"
	KeyMergeEditorUnsavedDetail         MessageKey = "KeyMergeEditorUnsavedDetail"
	KeyCouldNotLoadDiff                 MessageKey = "KeyCouldNotLoadDiff"
	KeyCouldNotUnstagePath              MessageKey = "KeyCouldNotUnstagePath"
	KeyCouldNotStagePath                MessageKey = "KeyCouldNotStagePath"
	KeyCouldNotDiscardPath              MessageKey = "KeyCouldNotDiscardPath"
	KeyDiscardWorkingImpact             MessageKey = "KeyDiscardWorkingImpact"
	KeyDiscardUntrackedImpact           MessageKey = "KeyDiscardUntrackedImpact"
	KeyCommitCreated                    MessageKey = "KeyCommitCreated"
	KeyCommitAmended                    MessageKey = "KeyCommitAmended"
	KeyCouldNotCreateCommit             MessageKey = "KeyCouldNotCreateCommit"
	KeyCommitUndone                     MessageKey = "KeyCommitUndone"
	KeyCouldNotUndoCommit               MessageKey = "KeyCouldNotUndoCommit"
	KeyUndoMergeCommitImpact            MessageKey = "KeyUndoMergeCommitImpact"
	KeyCouldNotOpenMergeEditor          MessageKey = "KeyCouldNotOpenMergeEditor"
	KeyConflictResolved                 MessageKey = "KeyConflictResolved"
	KeyConflictedFilesRemain            MessageKey = "KeyConflictedFilesRemain"
	KeyAllConflictsResolvedSummary      MessageKey = "KeyAllConflictsResolvedSummary"
	KeyMergeCompletionHint              MessageKey = "KeyMergeCompletionHint"
	KeyCouldNotMarkResolved             MessageKey = "KeyCouldNotMarkResolved"
	KeyCouldNotResolveDeleted           MessageKey = "KeyCouldNotResolveDeleted"
	KeyCouldNotReadCommitHistory        MessageKey = "KeyCouldNotReadCommitHistory"
	KeyCouldNotShowCommitInHistory      MessageKey = "KeyCouldNotShowCommitInHistory"
	KeyCouldNotOpenHistoricalVersion    MessageKey = "KeyCouldNotOpenHistoricalVersion"
	KeyCouldNotOpenCommitDiff           MessageKey = "KeyCouldNotOpenCommitDiff"
	KeyCouldNotCompareCommits           MessageKey = "KeyCouldNotCompareCommits"
	KeyCouldNotBlame                    MessageKey = "KeyCouldNotBlame"
	KeyCouldNotLoadInlineBlame          MessageKey = "KeyCouldNotLoadInlineBlame"
	KeyCouldNotOpenMultiDiff            MessageKey = "KeyCouldNotOpenMultiDiff"
	KeyCouldNotOpenMultiDiffFor         MessageKey = "KeyCouldNotOpenMultiDiffFor"
	KeyCouldNotStageAll                 MessageKey = "KeyCouldNotStageAll"
	KeyCouldNotUnstageAll               MessageKey = "KeyCouldNotUnstageAll"
	KeyExternalChangeDetected           MessageKey = "KeyExternalChangeDetected"
	KeyExternalChangePreservedDetail    MessageKey = "KeyExternalChangePreservedDetail"
	KeyCouldNotRefreshPath              MessageKey = "KeyCouldNotRefreshPath"
	KeyLargeDocumentImpact              MessageKey = "KeyLargeDocumentImpact"
	KeyLargeDocConfirmUnavailable       MessageKey = "KeyLargeDocConfirmUnavailable"
	KeyDeleteRemoteBranchImpact         MessageKey = "KeyDeleteRemoteBranchImpact"
	KeyCouldNotDeleteRemoteBranch       MessageKey = "KeyCouldNotDeleteRemoteBranch"
	KeyDeletedRemoteBranch              MessageKey = "KeyDeletedRemoteBranch"
	KeyRemoveWorktreeImpact             MessageKey = "KeyRemoveWorktreeImpact"
	KeyForceRemoveWorktreeImpact        MessageKey = "KeyForceRemoveWorktreeImpact"
	KeyWorktreePathsUnavailable         MessageKey = "KeyWorktreePathsUnavailable"
	KeyMorePaths                        MessageKey = "KeyMorePaths"
	KeyCouldNotAddWorktree              MessageKey = "KeyCouldNotAddWorktree"
	KeyCouldNotForceRemoveWorktree      MessageKey = "KeyCouldNotForceRemoveWorktree"
	KeyCouldNotRemoveWorktree           MessageKey = "KeyCouldNotRemoveWorktree"
	KeyWorktreeMigrationImpact          MessageKey = "KeyWorktreeMigrationImpact"
	KeyWorktreeMigrationCleanupSummary  MessageKey = "KeyWorktreeMigrationCleanupSummary"
	KeyWorktreeMigrationCleanupDetail   MessageKey = "KeyWorktreeMigrationCleanupDetail"
	KeyWorktreeMigrationSummary         MessageKey = "KeyWorktreeMigrationSummary"
	KeyWorktreeMigrationDetail          MessageKey = "KeyWorktreeMigrationDetail"
	KeyDiscardSelectionImpact           MessageKey = "KeyDiscardSelectionImpact"
	KeyCouldNotStageLines               MessageKey = "KeyCouldNotStageLines"
	KeyCouldNotUnstageLines             MessageKey = "KeyCouldNotUnstageLines"
	KeyCouldNotDiscardLines             MessageKey = "KeyCouldNotDiscardLines"
	KeyCouldNotCreateBranch             MessageKey = "KeyCouldNotCreateBranch"
	KeyCouldNotRenameBranch             MessageKey = "KeyCouldNotRenameBranch"
	KeyCouldNotSwitchBranch             MessageKey = "KeyCouldNotSwitchBranch"
	KeyCouldNotDeleteBranch             MessageKey = "KeyCouldNotDeleteBranch"
	KeyDeletingRemoteBranch             MessageKey = "KeyDeletingRemoteBranch"
	KeyDeleteRemoteBranchCanceled       MessageKey = "KeyDeleteRemoteBranchCanceled"
	KeyPruningRemote                    MessageKey = "KeyPruningRemote"
	KeyExternalChangeRefreshUnavailable MessageKey = "KeyExternalChangeRefreshUnavailable"
	KeyExternalMonitoringStopped        MessageKey = "KeyExternalMonitoringStopped"
)

var englishMessages = map[MessageKey]string{
	KeyPreferences:                      "Preferences",
	KeyCommands:                         "Commands",
	KeySearchCommands:                   "Search commands",
	KeyNoCommands:                       "No matching commands",
	KeyEditorTypography:                 "Editor typography",
	KeyEditorFontSize:                   "Editor font size",
	KeyEditorLineHeight:                 "Editor line height",
	KeySave:                             "Save",
	KeyCancel:                           "Cancel",
	KeyClose:                            "Close",
	KeyInvalidPreferences:               "Font size must be 10–32 points; line height must be 1.2–2.0.",
	KeyFile:                             "File",
	KeyOpenProject:                      "Open Project…",
	KeyNewWindow:                        "New Window",
	KeyOpenProjectInNewWindow:           "Open Project in New Window…",
	KeyNewWindowUnavailable:             "Opening %s in a new window is unavailable.",
	KeyWelcome:                          "Open a folder to browse and edit its files.",
	KeyExplorer:                         "Explorer",
	KeyNoFileSelected:                   "No file selected",
	KeySelectFile:                       "Select a text file in Explorer",
	KeyFileOpenHint:                     "The file will open here for editing.",
	KeyCheckForUpdates:                  "Check for Updates…",
	KeyCheckingForUpdates:               "Checking for updates…",
	KeyUpdateAvailable:                  "ByGit %s is available (current %s).",
	KeyUpdateUpToDate:                   "ByGit %s is up to date.",
	KeyUpdateCheckFailed:                "Update check failed: %s",
	KeyUpdateFeedNotConfigured:          "No update feed is configured.",
	KeyUpdateCheckCancelled:             "Update check cancelled.",
	KeyOpenReleasePage:                  "Open Release Page",
	KeyShowAllCommands:                  "Show All Commands",
	KeyQuit:                             "Quit",
	KeyDeleteBranchTitle:                "Delete branch?",
	KeyDeleteName:                       "Delete %s?",
	KeyForceDeleteBranchTitle:           "Force delete unmerged branch?",
	KeyForceDeleteName:                  "Force delete %s?",
	KeyForceDelete:                      "Force Delete",
	KeyDeleteRemoteBranchTitle:          "Delete remote branch?",
	KeyDeleteRemoteBranchMessage:        "Delete %s/%s from %s?",
	KeyFinishMergeTitle:                 "Finish merge?",
	KeyFinishMergeMessage:               "Commit the resolved merge?",
	KeyFinishMerge:                      "Finish Merge",
	KeyDeleteAllStashesTitle:            "Delete all stashes?",
	KeyDeleteAll:                        "Delete All",
	KeyForcePushLeaseTitle:              "Force push with lease?",
	KeyForcePushLeaseMessage:            "Force push %s to %s with lease?",
	KeyForcePushLeaseDetail:             "This can replace remote commits. The lease rejects the push if the remote changed since your last fetch.",
	KeyForcePushWithLease:               "Force Push with Lease",
	KeyConfiguredUpstream:               "the configured upstream",
	KeyForcePushOverwriteTitle:          "Force push and overwrite remote history?",
	KeyForcePushMessage:                 "Force push %s to %s?",
	KeyForcePush:                        "Force Push",
	KeyOpenLargeTextFile:                "Open large text file?",
	KeyOpenName:                         "Open %s?",
	KeyOpen:                             "Open",
	KeyRemoveWorktreeTitle:              "Remove worktree?",
	KeyRemoveWorktreeMessage:            "Remove this worktree?",
	KeyRemove:                           "Remove",
	KeyForceRemoveWorktreeTitle:         "Force remove worktree?",
	KeyForceRemoveWorktreeMessage:       "Discard the worktree and its uncommitted changes?",
	KeyContinue:                         "Continue",
	KeyConfirmForceRemoval:              "Confirm force removal",
	KeyPermanentlyDiscardUncommitted:    "Permanently discard uncommitted changes in %s?",
	KeyCannotBeUndoneBranchKept:         "This cannot be undone. The branch and its commits are kept.\n\n%s",
	KeyForceRemove:                      "Force Remove",
	KeyMigrateWorktreeChangesTitle:      "Migrate worktree changes?",
	KeyMigrateWorktreeChangesMessage:    "Move uncommitted changes to %s?",
	KeyMigrateChanges:                   "Migrate Changes",
	KeyUndoMergeCommitTitle:             "Undo merge commit?",
	KeyUndoMergeCommitMessage:           "Remove the merge result from the branch?",
	KeyUndoMergeCommit:                  "Undo Merge Commit",
	KeyChangeRemoteConfiguration:        "Change remote configuration?",
	KeyRemoveRemoteTitle:                "Remove remote?",
	KeyApply:                            "Apply",
	KeyDeleteLocalTagTitle:              "Delete local tag?",
	KeyDeleteRemoteTagTitle:             "Delete remote tag?",
	KeyDeleteFrom:                       "Delete %s from %s?",
	KeyPushAllTagsTitle:                 "Push all tags?",
	KeyPushTags:                         "Push %d tag(s) to %s?",
	KeyPushAllTags:                      "Push All Tags",
	KeyRebaseBranchTitle:                "Rebase branch?",
	KeyRebaseOntoQuestion:               "Rebase onto %s?",
	KeyRebase:                           "Rebase",
	KeyDeleteStashTitle:                 "Delete stash?",
	KeyDeleteItemTitle:                  "Delete item?",
	KeyDeleteItemDetail:                 "This cannot be undone.",
	KeyOpenProjectDialogTitle:           "Open Project",
	KeyDelete:                           "Delete",
	KeyRefresh:                          "Refresh",
	KeyDiagnostics:                      "Diagnostics",
	KeySearch:                           "Search",
	KeySourceControl:                    "Source Control",
	KeyFiles:                            "Files",
	KeyQuickOpen:                        "Quick open",
	KeyQuickOpenPlaceholder:             "Search by Project-relative path",
	KeyFileOperationPath:                "File operation path",
	KeyPathOrNewName:                    "Path or new name",
	KeyRename:                           "Rename",
	KeyMove:                             "Move",
	KeyCopyPath:                         "Copy Path",
	KeyReveal:                           "Reveal",
	KeyNewFile:                          "New File",
	KeyNewFolder:                        "New Folder",
	KeyProjectFolder:                    "Project folder",
	KeyProjectPathPlaceholder:           "/path/to/project",
	KeyInitializeGit:                    "Initialize Git",
	KeyCloneRepository:                  "Clone a repository",
	KeyCloneSource:                      "Clone source",
	KeyRepositoryURLOrLocalPath:         "Repository URL or local path",
	KeyCloneDestination:                 "Clone destination",
	KeyNewProjectPathPlaceholder:        "/path/to/new-project",
	KeyIncludeSubmodules:                "Include submodules",
	KeyCloneAndOpen:                     "Clone and Open",
	KeyCloseTab:                         "Close Tab",
	KeySaveAll:                          "Save All",
	KeyUnsavedWarning:                   "Your changes will be lost if you don't save them.",
	KeyUnsavedChanges:                   "Unsaved Changes",
	KeyDontSave:                         "Don't Save",
	KeyRecoveryAvailable:                "Recovery Available",
	KeyRecoveryDescription:              "Compare the recovered changes with the original on disk. Nothing is written until you Save.",
	KeyOriginalOnDisk:                   "Original on Disk",
	KeyRecoveredChanges:                 "Recovered Changes",
	KeyRestoreToEditor:                  "Restore to Editor",
	KeyDiscardRecovery:                  "Discard Recovery",
	KeyInlineBlame:                      "Inline Blame",
	KeyHideBlame:                        "Hide Blame",
	KeyFileNotText:                      "This file is not text, so it is not loaded into the editor.",
	KeyOpenWithDefaultApp:               "Open with Default App",
	KeyNoUpstream:                       "No upstream for %s; choose a remote and branch, then Publish Branch.",
	KeyUpstream:                         "Upstream: %s",
	KeyRemoteName:                       "Remote name",
	KeyRemoteURL:                        "Remote URL",
	KeyRemoteURLPlaceholder:             "https://… or ../remote.git",
	KeyAddRemote:                        "Add Remote",
	KeyFetchAll:                         "Fetch All",
	KeyFetchName:                        "Fetch %s",
	KeySetURLName:                       "Set URL %s",
	KeyFetchPruneName:                   "Fetch (Prune) %s",
	KeyRenameName:                       "Rename %s",
	KeyRemoveName:                       "Remove %s",
	KeyRemoteBranches:                   "Remote branches",
	KeyDeleteRemoteBranchName:           "Delete %s/%s",
	KeyRemoteBranch:                     "Remote branch",
	KeyCurrentBranchPlaceholder:         "Current branch",
	KeySetUpstream:                      "Set upstream",
	KeyForceWithLease:                   "Force with lease",
	KeyFollowTags:                       "Follow tags",
	KeyAnnotatedTagsHint:                "Branches push only annotated tags reachable from the pushed branch.",
	KeyPull:                             "Pull",
	KeyPullRebase:                       "Pull (Rebase)",
	KeyPush:                             "Push",
	KeySync:                             "Sync",
	KeySyncRebase:                       "Sync (Rebase)",
	KeyPublishBranch:                    "Publish Branch",
	KeyCancelRemoteOperation:            "Cancel Remote Operation",
	KeyChangeRemoteURL:                  "Change %s URL?",
	KeyRenameRemoteTo:                   "Rename %s to %s?",
	KeyRemoveRemoteName:                 "Remove %s?",
	KeyRefreshWorktrees:                 "Refresh Worktrees",
	KeyWorktreePath:                     "Worktree path",
	KeyWorktreePathPlaceholder:          "Absolute path outside this Project",
	KeyWorktreeBranch:                   "Worktree branch",
	KeyWorktreeBranchPlaceholder:        "Existing local branch",
	KeyAddWorktree:                      "Add Worktree",
	KeyWorktreeName:                     "Worktree %s",
	KeyOpenWorktree:                     "Open Worktree",
	KeyRemoveWorktree:                   "Remove Worktree",
	KeyForceRemoveWorktree:              "Force Remove Worktree",
	KeyMigrateChangesToTarget:           "Migrate Changes to Target",
	KeyDetachedWorktree:                 "(detached %s)",
	KeyWorktreeCurrent:                  "current",
	KeyWorktreeMain:                     "main",
	KeyWorktreeDetached:                 "detached",
	KeyLocked:                           "locked",
	KeyLockedReason:                     "locked: %s",
	KeyPrunable:                         "prunable",
	KeyMissing:                          "missing",
	KeyUncommittedChanges:               "uncommitted changes",
	KeyStatusError:                      "status error",
	KeyClean:                            "clean",
	KeyOpenWorktreeUnavailable:          "Open worktree: Project window support is unavailable",
	KeyWorkingTreeNotCommitted:          "Working tree · not committed",
	KeyBackToHistory:                    "Back to History",
	KeyReadOnlyVersion:                  "Read-only version %s at %s",
	KeySource:                           "Source",
	KeyPreview:                          "Preview",
	KeySplit:                            "Split",
	KeyInline:                           "Inline",
	KeyBlamePath:                        "Blame %s",
	KeyNoLinesToBlame:                   "No lines to blame",
	KeyWorkingTreeBasedOn:               "Working tree · based on %s",
	KeyBlameDiff:                        "Blame diff %s",
	KeyBaseDiff:                         "Base diff %s",
	KeyMultiDiff:                        "Multi-Diff · %d files",
	KeyNoChanges:                        "No changes",
	KeyOpenPath:                         "Open %s",
	KeyCommitDiff:                       "Commit diff %s · first-parent comparison",
	KeyCompareWithMergeBase:             "Compare %s with merge base of %s · base %s",
	KeyCompareWithBase:                  "Compare %s with %s · base %s",
	KeyNoChangesForPath:                 "No changes for this path",
	KeyBinaryNoTextDiff:                 "Binary file; no text diff is available.",
	KeyStatusAdded:                      "added",
	KeyStatusModified:                   "modified",
	KeyStatusDeleted:                    "deleted",
	KeyStatusRenamed:                    "renamed",
	KeyStatusCopied:                     "copied",
	KeyStatusTypeChanged:                "type changed",
	KeyStatusConflict:                   "conflict",
	KeyStatusChanged:                    "changed",
	KeyProjectSearch:                    "Project Search",
	KeySearchMenu:                       "Search",
	KeyFindInProject:                    "Find in Project…",
	KeySearchQuery:                      "Search query",
	KeySearchInProjectPlaceholder:       "Search in Project",
	KeyReplacement:                      "Replacement",
	KeyReplacementPlaceholder:           "Replacement text",
	KeyFind:                             "Find",
	KeyFindInFile:                       "Find in File",
	KeyReplaceNext:                      "Replace Next",
	KeyReplaceAllInFile:                 "Replace All in File",
	KeyReplaceAllInProject:              "Replace All in Project",
	KeySkipped:                          "Skipped %s: %s",
	KeyEnterSearchQuery:                 "Enter a search query.",
	KeySearching:                        "Searching…",
	KeySearchFailed:                     "Search failed.",
	KeySearchMatchesFiles:               "%d matches in %d files; %d skipped",
	KeySearchMatchesFile:                "%d matches in this file",
	KeyReplacedNextMatch:                "Replaced next match; Save to write the file.",
	KeyNoFurtherMatch:                   "No further match in this file.",
	KeyReplacedMatchesFile:              "Replaced %d matches in this file; Save to write it.",
	KeyReplacedMatchesFiles:             "Replaced %d matches in %d files; %d unsaved; %d failed; %d skipped",
	KeyMergeEditorResultClosed:          "The Merge Editor result is no longer open.",
	KeyMergeEditor:                      "Merge Editor",
	KeyMergeUnresolved:                  "%d unresolved",
	KeyNoConflictMarkers:                "No conflict markers",
	KeyUnresolvedMarkersRemain:          "Unresolved markers remain",
	KeySaveResult:                       "Save Result",
	KeyDiscardResult:                    "Discard Result",
	KeyMarkResolved:                     "Mark Resolved",
	KeyBaseCommonAncestor:               "Base (common ancestor)",
	KeyNotPresentSuffix:                 " — not present",
	KeyNoCommonBase:                     "No common base version.",
	KeyCurrentOurs:                      "Current (ours)",
	KeyIncomingTheirs:                   "Incoming (theirs)",
	KeyDeletedInVersion:                 "Deleted in this version.",
	KeyResultEditable:                   "Result — editable",
	KeyConflicts:                        "Conflicts",
	KeyDeletionResolutionHint:           "One version deleted this file. Resolve the deletion explicitly; completing an empty result is refused.",
	KeyResolveDeletedCurrent:            "Resolve as Deleted (current)",
	KeyResolveDeletedIncoming:           "Resolve as Deleted (incoming)",
	KeyKeepCurrentVersion:               "Keep Current Version",
	KeyKeepIncomingVersion:              "Keep Incoming Version",
	KeyNoMarkerRegions:                  "No marker-delimited regions remain. Review the Result, then save or complete.",
	KeyConflictHeader:                   "#%d · lines %d–%d",
	KeyAcceptCurrent:                    "Accept Current #%d",
	KeyAcceptIncoming:                   "Accept Incoming #%d",
	KeyAcceptBoth:                       "Accept Both #%d",
	KeyAcceptBase:                       "Accept Base #%d",
	KeyUpdatingConflictState:            "Updating Git conflict state…",
	KeyDeletedSuffix:                    " — deleted",
	KeyWorktrees:                        "Worktrees",
	KeyMultiDiffPlain:                   "Multi-Diff",
	KeyRemotes:                          "Remotes",
	KeyCurrentBranchLabel:               "Current: %s",
	KeySubmodules:                       "Submodules",
	KeySubmoduleLabel:                   "Submodule: %s",
	KeySubmoduleStateClean:              "Clean",
	KeySubmoduleStateModified:           "Modified",
	KeySubmoduleStateConflicted:         "Conflicted",
	KeySubmoduleStateNotInitialized:     "Not initialized",
	KeySubmoduleStateMissing:            "Missing",
	KeySubmoduleStateBroken:             "Broken",
	KeyOpenAsProject:                    "Open as Project",
	KeyBranchName:                       "Branch name",
	KeyNewOrRenamedBranch:               "New or renamed branch",
	KeyStartPoint:                       "Start point",
	KeyBranchTagOrRemote:                "Branch, tag, or remote",
	KeyCreateOnly:                       "Create only",
	KeyNewBranch:                        "New Branch",
	KeyRenameCurrent:                    "Rename Current",
	KeyContinueMerge:                    "Continue Merge",
	KeyAbortMerge:                       "Abort Merge",
	KeyMergeInProgress:                  "Merge in progress: %s",
	KeyAllConflictsResolved:             "All conflicts resolved. Commit the merge or choose Continue Merge to finish.",
	KeyMergeRevision:                    "Merge revision",
	KeyBranchTagOrCommit:                "Branch, tag, or commit",
	KeyFastForwardOnly:                  "Fast-forward only",
	KeyNoFastForward:                    "No fast-forward",
	KeySquash:                           "Squash",
	KeyMergeNoVerify:                    "Merge No Verify",
	KeyMerge:                            "Merge",
	KeyCancelMerge:                      "Cancel Merge",
	KeyDeleteBranchButton:               "Delete %s",
	KeyHistory:                          "History",
	KeyTags:                             "Tags",
	KeyFileHistory:                      "File History",
	KeyBlame:                            "Blame",
	KeyMergeEllipsis:                    "Merge…",
	KeyRebaseOnto:                       "Rebase onto",
	KeyTargetBranchOrCommit:             "Target branch or commit",
	KeyHeadOrCommit:                     "HEAD or commit",
	KeyCherryPickCommit:                 "Cherry-pick commit",
	KeyCommitToApply:                    "Commit to apply",
	KeyCherryPick:                       "Cherry Pick",
	KeyCherryPickName:                   "Cherry-pick",
	KeyPausedOperation:                  "%s paused: %s",
	KeyContinueOperation:                "Continue %s",
	KeySkipOperation:                    "Skip %s",
	KeyAbortOperation:                   "Abort %s",
	KeyHistoryPath:                      "History path",
	KeyProjectRelativeFile:              "Project-relative file",
	KeyNoHistoryForFile:                 "No history for this file",
	KeyCommitGraph:                      "Commit Graph",
	KeySelectedRevision:                 "Selected %s",
	KeyCompareWith:                      "Compare with",
	KeyBranchTagOrRef:                   "Branch, tag, or ref",
	KeyCompare:                          "Compare",
	KeyMergeBase:                        "Merge Base",
	KeyRoot:                             "root",
	KeyParents:                          "%s · Parents: %s",
	KeyRefs:                             "Refs: %s",
	KeyDiffRevision:                     "Diff %s",
	KeyPrepareDiffFailed:                "Prepare diff: %v",
	KeyVersionRevision:                  "Version %s",
	KeyTagName:                          "Tag name",
	KeyTagTarget:                        "Tag target",
	KeyTagMessage:                       "Tag message",
	KeyEmptyLightweight:                 "Empty = lightweight",
	KeyRemote:                           "Remote",
	KeyCreateTag:                        "Create Tag",
	KeyPushAllTagsTo:                    "Push all tags to %s",
	KeyLightweight:                      "lightweight",
	KeyAnnotated:                        "annotated",
	KeyTagDiff:                          "Tag diff %s",
	KeyDeleteTagName:                    "Delete tag %s",
	KeyPushTagName:                      "Push tag %s",
	KeyDeleteRemoteTagName:              "Delete remote tag %s",
	KeyNotGitRepository:                 "This Project is not a Git repository.",
	KeyCommitMessage:                    "Commit message",
	KeyMessage:                          "Message",
	KeyCommitAll:                        "Commit All",
	KeyAmend:                            "Amend",
	KeyEmpty:                            "Empty",
	KeyNoVerify:                         "No Verify",
	KeySignOff:                          "Sign-off",
	KeyCommit:                           "Commit",
	KeyUndoCommit:                       "Undo Commit",
	KeyStashMessage:                     "Stash message",
	KeyOptionalMessage:                  "Optional message",
	KeyStagedChangesOnly:                "Staged changes only",
	KeyIncludeUntracked:                 "Include untracked",
	KeyStash:                            "Stash",
	KeyStageAll:                         "Stage All",
	KeyUnstageAll:                       "Unstage All",
	KeyReadingGitStatus:                 "Reading Git status…",
	KeyStashes:                          "Stashes",
	KeyDeleteAllStashes:                 "Delete All Stashes",
	KeyLoadingStashDiff:                 "Loading stash diff…",
	KeySelectChangeToReview:             "Select a change to review",
	KeyApplyStash:                       "Apply Stash",
	KeyPopStash:                         "Pop Stash",
	KeyDeleteStash:                      "Delete Stash",
	KeyExpandUnchanged:                  "Expand unchanged",
	KeyCollapseUnchanged:                "Collapse unchanged",
	KeyIgnoreWhitespace:                 "Ignore whitespace",
	KeyExpandContext:                    "Expand context",
	KeySaveDiff:                         "Save Diff",
	KeyStage:                            "Stage",
	KeyUnstage:                          "Unstage",
	KeyDiscard:                          "Discard",
	KeyLoadingMergeEditor:               "Loading Merge Editor…",
	KeyLoadingDiff:                      "Loading diff…",
	KeyStageHunk:                        "Stage Hunk",
	KeyStageLines:                       "Stage Lines",
	KeyUnstageHunk:                      "Unstage Hunk",
	KeyUnstageLines:                     "Unstage Lines",
	KeyDiscardHunk:                      "Discard Hunk",
	KeyDiscardLines:                     "Discard Lines",
	KeyDiscardChangesTitle:              "Discard changes?",
	KeyDiscardSelectedLinesTitle:        "Discard selected lines?",
	KeyWorkingTreeArea:                  "Working Tree",
	KeyStagedArea:                       "Staged",
	KeyUntrackedArea:                    "Untracked",
	KeyStashedArea:                      "Stashed",
	KeyChangesArea:                      "Changes",
	KeyReloadDocumentsFailed:            "Some documents could not be reloaded after switching branches",
	KeyBranchDeleteMergedImpact:         "Delete local branch %s. It is fully merged into HEAD, so Git's safe delete keeps its commits reachable. Cancel is the safe default.",
	KeyBranchDeleteUnmergedImpact:       "Branch %s is not fully merged into HEAD. Force Delete removes the local branch ref and may leave its unique commits unreachable. Remote branches and other local branches are not changed. Cancel is the safe default.",
	KeyRemoteChangeURLImpact:            "Change remote %s URL to %s? Future fetch, pull and push commands use the new URL.",
	KeyRemoteRenameImpact:               "Rename remote %s to %s? Git updates remote-tracking refs and branch upstream configuration; nothing is pushed.",
	KeyRemoteRemoveImpact:               "Remove remote %s? Git deletes its remote-tracking refs and removes branch upstream configuration that points to it. Local branches and commits are kept.",
	KeyCouldNotAddRemote:                "Could not add remote %s",
	KeyRemoteAdded:                      "Remote %s added",
	KeyCouldNotRemoveRemote:             "Could not remove remote %s",
	KeyRemoteRemoved:                    "Remote %s removed",
	KeyCouldNotUpdateRemote:             "Could not update remote %s",
	KeyRemoteURLUpdated:                 "Remote %s URL updated",
	KeyCouldNotRenameRemote:             "Could not rename remote %s",
	KeyRemoteRenamed:                    "Remote %s renamed to %s",
	KeyRebaseImpact:                     "Rebase the current branch onto %s. This will rewrite replayed commit IDs. Cancel is the safe default.",
	KeyCouldNotCherryPick:               "Could not cherry-pick %s",
	KeyCouldNotContinueCherryPick:       "Could not continue cherry-pick",
	KeyCouldNotSkipCherryPick:           "Could not skip cherry-pick",
	KeyCouldNotAbortCherryPick:          "Could not abort cherry-pick",
	KeyCouldNotRebaseOnto:               "Could not rebase onto %s",
	KeyCouldNotContinueRebase:           "Could not continue rebase",
	KeyCouldNotSkipRebase:               "Could not skip rebase",
	KeyCouldNotAbortRebase:              "Could not abort rebase",
	KeyNoRemotesConfigured:              "No remotes are configured. Add a remote before fetching.",
	KeyCouldNotFetchAllRemotes:          "Could not fetch all remotes",
	KeyFetchingAllRemotes:               "Fetching all remotes…",
	KeyFetchingRemote:                   "Fetching %s…",
	KeyFetchAllCanceled:                 "Fetch all canceled",
	KeyFetchedAllRemotes:                "Fetched all remotes",
	KeyFetchedRemote:                    "Fetched %s",
	KeyPrunedRemote:                     "Pruned %s",
	KeyFetchCanceled:                    "Fetch canceled",
	KeyCouldNotFetchRemote:              "Could not fetch %s",
	KeyPullingUpstream:                  "Pulling %s…",
	KeyPullCanceled:                     "Pull canceled",
	KeyCouldNotPullUpstream:             "Could not pull %s",
	KeyPulledUpstream:                   "Pulled %s",
	KeyRebasedUpstream:                  "Rebased %s",
	KeySyncedUpstream:                   "Synced %s",
	KeyPushNeedsUpstream:                "Push needs an upstream",
	KeyPushingBranch:                    "Pushing %s…",
	KeyPushCanceled:                     "Push canceled",
	KeyCouldNotPushBranch:               "Could not push %s",
	KeyPushedBranch:                     "Pushed %s",
	KeyForcePushedBranch:                "Force pushed %s",
	KeyPushedTo:                         "Pushed %s to %s",
	KeyForcePushedTo:                    "Force pushed %s to %s",
	KeyForcePushImpact:                  "Force push %s to %s and overwrite remote history. Commits that exist only on %s can be lost. Force push with lease is safer because it refuses to overwrite a changed remote. Cancel is the safe default.",
	KeyDeleteLocalTagImpact:             "Delete only the local tag %s. Remote tags are never deleted. Cancel is the safe default.",
	KeyDeleteRemoteTagImpact:            "Delete only tag %s from remote %s. The local tag remains. Cancel is the safe default.",
	KeyPushAllTagsImpact:                "Push %d local tag(s) to remote %s: %s. Existing remote tags are never overwritten: a tag whose remote target differs is rejected and the push fails. Local tags and branches are not changed. Cancel is the safe default.",
	KeyPushedTag:                        "Pushed tag %s to %s",
	KeyNoTagsToPush:                     "No tags to push to %s",
	KeyNoLocalTagsDetail:                "There are no local tags. Nothing was sent to the remote.",
	KeyDeletedTag:                       "Deleted tag %s from %s",
	KeyPushingTagsTo:                    "Pushing tags to %s…",
	KeyTagPushCanceled:                  "Tag push canceled",
	KeyPushedAllTagsTo:                  "Pushed all tags to %s",
	KeyCouldNotDeleteTagFrom:            "Could not delete tag %s from %s",
	KeyCouldNotPushTagsTo:               "Could not push tags to %s",
	KeyCouldNotPushTag:                  "Could not push tag %s",
	KeyCouldNotPushTagTo:                "Could not push tag %s to %s",
	KeyCouldNotOpenTag:                  "Could not open tag %s",
	KeyCouldNotDeleteLocalTag:           "Could not delete local tag %s",
	KeyCouldNotListTags:                 "Could not list tags",
	KeyTagCreatedRefreshFailed:          "Tag created but could not refresh tags",
	KeyTagDeletedRefreshFailed:          "Tag deleted but could not refresh tags",
	KeyCouldNotCreateTag:                "Could not create tag %s",
	KeyMergeCompleted:                   "Merge completed",
	KeyMergeAborted:                     "Merge aborted",
	KeyMergeFinishImpact:                "Finish the merge and create the merge commit from the staged resolutions.",
	KeyCouldNotMerge:                    "Could not merge %s",
	KeyCouldNotContinueMerge:            "Could not continue merge",
	KeyCouldNotAbortMerge:               "Could not abort merge",
	KeyStashCreated:                     "Stash created",
	KeyStashApplied:                     "Stash applied",
	KeyStashPopped:                      "Stash popped",
	KeyCouldNotApplyStash:               "Could not apply %s",
	KeyCouldNotPopStash:                 "Could not pop %s",
	KeyCouldNotLoadStash:                "Could not load %s",
	KeyCouldNotLoadStashDiff:            "Could not load stash diff for %s",
	KeyDeleteStashImpact:                "Permanently delete %s (%s). This cannot be undone.",
	KeyDeleteAllStashesImpactOne:        "Permanently delete all %d stash. This cannot be undone.",
	KeyDeleteAllStashesImpactMany:       "Permanently delete all %d stashes. This cannot be undone.",
	KeyStashDeleted:                     "Stash deleted",
	KeyAllStashesDeleted:                "All stashes deleted",
	KeyDeletedAllStashEntries:           "Deleted all %d stash entries.",
	KeyCouldNotDeleteAllStashes:         "Could not delete all stashes",
	KeyStashDropAllProgress:             "%d of %d stashes deleted.",
	KeyStashListUnavailable:             "Could not list the remaining stashes.",
	KeyRemainingStashes:                 "Remaining: %s.",
	KeyRefreshSourceControlError:        "Refresh Source Control: %v",
	KeyCouldNotCreateStash:              "Could not create stash",
	KeyCouldNotDeleteStash:              "Could not delete %s",
	KeySourceControlStatusError:         "Source Control could not read Git status",
	KeySourceControlSubmodulesError:     "Source Control could not read submodules",
	KeySubmodulesNeedAttention:          "Some submodules need attention",
	KeyMergeEditorUnsavedSummary:        "Merge Editor has unsaved changes",
	KeyMergeEditorUnsavedDetail:         "Save or discard the result for %s before selecting another change.",
	KeyCouldNotLoadDiff:                 "Could not load diff for %s",
	KeyCouldNotUnstagePath:              "Could not unstage %s",
	KeyCouldNotStagePath:                "Could not stage %s",
	KeyCouldNotDiscardPath:              "Could not discard %s",
	KeyDiscardWorkingImpact:             "Discard working-tree changes to %s and restore the file from the Git index. This cannot be undone.",
	KeyDiscardUntrackedImpact:           "Permanently delete untracked file %s. This cannot be undone.",
	KeyCommitCreated:                    "Commit created",
	KeyCommitAmended:                    "Commit amended",
	KeyCouldNotCreateCommit:             "Could not create commit",
	KeyCommitUndone:                     "Commit undone",
	KeyCouldNotUndoCommit:               "Could not undo commit",
	KeyUndoMergeCommitImpact:            "Undo merge commit %s and remove the merge result from the branch. The merged contents stay staged; they will no longer be part of the branch history. This cannot be undone.",
	KeyCouldNotOpenMergeEditor:          "Could not open Merge Editor for %s",
	KeyConflictResolved:                 "Conflict resolved",
	KeyConflictedFilesRemain:            "%d conflicted file(s) still need resolution",
	KeyAllConflictsResolvedSummary:      "All conflicts resolved",
	KeyMergeCompletionHint:              "Commit the merge or choose Continue Merge to finish.",
	KeyCouldNotMarkResolved:             "Could not mark %s resolved",
	KeyCouldNotResolveDeleted:           "Could not resolve %s as deleted",
	KeyCouldNotReadCommitHistory:        "Could not read commit history",
	KeyCouldNotShowCommitInHistory:      "Could not show commit in history",
	KeyCouldNotOpenHistoricalVersion:    "Could not open historical version",
	KeyCouldNotOpenCommitDiff:           "Could not open commit diff",
	KeyCouldNotCompareCommits:           "Could not compare commits",
	KeyCouldNotBlame:                    "Could not blame %s",
	KeyCouldNotLoadInlineBlame:          "Could not load inline blame for %s",
	KeyCouldNotOpenMultiDiff:            "Could not open multi-diff",
	KeyCouldNotOpenMultiDiffFor:         "Could not open multi-diff for %s",
	KeyCouldNotStageAll:                 "Could not stage all changes",
	KeyCouldNotUnstageAll:               "Could not unstage all changes",
	KeyExternalChangeDetected:           "External Change detected; unsaved changes were preserved",
	KeyExternalChangePreservedDetail:    "The file changed on disk. Your editor content was not replaced: %s",
	KeyCouldNotRefreshPath:              "Could not refresh %s",
	KeyLargeDocumentImpact:              "This text file is %s (%d bytes), larger than the %s (%d bytes) text protection limit. Opening loads the entire file into the editor for this one open only.",
	KeyLargeDocConfirmUnavailable:       "Open document %s: large-file confirmation is unavailable.",
	KeyDeleteRemoteBranchImpact:         "Delete remote branch %s/%s from remote %s. This removes the remote ref for collaborators and may make commits reachable only from local branches. Local branches and commits are kept. Cancel is the safe default.",
	KeyCouldNotDeleteRemoteBranch:       "Could not delete remote branch %s/%s",
	KeyDeletedRemoteBranch:              "Deleted remote branch %s/%s",
	KeyRemoveWorktreeImpact:             "Remove the worktree at %s. The branch %s and its commits are kept. Cancel is the safe default; uncommitted files are protected by Git.",
	KeyForceRemoveWorktreeImpact:        "Force remove the worktree at %s and permanently discard its uncommitted changes to: %s. The branch %s and its commits are kept. Force removal cannot be undone. Cancel is the safe default.",
	KeyWorktreePathsUnavailable:         "(Git could not list the individual paths)",
	KeyMorePaths:                        ", and %d more",
	KeyCouldNotAddWorktree:              "Could not add worktree at %s",
	KeyCouldNotForceRemoveWorktree:      "Could not force remove worktree at %s",
	KeyCouldNotRemoveWorktree:           "Could not remove worktree at %s",
	KeyWorktreeMigrationImpact:          "Migrate %d uncommitted change(s) from %s (%s) to %s (%s): %s. The source worktree becomes clean, and staged changes stay staged in the target. Commits, branches, ignored files, and empty directories do not move. Existing target changes are preserved. If Git cannot apply every change, both worktrees are restored. Cancel is the safe default.",
	KeyWorktreeMigrationCleanupSummary:  "Worktree changes migrated; stash cleanup needs attention",
	KeyWorktreeMigrationCleanupDetail:   "Moved %d change(s) from %s to %s. %s",
	KeyWorktreeMigrationSummary:         "Worktree changes migrated",
	KeyWorktreeMigrationDetail:          "Moved %d change(s) from %s to %s. The source worktree is clean.",
	KeyDiscardSelectionImpact:           "Discard %s from %s and restore those lines from the Git index. This cannot be undone.",
	KeyCouldNotStageLines:               "Could not stage the selected lines in %s",
	KeyCouldNotUnstageLines:             "Could not unstage the selected lines in %s",
	KeyCouldNotDiscardLines:             "Could not discard the selected lines in %s",
	KeyCouldNotCreateBranch:             "Could not create branch %s",
	KeyCouldNotRenameBranch:             "Could not rename branch %s",
	KeyCouldNotSwitchBranch:             "Could not switch to %s",
	KeyCouldNotDeleteBranch:             "Could not delete branch %s",
	KeyDeletingRemoteBranch:             "Deleting %s/%s…",
	KeyDeleteRemoteBranchCanceled:       "Delete remote branch canceled",
	KeyPruningRemote:                    "Pruning %s…",
	KeyExternalChangeRefreshUnavailable: "Automatic External Change refresh is unavailable; use Refresh",
	KeyExternalMonitoringStopped:        "Directory monitoring stopped; use Refresh to load External Changes",
}

var simplifiedChineseMessages = map[MessageKey]string{
	KeyPreferences:                      "偏好设置",
	KeyCommands:                         "命令",
	KeySearchCommands:                   "搜索命令",
	KeyNoCommands:                       "没有匹配的命令",
	KeyEditorTypography:                 "编辑器排版",
	KeyEditorFontSize:                   "编辑器字体大小",
	KeyEditorLineHeight:                 "编辑器行高",
	KeySave:                             "存储",
	KeyCancel:                           "取消",
	KeyClose:                            "关闭",
	KeyInvalidPreferences:               "字体大小须为 10–32 点，行高须为 1.2–2.0。",
	KeyFile:                             "文件",
	KeyOpenProject:                      "打开项目…",
	KeyNewWindow:                        "新建窗口",
	KeyOpenProjectInNewWindow:           "在新窗口中打开项目…",
	KeyNewWindowUnavailable:             "无法在新窗口中打开 %s。",
	KeyWelcome:                          "打开文件夹以浏览和编辑文件。",
	KeyExplorer:                         "资源管理器",
	KeyNoFileSelected:                   "未选择文件",
	KeySelectFile:                       "在资源管理器中选择文本文件",
	KeyFileOpenHint:                     "文件将在这里打开以供编辑。",
	KeyCheckForUpdates:                  "检查更新…",
	KeyCheckingForUpdates:               "正在检查更新…",
	KeyUpdateAvailable:                  "发现新版本 %s（当前 %s）。",
	KeyUpdateUpToDate:                   "已是最新版本（ByGit %s）。",
	KeyUpdateCheckFailed:                "检查更新失败：%s",
	KeyUpdateFeedNotConfigured:          "未配置更新源",
	KeyUpdateCheckCancelled:             "已取消检查更新。",
	KeyOpenReleasePage:                  "打开发布页",
	KeyShowAllCommands:                  "显示所有命令",
	KeyQuit:                             "退出",
	KeyDeleteBranchTitle:                "删除分支？",
	KeyDeleteName:                       "删除 %s？",
	KeyForceDeleteBranchTitle:           "强制删除未合并的分支？",
	KeyForceDeleteName:                  "强制删除 %s？",
	KeyForceDelete:                      "强制删除",
	KeyDeleteRemoteBranchTitle:          "删除远程分支？",
	KeyDeleteRemoteBranchMessage:        "从 %[3]s 删除 %[1]s/%[2]s？",
	KeyFinishMergeTitle:                 "完成合并？",
	KeyFinishMergeMessage:               "提交已解决的合并？",
	KeyFinishMerge:                      "完成合并",
	KeyDeleteAllStashesTitle:            "删除所有贮藏？",
	KeyDeleteAll:                        "全部删除",
	KeyForcePushLeaseTitle:              "使用租约强制推送？",
	KeyForcePushLeaseMessage:            "使用租约强制推送 %s 到 %s？",
	KeyForcePushLeaseDetail:             "这可能替换远程提交。如果自上次获取以来远程已更改，租约会拒绝此次推送。",
	KeyForcePushWithLease:               "使用租约强制推送",
	KeyConfiguredUpstream:               "已配置的上游",
	KeyForcePushOverwriteTitle:          "强制推送并覆盖远程历史？",
	KeyForcePushMessage:                 "强制推送 %s 到 %s？",
	KeyForcePush:                        "强制推送",
	KeyOpenLargeTextFile:                "打开大型文本文件？",
	KeyOpenName:                         "打开 %s？",
	KeyOpen:                             "打开",
	KeyRemoveWorktreeTitle:              "移除工作树？",
	KeyRemoveWorktreeMessage:            "移除此工作树？",
	KeyRemove:                           "移除",
	KeyForceRemoveWorktreeTitle:         "强制移除工作树？",
	KeyForceRemoveWorktreeMessage:       "丢弃此工作树及其未提交的更改？",
	KeyContinue:                         "继续",
	KeyConfirmForceRemoval:              "确认强制移除",
	KeyPermanentlyDiscardUncommitted:    "永久丢弃 %s 中未提交的更改？",
	KeyCannotBeUndoneBranchKept:         "此操作无法撤销。分支及其提交将保留。\n\n%s",
	KeyForceRemove:                      "强制移除",
	KeyMigrateWorktreeChangesTitle:      "迁移工作树更改？",
	KeyMigrateWorktreeChangesMessage:    "将未提交的更改移动到 %s？",
	KeyMigrateChanges:                   "迁移更改",
	KeyUndoMergeCommitTitle:             "撤销合并提交？",
	KeyUndoMergeCommitMessage:           "从分支中移除合并结果？",
	KeyUndoMergeCommit:                  "撤销合并提交",
	KeyChangeRemoteConfiguration:        "更改远程配置？",
	KeyRemoveRemoteTitle:                "移除远程？",
	KeyApply:                            "应用",
	KeyDeleteLocalTagTitle:              "删除本地标签？",
	KeyDeleteRemoteTagTitle:             "删除远程标签？",
	KeyDeleteFrom:                       "从 %[2]s 删除 %[1]s？",
	KeyPushAllTagsTitle:                 "推送所有标签？",
	KeyPushTags:                         "将 %d 个标签推送到 %s？",
	KeyPushAllTags:                      "推送所有标签",
	KeyRebaseBranchTitle:                "变基分支？",
	KeyRebaseOntoQuestion:               "变基到 %s？",
	KeyRebase:                           "变基",
	KeyDeleteStashTitle:                 "删除贮藏？",
	KeyDeleteItemTitle:                  "删除项目？",
	KeyDeleteItemDetail:                 "此操作无法撤销。",
	KeyOpenProjectDialogTitle:           "打开项目",
	KeyDelete:                           "删除",
	KeyRefresh:                          "刷新",
	KeyDiagnostics:                      "诊断",
	KeySearch:                           "搜索",
	KeySourceControl:                    "源代码管理",
	KeyFiles:                            "文件",
	KeyQuickOpen:                        "快速打开",
	KeyQuickOpenPlaceholder:             "按项目相对路径搜索",
	KeyFileOperationPath:                "文件操作路径",
	KeyPathOrNewName:                    "路径或新名称",
	KeyRename:                           "重命名",
	KeyMove:                             "移动",
	KeyCopyPath:                         "复制路径",
	KeyReveal:                           "显示",
	KeyNewFile:                          "新建文件",
	KeyNewFolder:                        "新建文件夹",
	KeyProjectFolder:                    "项目文件夹",
	KeyProjectPathPlaceholder:           "/path/to/project",
	KeyInitializeGit:                    "初始化 Git",
	KeyCloneRepository:                  "克隆仓库",
	KeyCloneSource:                      "克隆源",
	KeyRepositoryURLOrLocalPath:         "仓库 URL 或本地路径",
	KeyCloneDestination:                 "克隆目标",
	KeyNewProjectPathPlaceholder:        "/path/to/new-project",
	KeyIncludeSubmodules:                "包含子模块",
	KeyCloneAndOpen:                     "克隆并打开",
	KeyCloseTab:                         "关闭标签页",
	KeySaveAll:                          "全部保存",
	KeyUnsavedWarning:                   "如果不保存，你的更改将会丢失。",
	KeyUnsavedChanges:                   "未保存的更改",
	KeyDontSave:                         "不保存",
	KeyRecoveryAvailable:                "可恢复内容",
	KeyRecoveryDescription:              "将恢复的更改与磁盘上的原始文件进行比较。在保存之前不会写入任何内容。",
	KeyOriginalOnDisk:                   "磁盘上的原始文件",
	KeyRecoveredChanges:                 "恢复的更改",
	KeyRestoreToEditor:                  "恢复到编辑器",
	KeyDiscardRecovery:                  "丢弃恢复内容",
	KeyInlineBlame:                      "内联追溯",
	KeyHideBlame:                        "隐藏追溯",
	KeyFileNotText:                      "此文件不是文本，因此未加载到编辑器中。",
	KeyOpenWithDefaultApp:               "用默认应用打开",
	KeyNoUpstream:                       "当前分支 %s 没有上游；请选择远程和分支，然后发布分支。",
	KeyUpstream:                         "上游：%s",
	KeyRemoteName:                       "远程名称",
	KeyRemoteURL:                        "远程 URL",
	KeyRemoteURLPlaceholder:             "https://… 或 ../remote.git",
	KeyAddRemote:                        "添加远程",
	KeyFetchAll:                         "获取全部",
	KeyFetchName:                        "获取 %s",
	KeySetURLName:                       "设置 %s 的 URL",
	KeyFetchPruneName:                   "获取（修剪）%s",
	KeyRenameName:                       "重命名 %s",
	KeyRemoveName:                       "移除 %s",
	KeyRemoteBranches:                   "远程分支",
	KeyDeleteRemoteBranchName:           "删除 %s/%s",
	KeyRemoteBranch:                     "远程分支",
	KeyCurrentBranchPlaceholder:         "当前分支",
	KeySetUpstream:                      "设置上游",
	KeyForceWithLease:                   "使用租约强制",
	KeyFollowTags:                       "跟随标签",
	KeyAnnotatedTagsHint:                "分支推送仅会推送从被推送分支可达的附注标签。",
	KeyPull:                             "拉取",
	KeyPullRebase:                       "拉取（变基）",
	KeyPush:                             "推送",
	KeySync:                             "同步",
	KeySyncRebase:                       "同步（变基）",
	KeyPublishBranch:                    "发布分支",
	KeyCancelRemoteOperation:            "取消远程操作",
	KeyChangeRemoteURL:                  "更改 %s 的 URL？",
	KeyRenameRemoteTo:                   "将 %s 重命名为 %s？",
	KeyRemoveRemoteName:                 "移除 %s？",
	KeyRefreshWorktrees:                 "刷新工作树",
	KeyWorktreePath:                     "工作树路径",
	KeyWorktreePathPlaceholder:          "此项目外的绝对路径",
	KeyWorktreeBranch:                   "工作树分支",
	KeyWorktreeBranchPlaceholder:        "现有本地分支",
	KeyAddWorktree:                      "添加工作树",
	KeyWorktreeName:                     "工作树 %s",
	KeyOpenWorktree:                     "打开工作树",
	KeyRemoveWorktree:                   "移除工作树",
	KeyForceRemoveWorktree:              "强制移除工作树",
	KeyMigrateChangesToTarget:           "将更改迁移到目标",
	KeyDetachedWorktree:                 "（分离头指针 %s）",
	KeyWorktreeCurrent:                  "当前",
	KeyWorktreeMain:                     "主",
	KeyWorktreeDetached:                 "分离头指针",
	KeyLocked:                           "已锁定",
	KeyLockedReason:                     "已锁定：%s",
	KeyPrunable:                         "可修剪",
	KeyMissing:                          "缺失",
	KeyUncommittedChanges:               "未提交的更改",
	KeyStatusError:                      "状态错误",
	KeyClean:                            "干净",
	KeyOpenWorktreeUnavailable:          "打开工作树：项目窗口支持不可用",
	KeyWorkingTreeNotCommitted:          "工作树 · 未提交",
	KeyBackToHistory:                    "返回历史",
	KeyReadOnlyVersion:                  "只读版本 %s（%s）",
	KeySource:                           "源码",
	KeyPreview:                          "预览",
	KeySplit:                            "拆分",
	KeyInline:                           "内联",
	KeyBlamePath:                        "追溯 %s",
	KeyNoLinesToBlame:                   "没有可追溯的行",
	KeyWorkingTreeBasedOn:               "工作树 · 基于 %s",
	KeyBlameDiff:                        "追溯差异 %s",
	KeyBaseDiff:                         "基础差异 %s",
	KeyMultiDiff:                        "多重差异 · %d 个文件",
	KeyNoChanges:                        "没有更改",
	KeyOpenPath:                         "打开 %s",
	KeyCommitDiff:                       "提交差异 %s · 第一父提交比较",
	KeyCompareWithMergeBase:             "比较 %s 与 %s 的合并基础 · 基础 %s",
	KeyCompareWithBase:                  "比较 %s 与 %s · 基础 %s",
	KeyNoChangesForPath:                 "此路径没有更改",
	KeyBinaryNoTextDiff:                 "二进制文件；没有可用的文本差异。",
	KeyStatusAdded:                      "已添加",
	KeyStatusModified:                   "已修改",
	KeyStatusDeleted:                    "已删除",
	KeyStatusRenamed:                    "已重命名",
	KeyStatusCopied:                     "已复制",
	KeyStatusTypeChanged:                "类型已更改",
	KeyStatusConflict:                   "冲突",
	KeyStatusChanged:                    "已更改",
	KeyProjectSearch:                    "项目搜索",
	KeySearchMenu:                       "搜索",
	KeyFindInProject:                    "在项目中查找…",
	KeySearchQuery:                      "搜索查询",
	KeySearchInProjectPlaceholder:       "在项目中搜索",
	KeyReplacement:                      "替换",
	KeyReplacementPlaceholder:           "替换文本",
	KeyFind:                             "查找",
	KeyFindInFile:                       "在文件中查找",
	KeyReplaceNext:                      "替换下一个",
	KeyReplaceAllInFile:                 "在文件中全部替换",
	KeyReplaceAllInProject:              "在项目中全部替换",
	KeySkipped:                          "已跳过 %s：%s",
	KeyEnterSearchQuery:                 "请输入搜索查询。",
	KeySearching:                        "正在搜索…",
	KeySearchFailed:                     "搜索失败。",
	KeySearchMatchesFiles:               "在 %d 个文件中有 %d 处匹配；已跳过 %d 处",
	KeySearchMatchesFile:                "此文件中有 %d 处匹配",
	KeyReplacedNextMatch:                "已替换下一个匹配；保存以写入文件。",
	KeyNoFurtherMatch:                   "此文件中没有更多匹配。",
	KeyReplacedMatchesFile:              "已替换此文件中的 %d 处匹配；保存以写入。",
	KeyReplacedMatchesFiles:             "已在 %d 个文件中替换 %d 处匹配；%d 个未保存；%d 个失败；%d 个已跳过",
	KeyMergeEditorResultClosed:          "合并编辑器结果已不再打开。",
	KeyMergeEditor:                      "合并编辑器",
	KeyMergeUnresolved:                  "%d 处未解决",
	KeyNoConflictMarkers:                "没有冲突标记",
	KeyUnresolvedMarkersRemain:          "仍有未解决的标记",
	KeySaveResult:                       "保存结果",
	KeyDiscardResult:                    "放弃结果",
	KeyMarkResolved:                     "标记为已解决",
	KeyBaseCommonAncestor:               "基线（共同祖先）",
	KeyNotPresentSuffix:                 " — 不存在",
	KeyNoCommonBase:                     "没有共同基线版本。",
	KeyCurrentOurs:                      "当前（我方）",
	KeyIncomingTheirs:                   "传入（对方）",
	KeyDeletedInVersion:                 "此版本中已删除。",
	KeyResultEditable:                   "结果 — 可编辑",
	KeyConflicts:                        "冲突",
	KeyDeletionResolutionHint:           "某个版本删除了此文件。请显式解决删除；空结果无法完成。",
	KeyResolveDeletedCurrent:            "按删除解决（当前）",
	KeyResolveDeletedIncoming:           "按删除解决（传入）",
	KeyKeepCurrentVersion:               "保留当前版本",
	KeyKeepIncomingVersion:              "保留传入版本",
	KeyNoMarkerRegions:                  "不再有标记分隔的区域。请检查结果，然后保存或完成。",
	KeyConflictHeader:                   "#%d · 第 %d–%d 行",
	KeyAcceptCurrent:                    "采用当前 #%d",
	KeyAcceptIncoming:                   "采用传入 #%d",
	KeyAcceptBoth:                       "两者都采用 #%d",
	KeyAcceptBase:                       "采用基线 #%d",
	KeyUpdatingConflictState:            "正在更新 Git 冲突状态…",
	KeyDeletedSuffix:                    " — 已删除",
	KeyWorktrees:                        "工作树",
	KeyMultiDiffPlain:                   "多重差异",
	KeyRemotes:                          "远程",
	KeyCurrentBranchLabel:               "当前：%s",
	KeySubmodules:                       "子模块",
	KeySubmoduleLabel:                   "子模块：%s",
	KeySubmoduleStateClean:              "干净",
	KeySubmoduleStateModified:           "已修改",
	KeySubmoduleStateConflicted:         "冲突",
	KeySubmoduleStateNotInitialized:     "未初始化",
	KeySubmoduleStateMissing:            "缺失",
	KeySubmoduleStateBroken:             "损坏",
	KeyOpenAsProject:                    "作为项目打开",
	KeyBranchName:                       "分支名称",
	KeyNewOrRenamedBranch:               "新建或重命名的分支",
	KeyStartPoint:                       "起点",
	KeyBranchTagOrRemote:                "分支、标签或远程",
	KeyCreateOnly:                       "仅创建",
	KeyNewBranch:                        "新建分支",
	KeyRenameCurrent:                    "重命名当前分支",
	KeyContinueMerge:                    "继续合并",
	KeyAbortMerge:                       "中止合并",
	KeyMergeInProgress:                  "合并进行中：%s",
	KeyAllConflictsResolved:             "所有冲突已解决。提交合并或选择“继续合并”以完成。",
	KeyMergeRevision:                    "合并修订",
	KeyBranchTagOrCommit:                "分支、标签或提交",
	KeyFastForwardOnly:                  "仅快进",
	KeyNoFastForward:                    "禁止快进",
	KeySquash:                           "压缩",
	KeyMergeNoVerify:                    "合并时不校验",
	KeyMerge:                            "合并",
	KeyCancelMerge:                      "取消合并",
	KeyDeleteBranchButton:               "删除 %s",
	KeyHistory:                          "历史",
	KeyTags:                             "标签",
	KeyFileHistory:                      "文件历史",
	KeyBlame:                            "追溯",
	KeyMergeEllipsis:                    "合并…",
	KeyRebaseOnto:                       "变基到",
	KeyTargetBranchOrCommit:             "目标分支或提交",
	KeyHeadOrCommit:                     "HEAD 或提交",
	KeyCherryPickCommit:                 "拣选提交",
	KeyCommitToApply:                    "要应用的提交",
	KeyCherryPick:                       "拣选",
	KeyCherryPickName:                   "拣选",
	KeyPausedOperation:                  "%s 已暂停：%s",
	KeyContinueOperation:                "继续 %s",
	KeySkipOperation:                    "跳过 %s",
	KeyAbortOperation:                   "中止 %s",
	KeyHistoryPath:                      "历史路径",
	KeyProjectRelativeFile:              "项目相对文件",
	KeyNoHistoryForFile:                 "此文件没有历史",
	KeyCommitGraph:                      "提交图",
	KeySelectedRevision:                 "已选择 %s",
	KeyCompareWith:                      "比较对象",
	KeyBranchTagOrRef:                   "分支、标签或引用",
	KeyCompare:                          "比较",
	KeyMergeBase:                        "合并基础",
	KeyRoot:                             "根",
	KeyParents:                          "%s · 父提交：%s",
	KeyRefs:                             "引用：%s",
	KeyDiffRevision:                     "差异 %s",
	KeyPrepareDiffFailed:                "准备差异失败：%v",
	KeyVersionRevision:                  "版本 %s",
	KeyTagName:                          "标签名称",
	KeyTagTarget:                        "标签目标",
	KeyTagMessage:                       "标签消息",
	KeyEmptyLightweight:                 "留空 = 轻量标签",
	KeyRemote:                           "远程",
	KeyCreateTag:                        "创建标签",
	KeyPushAllTagsTo:                    "将所有标签推送到 %s",
	KeyLightweight:                      "轻量",
	KeyAnnotated:                        "附注",
	KeyTagDiff:                          "标签差异 %s",
	KeyDeleteTagName:                    "删除标签 %s",
	KeyPushTagName:                      "推送标签 %s",
	KeyDeleteRemoteTagName:              "删除远程标签 %s",
	KeyNotGitRepository:                 "此项目不是 Git 仓库。",
	KeyCommitMessage:                    "提交消息",
	KeyMessage:                          "消息",
	KeyCommitAll:                        "提交全部",
	KeyAmend:                            "修补",
	KeyEmpty:                            "空提交",
	KeyNoVerify:                         "不校验",
	KeySignOff:                          "签署",
	KeyCommit:                           "提交",
	KeyUndoCommit:                       "撤销提交",
	KeyStashMessage:                     "贮藏消息",
	KeyOptionalMessage:                  "可选消息",
	KeyStagedChangesOnly:                "仅已暂存的更改",
	KeyIncludeUntracked:                 "包含未跟踪",
	KeyStash:                            "贮藏",
	KeyStageAll:                         "全部暂存",
	KeyUnstageAll:                       "全部取消暂存",
	KeyReadingGitStatus:                 "正在读取 Git 状态…",
	KeyStashes:                          "贮藏",
	KeyDeleteAllStashes:                 "删除所有贮藏",
	KeyLoadingStashDiff:                 "正在加载贮藏差异…",
	KeySelectChangeToReview:             "选择要审查的更改",
	KeyApplyStash:                       "应用贮藏",
	KeyPopStash:                         "弹出贮藏",
	KeyDeleteStash:                      "删除贮藏",
	KeyExpandUnchanged:                  "展开未更改",
	KeyCollapseUnchanged:                "折叠未更改",
	KeyIgnoreWhitespace:                 "忽略空白",
	KeyExpandContext:                    "扩展上下文",
	KeySaveDiff:                         "保存差异",
	KeyStage:                            "暂存",
	KeyUnstage:                          "取消暂存",
	KeyDiscard:                          "放弃",
	KeyLoadingMergeEditor:               "正在加载合并编辑器…",
	KeyLoadingDiff:                      "正在加载差异…",
	KeyStageHunk:                        "暂存块",
	KeyStageLines:                       "暂存行",
	KeyUnstageHunk:                      "取消暂存块",
	KeyUnstageLines:                     "取消暂存行",
	KeyDiscardHunk:                      "放弃块",
	KeyDiscardLines:                     "放弃行",
	KeyDiscardChangesTitle:              "放弃更改？",
	KeyDiscardSelectedLinesTitle:        "放弃选中的行？",
	KeyWorkingTreeArea:                  "工作树",
	KeyStagedArea:                       "已暂存",
	KeyUntrackedArea:                    "未跟踪",
	KeyStashedArea:                      "已贮藏",
	KeyChangesArea:                      "更改",
	KeyReloadDocumentsFailed:            "切换分支后部分文档无法重新加载",
	KeyBranchDeleteMergedImpact:         "删除本地分支 %s。它已完全合并到 HEAD，因此 Git 的安全删除会保持其提交可达。默认操作为取消，更安全。",
	KeyBranchDeleteUnmergedImpact:       "分支 %s 尚未完全合并到 HEAD。强制删除会移除本地分支引用，其独有提交可能变得不可达。远程分支和其他本地分支不会改变。默认操作为取消，更安全。",
	KeyRemoteChangeURLImpact:            "将远程 %s 的 URL 改为 %s？后续 fetch、pull 和 push 命令将使用新 URL。",
	KeyRemoteRenameImpact:               "将远程 %s 重命名为 %s？Git 会更新远程跟踪引用和分支上游配置；不会推送任何内容。",
	KeyRemoteRemoveImpact:               "移除远程 %s？Git 会删除其远程跟踪引用，并移除指向它的分支上游配置。本地分支和提交会保留。",
	KeyCouldNotAddRemote:                "无法添加远程 %s",
	KeyRemoteAdded:                      "已添加远程 %s",
	KeyCouldNotRemoveRemote:             "无法移除远程 %s",
	KeyRemoteRemoved:                    "已移除远程 %s",
	KeyCouldNotUpdateRemote:             "无法更新远程 %s",
	KeyRemoteURLUpdated:                 "已更新远程 %s 的 URL",
	KeyCouldNotRenameRemote:             "无法重命名远程 %s",
	KeyRemoteRenamed:                    "已将远程 %s 重命名为 %s",
	KeyRebaseImpact:                     "将当前分支变基到 %s。这会改写重放提交的 ID。默认操作为取消，更安全。",
	KeyCouldNotCherryPick:               "无法拣选 %s",
	KeyCouldNotContinueCherryPick:       "无法继续拣选",
	KeyCouldNotSkipCherryPick:           "无法跳过拣选",
	KeyCouldNotAbortCherryPick:          "无法中止拣选",
	KeyCouldNotRebaseOnto:               "无法变基到 %s",
	KeyCouldNotContinueRebase:           "无法继续变基",
	KeyCouldNotSkipRebase:               "无法跳过变基",
	KeyCouldNotAbortRebase:              "无法中止变基",
	KeyNoRemotesConfigured:              "未配置远程。请先添加远程再获取。",
	KeyCouldNotFetchAllRemotes:          "无法获取所有远程",
	KeyFetchingAllRemotes:               "正在获取所有远程…",
	KeyFetchingRemote:                   "正在获取 %s…",
	KeyFetchAllCanceled:                 "已取消获取全部远程",
	KeyFetchedAllRemotes:                "已获取所有远程",
	KeyFetchedRemote:                    "已获取 %s",
	KeyPrunedRemote:                     "已清理 %s",
	KeyFetchCanceled:                    "已取消获取",
	KeyCouldNotFetchRemote:              "无法获取 %s",
	KeyPullingUpstream:                  "正在拉取 %s…",
	KeyPullCanceled:                     "已取消拉取",
	KeyCouldNotPullUpstream:             "无法拉取 %s",
	KeyPulledUpstream:                   "已拉取 %s",
	KeyRebasedUpstream:                  "已变基 %s",
	KeySyncedUpstream:                   "已同步 %s",
	KeyPushNeedsUpstream:                "推送需要上游分支",
	KeyPushingBranch:                    "正在推送 %s…",
	KeyPushCanceled:                     "已取消推送",
	KeyCouldNotPushBranch:               "无法推送 %s",
	KeyPushedBranch:                     "已推送 %s",
	KeyForcePushedBranch:                "已强制推送 %s",
	KeyPushedTo:                         "已将 %s 推送到 %s",
	KeyForcePushedTo:                    "已将 %s 强制推送到 %s",
	KeyForcePushImpact:                  "强制将 %s 推送到 %s 并覆盖远程历史。仅存在于 %s 的提交可能丢失。带租约的强制推送更安全，因为远程已变化时它会拒绝覆盖。默认操作为取消，更安全。",
	KeyDeleteLocalTagImpact:             "仅删除本地标签 %s。远程标签永远不会被删除。默认操作为取消，更安全。",
	KeyDeleteRemoteTagImpact:            "仅从远程 %s 删除标签 %s。本地标签会保留。默认操作为取消，更安全。",
	KeyPushAllTagsImpact:                "将 %d 个本地标签推送到远程 %s：%s。现有远程标签永远不会被覆盖：远程目标不同的标签会被拒绝，推送将失败。本地标签和分支不会改变。默认操作为取消，更安全。",
	KeyPushedTag:                        "已将标签 %s 推送到 %s",
	KeyNoTagsToPush:                     "没有可推送到 %s 的标签",
	KeyNoLocalTagsDetail:                "没有本地标签。未向远程发送任何内容。",
	KeyDeletedTag:                       "已从 %s 删除标签 %s",
	KeyPushingTagsTo:                    "正在将标签推送到 %s…",
	KeyTagPushCanceled:                  "已取消标签推送",
	KeyPushedAllTagsTo:                  "已将所有标签推送到 %s",
	KeyCouldNotDeleteTagFrom:            "无法从 %s 删除标签 %s",
	KeyCouldNotPushTagsTo:               "无法将标签推送到 %s",
	KeyCouldNotPushTag:                  "无法推送标签 %s",
	KeyCouldNotPushTagTo:                "无法将标签 %s 推送到 %s",
	KeyCouldNotOpenTag:                  "无法打开标签 %s",
	KeyCouldNotDeleteLocalTag:           "无法删除本地标签 %s",
	KeyCouldNotListTags:                 "无法列出标签",
	KeyTagCreatedRefreshFailed:          "标签已创建，但无法刷新标签",
	KeyTagDeletedRefreshFailed:          "标签已删除，但无法刷新标签",
	KeyCouldNotCreateTag:                "无法创建标签 %s",
	KeyMergeCompleted:                   "合并完成",
	KeyMergeAborted:                     "已中止合并",
	KeyMergeFinishImpact:                "完成合并并从已暂存的解决方案创建合并提交。",
	KeyCouldNotMerge:                    "无法合并 %s",
	KeyCouldNotContinueMerge:            "无法继续合并",
	KeyCouldNotAbortMerge:               "无法中止合并",
	KeyStashCreated:                     "已创建贮藏",
	KeyStashApplied:                     "已应用贮藏",
	KeyStashPopped:                      "已弹出贮藏",
	KeyCouldNotApplyStash:               "无法应用 %s",
	KeyCouldNotPopStash:                 "无法弹出 %s",
	KeyCouldNotLoadStash:                "无法加载 %s",
	KeyCouldNotLoadStashDiff:            "无法加载 %s 的贮藏差异",
	KeyDeleteStashImpact:                "永久删除 %s（%s）。此操作无法撤销。",
	KeyDeleteAllStashesImpactOne:        "永久删除全部 %d 个贮藏。此操作无法撤销。",
	KeyDeleteAllStashesImpactMany:       "永久删除全部 %d 个贮藏。此操作无法撤销。",
	KeyStashDeleted:                     "已删除贮藏",
	KeyAllStashesDeleted:                "已删除所有贮藏",
	KeyDeletedAllStashEntries:           "已删除全部 %d 个贮藏条目。",
	KeyCouldNotDeleteAllStashes:         "无法删除所有贮藏",
	KeyStashDropAllProgress:             "已删除 %d/%d 个贮藏。",
	KeyStashListUnavailable:             "无法列出剩余贮藏。",
	KeyRemainingStashes:                 "剩余：%s。",
	KeyRefreshSourceControlError:        "刷新源代码管理：%v",
	KeyCouldNotCreateStash:              "无法创建贮藏",
	KeyCouldNotDeleteStash:              "无法删除 %s",
	KeySourceControlStatusError:         "源代码管理无法读取 Git 状态",
	KeySourceControlSubmodulesError:     "源代码管理无法读取子模块",
	KeySubmodulesNeedAttention:          "部分子模块需要处理",
	KeyMergeEditorUnsavedSummary:        "合并编辑器有未保存的更改",
	KeyMergeEditorUnsavedDetail:         "选择其他更改前，请保存或放弃 %s 的结果。",
	KeyCouldNotLoadDiff:                 "无法加载 %s 的差异",
	KeyCouldNotUnstagePath:              "无法取消暂存 %s",
	KeyCouldNotStagePath:                "无法暂存 %s",
	KeyCouldNotDiscardPath:              "无法放弃 %s",
	KeyDiscardWorkingImpact:             "放弃 %s 的工作区更改，并从 Git 索引恢复该文件。此操作无法撤销。",
	KeyDiscardUntrackedImpact:           "永久删除未跟踪文件 %s。此操作无法撤销。",
	KeyCommitCreated:                    "已创建提交",
	KeyCommitAmended:                    "已修补提交",
	KeyCouldNotCreateCommit:             "无法创建提交",
	KeyCommitUndone:                     "已撤销提交",
	KeyCouldNotUndoCommit:               "无法撤销提交",
	KeyUndoMergeCommitImpact:            "撤销合并提交 %s 并从分支移除合并结果。已合并的内容会保持暂存；它们将不再属于分支历史。此操作无法撤销。",
	KeyCouldNotOpenMergeEditor:          "无法为 %s 打开合并编辑器",
	KeyConflictResolved:                 "冲突已解决",
	KeyConflictedFilesRemain:            "%d 个冲突文件仍待解决",
	KeyAllConflictsResolvedSummary:      "所有冲突已解决",
	KeyMergeCompletionHint:              "提交合并或选择“继续合并”以完成。",
	KeyCouldNotMarkResolved:             "无法将 %s 标记为已解决",
	KeyCouldNotResolveDeleted:           "无法将 %s 解决为已删除",
	KeyCouldNotReadCommitHistory:        "无法读取提交历史",
	KeyCouldNotShowCommitInHistory:      "无法在历史中显示提交",
	KeyCouldNotOpenHistoricalVersion:    "无法打开历史版本",
	KeyCouldNotOpenCommitDiff:           "无法打开提交差异",
	KeyCouldNotCompareCommits:           "无法比较提交",
	KeyCouldNotBlame:                    "无法追溯 %s",
	KeyCouldNotLoadInlineBlame:          "无法加载 %s 的行内追溯",
	KeyCouldNotOpenMultiDiff:            "无法打开多文件差异",
	KeyCouldNotOpenMultiDiffFor:         "无法打开 %s 的多文件差异",
	KeyCouldNotStageAll:                 "无法暂存所有更改",
	KeyCouldNotUnstageAll:               "无法取消暂存所有更改",
	KeyExternalChangeDetected:           "检测到外部更改；未保存的更改已保留",
	KeyExternalChangePreservedDetail:    "磁盘上的文件已更改。编辑器内容未被替换：%s",
	KeyCouldNotRefreshPath:              "无法刷新 %s",
	KeyLargeDocumentImpact:              "此文本文件为 %s（%d 字节），超过 %s（%d 字节）的文本保护上限。打开时会将整个文件载入编辑器，仅限本次打开。",
	KeyLargeDocConfirmUnavailable:       "打开文档 %s：大文件确认不可用。",
	KeyDeleteRemoteBranchImpact:         "从远程 %s 删除远程分支 %s/%s。这会移除协作者可见的远程引用，并可能使提交仅能从本地分支访问。本地分支和提交会保留。默认操作为取消，更安全。",
	KeyCouldNotDeleteRemoteBranch:       "无法删除远程分支 %s/%s",
	KeyDeletedRemoteBranch:              "已删除远程分支 %s/%s",
	KeyRemoveWorktreeImpact:             "移除位于 %s 的工作树。分支 %s 及其提交会保留。默认操作为取消，更安全；Git 会保护未提交的文件。",
	KeyForceRemoveWorktreeImpact:        "强制移除位于 %s 的工作树，并永久放弃其中对以下文件的未提交更改：%s。分支 %s 及其提交会保留。强制移除无法撤销。默认操作为取消，更安全。",
	KeyWorktreePathsUnavailable:         "（Git 无法列出各个路径）",
	KeyMorePaths:                        "，另有 %d 个",
	KeyCouldNotAddWorktree:              "无法在 %s 添加工作树",
	KeyCouldNotForceRemoveWorktree:      "无法强制移除位于 %s 的工作树",
	KeyCouldNotRemoveWorktree:           "无法移除位于 %s 的工作树",
	KeyWorktreeMigrationImpact:          "将 %d 项未提交更改从 %s（%s）迁移到 %s（%s）：%s。源工作树将变为干净状态，已暂存的更改在目标中仍保持暂存。提交、分支、被忽略的文件和空目录不会移动。目标中现有的更改会保留。如果 Git 无法应用每一项更改，两个工作树都会恢复。默认操作为取消，更安全。",
	KeyWorktreeMigrationCleanupSummary:  "工作树更改已迁移；贮藏清理需要处理",
	KeyWorktreeMigrationCleanupDetail:   "已从 %s 向 %s 移动 %d 项更改。%s",
	KeyWorktreeMigrationSummary:         "工作树更改已迁移",
	KeyWorktreeMigrationDetail:          "已从 %s 向 %s 移动 %d 项更改。源工作树已干净。",
	KeyDiscardSelectionImpact:           "放弃 %s 中的 %s，并从 Git 索引恢复这些行。此操作无法撤销。",
	KeyCouldNotStageLines:               "无法暂存 %s 中选定的行",
	KeyCouldNotUnstageLines:             "无法取消暂存 %s 中选定的行",
	KeyCouldNotDiscardLines:             "无法放弃 %s 中选定的行",
	KeyCouldNotCreateBranch:             "无法创建分支 %s",
	KeyCouldNotRenameBranch:             "无法重命名分支 %s",
	KeyCouldNotSwitchBranch:             "无法切换到 %s",
	KeyCouldNotDeleteBranch:             "无法删除分支 %s",
	KeyDeletingRemoteBranch:             "正在删除 %s/%s…",
	KeyDeleteRemoteBranchCanceled:       "已取消删除远程分支",
	KeyPruningRemote:                    "正在清理 %s…",
	KeyExternalChangeRefreshUnavailable: "自动外部更改刷新不可用；请使用刷新",
	KeyExternalMonitoringStopped:        "目录监视已停止；请使用刷新加载外部更改",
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

// formatMessage localizes key and formats its arguments when present.
func formatMessage(language Language, key MessageKey, args ...any) string {
	value := Text(language, key)
	if len(args) == 0 {
		return value
	}
	return fmt.Sprintf(value, args...)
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

// Format localizes key and formats its arguments when present.
func (m Messages) Format(key MessageKey, args ...any) string {
	return formatMessage(m.language, key, args...)
}
