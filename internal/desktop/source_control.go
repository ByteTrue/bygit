package desktop

import (
	"context"
	"fmt"
	"strings"

	"bygit/internal/app"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func (s *shell) sourceControl(c *ui.Context, state app.State) {
	t := c.Theme()
	ui.Column(c).Width(290).FillHeight().Padding(8, 6).Gap(4).Background(t.Surface).Children(func() {
		ui.Row(c).Children(func() {
			ui.Text(c, "Source Control").FontSize(12).Bold().Grow(1)
			if ui.Button(c, "Worktrees").Clicked() {
				s.showWorktrees = !s.showWorktrees
				if s.showWorktrees {
					s.refreshWorktrees()
				}
			}
			if ui.Button(c, "Remotes").Clicked() {
				s.remotesExpanded = !s.remotesExpanded
			}
			if ui.Button(c, "Refresh").Clicked() {
				s.controller.RefreshProject()
			}
		})
		// The title and its toggles stay fixed; the rest scrolls so controls
		// below the fold remain reachable in short windows.
		ui.Scroll(c).Grow(1).FillWidth().TrackScroll(&s.sourceControlScroll).Children(func() {
			ui.Column(c).Gap(4).FillWidth().Children(func() {
				ui.Text(c, state.Project.Name).FontSize(12).TextColor(t.TextMuted)
				if state.IsRepository {
					ui.Text(c, "Current: "+state.CurrentBranch).FontSize(12).Bold()
					if s.showWorktrees {
						s.worktreeControls(c)
						return
					}
					s.remoteControls(c, state)
					if len(state.Submodules) > 0 {
						ui.Text(c, "Submodules").FontSize(11).Bold().Padding(4, 2)
						ui.Column(c).Gap(3).FillWidth().Children(func() {
							for _, submodule := range state.Submodules {
								submodule := submodule
								ui.Text(c, submodule.Path).FontSize(11).Bold()
								ui.Text(c, "Submodule: "+submodule.State.Label()).FontSize(10)
								if submodule.Detail != "" {
									ui.Text(c, submodule.Detail).FontSize(10).TextColor(t.TextMuted)
								}
								if submodule.Resolution != "" {
									ui.Text(c, submodule.Resolution).FontSize(10).TextColor(t.TextMuted)
								}
								if submodule.State == app.SubmoduleClean || submodule.State == app.SubmoduleModified || submodule.State == app.SubmoduleConflicted {
									if ui.Button(c.Key("open-submodule-"+submodule.Path), "Open as Project").Clicked() {
										s.openSubmoduleProject(submodule.Path)
									}
								}
							}
						})
					}
					ui.Row(c).Gap(4).Children(func() {
						ui.Column(c).Grow(1).Children(func() {
							ui.TextInput(c.Key("branch-name"), &s.branchName).Label("Branch name").Placeholder("New or renamed branch").FillWidth()
						})
						ui.Column(c).Grow(1).Children(func() {
							ui.TextInput(c.Key("branch-start-point"), &s.branchStartPoint).Label("Start point").Placeholder("Branch, tag, or remote").FillWidth()
						})
					})
					ui.Row(c).Gap(6).Children(func() {
						ui.Checkbox(c, &s.branchCreateOnly, "Create only")
						if ui.Button(c, "New Branch").Clicked() {
							s.createBranch()
						}
						if ui.Button(c, "Rename Current").Disabled(state.CurrentBranch == "").Clicked() {
							s.renameCurrentBranch()
						}
					})
					if state.Merge.InProgress {
						ui.Row(c).Gap(6).Children(func() {
							if ui.Button(c, "Continue Merge").Disabled(s.mergeRunning || !state.Merge.AwaitingCommit).Clicked() {
								s.continueMerge()
							}
							if ui.Button(c, "Abort Merge").Disabled(s.mergeRunning).Clicked() {
								s.abortMerge()
							}
						})

						ui.Text(c, "Merge in progress: "+shortRevision(state.Merge.Head)).FontSize(11).TextColor(t.TextMuted)
						if state.Merge.AwaitingCommit {
							ui.Text(c, "All conflicts resolved. Commit the merge or choose Continue Merge to finish.").FontSize(11).TextColor(t.TextMuted)
						}
					}
					if s.mergeVisible {
						ui.TextInput(c.Key("merge-revision"), &s.mergeRevision).Label("Merge revision").Placeholder("Branch, tag, or commit").FillWidth().Disabled(s.mergeRunning)
						ui.Checkbox(c, &s.mergeFFOnly, "Fast-forward only").Disabled(s.mergeRunning)
						ui.Checkbox(c, &s.mergeNoFF, "No fast-forward").Disabled(s.mergeRunning)
						ui.Checkbox(c, &s.mergeSquash, "Squash").Disabled(s.mergeRunning)
						ui.Checkbox(c, &s.mergeNoVerify, "Merge No Verify").Disabled(s.mergeRunning)
						ui.Row(c).Gap(6).Children(func() {
							if ui.Button(c, "Merge").Disabled(s.mergeRunning).Clicked() {
								s.merge()
							}
							if ui.Button(c, "Cancel Merge").Disabled(s.mergeRunning).Clicked() {
								s.mergeVisible = false
							}
						})
					}
					ui.Scroll(c).Height(100).FillWidth().Children(func() {
						ui.Column(c).Gap(3).Children(func() {
							for _, branch := range state.Branches {
								branch := branch
								ui.Row(c).Gap(4).Children(func() {
									if ui.Button(c.Key("switch-branch-"+branch.Name), branch.Name).Clicked() {
										s.switchBranch(branch.Name)
									}
									if branch.Upstream != "" {
										ui.Text(c, branch.Upstream).FontSize(10).TextColor(t.TextMuted).Grow(1)
									}
									if ui.Button(c.Key("delete-branch-"+branch.Name), "Delete "+branch.Name).Clicked() {
										s.deleteBranch(branch.Name)
									}
								})
							}
						})
					})
					ui.Row(c).Gap(4).Children(func() {
						if ui.Button(c, "History").Clicked() {
							s.showProjectHistory()
						}
						if ui.Button(c, "Tags").Clicked() {
							s.showTags = !s.showTags
							if s.showTags {
								s.listTags()
							}
						}
						if ui.Button(c, "Multi-Diff").Clicked() {
							s.showMultiDiff()
						}
					})
					ui.Row(c).Gap(4).Children(func() {
						if ui.Button(c, "File History").Disabled(s.historyPath == "").Clicked() {
							s.showFileHistory()
						}
						if ui.Button(c, "Blame").Disabled(s.historyPath == "").Clicked() {
							s.showBlame()
						}
						if ui.Button(c, "Merge…").Disabled(s.mergeRunning).Clicked() {
							s.mergeVisible = !s.mergeVisible
						}
					})
					if state.Operation == nil {
						ui.Row(c).Gap(6).Children(func() {
							ui.Column(c).Grow(1).Gap(4).Children(func() {
								ui.TextInput(c.Key("rebase-target"), &s.rebaseTarget).Label("Rebase onto").Placeholder("Target branch or commit").FillWidth()
								if ui.Button(c, "Rebase").Disabled(s.rebaseTarget == "").Clicked() {
									s.rebase()
								}
							})
							ui.Column(c).Grow(1).Gap(4).Children(func() {
								ui.TextInput(c.Key("cherry-pick-revision"), &s.cherryPickRevision).Label("Cherry-pick commit").Placeholder("Commit to apply").FillWidth()
								if ui.Button(c, "Cherry Pick").Disabled(s.cherryPickRevision == "").Clicked() {
									s.cherryPick()
								}
							})
						})
					}
					if operation := state.Operation; operation != nil {
						name := "Cherry-pick"
						if operation.Kind == app.OperationRebase {
							name = "Rebase"
						}
						ui.Text(c, name+" paused: "+operation.Subject).Bold()
						progress := shortRevision(operation.Commit)
						if operation.Total > 0 {
							progress = fmt.Sprintf("%d/%d · %s", operation.Step, operation.Total, progress)
						}
						ui.Text(c, progress).FontSize(11).TextColor(t.TextMuted)
						ui.Row(c).Gap(4).Children(func() {
							if ui.Button(c, "Continue "+name).Clicked() {
								s.continueHistoryOperation(operation.Kind)
							}
							if ui.Button(c, "Skip "+name).Clicked() {
								s.skipHistoryOperation(operation.Kind)
							}
						})
						ui.Row(c).Gap(4).Children(func() {
							if ui.Button(c, "Abort "+name).Clicked() {
								s.abortHistoryOperation(operation.Kind)
							}
						})
					}
					ui.TextInput(c.Key("history-path"), &s.historyPath).Label("History path").Placeholder("Project-relative file").FillWidth()
					if state.History != nil && len(state.History) == 0 {
						ui.Text(c, "No history for this file").TextColor(t.TextMuted)
					}
					if len(state.History) > 0 {
						ui.Row(c).Children(func() {
							ui.Text(c, "Commit Graph").FontSize(11).Bold().Grow(1)
							if state.HistorySelection != "" {
								ui.Text(c, "Selected "+shortRevision(state.HistorySelection)).FontSize(10).TextColor(t.TextMuted)
							}
						})
						ui.TextInput(c.Key("compare-ref"), &s.compareRef).Label("Compare with").Placeholder("Branch, tag, or ref").FillWidth()
						ui.Row(c).Gap(4).Children(func() {
							disabled := state.HistorySelection == "" || strings.TrimSpace(s.compareRef) == ""
							if ui.Button(c, "Compare").Disabled(disabled).Clicked() {
								s.compareHistoryCommit(state.HistorySelection, false)
							}
							if ui.Button(c, "Merge Base").Disabled(disabled).Clicked() {
								s.compareHistoryCommit(state.HistorySelection, true)
							}
						})
						graph := state.HistoryGraph
						ui.Scroll(c).Height(120).FillWidth().TrackScroll(&s.historyScroll).Children(func() {
							ui.Column(c).Gap(3).Children(func() {
								for index, commit := range state.History {
									commit := commit
									prefix := "*"
									laneCount := 1
									references := commit.References
									if graph != nil && index < len(graph.Rows) && graph.Rows[index].Commit == commit.Hash {
										row := graph.Rows[index]
										if row.Prefix != "" {
											prefix = row.Prefix
										}
										if len(row.References) > 0 {
											references = row.References
										}
										laneCount = graph.LaneCount
									}
									parents := make([]string, len(commit.Parents))
									for i, parent := range commit.Parents {
										parents[i] = shortRevision(parent)
									}
									parentLabel := "root"
									if len(parents) > 0 {
										parentLabel = strings.Join(parents, ", ")
									}
									subject := commit.Subject
									if commit.Hash == state.HistorySelection {
										subject = "● " + subject
									}
									ui.Row(c).Gap(4).Children(func() {
										ui.Text(c, prefix).Font("Menlo").FontSize(11).Width(float32(7 * max(1, 2*laneCount-1))).TextColor(t.TextMuted)
										ui.Column(c).Gap(1).Grow(1).Children(func() {
											if ui.Button(c.Key("history-select-"+commit.Hash), subject).Clicked() {
												s.selectHistoryCommit(commit.Hash)
											}
											ui.Text(c, fmt.Sprintf("%s · Parents: %s", shortRevision(commit.Hash), parentLabel)).FontSize(10).TextColor(t.TextMuted)
											if len(references) > 0 {
												ui.Text(c, "Refs: "+strings.Join(references, ", ")).FontSize(10).TextColor(t.TextMuted)
											}
											ui.Row(c).Gap(4).Children(func() {
												if ui.Button(c.Key("commit-diff-"+commit.Hash), "Diff "+shortRevision(commit.Hash)).Clicked() {
													s.openCommitDiff(commit.Hash)
												}
												if state.HistoryPath != "" && ui.Button(c.Key("commit-version-"+commit.Hash), "Version "+shortRevision(commit.Hash)).Clicked() {
													s.openHistoryVersion(commit.Hash)
												}
											})
										})
									})
								}
							})
						})
					}
					if s.showTags {
						ui.TextInput(c.Key("tag-name"), &s.tagName).Label("Tag name").Placeholder("v1.0.0").FillWidth()
						ui.TextInput(c.Key("tag-target"), &s.tagTarget).Label("Tag target").Placeholder("HEAD or commit").FillWidth()
						ui.TextInput(c.Key("tag-message"), &s.tagMessage).Label("Tag message").Placeholder("Empty = lightweight").FillWidth()
						ui.TextInput(c.Key("remote-name"), &s.remoteName).Label("Remote").Placeholder("origin").FillWidth()
						pushRemote := strings.TrimSpace(s.remoteName)
						if pushRemote == "" {
							pushRemote = "origin"
						}
						ui.Row(c).Gap(6).Children(func() {
							if ui.Button(c, "Create Tag").Disabled(strings.TrimSpace(s.tagName) == "").Clicked() {
								s.createTag()
							}
							if ui.Button(c.Key("push-all-tags"), "Push all tags to "+pushRemote).Clicked() {
								s.pushAllTags()
							}
						})
						if len(state.Tags) > 0 {
							ui.Scroll(c).Height(96).FillWidth().Children(func() {
								ui.Column(c).Gap(3).Children(func() {
									for _, tag := range state.Tags {
										tag := tag
										kind := "lightweight"
										if tag.Annotated {
											kind = "annotated"
										}
										label := tag.Name + " · " + kind
										if tag.Subject != "" {
											label += " · " + tag.Subject
										}
										if tag.TargetCommit != "" {
											label += " · " + shortRevision(tag.TargetCommit)
										}
										ui.Text(c, label).FontSize(10)
										ui.Row(c).Gap(3).Children(func() {
											if ui.Button(c.Key("tag-diff-"+tag.Name), "Tag diff "+tag.Name).Clicked() {
												s.openTag(tag.Name)
											}
											if ui.Button(c.Key("delete-tag-"+tag.Name), "Delete tag "+tag.Name).Clicked() {
												s.deleteLocalTag(tag.Name)
											}
										})
										ui.Row(c).Gap(3).Children(func() {
											if ui.Button(c.Key("push-tag-"+tag.Name), "Push tag "+tag.Name).Clicked() {
												s.pushTag(tag.Name)
											}
											if ui.Button(c.Key("delete-remote-tag-"+tag.Name), "Delete remote tag "+tag.Name).Clicked() {
												s.deleteRemoteTag(tag.Name)
											}
										})
									}
								})
							})
						}
					}
				}
				if !state.Loading && !state.IsRepository {
					ui.Text(c, "This Project is not a Git repository.").TextColor(t.TextMuted)
				}
				if state.IsRepository {
					ui.TextInput(c.Key("commit-message"), &s.commitMessage).Label("Commit message").Placeholder("Message").FillWidth().Disabled(s.commitRunning)
					ui.Row(c).Gap(8).Children(func() {
						ui.Checkbox(c, &s.commitAll, "Commit All").Disabled(s.commitRunning)
						ui.Checkbox(c, &s.commitAmend, "Amend").Disabled(s.commitRunning)
						ui.Checkbox(c, &s.commitEmpty, "Empty").Disabled(s.commitRunning)
					})
					ui.Row(c).Gap(8).Children(func() {
						ui.Checkbox(c, &s.commitNoVerify, "No Verify").Disabled(s.commitRunning)
						ui.Checkbox(c, &s.commitSignOff, "Sign-off").Disabled(s.commitRunning)
					})
					ui.Row(c).Gap(6).Children(func() {
						if ui.Button(c, "Commit").Disabled(s.commitRunning).Clicked() {
							s.commitChanges()
						}
						if ui.Button(c, "Undo Commit").Disabled(s.commitRunning).Clicked() {
							s.undoCommit()
						}
					})
					ui.TextInput(c.Key("stash-message"), &s.stashMessage).Label("Stash message").Placeholder("Optional message").FillWidth().Disabled(s.stashRunning)
					ui.Checkbox(c, &s.stashStagedOnly, "Staged changes only").Disabled(s.stashRunning)
					if s.stashStagedOnly {
						s.stashIncludeUntracked = false
					}
					ui.Checkbox(c, &s.stashIncludeUntracked, "Include untracked").Disabled(s.stashRunning || s.stashStagedOnly)
					if ui.Button(c, "Stash").Disabled(s.stashRunning).Clicked() {
						s.createStash()
					}
					stageable, staged := false, false
					for _, change := range state.Changes {
						switch change.Area {
						case app.WorkingTree, app.Untracked, app.Conflicts:
							stageable = true
						case app.Staged:
							staged = true
						}
					}
					ui.Row(c).Gap(6).Children(func() {
						if ui.Button(c, "Stage All").Disabled(s.batchRunning || !stageable).Clicked() {
							s.stageAll()
						}
						if ui.Button(c, "Unstage All").Disabled(s.batchRunning || !staged).Clicked() {
							s.unstageAll()
						}
					})
				}
				if state.IsRepository && !state.Loading && len(state.Changes) == 0 {
					ui.Text(c, "No changes").TextColor(t.TextMuted)
				}
				ui.Column(c).Grow(1).FillWidth().Children(func() {
					lastArea := app.ChangeArea(255)
					for _, change := range state.Changes {
						if change.Area != lastArea {
							ui.Text(c, areaName(change.Area)).FontSize(11).Bold().Padding(4, 2)
							lastArea = change.Area
						}
						change := change
						ui.Row(c).Gap(4).Children(func() {
							if ui.Button(c, change.Path).FillWidth().Clicked() {
								s.controller.SelectChange(change)
							}
							if change.Submodule != app.SubmoduleNone && change.Submodule != app.SubmoduleClean {
								ui.Text(c, "Submodule: "+change.Submodule.Label()).FontSize(10).TextColor(t.TextMuted)
							}
						})
					}
				})
				if state.Loading {
					ui.Text(c, "Reading Git status…").TextColor(t.TextMuted)
				}
				if len(state.Stashes) > 0 {
					ui.Row(c).Gap(6).Children(func() {
						ui.Text(c, "Stashes").FontSize(11).Bold().Padding(4, 2)
						if ui.Button(c, "Delete All Stashes").Disabled(s.stashRunning).Clicked() {
							s.deleteAllStashes()
						}
					})
					for _, stash := range state.Stashes {
						stash := stash
						ui.Row(c).Gap(4).Children(func() {
							if ui.Button(c, stash.Reference).Clicked() {
								s.controller.SelectStash(stash)
							}
							ui.Text(c, stash.Message).FontSize(11).Grow(1)
						})
						if state.SelectedStash != nil && *state.SelectedStash == stash {
							for _, change := range state.StashChanges {
								change := change
								if ui.Button(c, "  "+change.Path).FillWidth().Clicked() {
									s.controller.SelectStashChange(change)
								}
							}
						}
					}
				}
			})
			ui.Column(c).Grow(1).FillHeight().Children(func() {
				if state.Version != nil || state.CommitDiff != nil {
					s.historyView(c, state)
					return
				}
				if state.Blame != nil {
					s.blameView(c, state.Blame)
					return
				}
				if state.MultiDiff != nil {
					s.multiDiffView(c, state)
					return
				}
				if state.Selected == nil {
					ui.Column(c).Grow(1).Center().Children(func() {
						if state.SelectedStash != nil && state.DiffLoading {
							ui.Text(c, "Loading stash diff…").FontSize(16)
						} else {
							ui.Text(c, "Select a change to review").FontSize(16)
						}
					})
					return
				}
				ui.Row(c).Height(46).Padding(6, 12).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, state.Selected.Path).Grow(1)
					if state.SelectedStash != nil {
						if ui.Button(c, "Apply Stash").Disabled(s.stashRunning).Clicked() {
							s.restoreSelectedStash(false)
						}
						if ui.Button(c, "Pop Stash").Disabled(s.stashRunning).Clicked() {
							s.restoreSelectedStash(true)
						}
						if ui.Button(c, "Delete Stash").Disabled(s.stashRunning).Clicked() {
							s.deleteSelectedStash()
						}
					}
					if state.Selected.Area == app.Conflicts {
						disabled := state.MergeEditor != nil && state.MergeEditor.Path == state.Selected.Path
						if ui.Button(c, "Merge Editor").Disabled(disabled).Clicked() {
							s.openMergeEditor(*state.Selected)
						}
					}
					if state.Diff == nil {
						return
					}
					if ui.Button(c, "Auto").Disabled(state.Diff.LayoutAutomatic).Clicked() {
						s.controller.SetDiffLayout(app.Automatic)
					}
					if ui.Button(c, "Split").Disabled(!state.Diff.LayoutAutomatic && state.Diff.Layout == app.Split).Clicked() {
						s.controller.SetDiffLayout(app.Split)
					}
					if ui.Button(c, "Inline").Disabled(!state.Diff.LayoutAutomatic && state.Diff.Layout == app.Inline).Clicked() {
						s.controller.SetDiffLayout(app.Inline)
					}
					unchangedLabel := "Expand unchanged"
					if state.Diff.ExpandUnchanged {
						unchangedLabel = "Collapse unchanged"
					}
					if ui.Button(c, unchangedLabel).Clicked() {
						s.controller.SetDiffExpandUnchanged(!state.Diff.ExpandUnchanged)
					}
					if ui.Button(c, "Ignore whitespace").Clicked() {
						s.controller.ToggleIgnoreWhitespace()
					}
					if ui.Button(c, "Expand context").Disabled(state.Diff.ContextLines > 3).Clicked() {
						s.controller.ExpandDiffContext()
					}
					if state.Diff.Editable && ui.Button(c, "Save Diff").Disabled(!state.Diff.Dirty).Clicked() {
						s.saveDiff()
					}
					switch state.Selected.Area {
					case app.WorkingTree, app.Untracked, app.Conflicts:
						if ui.Button(c, "Stage").Clicked() {
							s.stageSelected()
						}
					case app.Staged:
						if ui.Button(c, "Unstage").Clicked() {
							s.unstageSelected()
						}
					}
					if state.Selected.Area == app.WorkingTree || state.Selected.Area == app.Untracked {
						if ui.Button(c, "Discard").Clicked() {
							s.discardSelected()
						}
					}
				})
				if state.MergeEditorLoading {
					ui.Text(c, "Loading Merge Editor…").Padding(12, 12).TextColor(t.TextMuted)
					return
				}
				if state.MergeEditor != nil && state.MergeEditor.Path == state.Selected.Path {
					s.mergeEditorPanel(c, state)
					return
				}
				if state.DiffLoading {
					ui.Text(c, "Loading diff…").Padding(12, 12).TextColor(t.TextMuted)
					return
				}
				if state.Diff == nil {
					return
				}
				if state.Diff.Binary {
					ui.Text(c, "Binary file; no text diff is available.").Padding(12, 12)
					return
				}
				s.syncDiff(state.Project.Root, state.Diff)
				s.announceDiffChange(c, state.Diff)
				if state.Diff.Editable && s.diffMatches(state) {
					hunk, hunkOK := s.currentHunkSelection()
					lines, linesOK := s.selectedLinesSelection()
					ui.Row(c).Padding(0, 12).Gap(6).Children(func() {
						switch state.Selected.Area {
						case app.WorkingTree, app.Untracked:
							if ui.Button(c, "Stage Hunk").Disabled(!hunkOK).Clicked() {
								s.stageDiffSelection(hunk)
							}
							if ui.Button(c, "Stage Lines").Disabled(!linesOK).Clicked() {
								s.stageDiffSelection(lines)
							}
						case app.Staged:
							if ui.Button(c, "Unstage Hunk").Disabled(!hunkOK).Clicked() {
								s.unstageDiffSelection(hunk)
							}
							if ui.Button(c, "Unstage Lines").Disabled(!linesOK).Clicked() {
								s.unstageDiffSelection(lines)
							}
						}
						if state.Selected.Area == app.WorkingTree {
							if ui.Button(c, "Discard Hunk").Disabled(!hunkOK).Clicked() {
								s.discardDiffSelection(hunk)
							}
							if ui.Button(c, "Discard Lines").Disabled(!linesOK).Clicked() {
								s.discardDiffSelection(lines)
							}
						}
					})
				}
				if s.diff != nil {
					view := editor.DiffView(c, s.diff).Grow(1).FillWidth()
					s.reportDiffWidth(view)
					if s.diff.Editable && s.diff.New != nil {
						_ = s.controller.EditDiff(s.diff.New.String())
						s.diffTexts[s.diffKey] = s.diff.New.String()
					}
				}
			})
		})
	})
}

