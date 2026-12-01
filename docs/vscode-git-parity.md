# VS Code Built-in Git parity acceptance

Acceptance date: 2026-12-01 (UTC).
Code evidence pin: integration/bygit commit cd181c0, the ticket 39 merge
("Merge ticket 39: split diff default and whitespace toggle").
Document revision: ticket 40, 2026-12-01. Ticket 40 changes documentation only; the
counts below were recounted against this commit and no code or test was changed.

This document is an item-by-item acceptance record for bygit against the Git support
that ships inside Visual Studio Code. It covers the built-in Git extension only. It does
not treat GitHub Pull Requests and Issues, GitHub Repositories, GitLens, Copilot, or any
other extension as part of the reference product.

## Evidence scale and what Match means

There are two separate evidence levels. This matrix records only the first, and the
counts below must not be read as the second.

| Level | What it covers | Evidence in this repository |
| --- | --- | --- |
| 1. Code behavior | Executable Go tests in internal/app that drive the shared Controller against real temporary Git repositories and the system Git CLI, plus headless tests in internal/desktop that drive the native shell without a visible window. Git is never mocked. | Every Match row in sections A-N, in the Code/headless evidence column. Excluded rows instead cite the nearest executable check or the source audit that establishes absence. |
| 2. Real-machine acceptance | A human installs and runs a built artifact on the real operating system: native window and pixel layout, Chinese IME, Unicode input and clipboard, keyboard and menu conventions, VoiceOver or other assistive technology, Gatekeeper and notarization, Windows installation, and frame-time or memory measurements. | None of the rows in sections A-N. These gaps are tracked in [release-status.md](release-status.md) and in Limits of this acceptance below. |

A Match in this matrix therefore means: the cited Level 1 evidence supports the stated
Git semantics, including cases where presentation differs. It does not mean any of the
following, and no row should be read as implying them:

- the native bygit window was compared with a running VS Code window;
- Chinese IME, Unicode clipboard, shortcut, selection, or undo behavior was exercised on
  a real machine;
- VoiceOver or any assistive technology was accepted, even where a row mentions
  accessibility nodes or announcements;
- any behavior was executed, installed, or observed on Windows;
- signing, notarization, Gatekeeper, or SmartScreen acceptance;
- large-repository frame-time or memory behavior.

Those are Level 2 claims. This document makes none of them. The open gaps and the
evidence required to close them are recorded in [release-status.md](release-status.md).

### Counting rule

A recorded item is exactly one table row whose ID cell is a section letter plus a
number, for example A1 or N7, with one row per ID and no duplicate or unnumbered
item rows in sections A-N. The result of a row is the first word of its Result cell.
"Match" includes "Match (superset)" because both assert that the cited Level 1
evidence covers the reference semantics; the qualifier only records an extra bygit
option or safety behavior. "Difference" and "Excluded" are counted separately, and their rationale
sections are prose, not additional rows. A recount of all 14 section tables at the
pinned commit on 2026-12-01 gives 151 items: 140 Match, 1 Difference (E12), and
10 Excluded (I8, L7, L8, N1-N7). 140 + 1 + 10 = 151.

## Reference and environment

| Item | Pinned value |
| --- | --- |
| VS Code stable release | 1.148.0 |
| Release publication time | 2026-11-25T09:44:02Z |
| VS Code source tag commit | 661626d0e72f97806550790a98fb87116c9db825 |
| Built-in Git extension version | 10.0.0 |
| VS Code documentation commit | d4293d9dff92ac20e9efded4bb85fc2b0ed3d81a |
| Documentation DateApproved | 11/25/2026 |
| bygit branch | integration/bygit |
| Host | macOS 27.0.1 (build 26A434), arm64 |
| Go | go1.27.3 darwin/arm64 |
| Git | 2.54.0 (Apple Git-157) |

The VS Code claims below are pinned to the source and documentation commits in the
table. VS Code is not installed on this machine. No native-window, visual, accessibility,
macOS-versus-Windows, or cross-platform claim is made from observation. The bygit
evidence is executable Go test evidence using real temporary repositories and the system
Git executable. Git is not mocked. Desktop evidence is headless native-shell evidence,
not a manual screenshot or a manual window inspection.

## Method and result vocabulary

Each row records the reference behavior, the bygit behavior, the code/headless evidence,
and the result. A test name is given with its source location. When a capability does not
exist, the row says so and names the nearest executable evidence plus the source audit
that establishes the absence. Absence is not presented as tested behavior. No row
records a real-machine acceptance result; see Evidence scale above.

| Result | Meaning |
| --- | --- |
| Match | The cited Level 1 evidence supports the reference semantics, including cases where the native presentation differs. It is not a native-window, IME, accessibility, or Windows acceptance result. |
| Match (superset) | The reference behavior is covered and bygit adds an explicit option or safety behavior beyond the built-in Git UI. |
| Difference | A deliberate or missing behavior difference. Every Difference is explained below. |
| Excluded | Explicitly outside bygit's specification or impossible on the pinned Git platform. Every Excluded row is explained below. |

Summary of the 151 recorded items, counted by the rule above:

| Result | Count |
| --- | --- |
| Match, including Match (superset) | 140 |
| Difference | 1 |
| Excluded | 10 |
| Total | 151 |

## A. Initialize, clone, and open

| ID | Item | VS Code 1.148.0 reference | bygit behavior | Code/headless evidence | Result |
| --- | --- | --- | --- | --- | --- |
| A1 | Initialize a repository in a folder | git.init, package.json:97; Welcome/SCM initialize flow | InitializeProject runs system git init and opens the repository | internal/app/project_test.go:15 TestInitializeProjectMakesSourceControlAvailable | Match: same result and diagnosable failure |
| A2 | Clone a repository | git.clone, package.json:85 | CloneProject runs system git clone into a chosen destination and opens it | internal/app/project_test.go:39 TestCloneProjectOpensClonedRepository | Match: no automatic remote fetch beyond the clone itself |
| A3 | Open an existing repository or a subdirectory of one | git.openRepository, package.json:104 | OpenProject resolves the enclosing repository root | internal/app/project_test.go:74 TestOpenProjectFindsEnclosingRepositoryRoot | Match: root discovery is equivalent |
| A4 | Open an ordinary non-repository folder | Built-in Git does not initialize a folder merely because it was opened | OpenProject leaves an ordinary directory without Source Control and does not run git init | internal/app/project_test.go:109 TestOpenOrdinaryDirectoryDoesNotInitializeRepository | Match: no implicit repository creation |
| A5 | Init or clone failure leaves no half-open project and reports Git diagnostics | Built-in Git surfaces the Git error and does not present a usable repository | InitializeProject and CloneProject return the Git error and do not open a project | internal/app/project_test.go:128 TestFailedInitializeDoesNotOpenProjectAndReturnsGitDiagnostics; internal/app/project_test.go:139 TestFailedCloneDoesNotOpenProjectAndReturnsGitDiagnostics | Match: complete diagnostic retained |

## B. Change groups

The reference groups are Changes (index versus working tree), Staged Changes (HEAD
versus index), and untracked files. Merge changes are shown as a separate conflict group.
The pinned documentation states these comparisons in the diff section of staging-commits.

| ID | Item | VS Code 1.148.0 reference | bygit behavior | Code/headless evidence | Result |
| --- | --- | --- | --- | --- | --- |
| B1 | Working-tree modifications | staging-commits, Changes group | Area WorkingTree, status Modified | internal/app/controller_test.go:244 TestSourceControlClassifiesRealGitChanges | Match |
| B2 | Staged modifications | staging-commits, Staged Changes group | Area Staged, status Modified | internal/app/controller_test.go:244 TestSourceControlClassifiesRealGitChanges | Match |
| B3 | Untracked files | staging-commits, untracked group | Area Untracked, status Added | internal/app/controller_test.go:244 TestSourceControlClassifiesRealGitChanges | Match |
| B4 | Same path present in both staged and working groups | staging-commits, index-versus-worktree comparison | The same path appears once per area with independent diffs | internal/app/controller_test.go:244 TestSourceControlClassifiesRealGitChanges, both.txt fixture | Match |
| B5 | Merge conflicts and both sides | merge-conflicts, conflict groups and merge editor | Area Conflicts with real unmerged status and both stage versions available | internal/app/controller_test.go:244 TestSourceControlClassifiesRealGitChanges; internal/app/merge_test.go:55 TestMergeConflictExposesRealMergeStateAndEditableMarkers | Match |
| B6 | Submodule gitlink changes and commit changes | package.json:3708 git.detectSubmodules; repository.ts:588 maps submodule resources; repository.ts:3081 loads submodules | Submodule state and gitlink changes are reported on the owning project | internal/app/submodule_test.go:276 TestSourceControlRecognizesSubmoduleChanges; internal/app/submodule_test.go:317 TestSourceControlRecognizesSubmoduleCommitChange | Match |
| B7 | Submodule conflicts | merge-conflicts conflict handling; submodule resources are ordinary conflicted paths | Submodule conflict is reported without breaking the parent project | internal/app/submodule_test.go:345 TestSourceControlRecognizesSubmoduleConflict | Match |
| B8 | Deleted and renamed paths | staging-commits change list uses Git status, including deleted and renamed resources | Deleted working and staged paths and renamed paths with OldPath are reported | internal/app/controller_test.go:298 TestSourceControlGroupsDeletedAndRenamedPaths | Match: this closes the previous evidence gap; rename detection is by Git content pairing |

## C. Stage, unstage, and discard

The built-in Git extension exposes whole-file operations and line or hunk operations.
commands.ts:1700 and 2048 are the file commands; commands.ts:1718 and 1727 are hunk and
selection staging; commands.ts:1989 is selected-range revert; staging.ts:16 applies line
changes. The bygit Controller exposes whole-file commands plus StageDiffSelection,
UnstageDiffSelection, RequestDiscardDiffSelection, StageAll, and UnstageAll. Partial
operations rebuild a patch from the selected units and pass it to system Git, so filters
and line endings stay Git's responsibility.

