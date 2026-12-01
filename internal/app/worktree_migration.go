package app

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// WorktreeMigrationConfirmation describes an explicit, cancelable request to
// move all uncommitted changes from the current worktree to another worktree.
type WorktreeMigrationConfirmation struct {
	Source       string
	Target       string
	SourceBranch string
	TargetBranch string
	Paths        []string
	Impact       string
	nonce        uint64
	sourceHead   string
	targetHead   string
	sourceStatus string
	targetStatus string
}

// RequestMigrateWorktreeChanges validates a migration from the current Project
// to the selected worktree without changing either worktree.
func (c *Controller) RequestMigrateWorktreeChanges(ctx context.Context, targetPath string) (WorktreeMigrationConfirmation, error) {
	project := c.Snapshot().Project
	if project.Root == "" {
		return WorktreeMigrationConfirmation{}, ErrNoProject
	}
	if !project.IsRepository() {
		return WorktreeMigrationConfirmation{}, ErrNotRepository
	}
	targetPath = strings.TrimSpace(targetPath)
	if targetPath == "" {
		return WorktreeMigrationConfirmation{}, fmt.Errorf("migrate worktree changes: target path is required")
	}
	if !filepath.IsAbs(targetPath) {
		return WorktreeMigrationConfirmation{}, fmt.Errorf("migrate worktree changes: target path %q must be absolute", targetPath)
	}

	c.mu.RLock()
	unsaved := c.unsavedPathsLocked()
	external := c.externalChangePathsLocked()
	c.mu.RUnlock()
	if len(unsaved) > 0 {
		return WorktreeMigrationConfirmation{}, fmt.Errorf("migrate worktree changes: save or resolve unsaved documents first: %s", strings.Join(unsaved, ", "))
	}
	if len(external) > 0 {
		return WorktreeMigrationConfirmation{}, fmt.Errorf("migrate worktree changes: resolve external changes first: %s", strings.Join(external, ", "))
	}

	sourceRoot := c.currentRoot()
	worktrees, err := readWorktrees(ctx, project.RepositoryRoot, sourceRoot)
	if err != nil {
		return WorktreeMigrationConfirmation{}, err
	}
	source := currentMigrationWorktree(worktrees)
	if source == nil {
		return WorktreeMigrationConfirmation{}, fmt.Errorf("migrate worktree changes: the current Project is not registered as a worktree")
	}
	target := findMigrationWorktree(worktrees, filepath.Clean(targetPath))
	if target == nil {
		return WorktreeMigrationConfirmation{}, fmt.Errorf("migrate worktree changes: %s is not a worktree of the current Project", targetPath)
	}
	if target.Current || sameDirectory(target.Path, source.Path) {
		return WorktreeMigrationConfirmation{}, fmt.Errorf("migrate worktree changes: %s is the current Project; select a different target worktree", target.Path)
	}
	if err := migrationTargetEligibilityError(target); err != nil {
		return WorktreeMigrationConfirmation{}, err
	}

	sourceSnapshot, err := readMigrationSnapshot(ctx, source.Path)
	if err != nil {
		return WorktreeMigrationConfirmation{}, err
	}
	if len(sourceSnapshot.Changes) == 0 {
		return WorktreeMigrationConfirmation{}, fmt.Errorf("migrate worktree changes: the current worktree has no uncommitted changes to migrate")
	}
	if migrationHasArea(sourceSnapshot.Changes, Conflicts) {
		return WorktreeMigrationConfirmation{}, fmt.Errorf("migrate worktree changes: resolve conflicts in the current worktree before migrating")
	}
	if err := ensureNoMigrationOperation(ctx, source.Path, "current"); err != nil {
		return WorktreeMigrationConfirmation{}, err
	}

	targetSnapshot, err := readMigrationSnapshot(ctx, target.Path)
	if err != nil {
		return WorktreeMigrationConfirmation{}, err
	}
	if migrationHasArea(targetSnapshot.Changes, Conflicts) {
		return WorktreeMigrationConfirmation{}, fmt.Errorf("migrate worktree changes: target worktree has unresolved conflicts; resolve them before migrating")
	}
	if err := ensureNoMigrationOperation(ctx, target.Path, "target"); err != nil {
		return WorktreeMigrationConfirmation{}, err
	}
	if staged := migrationStagedPaths(targetSnapshot.Changes); len(staged) > 0 {
		return WorktreeMigrationConfirmation{}, fmt.Errorf("migrate worktree changes: target worktree has staged changes to %s; commit or unstage them before migrating", strings.Join(staged, ", "))
	}
	if overlap := migrationOverlap(sourceSnapshot.Changes, targetSnapshot.Changes); len(overlap) > 0 {
		return WorktreeMigrationConfirmation{}, fmt.Errorf("migrate worktree changes: target worktree already has uncommitted changes to %s; commit, discard, or stash them before migrating", strings.Join(overlap, ", "))
	}

	paths := migrationPaths(sourceSnapshot.Changes)
	impact := migrationImpact(source, target, paths)
	c.mu.Lock()
	c.worktreeMigrationNonce++
	confirmation := WorktreeMigrationConfirmation{
		Source:       source.Path,
		Target:       target.Path,
		SourceBranch: source.Branch,
		TargetBranch: target.Branch,
		Paths:        paths,
		Impact:       impact,
		nonce:        c.worktreeMigrationNonce,
		sourceHead:   sourceSnapshot.Head,
		targetHead:   targetSnapshot.Head,
		sourceStatus: sourceSnapshot.Status,
		targetStatus: targetSnapshot.Status,
	}
	c.pendingWorktreeMigration = &confirmation
	c.mu.Unlock()
	return confirmation, nil
}