func (s *shell) createStash() {
	scope := app.StashAll
	if s.stashStagedOnly {
		scope = app.StashStaged
	}
	options := app.StashOptions{Message: s.stashMessage, Scope: scope, IncludeUntracked: s.stashIncludeUntracked && !s.stashStagedOnly}
	s.stashRunning = true
	s.run(func() {
		err := s.controller.CreateStash(context.Background(), options)
		s.update(func() {
			s.stashRunning = false
			if err == nil {
				s.stashMessage = ""
			}
		})
	})
}

func (s *shell) restoreSelectedStash(pop bool) {
	state := s.controller.Snapshot()
	if state.SelectedStash == nil {
		return
	}
	stash := *state.SelectedStash
	s.stashRunning = true
	s.run(func() {
		var err error
		if pop {
			err = s.controller.PopStash(context.Background(), stash)
		} else {
			err = s.controller.ApplyStash(context.Background(), stash)
		}
		s.update(func() { s.stashRunning = false })
		if err != nil {
			s.setError(err)
		}
	})
}

func (s *shell) deleteSelectedStash() {
	state := s.controller.Snapshot()
	if state.SelectedStash == nil {
		return
	}
	confirmation, err := s.controller.RequestDeleteStash(*state.SelectedStash)
	if err != nil {
		s.setError(err)
		return
	}
	s.stashRunning = true
	s.run(func() {
		confirmed, err := s.confirmStashDelete(confirmation)
		if err != nil {
			s.controller.CancelDeleteStash()
			s.update(func() { s.stashRunning = false })
			s.setError(err)
			return
		}
		if !confirmed {
			s.controller.CancelDeleteStash()
			s.update(func() { s.stashRunning = false })
			return
		}
		err = s.controller.ConfirmDeleteStash(context.Background(), confirmation)
		s.update(func() { s.stashRunning = false })
		if err != nil {
			s.setError(err)
		}
	})
}