| ID | Item | VS Code 1.148.0 reference | bygit behavior | Code/headless evidence | Result |
| --- | --- | --- | --- | --- | --- |
| C1 | Stage a whole file | commands.ts:1700 git.stageChange | StageChange runs git add -A for the saved path | internal/app/controller_test.go:715 TestStageChangeMovesTheSavedFileIntoTheRealGitIndex | Match |
| C2 | Unstage a whole file | commands.ts:2048 git.unstage; commands.ts:2140 unstageFile | UnstageChange runs git reset for the path without touching working bytes | internal/app/controller_test.go:748 TestUnstageChangeRestoresTheIndexWithoutRevertingWorkingText | Match |
| C3 | Discard a tracked file after confirmation | commands.ts:1971 revertChange; staging-commits discard description | RequestDiscard and ConfirmDiscard use a nonce and git restore --worktree | internal/app/controller_test.go:864 TestDiscardRequiresConfirmationAndRestoresWorkingTreeFromIndex | Match |
| C4 | Discard an untracked file after confirmation | commands.ts:1971; built-in Git deletes the untracked resource | ConfirmDiscard deletes only the confirmed untracked file | internal/app/controller_test.go:913 TestConfirmedDiscardDeletesOnlyTheUntrackedFile | Match |
| C5 | Stage a hunk or selected lines | commands.ts:1718 git.diff.stageHunk; commands.ts:1727 stageSelection; staging.ts:16 applyLineChanges | StageDiffSelection re-reads the selected file, rejects unsaved/stale/binary/oversize/conflict/renamed input, rebuilds only the selected units as a patch, and applies it to the index with git apply --cached --recount; the Diff View exposes Stage Hunk and Stage Lines | internal/app/hunk_staging_test.go:71 TestStageHunkStagesOnlyThatHunk; internal/app/hunk_staging_test.go:115 TestStageSelectedLinesStagesOnlyThoseAddedLines; internal/app/hunk_staging_test.go:148 TestStageSelectedLinesRejectsSplittingAReplacementBlock; internal/desktop/shell_test.go:725 TestSourceControlStagesHunkThenAllAndUnstagesAll; internal/desktop/shell_test.go:840 TestSourceControlStagesAndUnstagesSelectedLines | Match: hunk and line staging use the same system-Git index semantics as VS Code |
| C6 | Unstage a hunk or selected lines | commands.ts:2048 and 2079 unstageSelectedRanges | UnstageDiffSelection rebuilds the inverse of the selected units and applies it to the index; unstaging every line of a newly added file removes the index entry | internal/app/hunk_staging_test.go:177 TestUnstageHunkRestoresOnlyThatHunkInTheIndex; internal/app/hunk_staging_test.go:214 TestUnstageSelectedLineKeepsOtherLinesStagedForNewFile; internal/app/hunk_staging_test.go:239 TestUnstageEveryLineRemovesTheIndexEntryForANewFile; internal/desktop/shell_test.go:840 TestSourceControlStagesAndUnstagesSelectedLines | Match: selected lines leave the index while the working tree and other staged lines stay byte-identical |
| C7 | Discard a hunk or selected lines | commands.ts:1989 revertSelectedRanges | RequestDiscardDiffSelection returns a nonce-bound confirmation explaining the impact and defaults to Cancel; confirming restores only the selected units from the index without touching other working lines | internal/app/hunk_staging_test.go:266 TestDiscardHunkRequiresConfirmationAndRestoresOnlyThatHunk; internal/app/hunk_staging_test.go:329 TestPartialDiscardRejectsStaleDiffSnapshot | Match: discard requires explicit confirmation and restores only the selected hunk or lines |
| C8 | Stage all changes | commands.ts:1598 stageAll, including tracked and untracked | StageAll re-reads status, refuses the whole batch on any unsaved edit or unresolved conflict markers, runs git add -A, and refreshes groups and diff | internal/app/hunk_staging_test.go:351 TestStageAllStagesTrackedAndUntrackedChanges; internal/app/hunk_staging_test.go:384 TestStageAllRejectsTheWholeBatchWhenAnyPathHasUnsavedEdits; internal/app/hunk_staging_test.go:555 TestPartialOperationsRejectConflictPaths; internal/desktop/shell_test.go:725 TestSourceControlStagesHunkThenAllAndUnstagesAll | Match: tracked and untracked changes enter the index in one command with all-or-nothing safety checks |
| C9 | Unstage all changes | commands.ts:2074 unstageAll | UnstageAll refuses unsaved edits and conflict paths, runs git reset (or removes index entries before the first commit), and leaves untracked or working changes in place | internal/app/hunk_staging_test.go:414 TestUnstageAllRestoresTheIndexAndKeepsWorkingTreeBytes; internal/app/hunk_staging_test.go:458 TestUnstageAllWorksBeforeTheFirstCommit; internal/app/hunk_staging_test.go:581 TestUnstageAllRejectsConflictPathsWithoutResettingThem; internal/desktop/shell_test.go:725 TestSourceControlStagesHunkThenAllAndUnstagesAll | Match: every staged path leaves the index and working bytes are preserved, including an unborn HEAD |

## D. Commit, amend, no-verify, and undo

| ID | Item | VS Code 1.148.0 reference | bygit behavior | Code/headless evidence | Result |
| --- | --- | --- | --- | --- | --- |
| D1 | Commit staged changes | package.json:337 git.commit; git.ts commit arguments | Commit runs git commit -m against the real index | internal/app/commit_test.go:14 TestCommitCreatesCommitFromStagedChangesAndRefreshesSourceControl | Match |
| D2 | Amend the latest commit | package.json:344 git.commitAmend; git.ts --amend | CommitOptions.Amend runs git commit --amend without adding a parent | internal/app/commit_test.go:286 TestCommitAmendReplacesHeadWithoutAddingAParent | Match |
| D3 | Commit with no-verify | package.json:400 git.commitNoVerify; git.ts --no-verify | CommitOptions.NoVerify skips pre-commit and commit-msg but still runs post-commit | internal/app/commit_test.go:246 TestCommitNoVerifySkipsPreCommitAndCommitMsgButRunsPostCommit | Match |
| D4 | Undo the latest non-root commit and keep changes staged | commands.ts:2803 undoCommit uses reset HEAD~ | UndoCommit runs git reset --soft HEAD~1 and refreshes staged state | internal/app/commit_test.go:193 TestUndoCommitSoftResetsHeadAndRestoresCommittedChangesToIndex | Match |
| D5 | Undo the repository first commit; files become untracked | staging-commits, Undo the last commit; commands.ts:2803 root path deletes HEAD then unstages | UndoCommit deletes HEAD for a root commit, resets the index, and leaves files untracked | internal/app/commit_test.go:351 TestUndoCommitRemovesRootCommitAndLeavesFilesUntracked | Match: fixed in this ticket |
| D6 | Hook failure keeps the index and reports complete diagnostics | Built-in Git runs hooks and surfaces stdout/stderr | A failing hook keeps the index and publishes full command output | internal/app/commit_test.go:55 TestCommitHookFailureKeepsIndexAndPublishesCompleteDiagnostics | Match |
| D7 | Commit with nothing staged fails like system Git | Built-in Git reports the Git error | The Controller returns the real git commit failure without inventing a commit | internal/app/commit_test.go:323 TestCommitWithoutStagedChangesFailsLikeSystemGit | Match |
| D8 | Undo a merge commit asks for confirmation | commands.ts:2803-2827 asks before undoing a merge commit | RequestUndoCommit reports the merge and its impact; UndoCommit refuses a merge and ConfirmUndoCommit checks the pending nonce and HEAD before resetting to the first parent. A pending confirmation is cleared when the Project changes. The desktop Source Control flow invokes a separate confirmation before confirming the merge undo. | internal/app/commit_test.go:493 TestUndoMergeCommitRequiresSeparateConfirmation; internal/app/commit_test.go:676 TestUndoMergeCommitRejectsStaleAndTamperedConfirmations; internal/app/commit_test.go:754 TestConfirmUndoCommitIsClearedOnProjectChange; internal/desktop/commit_test.go:153 TestSourceControlCommitOptionsAndMergeUndoConfirmationUseSharedController | Match |
| D9 | Commit all tracked working-tree changes | package.json:382 git.commitAll | CommitOptions.All runs git commit --all; unstaged tracked changes are committed and untracked files remain untracked | internal/app/commit_test.go:389 TestCommitAllIncludesTrackedChangesAndLeavesUntrackedFiles; internal/app/commit_test.go:575 TestCommitOptionsComposeWithHooksAmendAndNoVerify; internal/desktop/commit_test.go:153 TestSourceControlCommitOptionsAndMergeUndoConfirmationUseSharedController | Match |
| D10 | Create an empty commit | package.json:364 git.commitEmpty | CommitOptions.Empty runs git commit --allow-empty; without it Git's nothing-to-commit failure is surfaced with diagnostics | internal/app/commit_test.go:424 TestCommitEmptyCreatesCommitWithUnchangedTreeAndRefusesWithoutOption; internal/desktop/commit_test.go:153 TestSourceControlCommitOptionsAndMergeUndoConfirmationUseSharedController | Match |
| D11 | Create a signed-off commit | package.json:351 git.commitSigned | CommitOptions.SignOff runs git commit --signoff; Git appends the Signed-off-by trailer | internal/app/commit_test.go:467 TestCommitSignOffAppendsGitTrailer; internal/app/commit_test.go:575 TestCommitOptionsComposeWithHooksAmendAndNoVerify; internal/desktop/commit_test.go:153 TestSourceControlCommitOptionsAndMergeUndoConfirmationUseSharedController | Match |

## E. Diff

The reference diff editor compares index versus working tree for Changes, HEAD versus
index for Staged Changes, and has no earlier version for untracked files. It supports
inline and side-by-side layouts, automatic width-based layout, collapse unchanged
regions, whitespace ignoring, editable current side, and an accessible diff viewer.
bygit deliberately deviates on the default layout: its specification requires split at
every width, so E12 is a Difference rather than a Match.