// CancelMigrateWorktreeChanges invalidates the pending migration confirmation.
func (c *Controller) CancelMigrateWorktreeChanges() {
	c.mu.Lock()
	c.pendingWorktreeMigration = nil
	c.mu.Unlock()
}

// ConfirmMigrateWorktreeChanges rechecks both worktrees, moves the changes with
// recoverable stashes, and restores both sides if Git cannot apply them.
func (c *Controller) ConfirmMigrateWorktreeChanges(ctx context.Context, confirmation WorktreeMigrationConfirmation) error {
	c.opMu.Lock()
	defer c.opMu.Unlock()

	c.mu.Lock()
	pending := c.pendingWorktreeMigration
	if pending == nil || pending.nonce != confirmation.nonce || !sameDirectory(pending.Source, confirmation.Source) || !sameDirectory(pending.Target, confirmation.Target) {
		c.mu.Unlock()
		return fmt.Errorf("migrate worktree changes: confirmation is no longer pending")
	}
	c.pendingWorktreeMigration = nil
	c.mu.Unlock()

	project := c.Snapshot().Project
	if project.Root == "" {
		return ErrNoProject
	}
	if !project.IsRepository() {
		return ErrNotRepository
	}
	sourceRoot := c.currentRoot()
	if !sameDirectory(pending.Source, sourceRoot) {
		return fmt.Errorf("migrate worktree changes: the current Project changed since the migration request")
	}

	c.mu.RLock()
	unsaved := c.unsavedPathsLocked()
	external := c.externalChangePathsLocked()
	canonicalRoot := c.resolvedRoot
	c.mu.RUnlock()
	if len(unsaved) > 0 {
		return fmt.Errorf("migrate worktree changes: save or resolve unsaved documents first: %s", strings.Join(unsaved, ", "))
	}
	if len(external) > 0 {
		return fmt.Errorf("migrate worktree changes: resolve external changes first: %s", strings.Join(external, ", "))
	}

	worktrees, err := readWorktrees(ctx, project.RepositoryRoot, sourceRoot)
	if err != nil {
		return err
	}
	targetWorktree := findMigrationWorktree(worktrees, pending.Target)
	if targetWorktree == nil {
		return fmt.Errorf("migrate worktree changes: target worktree %s is no longer registered", pending.Target)
	}
	if err := migrationTargetEligibilityError(targetWorktree); err != nil {
		return err
	}
	if targetWorktree.Current {
		return fmt.Errorf("migrate worktree changes: target worktree is now the current Project")
	}

	sourceSnapshot, err := readMigrationSnapshot(ctx, pending.Source)
	if err != nil {
		return err
	}
	targetSnapshot, err := readMigrationSnapshot(ctx, pending.Target)
	if err != nil {
		return err
	}
	if sourceSnapshot.Head != pending.sourceHead || sourceSnapshot.Status != pending.sourceStatus {
		return fmt.Errorf("migrate worktree changes: the source worktree changed since the migration request; review it and request migration again")
	}
	if targetSnapshot.Head != pending.targetHead || targetSnapshot.Status != pending.targetStatus {
		return fmt.Errorf("migrate worktree changes: the target worktree changed since the migration request; review it and request migration again")
	}
	if len(sourceSnapshot.Changes) == 0 {
		return fmt.Errorf("migrate worktree changes: the source worktree no longer has uncommitted changes")
	}
	if migrationHasArea(sourceSnapshot.Changes, Conflicts) {
		return fmt.Errorf("migrate worktree changes: resolve conflicts in the current worktree before migrating")
	}
	if migrationHasArea(targetSnapshot.Changes, Conflicts) {
		return fmt.Errorf("migrate worktree changes: target worktree has unresolved conflicts; resolve them before migrating")
	}
	if err := ensureNoMigrationOperation(ctx, pending.Source, "current"); err != nil {
		return err
	}
	if err := ensureNoMigrationOperation(ctx, pending.Target, "target"); err != nil {
		return err
	}
	if staged := migrationStagedPaths(targetSnapshot.Changes); len(staged) > 0 {
		return fmt.Errorf("migrate worktree changes: target worktree has staged changes to %s; commit or unstage them before migrating", strings.Join(staged, ", "))
	}
	if overlap := migrationOverlap(sourceSnapshot.Changes, targetSnapshot.Changes); len(overlap) > 0 {
		return fmt.Errorf("migrate worktree changes: target worktree already has uncommitted changes to %s; commit, discard, or stash them before migrating", strings.Join(overlap, ", "))
	}

	token := "bygit migrate " + strconv.FormatUint(pending.nonce, 10) + " " + strconv.FormatInt(time.Now().UnixNano(), 10)
	sourceStash, err := createMigrationStash(ctx, pending.Source, token+" source")
	if err != nil {
		return fmt.Errorf("migrate worktree changes: %w", err)
	}
	if err := verifyMigrationStatus(ctx, pending.Source, ""); err != nil {
		return c.rollbackWorktreeMigration(ctx, pending, sourceStash, nil, false, fmt.Errorf("source worktree did not become clean after stashing its changes: %w", err))
	}

	var targetBackup *Stash
	targetTouched := false
	if pending.targetStatus != "" {
		backup, err := createMigrationStash(ctx, pending.Target, token+" target backup")
		if err != nil {
			return c.rollbackWorktreeMigration(ctx, pending, sourceStash, nil, false, fmt.Errorf("could not back up target changes: %w", err))
		}
		targetBackup = &backup
		targetTouched = true
		if result, err := runGit(ctx, pending.Target, "stash", "apply", "--index", backup.Object); err != nil {
			return c.rollbackWorktreeMigration(ctx, pending, sourceStash, targetBackup, targetTouched, gitCommandError(result, err))
		}
		if err := verifyMigrationStatus(ctx, pending.Target, pending.targetStatus); err != nil {
			return c.rollbackWorktreeMigration(ctx, pending, sourceStash, targetBackup, targetTouched, fmt.Errorf("target changes were not restored after backup: %w", err))
		}
	}

	targetTouched = true
	result, err := runGit(ctx, pending.Target, "stash", "apply", "--index", sourceStash.Object)
	if err != nil {
		return c.rollbackWorktreeMigration(ctx, pending, sourceStash, targetBackup, targetTouched, gitCommandError(result, err))
	}

	var cleanupProblems []string
	if targetBackup != nil {
		if err := dropMigrationStash(ctx, pending.Target, *targetBackup); err != nil {
			cleanupProblems = append(cleanupProblems, fmt.Sprintf("target backup stash %s remains: %v", migrationStashLabel(*targetBackup), err))
		}
	}
	if err := dropMigrationStash(ctx, pending.Source, sourceStash); err != nil {
		cleanupProblems = append(cleanupProblems, fmt.Sprintf("source stash %s remains: %v", migrationStashLabel(sourceStash), err))
	}

	reloadErr := c.reloadDocumentsAfterWorktreeMigration(project.Root, canonicalRoot)
	refreshErr := c.refreshSourceControlNow(ctx, nil)
	if reloadErr != nil {
		return fmt.Errorf("changes migrated to %s, but reload open documents: %w", pending.Target, reloadErr)
	}
	if refreshErr != nil {
		return fmt.Errorf("changes migrated to %s, but refresh Source Control: %w", pending.Target, refreshErr)
	}

	c.mu.Lock()
	if len(cleanupProblems) > 0 {
		c.publishNotificationLocked(&Notification{
			Summary: "Worktree changes migrated; stash cleanup needs attention",
			Detail:  fmt.Sprintf("Moved %d change(s) from %s to %s. %s", len(pending.Paths), pending.Source, pending.Target, strings.Join(cleanupProblems, "; ")),
			Success: true,
		}, notificationOperation)
	} else {
		c.publishNotificationLocked(&Notification{
			Summary: "Worktree changes migrated",
			Detail:  fmt.Sprintf("Moved %d change(s) from %s to %s. The source worktree is clean.", len(pending.Paths), pending.Source, pending.Target),
			Success: true,
		}, notificationOperation)
	}
	c.mu.Unlock()
	c.signal()
	return nil
}

