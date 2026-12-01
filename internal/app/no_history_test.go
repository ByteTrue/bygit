package app_test

import (
	"context"
	"testing"

	"bygit/internal/app"
)

func TestNoHistoryFileHasEmptyHistoryAndActionableBlameDiagnostic(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "untracked.txt", "not committed\n")
	controller, err := app.OpenProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	if err := controller.ShowFileHistory(context.Background(), "untracked.txt"); err != nil {
		t.Fatal(err)
	}
	if history := controller.Snapshot().History; history == nil || len(history) != 0 {
		t.Fatalf("untracked file history = %#v, want loaded empty history", history)
	}
	if err := controller.ShowBlame(context.Background(), "untracked.txt"); err == nil {
		t.Fatal("blame of an untracked file unexpectedly succeeded")
	}
	notification := controller.Snapshot().Notification
	if notification == nil || notification.Summary != "Could not blame untracked.txt" || notification.Detail == "" {
		t.Fatalf("untracked blame diagnostic = %+v", notification)
	}
}