| ID | Item | VS Code 1.148.0 reference | bygit behavior | Code/headless evidence | Result |
| --- | --- | --- | --- | --- | --- |
| E1 | Single-file working-tree diff | staging-commits, diff editor section | Structured split diff with hunks for the selected working change | internal/app/controller_test.go:339 TestSelectedWorkingTreeChangeLoadsStructuredSplitDiff | Match |
| E2 | Single-file staged diff | staging-commits, Staged Changes comparison | Staged diff is loaded from the index | internal/app/controller_test.go:630 TestStagedAndUntrackedSelectionsLoadTheirOwnDiffs | Match |
| E3 | Single-file untracked diff | staging-commits, untracked has no earlier version | Untracked diff is generated as a new-file diff without an earlier commit | internal/app/controller_test.go:630 TestStagedAndUntrackedSelectionsLoadTheirOwnDiffs | Match |
| E4 | Multi-file diff | package.json:159 git.openAllChanges | ShowMultiDiff loads every changed file with its own diff | internal/app/multi_diff_test.go:10 TestMultiDiffReviewsRealChangesAndOpensEditableSingleDiff | Match |
| E5 | Split and inline layouts | staging-commits diff layout table | SetDiffLayout switches structured split and inline views | internal/app/controller_test.go:437 TestDiffLayoutCanSwitchBetweenSplitAndInline | Match |
| E6 | Ignore whitespace | staging-commits, diff editor whitespace option | ToggleIgnoreWhitespace reloads the selected diff with Git whitespace options; the toggle flips authoritative controller state, so two rapid toggles still match real git diff output | internal/app/controller_test.go:462 TestIgnoreWhitespaceReloadsTheSelectedDiff; internal/app/controller_test.go:529 TestIgnoreWhitespaceDoubleToggleMatchesGitDiff | Match |
| E7 | Expand diff context | staging-commits, diff context controls | ExpandDiffContext reloads with the whole file as context | internal/app/controller_test.go:492 TestExpandDiffContextLoadsTheWholeFile | Match |
| E8 | Edit the current working-tree side and save | staging-commits, editable diff current side | Editable working diff saves through the shared document | internal/app/controller_test.go:659 TestWorkingTreeDiffEditsSaveThroughTheSharedDocument | Match |
| E9 | Edit the staged index side | staging-commits, Staged Changes comparison | StagedDiffSave updates only the index blob, not the working file | internal/app/controller_test.go:986 TestStagedDiffSaveUpdatesOnlyTheIndexBlob | Match: comparison matches; index save is bygit's explicit behavior |
| E10 | Rename old path and content origin | staging-commits change list; history rename following | Diff keeps OldPath and rename content origin | internal/app/commit_diff_test.go:53 TestFileHistoryCommitDiffKeepsRenameContentAndOrigin | Match |
| E11 | Conflict diff with the working resolution | merge-conflicts, conflict editor and diff | Conflict selection loads the working resolution diff with both text sides | internal/app/controller_test.go:529 TestConflictSelectionLoadsWorkingResolutionDiff | Match |
| E12 | Automatic layout by available width | staging-commits diff layout table, Automatic default | bygit spec.md:161 requires the Diff View to default to split. The controller starts in Split at every width; there is no automatic inline downgrade and no 720 DIP threshold. An explicit Inline choice persists across file switches, Source Control refreshes, and diff reloads. | internal/app/diff_reading_test.go:65 TestDiffLayoutDefaultsToSplitAndExplicitInlinePersists; internal/app/diff_reading_test.go:229 TestDiffLayoutAndCollapseSurviveLargeDiffReload; internal/desktop/diff_reading_test.go:86 TestDiffLayoutDefaultsToSplitOnNarrowViewportAndExplicitInlinePersists | Difference: accepted spec deviation, spec.md:161 requires Split by default; VS Code resolves Automatic from the available width |
| E13 | Collapse unchanged regions | staging-commits diff editor, Collapse Unchanged Regions | Unchanged regions between hunks collapse with three context lines and expand through SetDiffExpandUnchanged or the toolbar. Expanding and collapsing is presentation-only: Git text, hunks, context expansion, editing, and hunk staging stay intact. | internal/app/diff_reading_test.go:124 TestCollapseUnchangedRegionsKeepsContextAndEditing; internal/app/diff_reading_test.go:168 TestExpandDiffContextAndPresentationCollapseAreIndependent; internal/desktop/diff_reading_test.go:164 TestDiffUnchangedRegionsCollapseExpandAndStageFromCollapsedView | Match: collapse and expand without changing loaded diff content |
| E14 | Accessible diff viewer | staging-commits, accessible diff viewer actions | MyGo's Diff View exposes added, deleted, and unchanged lines as accessibility nodes. bygit adds F7 and Shift+F7 navigation across change runs, including separate changes that share one Git hunk; each move focuses the run and announces a semantic summary such as "Change 2 of 2: replaced old line 50 with new line 50". | internal/desktop/diff_reading_test.go:223 TestDiffChangeNavigationAnnouncesSemanticChange; internal/desktop/diff_reading_test.go:257 TestDiffChangeNavigationSplitsOneGitHunkIntoChanges; internal/app/diff_reading_test.go:195 TestDiffChangeSummaryDescribesRealGitHunks; internal/app/diff_reading_test.go:217 TestDiffChangeSummarySplitsMergedGitHunkIntoChanges; internal/app/diff_reading_test.go:307 TestDiffChangeSummarySplitsRunsInsideOneHunk; internal/app/diff_reading_test.go:329 TestDiffChangeSummaryWordsAdditionsAndDeletions | Match: headless screen-reader announcements and accessible line nodes; no manual VoiceOver verification, which remains a release gate |
| E15 | Read-only commit diff, including merge first parent | history and commit inspection | OpenCommitDiff provides structured read-only diffs; merge commits use first parent | internal/app/commit_diff_test.go:11 TestCommitDiffProvidesStructuredReadOnlyDiffForEveryChangedFile; internal/app/commit_diff_test.go:90 TestMergeCommitDiffUsesFirstParentAndShowsMergedChanges | Match |

## F. Branches

Create Branch and Create Branch From both switch to the new branch, matching the pinned
documentation. The explicit Create only option preserves HEAD when a user wants a ref only.

| ID | Item | VS Code 1.148.0 reference | bygit behavior | Code/headless evidence | Result |
| --- | --- | --- | --- | --- | --- |
| F1 | Switch branch and reload clean documents | branches-worktrees, checkout | SwitchBranch rejects unsaved documents, runs git switch, and reloads clean documents | internal/app/branches_test.go:58 TestSwitchBranchReloadsCleanDocumentsAndClosesMissingTabs | Match |
| F2 | Create a branch and switch to it | branches-worktrees, Create Branch and Create Branch From both switch; commands.ts:3102 _branch always checks out | CreateBranch defaults to git switch --create; the explicit Create only option keeps HEAD checked out | internal/app/branch_operations_test.go:43 TestCreateBranchSwitchesByDefaultAndCreateOnlyLeavesHead; internal/desktop/branches_test.go:128 TestSourceControlBranchStartPointAndCreateOnlyUseController | Match |
| F3 | Create a branch from an arbitrary branch, tag, or remote ref | branches-worktrees, Create Branch From prompts for a ref | BranchCreateOptions.StartPoint accepts a branch, tag, or remote-tracking ref; remote starts configure upstream | internal/app/branch_operations_test.go:85 TestCreateBranchUsesBranchTagAndRemoteTrackingStartPoints; internal/desktop/branches_test.go:128 TestSourceControlBranchStartPointAndCreateOnlyUseController | Match |
| F4 | Rename the current branch and preserve upstream | branches-worktrees, rename branch | RenameBranch runs git branch -m and refreshes upstream state | internal/app/branches_test.go:157 TestRenameCurrentBranchPreservesUpstreamAndRefreshesState | Match |
| F5 | Delete a merged local branch after confirmation | branches-worktrees, delete branch | RequestDeleteBranch and ConfirmDeleteBranch require a matching confirmation and delete a merged branch | internal/app/branches_test.go:203 TestDeleteBranchConfirmationIsCancelableAndRequiresForceForUnmerged | Match |
| F6 | Delete an unmerged branch with an explicit force choice | branches-worktrees, not-fully-merged warning with Force Delete | RequestDeleteBranch reports Unmerged and impact; the warning dialog defaults to Cancel and labels Force Delete; ConfirmDeleteBranch refuses without force and uses git branch -D only after explicit force | internal/app/branch_operations_test.go:148 TestDeleteBranchRequiresForceForUnmergedAndKeepsCommitObject; internal/desktop/branches_test.go:203 TestSourceControlUnmergedBranchRequiresForceConfirmation; internal/desktop/shell_test.go:18 TestBranchDeletionDialogsUseCancelAsDefault | Match |
| F7 | Refuse to delete the current branch | branches-worktrees, cannot delete active branch | ConfirmDeleteBranch refuses the current branch | internal/app/branches_test.go:203 TestDeleteBranchConfirmationIsCancelableAndRequiresForceForUnmerged | Match |
| F8 | Delete a remote branch | branches-worktrees:89, Delete Remote Branch; commands.ts:3313 deleteRemoteBranch | RemoteBranches lists non-symbolic tracking refs; confirmation explains collaborator impact and defaults to Cancel; ConfirmDeleteRemoteBranch runs explicit git push --delete and preserves local branches and commits | internal/app/branch_operations_test.go:335 TestDeleteRemoteBranchRequiresConfirmationAndPreservesLocalBranch; internal/desktop/branches_test.go:265 TestSourceControlRemoteBranchDeletionNeedsConfirmation; internal/desktop/shell_test.go:18 TestBranchDeletionDialogsUseCancelAsDefault | Match |

## G. Remotes and network operations