func currentMigrationWorktree(worktrees []Worktree) *Worktree {
	for i := range worktrees {
		if worktrees[i].Current {
			return &worktrees[i]
		}
	}
	return nil
}

func findMigrationWorktree(worktrees []Worktree, path string) *Worktree {
	for i := range worktrees {
		if sameDirectory(worktrees[i].Path, path) {
			return &worktrees[i]
		}
	}
	return nil
}

func migrationTargetEligibilityError(worktree *Worktree) error {
	switch {
	case worktree.Bare:
		return fmt.Errorf("migrate worktree changes: %s is bare", worktree.Path)
	case worktree.Missing:
		return fmt.Errorf("migrate worktree changes: %s is missing; prune it with Git first", worktree.Path)
	case worktree.Prunable:
		if worktree.PruneReason != "" {
			return fmt.Errorf("migrate worktree changes: %s is prunable: %s; prune it with Git first", worktree.Path, worktree.PruneReason)
		}
		return fmt.Errorf("migrate worktree changes: %s is prunable; prune it with Git first", worktree.Path)
	case worktree.StatusError != "":
		return fmt.Errorf("migrate worktree changes: could not inspect %s: %s", worktree.Path, worktree.StatusError)
	default:
		return nil
	}
}

type migrationSnapshot struct {
	Head    string
	Status  string
	Changes []Change
}