func (s *shell) deleteAllStashes() {
	confirmation, err := s.controller.RequestDeleteAllStashes()
	if err != nil {
		s.setError(err)
		return
	}
	s.stashRunning = true
	s.run(func() {
		confirmed, err := s.confirmStashDropAll(confirmation)
		if err != nil {
			s.controller.CancelDeleteAllStashes()
			s.update(func() { s.stashRunning = false })
			s.setError(err)
			return
		}
		if !confirmed {
			s.controller.CancelDeleteAllStashes()
			s.update(func() { s.stashRunning = false })
			return
		}
		err = s.controller.ConfirmDeleteAllStashes(context.Background(), confirmation)
		s.update(func() { s.stashRunning = false })
		if err != nil {
			s.setError(err)
		}
	})
}

func (s *shell) commitChanges() {
	options := app.CommitOptions{
		Message:  s.commitMessage,
		Amend:    s.commitAmend,
		All:      s.commitAll,
		Empty:    s.commitEmpty,
		NoVerify: s.commitNoVerify,
		SignOff:  s.commitSignOff,
	}
	s.commitRunning = true
	s.run(func() {
		err := s.controller.Commit(context.Background(), options)
		s.update(func() {
			s.commitRunning = false
			if err == nil {
				s.commitMessage = ""
			}
		})
	})
}

