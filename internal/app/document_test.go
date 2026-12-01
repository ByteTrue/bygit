package app_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bygit/internal/app"
)

const documentTestLimit = 8 * 1024 * 1024

func TestOpenDocumentDescribesNonTextDocuments(t *testing.T) {
	png := append([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}, bytes.Repeat([]byte{0}, 2048)...)
	cases := []struct {
		name       string
		path       string
		contents   []byte
		mediaType  string
		mediaLabel string
		sizeLabel  string
	}{
		{name: "png", path: "picture.png", contents: png, mediaType: "image/png", mediaLabel: "PNG image", sizeLabel: "2.0 KB"},
		{name: "random bytes without an extension", path: "blob", contents: []byte{0x00, 0x01, 0x02, 0x03, 0x80, 0x81, 0xff}, mediaType: "application/octet-stream", mediaLabel: "Binary file", sizeLabel: "7 B"},
		{name: "utf-16le", path: "utf16.txt", contents: []byte{0xff, 0xfe, 'h', 0, 'i', 0}, mediaType: "text/plain; charset=utf-16le", mediaLabel: "UTF-16LE text", sizeLabel: "6 B"},
		{name: "utf-16be", path: "utf16be.txt", contents: []byte{0xfe, 0xff, 0, 'h', 0, 'i'}, mediaType: "text/plain; charset=utf-16be", mediaLabel: "UTF-16BE text", sizeLabel: "6 B"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeSearchFixture(t, root, tc.path, tc.contents)
			controller := openSearchController(t, root)

			if err := controller.OpenDocument(context.Background(), tc.path); err != nil {
				t.Fatalf("OpenDocument() error = %v", err)
			}
			state := controller.Snapshot()
			document := state.Document
			if document.IsText() || document.Kind != app.DocumentNonText {
				t.Fatalf("document kind = %q, IsText = %v, want non-text", document.Kind, document.IsText())
			}
			if document.Text != "" {
				t.Fatalf("non-text document kept %d bytes of content in Text", len(document.Text))
			}
			if document.MediaType != tc.mediaType {
				t.Fatalf("media type = %q, want %q", document.MediaType, tc.mediaType)
			}
			if document.Size != int64(len(tc.contents)) {
				t.Fatalf("size = %d, want %d", document.Size, len(tc.contents))
			}
			if got := document.MediaLabel(); got != tc.mediaLabel {
				t.Fatalf("media label = %q, want %q", got, tc.mediaLabel)
			}
			if got := document.SizeLabel(); got != tc.sizeLabel {
				t.Fatalf("size label = %q, want %q", got, tc.sizeLabel)
			}
			if got, want := document.Description(), tc.mediaLabel+" · "+tc.sizeLabel; got != want {
				t.Fatalf("description = %q, want %q", got, want)
			}
			if len(state.Documents) != 1 || state.Documents[0].Text != "" {
				t.Fatalf("open documents = %#v, want one descriptor tab", state.Documents)
			}
		})
	}
}

func TestOpenDocumentDescribesOversizedBinaryWithoutReadingIt(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "huge.png")
	if err := os.WriteFile(path, []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}, 0o600); err != nil {
		t.Fatal(err)
	}
	const size = int64(64 * 1024 * 1024)
	if err := os.Truncate(path, size); err != nil {
		t.Fatal(err)
	}
	controller := openSearchController(t, root)

	start := time.Now()
	err := controller.OpenDocument(context.Background(), "huge.png")
	elapsed := time.Since(start)
	t.Logf("opened 64 MiB binary descriptor in %s", elapsed)
	if err != nil {
		t.Fatalf("OpenDocument() error = %v", err)
	}
	document := controller.Snapshot().Document
	if document.IsText() || document.MediaType != "image/png" {
		t.Fatalf("document = %+v, want PNG descriptor", document)
	}
	if document.Text != "" {
		t.Fatal("oversized binary was loaded into Text")
	}
	if document.Size != size || document.SizeLabel() != "64.0 MB" {
		t.Fatalf("size = %d (%q), want %d (64.0 MB)", document.Size, document.SizeLabel(), size)
	}
	if elapsed > 5*time.Second {
		t.Fatalf("descriptor open took %s, want a prompt prefix-only read", elapsed)
	}
}