func readMigrationSnapshot(ctx context.Context, root string) (migrationSnapshot, error) {
	headResult, err := runGit(ctx, root, "rev-parse", "--verify", "HEAD")
	if err != nil {
		return migrationSnapshot{}, gitCommandError(headResult, err)
	}
	statusResult, err := runGit(ctx, root, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return migrationSnapshot{}, gitCommandError(statusResult, err)
	}
	changes, err := parseGitStatus(statusResult.stdout)
	if err != nil {
		return migrationSnapshot{}, err
	}
	return migrationSnapshot{
		Head:    strings.TrimSpace(headResult.stdout),
		Status:  statusResult.stdout,
		Changes: changes,
	}, nil
}

func ensureNoMigrationOperation(ctx context.Context, root, label string) error {
	merge, err := readMergeState(ctx, root)
	if err != nil {
		return err
	}
	if merge.InProgress {
		return fmt.Errorf("migrate worktree changes: merge is in progress in the %s worktree; complete or abort it first", label)
	}
	operation, err := readHistoryOperation(ctx, root)
	if err != nil {
		return err
	}
	if operation != nil {
		return fmt.Errorf("migrate worktree changes: %s is in progress in the %s worktree; complete or abort it first", operation.Kind, label)
	}
	return nil
}

func migrationHasArea(changes []Change, area ChangeArea) bool {
	for _, change := range changes {
		if change.Area == area {
			return true
		}
	}
	return false
}

