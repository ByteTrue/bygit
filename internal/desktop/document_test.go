package desktop

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
)

func TestLargeTextDocumentDialogDefaultsToCancel(t *testing.T) {
	confirmation := app.LargeDocumentConfirmation{
		Path:   "large.txt",
		Size:   8*1024*1024 + 1,
		Limit:  8 * 1024 * 1024,
		Impact: "This text file is 8.0 MB (8388609 bytes), larger than the 8.0 MB (8388608 bytes) protection limit.",
	}
	options := largeDocumentDialog(nil, app.Messages{}, confirmation)
	if options.DefaultButton != 0 || options.CancelButton != 0 {
		t.Fatalf("default/cancel buttons = %d/%d, want 0/0", options.DefaultButton, options.CancelButton)
	}
	if len(options.Buttons) != 2 || options.Buttons[0] != "Cancel" || options.Buttons[1] != "Open" {
		t.Fatalf("buttons = %#v, want {Cancel, Open}", options.Buttons)
	}
	if !strings.Contains(options.Message, confirmation.Path) {
		t.Fatalf("message %q does not name %q", options.Message, confirmation.Path)
	}
	if options.Detail != confirmation.Impact {
		t.Fatalf("detail = %q, want %q", options.Detail, confirmation.Impact)
	}
}

func TestNonTextDocumentRendersDescriptorAndOpensWithSystemAdapter(t *testing.T) {
	root := t.TempDir()
	png := append([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}, bytes.Repeat([]byte{0}, 2048)...)
	if err := os.WriteFile(filepath.Join(root, "picture.png"), png, 0o600); err != nil {
		t.Fatal(err)
	}
	platform := &desktopPlatform{}
	controller := newDesktopControllerWithPlatform(t, platform)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	shell.openDocument("picture.png")

	document := controller.Snapshot().Document
	if document.IsText() || document.Text != "" {
		t.Fatalf("document = %+v, want a non-text descriptor with no buffer content", document)
	}
	if shell.editor != nil {
		t.Fatal("a non-text document created an editor buffer")
	}
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()
	for _, want := range []string{"PNG image", "2.0 KB", "Open with Default App"} {
		if !tt.HasText(want) {
			t.Fatalf("descriptor view does not show %q", want)
		}
	}
	if err := tt.Click("Open with Default App"); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, "picture.png"); platform.openFile != want {
		t.Fatalf("platform opened %q, want %q", platform.openFile, want)
	}
}

func TestOversizeDocumentOpenCancelAndConfirmKeepTabsCorrect(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("note"), 0o600); err != nil {
		t.Fatal(err)
	}
	large := bytes.Repeat([]byte("a"), 8*1024*1024+1)
	if err := os.WriteFile(filepath.Join(root, "large.txt"), large, 0o600); err != nil {
		t.Fatal(err)
	}
	controller := newDesktopControllerWithPlatform(t, &desktopPlatform{})
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	shell.openDocument("note.txt")

	var captured app.LargeDocumentConfirmation
	shell.confirmOpenLarge = func(confirmation app.LargeDocumentConfirmation) (bool, error) {
		captured = confirmation
		return false, nil
	}
	shell.openDocument("large.txt")
	afterCancel := controller.Snapshot()
	if len(afterCancel.Documents) != 1 || afterCancel.Document.Path != "note.txt" {
		t.Fatalf("cancel changed tabs: %+v", afterCancel.Documents)
	}
	if shell.err != "" {
		t.Fatalf("cancel set an error: %s", shell.err)
	}
	if captured.Path != "large.txt" || captured.Size != int64(len(large)) || captured.Limit != 8*1024*1024 {
		t.Fatalf("confirmation = %#v", captured)
	}

	shell.confirmOpenLarge = func(app.LargeDocumentConfirmation) (bool, error) { return true, nil }
	shell.openDocument("large.txt")
	afterConfirm := controller.Snapshot()
	if len(afterConfirm.Documents) != 2 || afterConfirm.Document.Path != "large.txt" {
		t.Fatalf("confirm did not open the document: %+v", afterConfirm.Documents)
	}
	if !afterConfirm.Document.IsText() || len(afterConfirm.Document.Text) != len(large) {
		t.Fatalf("confirmed document = kind %q with %d bytes, want text with %d bytes", afterConfirm.Document.Kind, len(afterConfirm.Document.Text), len(large))
	}
}