func TestOversizedTextDocumentRequiresOneShotConfirmation(t *testing.T) {
	root := t.TempDir()
	contents := bytes.Repeat([]byte("a"), documentTestLimit+1)
	writeSearchFixture(t, root, "large.txt", contents)
	controller := openSearchController(t, root)

	err := controller.OpenDocument(context.Background(), "large.txt")
	var tooLarge *app.TextTooLargeError
	if !errors.As(err, &tooLarge) {
		t.Fatalf("OpenDocument() error = %v, want TextTooLargeError", err)
	}
	if tooLarge.Path != "large.txt" || tooLarge.Size != int64(len(contents)) || tooLarge.Limit != documentTestLimit {
		t.Fatalf("protection error = %#v", tooLarge)
	}
	if state := controller.Snapshot(); len(state.Documents) != 0 || state.Document.Path != "" {
		t.Fatalf("oversized open created state: %+v", state.Documents)
	}

	confirmation, err := controller.RequestOpenLargeDocument("large.txt")
	if err != nil {
		t.Fatalf("RequestOpenLargeDocument() error = %v", err)
	}
	if confirmation.Path != "large.txt" || confirmation.Size != int64(len(contents)) || confirmation.Limit != documentTestLimit {
		t.Fatalf("confirmation = %#v", confirmation)
	}
	for _, want := range []string{"8388609", "8388608", "8.0 MB"} {
		if !strings.Contains(confirmation.Impact, want) {
			t.Fatalf("impact %q does not contain %q", confirmation.Impact, want)
		}
	}

	started := time.Now()
	if err := controller.ConfirmOpenLargeDocument(context.Background(), confirmation); err != nil {
		t.Fatalf("ConfirmOpenLargeDocument() error = %v", err)
	}
	elapsed := time.Since(started)
	t.Logf("opened 8 MiB+1 text after confirmation in %s", elapsed)
	if elapsed > 5*time.Second {
		t.Fatalf("confirmed open took %s, want a prompt one-shot read", elapsed)
	}
	state := controller.Snapshot()
	if !state.Document.IsText() || state.Document.Text != string(contents) {
		t.Fatalf("confirmed document is not the exact text file: kind=%q bytes=%d", state.Document.Kind, len(state.Document.Text))
	}
	if state.Document.Size != int64(len(contents)) || len(state.Documents) != 1 {
		t.Fatalf("confirmed state = %+v", state.Document)
	}
	if err := controller.ConfirmOpenLargeDocument(context.Background(), confirmation); err == nil {
		t.Fatal("a large-file confirmation was accepted twice")
	}
}

func TestLargeTextConfirmationRejectsAChangedFile(t *testing.T) {
	root := t.TempDir()
	contents := bytes.Repeat([]byte("a"), documentTestLimit+1)
	writeSearchFixture(t, root, "large.txt", contents)
	controller := openSearchController(t, root)
	confirmation, err := controller.RequestOpenLargeDocument("large.txt")
	if err != nil {
		t.Fatal(err)
	}

	writeSearchFixture(t, root, "large.txt", bytes.Repeat([]byte("b"), len(contents)+7))
	err = controller.ConfirmOpenLargeDocument(context.Background(), confirmation)
	if err == nil || !strings.Contains(err.Error(), "size changed") {
		t.Fatalf("ConfirmOpenLargeDocument() error = %v, want a size-changed rejection", err)
	}
	if state := controller.Snapshot(); len(state.Documents) != 0 || state.Document.Path != "" {
		t.Fatalf("stale confirmation opened a document: %+v", state.Documents)
	}
	if err := controller.ConfirmOpenLargeDocument(context.Background(), confirmation); err == nil {
		t.Fatal("stale confirmation remained valid after its one shot was consumed")
	}
}