| ID | Item | VS Code 1.148.0 reference | bygit behavior | Code/headless evidence | Result |
| --- | --- | --- | --- | --- | --- |
| G1 | Add a remote | repos-remotes, add remote; commands.ts:2427 repository.addRemote | AddRemote writes real Git configuration and refreshes state | internal/app/remotes_test.go:20 TestAddRemoteUpdatesRealGitConfigurationAndSourceControlState | Match |
| G2 | Edit a remote URL | Built-in Git documents add and remove; no edit URL command is in package.json | SetRemoteURL changes the real configuration with a confirmation | internal/app/remotes_test.go:72 TestSetRemoteURLChangesRealConfigurationAndState | Match (superset): bygit adds edit |
| G3 | Rename a remote | Built-in Git has no rename-remote command in package.json | RenameRemote updates real configuration and sorted state with a confirmation | internal/app/remotes_test.go:99 TestRenameRemoteUpdatesRealConfigurationAndSortedState | Match (superset): bygit adds rename |
| G4 | Remove a remote | repos-remotes, remove remote; commands.ts:735 removeRemote | RemoveRemote deletes real configuration and refreshes deleted upstream state | internal/app/remotes_test.go:45 TestRemoveRemoteDeletesRealConfigurationAndState; internal/app/remote_operations_test.go:492 TestRemoveRemoteRefreshesDeletedUpstream | Match |
| G5 | Fetch one explicit remote | repos-remotes, fetch; package.json:611 | Fetch updates remote-tracking refs without changing the worktree | internal/app/remote_operations_test.go:58 TestFetchUpdatesRemoteTrackingWithoutChangingWorktree | Match |
| G6 | Fetch all remotes | repos-remotes, Fetch All; package.json fetch-all command | FetchAll fetches every configured remote, continues after a failing remote, and reports each failure in the diagnostic | internal/app/remote_sync_parity_test.go:30 TestFetchAllUpdatesEveryRemote; internal/app/remote_sync_parity_test.go:57 TestFetchAllReportsFailingRemoteAndStillFetchesHealthyRemotes; internal/desktop/remotes_test.go:269 TestSourceControlFetchAllPrunePullRebaseAndSyncRebaseUseSharedController | Match |
| G7 | Fetch with prune | repos-remotes:193, Fetch (Prune) | FetchPrune runs git fetch --prune for one remote and removes tracking refs deleted there while keeping live refs | internal/app/remote_sync_parity_test.go:100 TestFetchPruneRemovesDeletedRemoteBranches; internal/desktop/remotes_test.go:269 TestSourceControlFetchAllPrunePullRebaseAndSyncRebaseUseSharedController | Match |
| G8 | Pull with merge | repos-remotes, Pull; explicit merge integration | Pull runs git pull --no-edit --no-rebase and reloads clean documents | internal/app/remote_operations_test.go:86 TestPullMergesUpstreamAndReloadsCleanOpenDocuments | Match |
| G9 | Pull with rebase | repos-remotes, Pull with rebase; package.json:643 | PullRebase runs git pull --rebase; conflicts enter the existing rebase operation with Continue, Skip, and Abort; unsaved documents are refused first | internal/app/remote_sync_parity_test.go:228 TestPullRebaseReplaysLocalCommitsOnUpstream; internal/app/remote_sync_parity_test.go:262 TestPullRebaseRejectsUnsavedEditorsBeforeContactingRemote; internal/app/remote_sync_parity_test.go:316 TestPullRebaseConflictContinuesThroughExistingFlow; internal/app/remote_sync_parity_test.go:337 TestPullRebaseConflictSkipsThroughExistingFlow; internal/app/remote_sync_parity_test.go:353 TestPullRebaseConflictAbortsThroughExistingFlow; internal/desktop/remotes_test.go:497 TestSourceControlPullRebaseConflictUsesExistingOperationControls | Match |
| G10 | Push to the configured upstream | repos-remotes, Push | Push uses the configured upstream by default | internal/app/remote_operations_test.go:182 TestPushUsesConfiguredUpstreamByDefault | Match |
| G11 | Publish a branch and set upstream | repos-remotes, Publish Branch | Push with SetUpstream publishes and records the upstream | internal/app/remote_operations_test.go:230 TestPushCanExplicitlyPublishAndSetUpstream | Match |
| G12 | Force-with-lease push | commands.ts:4078-4106 force-push modes; bygit exposes the lease mode | Push supports --force-with-lease only when explicitly requested | internal/app/remote_operations_test.go:275 TestExplicitForceWithLeasePushesAfterFetchRefreshesLease; internal/app/remote_operations_test.go:252 TestForceWithLeaseDoesNotOverwriteUnknownRemoteCommit | Match |
| G13 | Plain force push | commands.ts:4084 can select Force in addition to lease modes | Plain force push runs only after RequestForcePush and ConfirmForcePush; the single-use confirmation states that remote history is overwritten and defaults to Cancel; ordinary Push never forces and force-with-lease remains available | internal/app/remote_sync_parity_test.go:417 TestForcePushRequiresExplicitConfirmationAndOverwritesRemoteHistory; internal/app/remote_sync_parity_test.go:462 TestForcePushRejectsStaleOrCanceledConfirmations; internal/desktop/remotes_test.go:406 TestSourceControlForcePushRequiresConfirmationAndOverwritesRemote; internal/desktop/shell_test.go:51 TestForcePushDialogsUseCancelAsDefault | Match |
| G14 | Sync: pull then push | repos-remotes, Sync | Sync performs the merge pull and then pushes, stopping on pull failure | internal/app/remote_operations_test.go:510 TestSyncPullsRemoteChangesAndPushesLocalCommits | Match |
| G15 | Sync with rebase | repos-remotes, sync rebase command; package.json:747 | SyncRebase pulls with rebase, stops on a pull failure, then pushes the configured upstream | internal/app/remote_sync_parity_test.go:372 TestSyncRebaseRebasesThenPushes; internal/app/remote_sync_parity_test.go:398 TestSyncRebaseConflictStopsBeforePush; internal/desktop/remotes_test.go:269 TestSourceControlFetchAllPrunePullRebaseAndSyncRebaseUseSharedController | Match |
| G16 | Redact credentials from state and diagnostics | Built-in Git must not expose remote credentials in SCM state | Remote URLs and credential-bearing change impacts are redacted | internal/app/remotes_test.go:147 TestRemoteCredentialsAreRedactedFromStateAndDiagnostics; internal/app/remotes_test.go:286 TestRemoteCredentialURLsAreRedactedInChangeImpact | Match |
| G17 | Stream remote progress and allow cancellation | Built-in Git reports remote progress; bygit also exposes explicit cancellation | Remote operations stream progress and CancelRemoteOperation stops partial work with diagnostics | internal/app/remote_operations_test.go:336 TestPushStreamsRemoteProgressAndKeepsDiagnostics; internal/app/remote_operations_test.go:385 TestCancelRemoteOperationStopsPushAndReportsPartialDiagnostics | Match (superset): cancellation is explicit |
| G18 | Push all tags or follow tags | package.json:686 git.pushTags; commands.ts:4240 pushTags | RequestPushAllTags and ConfirmPushAllTags push every local tag only after a matching nonce bound to the project root, the tag set and each tag object ID; a pending confirmation is cleared on project change; a branch push can follow annotated tags reachable from that branch | internal/app/tags_test.go:464 TestPushAllTagsConfirmationIsClearedOnProjectChange; internal/app/tags_test.go:502 TestPushAllTagsRejectsTagMovedAfterRequest; internal/app/tags_test.go:565 TestPushAllTagsRejectsRetaggedAnnotatedTagWithSameTarget; internal/app/tags_test.go:615 TestPushAllTagsRejectsTagRenamedAfterRequest; internal/app/tags_test.go:655 TestPushAllTagsImpactDoesNotImplyRemoteTagUpdates; internal/app/tags_test.go:686 TestPushAllTagsListsTagNamesWhenABranchSharesTheName; internal/app/tags_test.go:208 TestPushAllTagsPushesEveryLocalTagAndKeepsResultThroughRefresh; internal/app/tags_test.go:326 TestPushAllTagsReportsRemoteTagConflictWithoutMovingLocalTag; internal/app/remote_operations_test.go:590 TestPushFollowTagsPublishesOnlyReachableAnnotatedTags; internal/desktop/tags_push_test.go:14 TestTagsPanelPushesAllTagsOnlyAfterConfirmation; internal/desktop/tags_push_test.go:139 TestRemotesFollowTagsCheckboxFollowsReachableAnnotatedTags | Match: push-all-tags and follow-tags are explicit and use real Git refs |

## H. Stashes

| ID | Item | VS Code 1.148.0 reference | bygit behavior | Code/headless evidence | Result |
| --- | --- | --- | --- | --- | --- |
| H1 | Stash tracked changes | branches-worktrees, Manage stashes | CreateStash with the tracked scope saves the selected work | internal/app/stash_test.go:14 TestCreateStashSavesSelectedScopeAndRefreshesProject | Match |
| H2 | Include untracked files in a stash | branches-worktrees, include untracked option | StashOptions.IncludeUntracked includes real untracked files | internal/app/stash_test.go:365 TestCreateAndApplyStashReloadAnOpenUntrackedFile | Match |
| H3 | Stash only staged changes | branches-worktrees, staged stash for Git 2.35 and later | StashScope StashStaged saves only the index | internal/app/stash_test.go:62 TestCreateStashCanIncludeOnlyStagedChanges | Match |
| H4 | List and select stashes | branches-worktrees, View Stash | LoadStashes exposes entries and SelectStash selects one | internal/app/stash_test.go:431 TestRefreshSourceControlReloadsExternalStashChanges | Match |
| H5 | Inspect tracked and untracked stash diffs | branches-worktrees, stash diff | Stash selection loads tracked and untracked diffs | internal/app/stash_test.go:101 TestStashSelectionShowsTrackedAndUntrackedDiffs | Match |
| H6 | Apply a selected stash and keep it | branches-worktrees, Apply Stash | ApplyStash restores worktree and index and keeps the entry | internal/app/stash_test.go:144 TestApplyStashRestoresWorktreeAndIndexAndKeepsEntry | Match |
| H7 | Pop a selected stash and drop only that entry | branches-worktrees, Pop Stash | PopStash restores changes and drops only the selected entry | internal/app/stash_test.go:187 TestPopStashRestoresChangesAndDropsOnlyThatEntry | Match |
| H8 | Drop a selected stash after confirmation | branches-worktrees, Drop Stash | RequestDeleteStash and ConfirmDeleteStash require a matching confirmation | internal/app/stash_test.go:265 TestStashDeletionRequiresCurrentConfirmation | Match |
| H9 | A conflicting pop preserves the stash and reports recovery state | branches-worktrees, conflict handling | A conflicting pop keeps the entry and publishes recovery state | internal/app/stash_test.go:221 TestPopStashConflictPreservesEntryAndPublishesRecoveryState | Match |
| H10 | Stash commands do not silently lose unsaved editor text | Built-in Git uses dirty-editor protections | Stash commands reject unsaved documents before running Git | internal/app/stash_test.go:312 TestStashCommandsProtectUnsavedDocuments | Match (superset): explicit refusal is the safe default |
| H11 | Drop all stashes | branches-worktrees:142, Drop All Stashes | RequestDeleteAllStashes binds a single-use confirmation to the full list, the native dialog defaults to Cancel, and confirmation drops highest index first, leaves the worktree and index untouched, and reports which entries remain on failure | internal/app/stash_test.go:507 TestDeleteAllStashesRequiresDefaultSafeConfirmation; internal/app/stash_test.go:576 TestDeleteAllStashesReportsPartialDeletion; internal/app/stash_test.go:612 TestDeleteAllStashesLeavesWorktreeAndIndexUntouched; internal/desktop/shell_test.go:1435 TestStashDropAllDialogUsesCancelAsDefault; internal/desktop/stash_test.go:155 TestSourceControlDeleteAllStashesUsesDefaultSafeConfirmation | Match |

## I. Merge, rebase, cherry-pick, and merge editor

VS Code's built-in Git exposes a default merge command, merge abort, rebase, cherry-pick,
and cherry-pick abort. It does not expose dedicated no-ff, ff-only, or squash commands.
bygit exposes those strategies explicitly. Git 2.54.0 has no git merge --skip; the command
prints "error: unknown option 'skip'" and exits 129. VS Code has no merge-skip command
either, so this is excluded rather than presented as a bygit omission.