func (s *shell) undoCommit() {
	confirmation, err := s.controller.RequestUndoCommit(context.Background())
	if err != nil {
		s.setError(err)
		return
	}
	s.commitRunning = true
	s.run(func() {
		if confirmation.Merge {
			confirmed, err := s.confirmUndoMerge(confirmation)
			if err != nil {
				s.controller.CancelUndoCommit()
				s.update(func() { s.commitRunning = false })
				s.setError(err)
				return
			}
			if !confirmed {
				s.controller.CancelUndoCommit()
				s.update(func() { s.commitRunning = false })
				return
			}
			err = s.controller.ConfirmUndoCommit(context.Background(), confirmation)
			s.update(func() { s.commitRunning = false })
			if err != nil {
				s.setError(err)
			}
			return
		}
		err := s.controller.UndoCommit(context.Background())
		s.update(func() { s.commitRunning = false })
		if err != nil {
			s.setError(err)
		}
	})
}

func (s *shell) stageSelected() {
	state := s.controller.Snapshot()
	if state.Selected == nil {
		return
	}
	change := *state.Selected
	s.run(func() {
		if err := s.controller.StageChange(context.Background(), change); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) unstageSelected() {
	state := s.controller.Snapshot()
	if state.Selected == nil {
		return
	}
	change := *state.Selected
	s.run(func() {
		if err := s.controller.UnstageChange(context.Background(), change); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) discardSelected() {
	state := s.controller.Snapshot()
	if state.Selected == nil {
		return
	}
	confirmation, err := s.controller.RequestDiscard(*state.Selected)
	if err != nil {
		s.err = fmt.Sprint(err)
		return
	}
	s.run(func() {
		result, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: s.window, Type: mygo.MessageWarning, Title: "Discard changes?",
			Message: confirmation.Path, Detail: confirmation.Impact,
			Buttons: []string{"Cancel", "Discard"}, DefaultButton: 0, CancelButton: 0,
			DestructiveButtons: []int{1},
		})
		if err != nil {
			s.controller.CancelDiscard()
			s.setError(err)
			return
		}
		if result.Button != 1 {
			s.controller.CancelDiscard()
			s.update(func() {})
			return
		}
		if err := s.controller.ConfirmDiscard(context.Background(), confirmation); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) stageAll() {
	if s.batchRunning {
		return
	}
	s.batchRunning = true
	s.run(func() {
		err := s.controller.StageAll(context.Background())
		s.update(func() {
			s.batchRunning = false
			if err != nil {
				s.err = fmt.Sprint(err)
			}
		})
	})
}

func (s *shell) unstageAll() {
	if s.batchRunning {
		return
	}
	s.batchRunning = true
	s.run(func() {
		err := s.controller.UnstageAll(context.Background())
		s.update(func() {
			s.batchRunning = false
			if err != nil {
				s.err = fmt.Sprint(err)
			}
		})
	})
}

func (s *shell) stageDiffSelection(selection app.DiffSelection) {
	state := s.controller.Snapshot()
	if state.Selected == nil {
		return
	}
	change := *state.Selected
	s.run(func() {
		if err := s.controller.StageDiffSelection(context.Background(), change, selection); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) unstageDiffSelection(selection app.DiffSelection) {
	state := s.controller.Snapshot()
	if state.Selected == nil {
		return
	}
	change := *state.Selected
	s.run(func() {
		if err := s.controller.UnstageDiffSelection(context.Background(), change, selection); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) discardDiffSelection(selection app.DiffSelection) {
	state := s.controller.Snapshot()
	if state.Selected == nil {
		return
	}
	confirmation, err := s.controller.RequestDiscardDiffSelection(*state.Selected, selection)
	if err != nil {
		s.err = fmt.Sprint(err)
		return
	}
	s.run(func() {
		result, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: s.window, Type: mygo.MessageWarning, Title: "Discard selected lines?",
			Message: confirmation.Path, Detail: confirmation.Impact,
			Buttons: []string{"Cancel", "Discard"}, DefaultButton: 0, CancelButton: 0,
			DestructiveButtons: []int{1},
		})
		if err != nil {
			s.controller.CancelDiscard()
			s.setError(err)
			return
		}
		if result.Button != 1 {
			s.controller.CancelDiscard()
			s.update(func() {})
			return
		}
		if err := s.controller.ConfirmDiscard(context.Background(), confirmation); err != nil {
			s.setError(err)
			return
		}
		s.update(func() {})
	})
}

func (s *shell) diffMatches(state app.State) bool {
	if state.Diff == nil || s.diff == nil {
		return false
	}
	return s.diffStates[diffStateKey(state.Project.Root, state.Diff, "")] == s.diff
}

func (s *shell) currentHunkSelection() (app.DiffSelection, bool) {
	if s.diff == nil {
		return app.DiffSelection{}, false
	}
	hunk, inside := s.diff.CurrentHunk()
	if !inside || hunk < 0 {
		return app.DiffSelection{}, false
	}
	return app.DiffSelection{Hunk: hunk}, true
}

func (s *shell) selectedLinesSelection() (app.DiffSelection, bool) {
	if s.diff == nil {
		return app.DiffSelection{}, false
	}
	lines, ok := s.diff.SelectedLines()
	if !ok {
		return app.DiffSelection{}, false
	}
	side := app.NewLines
	if lines.Side == editor.DiffOld {
		side = app.OldLines
	}
	return app.DiffSelection{Lines: &app.LineSelection{Side: side, Start: lines.Start + 1, End: lines.End + 1}}, true
}

func areaName(area app.ChangeArea) string {
	switch area {
	case app.WorkingTree:
		return "Working Tree"
	case app.Staged:
		return "Staged"
	case app.Untracked:
		return "Untracked"
	case app.Conflicts:
		return "Conflicts"
	case app.Stashed:
		return "Stashed"
	default:
		return "Changes"
	}
}

func diffStateKey(root string, diff *app.DiffView, scope string) string {
	return fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%d", scope, root, diff.Path, diff.OldPath, diff.Area)
}

// reportDiffWidth feeds the rendered diff width back to the controller so the
// automatic layout follows the actual pane, not the window.
func (s *shell) reportDiffWidth(view ui.Element) {
	if bounds := view.LayoutBounds(); bounds.W > 0 {
		s.controller.SetDiffViewportWidth(int(bounds.W))
	}
}

// announceDiffChange tells assistive technology which change the caret entered.
// A newly shown diff seeds its position silently: opening a file is not a
// navigation event and should not read a hunk aloud.
func (s *shell) announceDiffChange(c *ui.Context, diff *app.DiffView) {
	if s.diff == nil || diff == nil {
		return
	}
	hunk, inside := s.diff.CurrentHunk()
	if s.announcedDiffKey != s.diffKey {
		s.announcedDiffKey = s.diffKey
		s.announcedDiffHunk = hunk
		s.announcedDiffInside = inside
		return
	}
	if hunk == s.announcedDiffHunk && inside == s.announcedDiffInside {
		return
	}
	s.announcedDiffHunk = hunk
	s.announcedDiffInside = inside
	if hunk >= 0 && inside {
		c.Announce(diff.ChangeSummary(hunk))
	}
}

// navigateDiffChange moves the selected diff's caret one change, wrapping at
// either end, and leaves focus in the diff for repeated keyboard navigation.
func (s *shell) navigateDiffChange(delta int) {
	if s.diff == nil {
		return
	}
	total := len(s.diff.Hunks())
	if total == 0 {
		return
	}
	current, inside := s.diff.CurrentHunk()
	next := current
	switch {
	case current < 0:
		if delta < 0 {
			next = total - 1
		} else {
			next = 0
		}
	case !inside:
		if delta < 0 {
			next = current
		} else {
			next = current + 1
		}
	default:
		next = current + delta
	}
	if next < 0 {
		next = total - 1
	} else if next >= total {
		next = 0
	}
	s.diff.GoToHunk(next)
	s.diff.Focus()
	s.update(func() {})
}

func (s *shell) syncDiff(root string, diff *app.DiffView, scopes ...string) {
	scope := ""
	if len(scopes) > 0 {
		scope = scopes[0]
	}
	key := diffStateKey(root, diff, scope)
	layout := editor.DiffSplit
	if diff.Layout == app.Inline {
		layout = editor.DiffUnified
	}
	if state := s.diffStates[key]; state != nil {
		state.Layout = layout
		state.Editable = diff.Editable
		state.LineSelection = true
		state.ExpandUnchanged = diff.ExpandUnchanged
		if state.Old.String() != diff.OldText {
			state.Old.Edit(editor.Edit{Start: 0, End: state.Old.Len(), Text: diff.OldText})
		}
		if diff.Editable && state.New.String() != s.diffTexts[key] {
			_ = s.controller.EditDiff(state.New.String())
		} else if !diff.Dirty && state.New.String() != diff.CurrentText {
			state.New.Edit(editor.Edit{Start: 0, End: state.New.Len(), Text: diff.CurrentText})
		}
		s.diffTexts[key] = state.New.String()
		s.diff = state
		s.diffKey = key
		return
	}
	patch := editor.FilePatch{OldName: diff.OldPath, NewName: diff.Path, Binary: diff.Binary}
	if patch.OldName == "" {
		patch.OldName = diff.Path
	}
	for _, hunk := range diff.Hunks {
		converted := editor.PatchHunk{
			OldStart: hunk.OldStart, OldLines: hunk.OldLines,
			NewStart: hunk.NewStart, NewLines: hunk.NewLines, Section: hunk.Section,
		}
		for _, line := range hunk.Lines {
			prefix := byte(' ')
			switch line.Kind {
			case app.DeletedLine:
				prefix = '-'
			case app.AddedLine:
				prefix = '+'
			}
			converted.Lines = append(converted.Lines, string(prefix)+line.Text)
			if line.NoNewline {
				converted.Lines = append(converted.Lines, `\ No newline at end of file`)
			}
		}
		patch.Hunks = append(patch.Hunks, converted)
	}
	state := &editor.DiffState{Inline: editor.DiffInlineChar, ExpandUnchanged: diff.ExpandUnchanged, Editable: diff.Editable, LineSelection: true}
	if err := state.SetPatchFiles(patch, diff.OldText, diff.CurrentText); err != nil {
		s.err = fmt.Sprintf("prepare diff: %v", err)
		s.diff = nil
		return
	}
	state.Layout = layout
	s.diffStates[key] = state
	s.diffTexts[key] = diff.CurrentText
	s.diff = state
	s.diffKey = key
}