func TestCancelLargeTextOpenLeavesDocumentTabsAndGitUntouched(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init")
	git(t, root, "config", "user.name", "bygit tests")
	git(t, root, "config", "user.email", "tests@example.invalid")
	writeFile(t, root, "note.txt", "base\n")
	git(t, root, "add", "note.txt")
	git(t, root, "commit", "-m", "base")
	large := bytes.Repeat([]byte("a"), documentTestLimit+1)
	writeSearchFixture(t, root, "large.txt", large)

	controller := openSearchController(t, root)
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("unsaved draft"); err != nil {
		t.Fatal(err)
	}
	before := controller.Snapshot()
	beforeStatus := git(t, root, "status", "--porcelain")

	var tooLarge *app.TextTooLargeError
	if err := controller.OpenDocument(context.Background(), "large.txt"); !errors.As(err, &tooLarge) {
		t.Fatalf("OpenDocument() error = %v, want TextTooLargeError", err)
	}
	if _, err := controller.RequestOpenLargeDocument("large.txt"); err != nil {
		t.Fatal(err)
	}
	controller.CancelOpenLargeDocument()

	after := controller.Snapshot()
	if len(after.Documents) != len(before.Documents) {
		t.Fatalf("cancel changed tabs: before %d, after %d", len(before.Documents), len(after.Documents))
	}
	if after.Document.Path != before.Document.Path || after.Document.Text != before.Document.Text || after.Document.Dirty != before.Document.Dirty {
		t.Fatalf("cancel changed the current document: before %+v, after %+v", before.Document, after.Document)
	}
	if afterStatus := git(t, root, "status", "--porcelain"); afterStatus != beforeStatus {
		t.Fatalf("cancel changed Git status: before %q, after %q", beforeStatus, afterStatus)
	}
}

func TestNonTextDocumentRejectsEditingAndSaving(t *testing.T) {
	root := t.TempDir()
	png := append([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}, bytes.Repeat([]byte{0}, 32)...)
	writeSearchFixture(t, root, "picture.png", png)
	controller := openSearchController(t, root)
	if err := controller.OpenDocument(context.Background(), "picture.png"); err != nil {
		t.Fatal(err)
	}

	if err := controller.EditDocument("replacement"); err == nil || !strings.Contains(err.Error(), "not a text document") {
		t.Fatalf("EditDocument() error = %v, want a non-text rejection", err)
	}
	if err := controller.SaveDocument(context.Background()); err == nil || !strings.Contains(err.Error(), "not a text document") {
		t.Fatalf("SaveDocument() error = %v, want a non-text rejection", err)
	}
	onDisk, err := os.ReadFile(filepath.Join(root, "picture.png"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(onDisk, png) {
		t.Fatal("saving a non-text document modified the file")
	}
}

func TestOpenDocumentExternallyUsesPlatformSeam(t *testing.T) {
	root := t.TempDir()
	writeSearchFixture(t, root, "picture.png", []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0, 0})
	platform := &recordingPlatform{}
	controller := newExplorerControllerWithPlatform(t, platform)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "picture.png"); err != nil {
		t.Fatal(err)
	}

	if err := controller.OpenDocumentExternally(context.Background(), "picture.png"); err != nil {
		t.Fatalf("OpenDocumentExternally() error = %v", err)
	}
	if want := filepath.Join(root, "picture.png"); platform.opened != want {
		t.Fatalf("platform opened %q, want %q", platform.opened, want)
	}
	if document := controller.Snapshot().Document; document.IsText() || document.Text != "" {
		t.Fatalf("external open changed the descriptor: %+v", document)
	}
}

func TestSessionRestoresNonTextDescriptorWithoutContent(t *testing.T) {
	stateDir := t.TempDir()
	root := t.TempDir()
	writeSearchFixture(t, root, "picture.png", []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0, 0})
	first, err := app.NewControllerWithOptions(app.Options{ConfigDir: stateDir})
	if err != nil {
		t.Fatal(err)
	}
	if err := first.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := first.OpenDocument(context.Background(), "picture.png"); err != nil {
		t.Fatal(err)
	}
	first.Close()

	second, err := app.NewControllerWithOptions(app.Options{ConfigDir: stateDir})
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if err := second.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	document := second.Snapshot().Document
	if document.IsText() || document.MediaType != "image/png" || document.Text != "" {
		t.Fatalf("restored document = %+v, want a PNG descriptor with no content", document)
	}
	if document.Size != 10 || document.SizeLabel() != "10 B" {
		t.Fatalf("restored size = %d (%q), want 10 B", document.Size, document.SizeLabel())
	}
}