| ID | Item | VS Code 1.148.0 reference | bygit behavior | Code/headless evidence | Result |
| --- | --- | --- | --- | --- | --- |
| I1 | Merge with default fast-forward behavior | package.json:544 git.merge | Merge runs system git merge and fast-forwards when possible | internal/app/merge_test.go:13 TestMergeFastForwardsAndRefreshesOpenDocuments | Match |
| I2 | Merge with no fast-forward | Built-in UI has no dedicated no-ff command | MergeOptions.NoFastForward passes --no-ff and creates a merge commit | internal/app/merge_test.go:241 TestMergeNoFastForwardCreatesMergeCommit | Match (superset): explicit option |
| I3 | Merge fast-forward only | Built-in UI has no dedicated ff-only command | MergeOptions.FastForwardOnly rejects divergence without moving HEAD | internal/app/merge_test.go:270 TestMergeFastForwardOnlyRejectsDivergenceWithoutChangingHead | Match (superset): explicit option |
| I4 | Squash merge | Built-in UI has no dedicated squash command | MergeOptions.Squash stages the result for an ordinary commit without merge state | internal/app/merge_test.go:305 TestSquashMergeStagesResultForOrdinaryCommitWithoutMergeState | Match (superset): explicit option |
| I5 | Merge conflict exposes the real merge state and editable markers | merge-conflicts, conflict controls | Conflict state and marker text come from the real index stages | internal/app/merge_test.go:55 TestMergeConflictExposesRealMergeStateAndEditableMarkers | Match |
| I6 | Continue a merge after resolution | merge-conflicts, commit or continue after resolving | ContinueMerge commits the saved resolution and keeps unrelated work | internal/app/merge_test.go:127 TestContinueMergeCommitsSavedResolutionAndKeepsUnrelatedWork | Match |
| I7 | Abort a merge | package.json:550 git.mergeAbort | AbortMerge restores the pre-merge HEAD and preserves other work | internal/app/merge_test.go:190 TestAbortMergeRestoresPreMergeHeadAndPreservesOtherWork | Match |
| I8 | Skip a merge step | Built-in Git has no merge-skip command; Git 2.54.0 rejects git merge --skip with exit 129 | No merge-skip command exists, by design and platform limitation | Executable platform check on 2026-12-01: git merge --skip prints error unknown option skip and exits 129; source audit of internal/app/merge.go | Excluded: no such Git operation on the pinned platform |
| I9 | Rebase onto a target | package.json:556 git.rebase | RequestRebase requires a cancelable confirmation and replays commits onto the target | internal/app/history_operations_test.go:263 TestRebaseRequiresCancelableConfirmationAndReplaysCommitOntoTarget | Match |
| I10 | Rebase continue | merge-conflicts, continue operation | ContinueRebase continues after resolution and publishes the rewritten head | internal/app/history_operations_test.go:363 TestRebaseContinuesAfterConflictResolutionAndPublishesRewrittenHead | Match |
| I11 | Rebase skip | merge-conflicts, skip operation | SkipRebase omits the paused commit and returns the branch to the target | internal/app/history_operations_test.go:412 TestSkipRebaseOmitsPausedCommitAndReturnsBranchToTarget | Match |
| I12 | Rebase abort | package.json:904 git.rebaseAbort | AbortRebase restores the original branch head and keeps untracked work | internal/app/history_operations_test.go:451 TestAbortRebaseRestoresOriginalBranchHeadAndKeepsUntrackedWork | Match |
| I13 | Cherry-pick a commit | package.json:711 git.cherryPick | CherryPick applies the commit and refreshes documents and Source Control | internal/app/history_operations_test.go:25 TestCherryPickAppliesCommitAndRefreshesOpenDocumentAndSourceControl | Match |
| I14 | Cherry-pick continue | merge-conflicts, continue operation | CherryPickContinue continues after conflict resolution through the shared Controller | internal/app/history_operations_test.go:102 TestCherryPickContinuesAfterConflictResolutionThroughSourceControl | Match |
| I15 | Cherry-pick skip | merge-conflicts, skip operation | SkipCherryPick discards only the paused commit and refreshes state | internal/app/history_operations_test.go:143 TestSkipCherryPickDiscardsOnlyPausedCommitAndRefreshesState | Match |
| I16 | Cherry-pick abort | package.json:723 git.cherryPickAbort | AbortCherryPick restores the original head and keeps untracked work | internal/app/history_operations_test.go:178 TestAbortCherryPickRestoresOriginalHeadAndKeepsUntrackedWork | Match |
| I17 | Merge editor loads real base, current, and incoming stages | merge-conflicts, three-way merge editor | OpenMergeEditor reads real :1, :2, and :3 stages | internal/app/merge_editor_test.go:80 TestMergeEditorLoadsRealBaseCurrentAndIncomingStages | Match |
| I18 | Accept current, incoming, or a combination | merge-conflicts, accept current or incoming and combine | AcceptMergeFile and EditMergeResult support the three resolution choices | internal/app/merge_editor_test.go:123 TestMergeEditorAcceptsCombinesEditsSavesAndDiscards | Match |
| I19 | Edit the result and accept individual regions | merge-conflicts, result editor and region actions | EditDiff and AcceptMergeRegion edit the result and accept regions | internal/app/merge_editor_test.go:123 TestMergeEditorAcceptsCombinesEditsSavesAndDiscards | Match |
| I20 | Save or discard the merge result | merge-conflicts, merge editor completion and abort | SaveMergeEditor, DiscardMergeEditor, and dirty-result protection operate on the real result | internal/app/merge_editor_test.go:123 TestMergeEditorAcceptsCombinesEditsSavesAndDiscards; internal/app/merge_editor_test.go:867 TestMergeEditorDirtyResultRefusesAbortAndSavedResultAbortsCleanly | Match |
| I21 | Complete one merge file and stage only that file | merge-conflicts:123, Complete Merge stages that file and does not finish the repository operation | CompleteMergeEditor stages one path and leaves other conflicts pending | internal/app/merge_editor_test.go:194 TestMergeEditorCompleteStagesOneFileAndContinuesOnlyAfterAllResolved | Match |
| I22 | After the last conflicted file, require a separate user commit or continue action | merge-conflicts:123 and 141-156, user must commit or continue after the merge editor | Completing the last unresolved file stages it, leaves the merge in progress, and publishes All conflicts resolved; RequestContinueMerge/ContinueMerge require a single-use, head-bound confirmation whose dialog defaults to Cancel, a failing commit hook keeps MERGE_HEAD and history unchanged while publishing diagnostics, and Commit or ContinueMerge performs the separate finish | internal/app/merge_editor_test.go:194 TestMergeEditorCompleteStagesOneFileAndContinuesOnlyAfterAllResolved; internal/app/merge_editor_test.go:280 TestContinueMergeRequiresSingleUseFinishConfirmation; internal/app/merge_editor_test.go:607 TestMergeEditorExplicitCommitFinishesResolvedMerge; internal/app/merge_editor_test.go:645 TestMergeEditorAbortAfterAllConflictsResolvedHonorsUnsavedDocuments; internal/app/merge_editor_test.go:922 TestContinueMergeSurfacesPreCommitHookFailureAndKeepsHistory; internal/app/merge_test.go:392 TestContinueAndAbortMergeRejectUnsavedEditors; internal/desktop/shell_test.go:1452 TestMergeFinishDialogUsesCancelAsDefault | Match |
| I23 | Resolve modify/delete conflicts in both directions | merge-conflicts, deleted-side handling | ResolveMergeDeletion handles deletion and surviving-side choices in both directions | internal/app/merge_editor_test.go:696 TestMergeEditorResolvesModifyDeleteAsDeletionInBothDirections; internal/app/merge_editor_test.go:760 TestMergeEditorResolvesModifyDeleteKeepingSurvivingSide | Match |
| I24 | Edit conflict text directly | merge-conflicts, edit conflict markers in the editor | Conflict diff text is editable and staging refuses unresolved markers | internal/app/merge_test.go:55 TestMergeConflictExposesRealMergeStateAndEditableMarkers; internal/app/merge_editor_test.go:485 TestStageChangeRefusesUnresolvedConflictMarkers | Match |
| I25 | Protect a dirty merge-editor result on abort | merge-conflicts, confirmation and safe abort | Abort and discard refuse a dirty result and succeed after save | internal/app/merge_editor_test.go:867 TestMergeEditorDirtyResultRefusesAbortAndSavedResultAbortsCleanly | Match |

## J. Tags

| ID | Item | VS Code 1.148.0 reference | bygit behavior | Code/headless evidence | Result |
| --- | --- | --- | --- | --- | --- |
| J1 | Create a lightweight tag | package.json:562 git.createTag; commands.ts:3466 | CreateTag with an empty message creates a lightweight tag | internal/app/tags_test.go:14 TestTagLifecycleUsesRealRefsAndNeverDeletesRemoteTags | Match |
| J2 | Create an annotated tag | package.json:562 and 569; commands.ts:3466 | CreateTag with a message creates an annotated tag | internal/app/tags_test.go:14 TestTagLifecycleUsesRealRefsAndNeverDeletesRemoteTags | Match |
| J3 | Delete a local tag after confirmation | package.json:569 git.deleteTag; commands.ts:3471 | RequestDeleteLocalTag and ConfirmDeleteLocalTag require a matching nonce and never touch the remote | internal/app/tags_test.go:14 TestTagLifecycleUsesRealRefsAndNeverDeletesRemoteTags | Match |
| J4 | Push tags to a remote | package.json:686 git.pushTags; commands.ts:4240; git.ts:2617 adds --tags, so the command pushes every tag | RequestPushAllTags and ConfirmPushAllTags push every local tag with git push --tags only after a matching nonce bound to the project root, the tag set and each tag object ID; no tag is forced, differing remote tags fail with diagnostics, and the confirmation says so | internal/app/tags_test.go:464 TestPushAllTagsConfirmationIsClearedOnProjectChange; internal/app/tags_test.go:502 TestPushAllTagsRejectsTagMovedAfterRequest; internal/app/tags_test.go:565 TestPushAllTagsRejectsRetaggedAnnotatedTagWithSameTarget; internal/app/tags_test.go:615 TestPushAllTagsRejectsTagRenamedAfterRequest; internal/app/tags_test.go:655 TestPushAllTagsImpactDoesNotImplyRemoteTagUpdates; internal/app/tags_test.go:686 TestPushAllTagsListsTagNamesWhenABranchSharesTheName; internal/app/tags_test.go:208 TestPushAllTagsPushesEveryLocalTagAndKeepsResultThroughRefresh; internal/app/tags_test.go:293 TestPushAllTagsReportsNoTagsWithoutContactingRemote; internal/app/tags_test.go:326 TestPushAllTagsReportsRemoteTagConflictWithoutMovingLocalTag; internal/app/tags_test.go:380 TestPushAllTagsTargetsOnlyTheConfirmedRemote; internal/app/tags_test.go:426 TestPushAllTagsRejectsScopeChangedAfterRequest; internal/desktop/tags_push_test.go:14 TestTagsPanelPushesAllTagsOnlyAfterConfirmation | Match: every tag can be pushed explicitly to the confirmed remote |
| J5 | Delete a remote tag after confirmation | package.json:605 git.deleteRemoteTag; commands.ts:3850 | RequestDeleteRemoteTag and ConfirmDeleteRemoteTag delete exactly one confirmed remote tag and keep the local tag | internal/app/tags_test.go:115 TestRemoteTagOperationsAreExplicitAndConfirmed | Match |
| J6 | List and open tags | Built-in Git tag commands and SCM tag actions | ListTags reads local metadata and OpenTag resolves the target commit | internal/app/tags_test.go:14 TestTagLifecycleUsesRealRefsAndNeverDeletesRemoteTags | Match |
| J7 | Follow tags on a branch push | repository.ts:2563 pushFollowTags; git.ts:2617 --follow-tags | PushOptions.FollowTags adds --follow-tags to a branch push; only annotated tags reachable from the pushed branch travel | internal/app/remote_operations_test.go:590 TestPushFollowTagsPublishesOnlyReachableAnnotatedTags; internal/app/remote_operations_test.go:622 TestPushWithoutFollowTagsLeavesReachableAnnotatedTagsLocal; internal/desktop/tags_push_test.go:139 TestRemotesFollowTagsCheckboxFollowsReachableAnnotatedTags | Match: reachable annotated tags follow, lightweight tags do not |

