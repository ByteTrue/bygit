package desktop

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"bygit/internal/app"

	"github.com/egoist/mygo/ui"
)

// The wheel goes over the panel, beside the activity bar and below the
// fixed header, as a pointer resting on its content.
const (
	sourceControlWheelX = 200
	sourceControlWheelY = 350
)

// wheelSourceControl scrolls the Source Control panel with the pointer over
// it until label can be clicked, then clicks it. Clicking checks that the
// label's center reaches its control, so a failed attempt sends no input and
// the wheel can bring the control into the panel's viewport first. A control
// laid out above the content viewport (the header stays in place) is reached
// upward; one below it, downward.
func wheelSourceControl(t *testing.T, tt *ui.Tester, label string) int {
	t.Helper()
	header, ok := tt.Find("Worktrees")
	if !ok {
		t.Fatalf("Source Control header missing: %v", tt.Texts())
	}
	contentTop := header.Y + header.H + 4
	for notch := 0; notch < 40; notch++ {
		if err := tt.Click(label); err == nil {
			return notch
		}
		dy := float32(120)
		if rect, ok := tt.Find(label); ok && rect.Y+rect.H/2 < contentTop {
			dy = -120
		}
		tt.Wheel(sourceControlWheelX, sourceControlWheelY, 0, dy)
		tt.Advance(250 * time.Millisecond)
		tt.Frame()
	}
	t.Fatalf("wheel-scroll to %q: control never became clickable: %v", label, tt.Texts())
	return 0
}

// scrollSourceControlTop scrolls the panel back to its start. An inner
// bounded list under the pointer may take the first scroll to its own start,
// so repeat until the panel's own offset reaches zero.
func scrollSourceControlTop(t *testing.T, tt *ui.Tester, scroll *ui.ScrollState) {
	t.Helper()
	for attempt := 0; attempt < 10; attempt++ {
		if scroll.Y == 0 {
			return
		}
		tt.Scroll(sourceControlWheelX, sourceControlWheelY, 0, -100000)
		tt.Frame()
	}
	t.Fatalf("Source Control panel did not return to its start: %+v", scroll)
}

// TestSourceControlScrollsBottomControlsIntoView fixes ticket 34 at a short
// window size: the panel's header stays put, and its content scrolls to the
// controls below the fold, which stay clickable while a notification is
// shown above the panel.
func TestSourceControlScrollsBottomControlsIntoView(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{{"init"}, {"config", "user.name", "Alice"}, {"config", "user.email", "alice@example.invalid"}} {
		desktopGit(t, root, args...)
	}
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("first\nsecond\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktopGit(t, root, "add", "note.txt")
	desktopGit(t, root, "commit", "-m", "base")
	desktopGit(t, root, "tag", "-a", "v1.0.0", "-m", "Release")
	remoteParent := t.TempDir()
	remote := filepath.Join(remoteParent, "remote.git")
	desktopGit(t, remoteParent, "init", "--bare", remote)
	desktopGit(t, root, "remote", "add", "origin", remote)
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("first\nchanged\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	controller := app.NewControllerWithStateDir(t.TempDir())
	defer controller.Close()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	allowRemoteDelete := false
	remoteDeletes := []app.RemoteTagDeleteConfirmation{}
	shell.confirmRemoteTagDelete = func(confirmation app.RemoteTagDeleteConfirmation) (bool, error) {
		remoteDeletes = append(remoteDeletes, confirmation)
		return allowRemoteDelete, nil
	}
	allowLocalDelete := false
	localDeletes := 0
	shell.confirmTagDelete = func(app.LocalTagDeleteConfirmation) (bool, error) {
		localDeletes++
		return allowLocalDelete, nil
	}
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	if err := tt.Click("Source Control"); err != nil {
		t.Fatal(err)
	}
	waitDesktopState(t, controller, func(state app.State) bool { return state.Sidebar == app.SidebarSourceControl && !state.Loading })
	tt.Frame()

	wheelSourceControl(t, tt, "Tags")
	waitDesktopState(t, controller, func(state app.State) bool { return len(state.Tags) == 1 })
	tt.Frame()

	wheelSourceControl(t, tt, "Push tag v1.0.0")
	tt.Frame()
	desktopGit(t, remote, "rev-parse", "--verify", "refs/tags/v1.0.0")
	if !tt.HasText("Pushed tag v1.0.0 to origin") {
		t.Fatalf("push notification is not rendered: %v", tt.Texts())
	}
	if shell.sourceControlScroll.MaxY <= 0 {
		t.Fatalf("Source Control content does not scroll: %+v", shell.sourceControlScroll)
	}
	headerBefore, ok := tt.Find("Worktrees")
	if !ok {
		t.Fatalf("Source Control header missing: %v", tt.Texts())
	}

	// From the start of the panel, with the notification above it still
	// showing, the bottom controls are out of view: the wheel has to reach
	// them, and the fixed header stays where it was.
	scrollSourceControlTop(t, tt, &shell.sourceControlScroll)
	headerAfter, ok := tt.Find("Worktrees")
	if !ok {
		t.Fatalf("Source Control header missing after scrolling: %v", tt.Texts())
	}
	if headerAfter != headerBefore {
		t.Fatalf("header moved from %+v to %+v while the content scrolled", headerBefore, headerAfter)
	}
	if !tt.HasText("Pushed tag v1.0.0 to origin") {
		t.Fatalf("push notification disappeared while scrolling: %v", tt.Texts())
	}
	if got := shell.sourceControlScroll.Y; got != 0 {
		t.Fatalf("panel starts at scroll %v, want 0", got)
	}

	notches := wheelSourceControl(t, tt, "Delete remote tag v1.0.0")
	if notches == 0 {
		t.Fatalf("Delete remote tag was clickable without scrolling")
	}
	if shell.sourceControlScroll.Y <= 0 {
		t.Fatalf("panel did not scroll before clicking Delete remote tag: %+v", shell.sourceControlScroll)
	}
	tt.Frame()
	if len(remoteDeletes) != 1 || remoteDeletes[0].Name != "v1.0.0" || remoteDeletes[0].Remote != "origin" {
		t.Fatalf("remote tag delete confirmations = %+v", remoteDeletes)
	}
	desktopGit(t, remote, "rev-parse", "--verify", "refs/tags/v1.0.0")

	allowRemoteDelete = true
	wheelSourceControl(t, tt, "Delete remote tag v1.0.0")
	tt.Frame()
	if output, err := exec.Command("git", "-C", remote, "rev-parse", "--verify", "refs/tags/v1.0.0").CombinedOutput(); err == nil {
		t.Fatalf("confirmed UI remote tag deletion retained ref: %s", output)
	}

	allowLocalDelete = true
	wheelSourceControl(t, tt, "Delete tag v1.0.0")
	tt.Frame()
	if localDeletes != 1 {
		t.Fatalf("local tag delete confirmations = %d, want 1", localDeletes)
	}
	if output, err := exec.Command("git", "-C", root, "rev-parse", "--verify", "refs/tags/v1.0.0").CombinedOutput(); err == nil {
		t.Fatalf("confirmed UI tag deletion retained ref: %s", output)
	}

	wheelSourceControl(t, tt, "Stash")
	tt.Frame()
	if got := desktopGit(t, root, "stash", "list"); got == "" {
		t.Fatalf("Stash control clicked but no stash was created")
	}
}