func migrationStagedPaths(changes []Change) []string {
	seen := make(map[string]bool)
	for _, change := range changes {
		if change.Area == Staged {
			seen[change.Path] = true
		}
	}
	paths := make([]string, 0, len(seen))
	for path := range seen {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

func migrationPaths(changes []Change) []string {
	seen := make(map[string]bool)
	for _, change := range changes {
		if change.Path != "" {
			seen[change.Path] = true
		}
		if change.OldPath != "" {
			seen[change.OldPath] = true
		}
	}
	paths := make([]string, 0, len(seen))
	for path := range seen {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

func migrationOverlap(source, target []Change) []string {
	targetPaths := make(map[string]bool)
	for _, change := range target {
		if change.Path != "" {
			targetPaths[change.Path] = true
		}
		if change.OldPath != "" {
			targetPaths[change.OldPath] = true
		}
	}
	seen := make(map[string]bool)
	for _, change := range source {
		for _, path := range []string{change.Path, change.OldPath} {
			if path != "" && targetPaths[path] {
				seen[path] = true
			}
		}
	}
	paths := make([]string, 0, len(seen))
	for path := range seen {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

func migrationImpact(source, target *Worktree, paths []string) string {
	const maxListed = 20
	listed := paths
	more := 0
	if len(listed) > maxListed {
		more = len(listed) - maxListed
		listed = listed[:maxListed]
	}
	fileList := strings.Join(listed, ", ")
	if more > 0 {
		fileList += fmt.Sprintf(", and %d more", more)
	}
	return fmt.Sprintf("Migrate %d uncommitted change(s) from %s (%s) to %s (%s): %s. The source worktree becomes clean, and staged changes stay staged in the target. Commits, branches, ignored files, and empty directories do not move. Existing target changes are preserved. If Git cannot apply every change, both worktrees are restored. Cancel is the safe default.",
		len(paths), source.Path, displayBranch(source.Branch), target.Path, displayBranch(target.Branch), fileList)
}

func createMigrationStash(ctx context.Context, root, message string) (Stash, error) {
	before := ""
	if result, err := runGit(ctx, root, "rev-parse", "--verify", "--quiet", "refs/stash"); err == nil {
		before = strings.TrimSpace(result.stdout)
	}
	result, err := runGit(ctx, root, "stash", "push", "--quiet", "--include-untracked", "--message", message)
	if err != nil {
		return Stash{}, gitCommandError(result, err)
	}
	stashes, listErr := loadStashes(ctx, root)
	if listErr == nil {
		for _, stash := range stashes {
			if strings.Contains(stash.Message, message) {
				return stash, nil
			}
		}
	}
	afterResult, afterErr := runGit(ctx, root, "rev-parse", "--verify", "--quiet", "refs/stash")
	if afterErr == nil {
		after := strings.TrimSpace(afterResult.stdout)
		if after != "" && after != before {
			if listErr == nil {
				for _, stash := range stashes {
					if stash.Object == after {
						return stash, nil
					}
				}
			}
			return Stash{Object: after, Message: message}, nil
		}
	}
	if listErr != nil {
		return Stash{}, listErr
	}
	return Stash{}, fmt.Errorf("Git did not create the expected stash entry")
}

func verifyMigrationStatus(ctx context.Context, root, want string) error {
	result, err := runGit(ctx, root, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return gitCommandError(result, err)
	}
	if result.stdout != want {
		return fmt.Errorf("worktree status does not match the expected state")
	}
	return nil
}

func dropMigrationStash(ctx context.Context, root string, stash Stash) error {
	if stash.Object == "" {
		return nil
	}
	stashes, err := loadStashes(ctx, root)
	if err != nil {
		return err
	}
	for _, current := range stashes {
		if current.Object != stash.Object {
			continue
		}
		result, err := runGit(ctx, root, "stash", "drop", current.Reference)
		if err != nil {
			return gitCommandError(result, err)
		}
		return nil
	}
	return nil
}

func migrationStashLabel(stash Stash) string {
	if stash.Reference != "" {
		return stash.Reference + " (" + stash.Object + ")"
	}
	return stash.Object
}

func resetMigrationWorktree(ctx context.Context, root string) error {
	result, err := runGit(ctx, root, "reset", "--hard", "HEAD")
	if err != nil {
		return gitCommandError(result, err)
	}
	result, err = runGit(ctx, root, "clean", "-fd")
	if err != nil {
		return gitCommandError(result, err)
	}
	return nil
}

func (c *Controller) rollbackWorktreeMigration(ctx context.Context, pending *WorktreeMigrationConfirmation, sourceStash Stash, targetBackup *Stash, targetTouched bool, cause error) error {
	var problems []string
	if targetTouched {
		if err := resetMigrationWorktree(ctx, pending.Target); err != nil {
			problems = append(problems, fmt.Sprintf("reset target worktree: %v", err))
		} else if targetBackup != nil {
			if result, err := runGit(ctx, pending.Target, "stash", "apply", "--index", targetBackup.Object); err != nil {
				problems = append(problems, fmt.Sprintf("restore target changes from %s: %v", migrationStashLabel(*targetBackup), gitCommandError(result, err)))
			} else if err := verifyMigrationStatus(ctx, pending.Target, pending.targetStatus); err != nil {
				problems = append(problems, fmt.Sprintf("target changes remain in %s but the restored status differs: %v", migrationStashLabel(*targetBackup), err))
			} else if err := dropMigrationStash(ctx, pending.Target, *targetBackup); err != nil {
				problems = append(problems, fmt.Sprintf("target restored but backup stash %s remains: %v", migrationStashLabel(*targetBackup), err))
			}
		} else if err := verifyMigrationStatus(ctx, pending.Target, pending.targetStatus); err != nil {
			problems = append(problems, fmt.Sprintf("target worktree was not restored to its original clean state: %v", err))
		}
	}

	statusResult, statusErr := runGit(ctx, pending.Source, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	switch {
	case statusErr != nil:
		problems = append(problems, fmt.Sprintf("inspect source worktree: %v", gitCommandError(statusResult, statusErr)))
	case statusResult.stdout == pending.sourceStatus:
		if err := dropMigrationStash(ctx, pending.Source, sourceStash); err != nil {
			problems = append(problems, fmt.Sprintf("source was unchanged but stash %s remains: %v", migrationStashLabel(sourceStash), err))
		}
	default:
		if result, err := runGit(ctx, pending.Source, "stash", "apply", "--index", sourceStash.Object); err != nil {
			problems = append(problems, fmt.Sprintf("restore source changes from %s: %v", migrationStashLabel(sourceStash), gitCommandError(result, err)))
		} else if err := verifyMigrationStatus(ctx, pending.Source, pending.sourceStatus); err != nil {
			problems = append(problems, fmt.Sprintf("source changes remain in %s but the restored status differs: %v", migrationStashLabel(sourceStash), err))
		} else if err := dropMigrationStash(ctx, pending.Source, sourceStash); err != nil {
			problems = append(problems, fmt.Sprintf("source restored but stash %s remains: %v", migrationStashLabel(sourceStash), err))
		}
	}

	if len(problems) == 0 {
		return fmt.Errorf("migrate worktree changes: %v; both worktrees were restored and no changes were lost", cause)
	}
	return fmt.Errorf("migrate worktree changes: %v; automatic restore was incomplete: %s", cause, strings.Join(problems, "; "))
}

func (c *Controller) reloadDocumentsAfterWorktreeMigration(root, canonicalRoot string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || root != c.state.Project.Root {
		return fmt.Errorf("reload documents after worktree migration: Project changed")
	}
	c.refreshVersion++
	c.documentsAfterBranchSwitchLocked(root, canonicalRoot)
	c.state.Selected = nil
	c.state.Diff = nil
	c.state.DiffLoading = false
	return c.saveSessionLocked()
}