## K. Graph, history, blame, and multi-diff

| ID | Item | VS Code 1.148.0 reference | bygit behavior | Code/headless evidence | Result |
| --- | --- | --- | --- | --- | --- |
| K1 | Project history graph with parents, refs, and lanes | history, Source Control Graph | The graph exposes merge parents, branch references, stable lanes, and edges | internal/app/history_graph_test.go:14 TestProjectHistoryExposesMergeParentsAndBranchReferences; internal/app/history_graph_test.go:65 TestHistoryGraphAssignsStableLanesEdgesAndReferencesForRealMerge | Match |
| K2 | File history, following renames | history, file history and Timeline | ShowFileHistory uses git log --follow and filters the selected file | internal/app/branches_test.go:280 TestHistoryUsesRealGitAndFiltersFileCommits | Match |
| K3 | Open an immutable historical file version | history, open file at revision | OpenHistoryVersion opens a read-only historical blob without changing the worktree | internal/app/branches_test.go:326 TestHistoryOpensImmutableVersionAndRealCommitDiffWithoutChangingWorktree | Match |
| K4 | Open a commit diff | history, inspect commit | OpenCommitDiff loads the structured read-only commit diff | internal/app/commit_diff_test.go:11 TestCommitDiffProvidesStructuredReadOnlyDiffForEveryChangedFile | Match |
| K5 | Multi-file diff for a change set or commit | package.json:159 git.openAllChanges | ShowMultiDiff reviews all real changes and can open one editable diff | internal/app/multi_diff_test.go:10 TestMultiDiffReviewsRealChangesAndOpensEditableSingleDiff | Match |
| K6 | Blame committed and working lines | history, blame editor decoration and status bar | ShowBlame attributes committed and working lines, including NotCommitted | internal/app/blame_test.go:11 TestBlameAttributesCommittedAndWorkingLinesAndJumpsToCommitDiff | Match |
| K7 | Jump from blame to the commit diff | history, blame navigation | OpenBlameLine opens the relevant commit diff, including working-tree base commit | internal/app/blame_test.go:11 TestBlameAttributesCommittedAndWorkingLinesAndJumpsToCommitDiff; internal/app/blame_test.go:90 TestWorkingTreeBlameNavigationOpensTheLineBaseCommit | Match |
| K8 | No-history file has an actionable diagnostic | history, file with no commits | No-history file yields empty history and an actionable blame diagnostic | internal/app/no_history_test.go:10 TestNoHistoryFileHasEmptyHistoryAndActionableBlameDiagnostic | Match |
| K9 | Compare a commit with a branch, tag, or arbitrary ref | history, compare commit with branch or tag; commands.ts:3240 git.graph.compareRef | A selected commit can be compared with a branch, tag, remote-tracking ref, or any commit-ish revision. The read-only comparison reuses the commit-diff surface with its file list, per-file patches, and split/inline layout. | internal/app/compare_test.go:37 TestCompareCommitWithBranchTagAndRemoteRef; internal/desktop/history_compare_blame_test.go:65 TestHistoryCompareWithBranchAndMergeBaseRendersReadOnlyDiff; internal/desktop/history_compare_blame_test.go:152 TestHistoryCompareLoadIsDispatchedWithoutBlockingTheUI | Match |
| K10 | Compare with a remote or merge base | commands.ts:3380-3420 compareWithRemote and compareWithMergeBase | CompareHistoryCommitWithMergeBase diffs the selected commit against Git's merge base with a branch, tag, remote-tracking ref, or commit. Remote-tracking refs also work through the explicit comparison command. | internal/app/compare_test.go:37 TestCompareCommitWithBranchTagAndRemoteRef; internal/app/compare_test.go:121 TestCompareCommitWithMergeBase; internal/desktop/history_compare_blame_test.go:65 TestHistoryCompareWithBranchAndMergeBaseRendersReadOnlyDiff | Match |
| K11 | Inline blame decoration and status bar item | history, blame editor decoration and status bar | The Text Editor shows opt-in trailing author and short-commit attribution for visible lines. A status-bar item shows the caret line's author, summary, and commit and can jump back to the Commit Graph. The dedicated Blame view remains. | internal/app/compare_test.go:183 TestInlineBlameAttributesDocumentLinesAndHides; internal/app/compare_test.go:231 TestShowCommitInHistorySelectsBlamedCommit; internal/desktop/history_compare_blame_test.go:243 TestInlineBlameDecorationStatusBarAndHistoryJump; internal/desktop/history_compare_blame_test.go:323 TestInlineBlameLoadIsDispatchedWithoutBlockingTheUI; internal/desktop/history_compare_blame_test.go:372 TestInlineBlameInlaysFollowLinesAndIgnoreStaleText | Match |

## L. Worktrees

| ID | Item | VS Code 1.148.0 reference | bygit behavior | Code/headless evidence | Result |
| --- | --- | --- | --- | --- | --- |
| L1 | List worktrees with branch, path, and status | branches-worktrees, worktree management | ListWorktrees reads real metadata and status | internal/app/worktrees_test.go:29 TestWorktreesListRealMetadataBranchPathAndStatus | Match |
| L2 | Add a worktree | branches-worktrees, Create Worktree; package.json:581 | AddWorktree creates a real checkout and keeps one project root | internal/app/worktrees_test.go:89 TestAddWorktreeCreatesRealCheckoutAndKeepsOneRoot | Match |
| L3 | Open a worktree as an independent project window | branches-worktrees, worktrees appear as separate repositories | The native shell opens the worktree as an independent project | internal/desktop/worktrees_test.go:13 TestWorktreesPanelAddsOpensAndRemovesRealWorktree | Match |
| L4 | Remove a clean worktree after confirmation | branches-worktrees, delete worktree | RequestRemoveWorktree and ConfirmRemoveWorktree recheck eligibility and require a matching confirmation | internal/app/worktrees_test.go:162 TestRemoveWorktreeRequiresEligibilityAndCancelFirstConfirmation | Match |
| L5 | Force-delete a dirty worktree with untracked or modified files | branches-worktrees, Force Delete for modified or untracked worktrees | RequestForceRemoveWorktree prepares a nonce-bound force confirmation for a dirty linked worktree, refuses current, main, locked, missing, and prunable worktrees, and lists the uncommitted paths that will be lost. ConfirmRemoveWorktree rechecks HEAD and raw status, then runs git worktree remove --force; the branch and its commits are kept. The desktop flow requires two explicit confirmations, both defaulting to Cancel. | internal/app/worktree_force_test.go:13 TestForceRemoveWorktreeRequiresFreshConfirmationAndKeepsBranchCommit; internal/app/worktree_force_test.go:121 TestForceRemoveWorktreeKeepsCurrentMainLockedAndMissingRules; internal/desktop/worktree_force_migrate_test.go:32 TestWorktreesPanelForceRemoveRequiresTwoConfirmations | Match (superset): VS Code offers one force-delete prompt; bygit adds a second confirmation, a single-use nonce, and a stale-status recheck |
| L6 | Compare or migrate changes between worktrees | commands.ts:3492 git.migrateWorktreeChanges | RequestMigrateWorktreeChanges and ConfirmMigrateWorktreeChanges move the current worktree's staged, working, and untracked changes to a selected target. The confirmation lists the moved paths and states what stays behind. They refuse unsaved editors, External Change, merge, rebase, or cherry-pick state, conflicts, target staged changes, and exact source/target path overlap. The stash transaction preserves non-overlapping target changes and restores both worktrees when the real Git apply conflicts. | internal/app/worktree_migration_test.go:22 TestMigrateWorktreeChangesMovesStagedWorkingAndUntracked; internal/app/worktree_migration_test.go:118 TestMigrateWorktreeChangesPreservesNonOverlappingTargetChanges; internal/app/worktree_migration_test.go:164 TestMigrateWorktreeChangesRefusesTargetOverlapWithoutChangingEitherWorktree; internal/app/worktree_migration_test.go:249 TestMigrateWorktreeChangesRestoresBothWorktreesOnRealGitConflict; internal/desktop/worktree_force_migrate_test.go:122 TestWorktreesPanelMigratesRealChangesToSelectedWorktree | Match: the migration capability is equivalent; bygit migrates the current worktree into the selected target, the reverse direction of the VS Code command |
| L7 | Worktree include and symlink experimental features | branches-worktrees, worktree include and symlink settings | Not implemented | Spec excludes these experimental features; no executable test | Excluded: out of scope |
| L8 | Aggregate multiple worktrees in one window | branches-worktrees, worktrees are separate repositories in the multi-root UI | bygit is single-root and does not aggregate worktrees | internal/app/worktrees_test.go:427 TestWorktreeWindowsDoNotAggregateChanges | Excluded: single-root specification |

## M. Submodules

| ID | Item | VS Code 1.148.0 reference | bygit behavior | Code/headless evidence | Result |
| --- | --- | --- | --- | --- | --- |
| M1 | Detect clean, modified, uninitialized, missing, and broken submodules | package.json:3708 detectSubmodules; repository.ts:3081 loads submodule state | Submodule state exposes clean, modified, conflicted, uninitialized, missing, and broken states with details | internal/app/submodule_test.go:117 TestSourceControlExplainsMissingAndUninitializedSubmodules; internal/app/submodule_test.go:239 TestSourceControlReportsBrokenSubmoduleAndKeepsProjectUsable | Match |
| M2 | Recognize a gitlink working-tree modification | repository.ts:588 maps submodule resources to SCM changes | A modified submodule worktree is reported on the parent project | internal/app/submodule_test.go:276 TestSourceControlRecognizesSubmoduleChanges | Match |
| M3 | Recognize a submodule commit change | repository.ts:3081 submodule commits; SCM gitlink status | A changed recorded submodule commit is reported | internal/app/submodule_test.go:317 TestSourceControlRecognizesSubmoduleCommitChange | Match |
| M4 | Recognize a submodule conflict | merge-conflicts, conflicted resources | A submodule conflict is reported and keeps the parent project usable | internal/app/submodule_test.go:345 TestSourceControlRecognizesSubmoduleConflict | Match |
| M5 | Open a submodule as an independent project | Built-in Git opens a submodule repository | SubmoduleProjectRoot opens an independent project with its own root and diagnostics | internal/app/submodule_test.go:155 TestSubmoduleProjectRootOpensIndependentProject; internal/desktop/submodule_test.go:49 TestSourceControlOpensSubmoduleAsIndependentProjectWindow | Match |
| M6 | Recursive clone obtains submodules | package.json:91 git.cloneRecursive | CloneProjectWithOptions RecurseSubmodules obtains the real submodule checkout | internal/app/submodule_test.go:61 TestRecursiveCloneObtainsSubmodules; internal/desktop/submodule_test.go:129 TestCloneFromWelcomeIncludesSubmodulesByDefault | Match |
| M7 | Non-recursive clone leaves the submodule uninitialized | Built-in Git clone and submodule behavior | Non-recursive clone leaves the submodule uninitialized and visible as such | internal/app/submodule_test.go:90 TestNonRecursiveCloneLeavesSubmoduleUninitialized | Match |
| M8 | Recursive clone failure cleans up without a half-open project | Built-in Git clone failure handling | A failed recursive clone leaves no project | internal/app/submodule_test.go:399 TestRecursiveCloneFailureLeavesNoProject | Match |

## N. Explicit exclusions

These are not parity failures. They are outside bygit's specification or are extension
products that are not part of VS Code's built-in Git.

| ID | Item | VS Code 1.148.0 reference | bygit behavior | Code/headless evidence | Result |
| --- | --- | --- | --- | --- | --- |
| N1 | Automatic background fetch | repos-remotes documents the autofetch setting | No automatic fetch; every fetch is explicit | internal/app/remote_operations_test.go:442 TestRefreshSourceControlNeverFetchesAutomatically | Excluded: bygit spec requires explicit network actions |
| N2 | Multi-root or multi-repository aggregation | repos-remotes documents the Repositories view for multiple folders | One Project and one repository root per window | internal/app/controller_test.go:131 TestOpeningAnotherProjectReplacesTheSingleWindowRoot | Excluded: single-root specification |
| N3 | GitHub identity, pull requests, and issues | github documentation; provided by the GitHub Pull Requests extension, not built-in Git | Not implemented | No executable test: product scope excludes non-Git provider features | Excluded: not built-in Git |
| N4 | GitLens, blame extensions, and arbitrary Git extensions | Extension marketplace features, not built-in Git | Not implemented | No executable test: product scope excludes extension-provided features | Excluded: not built-in Git |
| N5 | AI or Copilot conflict resolution | merge-conflicts, experimental AI conflict resolution | Not implemented | No executable test: product scope excludes AI integration | Excluded: outside specification |
| N6 | Non-Git Timeline providers | history, Timeline integration | Only the Git history and file history views are provided | No executable test: product scope excludes non-Git Timeline | Excluded: outside specification |
| N7 | GitHub Repositories virtual filesystem and browse-without-clone | github documentation; provided by the GitHub Repositories extension | Not implemented; bygit always uses a real local worktree | No executable test: product scope excludes virtual repositories | Excluded: not built-in Git |

## Fixed gaps

Two acceptance gaps were closed in the ticket that produced the main record. They are
the only production changes and new evidence tests from that pass. The five gaps that
follow were closed later by follow-up ticket 25 and are held to the same executable
standard. Tickets 28 and 31 closed the remaining remote-sync, history-comparison,
and inline-blame gaps recorded as items 8-11.

1. Undoing the repository's first commit. The Controller previously ran reset --soft HEAD~1
   and failed on a root commit. It now inspects rev-list --parents and, for a root commit,
   deletes HEAD and resets the index, leaving the files untracked. This matches the
   documented VS Code behavior. Evidence: internal/app/commit_test.go:351
   TestUndoCommitRemovesRootCommitAndLeavesFilesUntracked. Source: internal/app/commit.go.

2. Deleted and renamed change groups. The existing status parser already returned the
   correct areas and statuses, but there was no acceptance test that separated a deleted
   working file, a deleted staged file, and a staged rename with OldPath. The new test uses
   unique file contents so Git cannot pair the rename with an unrelated deletion. Evidence:
   internal/app/controller_test.go:298 TestSourceControlGroupsDeletedAndRenamedPaths.

3. Hunk and selected-line staging. StageDiffSelection rebuilds a patch for the selected
   units and applies it with git apply --cached --recount, so the working tree is never
   modified. It rejects a stale snapshot, unsaved edits, binary or oversize content,
   conflict paths, renames, and a line selection that splits a replacement block before
   Git runs. Evidence: internal/app/hunk_staging_test.go
   TestStageHunkStagesOnlyThatHunk, TestStageSelectedLinesStagesOnlyThoseAddedLines,
   TestStageSelectedLinesRejectsSplittingAReplacementBlock,
   TestPartialStageRejectsStaleDiffSnapshot,
   TestPartialStageRejectsUnsavedEditsWithoutTouchingTheIndex,
   TestPartialStageRejectsBinaryDiff, TestPartialStageRejectsOversizeText, and
   TestPartialOperationsRejectConflictPaths; the desktop flow is covered by
   internal/desktop/shell_test.go TestSourceControlStagesHunkThenAllAndUnstagesAll and
   TestSourceControlStagesAndUnstagesSelectedLines. Source:
   internal/app/diff_selection.go.

4. Hunk and selected-line unstaging. UnstageDiffSelection applies the inverse selection
   to the index and leaves other staged hunks in place. Unstaging every line of a newly
   added file removes its index entry instead of leaving an empty file. Evidence:
   internal/app/hunk_staging_test.go TestUnstageHunkRestoresOnlyThatHunkInTheIndex,
   TestUnstageSelectedLineKeepsOtherLinesStagedForNewFile,
   TestUnstageEveryLineRemovesTheIndexEntryForANewFile, and
   TestPartialUnstageRejectsRenamedPath.

5. Hunk and selected-line discard. RequestDiscardDiffSelection records a nonce-bound
   pending discard, and the native dialog defaults to Cancel. Confirming restores only
   the selected lines from the index with git apply --recount and rechecks the snapshot
   first. Evidence: internal/app/hunk_staging_test.go
   TestDiscardHunkRequiresConfirmationAndRestoresOnlyThatHunk and
   TestPartialDiscardRejectsStaleDiffSnapshot; internal/desktop/shell_test.go
   TestSourceControlStagesHunkThenAllAndUnstagesAll covers the hunk action surface.

6. Stage All. StageAll reads fresh status and refuses the whole batch if any changed path
   has unsaved edits or an unresolved conflict marker, then runs git add -A for tracked
   and untracked files and refreshes the groups and diff. Evidence:
   internal/app/hunk_staging_test.go TestStageAllStagesTrackedAndUntrackedChanges,
   TestStageAllRejectsTheWholeBatchWhenAnyPathHasUnsavedEdits, and
   TestPartialOperationsRejectConflictPaths; internal/desktop/shell_test.go
   TestSourceControlStagesHunkThenAllAndUnstagesAll.

7. Unstage All. UnstageAll refuses unsaved edits and conflict paths, then restores the
   index with git reset -q, or git rm -r --cached for a repository without HEAD, and
   leaves untracked files untracked. Evidence: internal/app/hunk_staging_test.go
   TestUnstageAllRestoresTheIndexAndKeepsWorkingTreeBytes,
   TestUnstageAllWorksBeforeTheFirstCommit, and
   TestUnstageAllRejectsConflictPathsWithoutResettingThem; internal/desktop/shell_test.go
   TestSourceControlStagesHunkThenAllAndUnstagesAll.

8. Compare with a branch, tag, remote ref, or arbitrary commit. CompareHistoryCommitWithRef
   resolves both sides with git rev-parse, then reuses readDiffBetween for the read-only
   file list and per-file patches. The comparison cannot edit either side. Evidence:
   internal/app/compare_test.go:37 TestCompareCommitWithBranchTagAndRemoteRef;
   internal/desktop/history_compare_blame_test.go:65
   TestHistoryCompareWithBranchAndMergeBaseRendersReadOnlyDiff. Source:
   internal/app/compare.go, internal/app/commit_diff.go.

9. Compare with a merge base. CompareHistoryCommitWithMergeBase resolves both revisions,
   runs git merge-base, and compares the selected commit with that base. An unresolvable
   ref or unrelated histories publish the Git failure instead of an empty diff. Evidence:
   internal/app/compare_test.go:121 TestCompareCommitWithMergeBase;
   internal/app/compare_test.go:141 TestCompareCommitFailuresPublishDiagnostics. Source:
   internal/app/compare.go.

10. Inline blame decoration and status bar. ShowInlineBlame keeps a separate snapshot
    from the dedicated Blame view. The desktop editor renders trailing author and
    short-commit attribution for the visible range, hides attribution when edited text no
    longer matches the snapshot, and shows the caret line's author, summary, and commit in
    a status-bar row. The toggle loads blame through the background dispatcher; the jump
    back to history selects the blamed commit. Evidence:
    internal/app/compare_test.go:183 TestInlineBlameAttributesDocumentLinesAndHides;
    internal/app/compare_test.go:231 TestShowCommitInHistorySelectsBlamedCommit;
    internal/desktop/history_compare_blame_test.go:243
    TestInlineBlameDecorationStatusBarAndHistoryJump;
    internal/desktop/history_compare_blame_test.go:323
    TestInlineBlameLoadIsDispatchedWithoutBlockingTheUI. Source: internal/app/blame.go,
    internal/desktop/inline_blame.go.

11. Remote-sync command gaps (G6, G7, G9, G13, G15). FetchAll iterates every configured
    remote instead of relying on git fetch --all, so each remote gets its own progress and
    cancellation and failures are collected into one per-remote diagnostic. A local Git
    2.54.0 experiment showed fetch --all also exits 1 and still updates healthy remotes,
    so the loop is about attribution and control, not the exit status. FetchPrune runs the
    explicit prune fetch. PullRebase and SyncRebase enter the existing rebase operation on
    conflict, including its Continue, Skip, and Abort controls. Plain force push is
    reachable only through a single-use RequestForcePush/ConfirmForcePush confirmation
    with a Cancel default; ordinary Push remains non-forcing and force-with-lease is
    unchanged. Evidence: internal/app/remote_sync_parity_test.go
    TestFetchAllUpdatesEveryRemote, TestFetchAllReportsFailingRemoteAndStillFetchesHealthyRemotes,
    TestFetchPruneRemovesDeletedRemoteBranches, TestPullRebaseReplaysLocalCommitsOnUpstream,
    TestPullRebaseConflictContinuesThroughExistingFlow,
    TestPullRebaseConflictSkipsThroughExistingFlow,
    TestPullRebaseConflictAbortsThroughExistingFlow, TestSyncRebaseRebasesThenPushes,
    TestForcePushRequiresExplicitConfirmationAndOverwritesRemoteHistory,
    TestForcePushRejectsStaleOrCanceledConfirmations, and
    TestRemoteCredentialFailureIsDiagnosedWithoutPrompting;
    internal/desktop/remotes_test.go
    TestSourceControlFetchAllPrunePullRebaseAndSyncRebaseUseSharedController,
    TestSourceControlForcePushRequiresConfirmationAndOverwritesRemote, and
    TestSourceControlPullRebaseConflictUsesExistingOperationControls;
    internal/desktop/shell_test.go TestForcePushDialogsUseCancelAsDefault. Source:
    internal/app/remote_operations.go, internal/desktop/remotes.go, and
    internal/desktop/shell.go.

No other production behavior was changed by the ticket 25 acceptance pass. Ticket 26's
commit-option and merge-undo work is recorded in D8-D11 rather than repeated here. Ticket
31's comparison and inline-blame work is recorded in K9-K11. Ticket 28 limited its
changes to the remote-sync commands and their desktop controls. Ticket 33's worktree
force-removal and migration work closed L5 and L6. E12 remains an accepted Difference
because spec.md:161 requires Split by default; the rationale below records that deviation.

## Documented differences and rationale

Commit-all, empty commit, signoff, and the separate merge-commit undo confirmation were
implemented by ticket 26 and are recorded in D8-D11 with executable evidence. Per-hunk
and per-line stage, unstage, and discard, plus Stage All and Unstage All, were implemented
by ticket 25 and are no longer differences; the fixed-gaps record above names their
executable evidence.

Branch creation now defaults to switching and accepts an arbitrary start point, with an
explicit Create only option for ref-only creation. Unmerged branch deletion follows VS
Code's warning-and-force flow: Cancel is the default, Force Delete is clearly labeled, and
the Controller requires the explicit force choice. Dirty worktree removal refuses by
default and offers a two-confirmation force removal that lists the uncommitted paths,
rechecks HEAD and raw status, keeps the branch and its commits, and still refuses the
current, main, locked, missing, and prunable worktrees. Worktree changes can be migrated
to a selected target after a confirmation that lists the moved paths and states what does
not move; migration refuses unsaved editors, External Change, in-progress operations,
conflicts, target staged changes, and path overlap, and restores both worktrees when the
real Git apply conflicts. Remote branch deletion is explicit, explains the collaborator
impact, defaults to Cancel, and never fetches implicitly.

Pull still defaults to a merge and does not consult pull.rebase; Pull with rebase and
Sync with rebase are explicit separate commands, so neither rewrites history implicitly.
Plain force push is available only after a single-use confirmation that states the remote
history overwrite and defaults to Cancel; ordinary Push never forces, and
force-with-lease remains the safer explicit force mode. Fetch supports one remote, an
explicit prune, and all configured remotes with per-remote diagnostics. Push-all-tags is a
separate nonce-confirmed command that never forces; branch push can follow only annotated
tags reachable from the pushed branch.

Undoing a merge commit asks for a separate destructive confirmation that states the merge
result will be removed; the confirmed action resets to the first parent and keeps the
merged contents staged. Ordinary undo does not prompt. The merge editor stages the last
resolved file and leaves the merge in progress with an explicit commit-or-continue state;
this matches VS Code's separate completion action. Merge-skip is excluded because
Git 2.54.0 has no merge --skip operation, and VS Code's built-in Git has no such command.

Diff layout defaults to Split at every width, as required by spec.md:161, instead of
VS Code's automatic width-based layout. The 720 DIP automatic inline downgrade and its
width tracking were removed; an explicit Inline choice persists across file switches,
refreshes, and reloads. Unchanged regions collapse and expand independently of context
expansion, editing, and staging. The diff viewer exposes accessible line nodes, and F7 or Shift+F7
moves change by change with a semantic announcement. Inline blame decorates the visible
range plus a fixed margin and refreshes when toggled or reloaded; it is not continuously
repainted after external history changes, and edited lines lose attribution until blame
is loaded again. These are presentation or scope differences and are listed individually
above rather than folded into a general claim.

## Follow-up ownership

Every Difference row has an owner. Tickets 25, 26, 27, 28, 29, 30, 31, 32, and 33
converted C5-C9, D8-D11, F2/F3/F6/F8, G6/G7/G9/G13/G15, G18/J4/J7, H11/I22, E13-E14,
and L5/L6 to Match. Ticket 39 closed E12 as an accepted spec deviation rather than a
Match, so E12 remains a Difference with an explicit owner.

| Follow-up ticket | Matrix rows |
| --- | --- |
| 39 (closed: accepted spec deviation, spec.md:161) | E12 |

## Acceptance commands and result

The Level 1 gate was run on 2026-12-01 at code evidence pin cd181c0 against the
pinned environment above. These commands establish code behavior only; they do not
close any row of [release-status.md](release-status.md).

- go test -race -count=1 ./... passed for bygit/internal/app, bygit/internal/desktop, and bygit/internal/release.
- go vet ./... completed with no findings.
- The root-undo and deleted/renamed evidence was also run directly with -run before the full suite.
- The D8-D11 commit-option and desktop merge-undo evidence was also run directly with -run.
- The C5-C9 hunk, selected-line, and batch evidence was also run directly with -run.
- The E6/E12 double-toggle whitespace, Split default, explicit Inline persistence,
  collapse, and semantic-announcement evidence was also run directly with -run before the
  full suite.
- The ticket 28 remote-sync evidence was run directly with -run, then the full race suite and vet gate were rerun before merge.
- The K9-K11 branch/tag/remote/arbitrary-commit and merge-base comparisons, inline-blame
  decoration, status-bar history jump, and the existing 5000-commit history dispatch test
  were also run directly with -run.

No timeout was raised and no assertion was loosened to obtain these results.

## Limits of this acceptance

This is the authoritative list of what the 151 rows do not establish. Each open gap is
also a row in [release-status.md](release-status.md), which records the evidence needed
to close it; the mapping to matrix rows is repeated there so the two documents cannot
drift apart silently.

- No VS Code installation was available. No manual native-window behavior, pixel layout,
  theme, keyboard, screen-reader, or accessibility claim was tested. The reference is the
  pinned 1.148.0 source and the pinned documentation commit only. No matrix row is a
  native-window or visual comparison, including the E12 Difference.
- Only macOS 27.0.1 arm64, Go 1.27.3, and Git 2.54.0 were exercised. No Windows, Linux,
  other Git versions, or other macOS versions were tested. Every row in sections A-N is
  therefore macOS-executed code evidence; none is a Windows execution or installation
  result.
- Chinese IME, Unicode clipboard, shortcut, selection, and undo behavior were not
  exercised through a real OS input method or a real-machine session. No row claims IME
  or clipboard acceptance.
- Accessibility evidence is headless: E14's accessible line nodes and F7 announcements
  were asserted in tests. No VoiceOver or other assistive-technology session was run, so
  no row is an accessibility acceptance result.
- Remote tests use real local bare repositories and file remotes. They do not prove
  behavior against GitHub, GitLab, SSH servers, credential managers, proxies, or hosting
  provider protections. The credential-failure test uses a local HTTP server that returns
  401, not a real hosting provider.
- Force-push safety is asserted from the confirmation dialog options (Cancel default,
  destructive second button, overwrite wording) and from the headless shell; no manual
  native confirmation click was performed.
- No large-repository performance, memory, filesystem-watcher, LFS, GPG-signing, or
  cross-platform hook test was performed. E13's large-diff reload test is a correctness
  assertion, not a frame-time or memory measurement. No test timeout or assertion was
  relaxed.
- No archive installation, Gatekeeper, notarization, code-signing, or Windows signature
  check is in scope here; those are release-validation gaps, not matrix items.
- Match means the cited Level 1 evidence supports the stated semantics. It does not
  mean the native bygit window was visually compared with a running VS Code window, and
  it does not upgrade any Excluded or Difference row.

## Pinned sources

[cmd]: https://github.com/microsoft/vscode/blob/661626d0e72f97806550790a98fb87116c9db825/extensions/git/src/commands.ts
[stage-src]: https://github.com/microsoft/vscode/blob/661626d0e72f97806550790a98fb87116c9db825/extensions/git/src/staging.ts
[git-src]: https://github.com/microsoft/vscode/blob/661626d0e72f97806550790a98fb87116c9db825/extensions/git/src/git.ts
[repo-src]: https://github.com/microsoft/vscode/blob/661626d0e72f97806550790a98fb87116c9db825/extensions/git/src/repository.ts
[pkg]: https://github.com/microsoft/vscode/blob/661626d0e72f97806550790a98fb87116c9db825/extensions/git/package.json
[nls]: https://github.com/microsoft/vscode/blob/661626d0e72f97806550790a98fb87116c9db825/extensions/git/package.nls.json
[d-staging]: https://github.com/microsoft/vscode-docs/blob/d4293d9dff92ac20e9efded4bb85fc2b0ed3d81a/docs/sourcecontrol/staging-commits.md
[d-branches]: https://github.com/microsoft/vscode-docs/blob/d4293d9dff92ac20e9efded4bb85fc2b0ed3d81a/docs/sourcecontrol/branches-worktrees.md
[d-remotes]: https://github.com/microsoft/vscode-docs/blob/d4293d9dff92ac20e9efded4bb85fc2b0ed3d81a/docs/sourcecontrol/repos-remotes.md
[d-merge]: https://github.com/microsoft/vscode-docs/blob/d4293d9dff92ac20e9efded4bb85fc2b0ed3d81a/docs/sourcecontrol/merge-conflicts.md
[d-history]: https://github.com/microsoft/vscode-docs/blob/d4293d9dff92ac20e9efded4bb85fc2b0ed3d81a/docs/sourcecontrol/history.md
