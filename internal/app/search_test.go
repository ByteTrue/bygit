package app_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"bygit/internal/app"
)

func openSearchController(t *testing.T, root string) *app.Controller {
	t.Helper()
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	return controller
}

func writeSearchFixture(t *testing.T, root, path string, contents []byte) {
	t.Helper()
	fullPath := filepath.Join(root, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fullPath, contents, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestOpenDocumentDoesNotDiscardAnAlreadyOpenUnsavedDocument(t *testing.T) {
	root := t.TempDir()
	writeSearchFixture(t, root, "note.txt", []byte("before"))
	controller := openSearchController(t, root)
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if err := controller.EditDocument("unsaved"); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	document := controller.Snapshot().Document
	if document.Text != "unsaved" || !document.Dirty {
		t.Fatalf("reopened document = %#v; want existing dirty document", document)
	}
}

func TestFindTextSupportsUnicodeAndReportsPositions(t *testing.T) {
	root := t.TempDir()
	text := "zero\n中文🙂 café\n中文🙂\n"
	writeSearchFixture(t, root, "note.txt", []byte(text))
	controller := openSearchController(t, root)
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	matches, err := controller.FindText("中文🙂")
	if err != nil {
		t.Fatal(err)
	}
	want := []app.Match{
		{Path: "note.txt", Offset: 5, Length: 10, Line: 2, Column: 1},
		{Path: "note.txt", Offset: 22, Length: 10, Line: 3, Column: 1},
	}
	if !reflect.DeepEqual(matches, want) {
		t.Fatalf("FindText() = %#v, want %#v", matches, want)
	}
}

func TestReplaceNextAdvancesThroughUnsavedTextAndSaveWritesDisk(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	original := "one 🐈 one 🐈"
	writeSearchFixture(t, root, "note.txt", []byte(original))
	controller := openSearchController(t, root)
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}

	replaced, err := controller.ReplaceNext("🐈", "🐶")
	if err != nil || !replaced {
		t.Fatalf("first ReplaceNext() replaced = %v, err = %v", replaced, err)
	}
	first := controller.Snapshot().Document
	if first.Text != "one 🐶 one 🐈" || !first.Dirty {
		t.Fatalf("first ReplaceNext() document = %#v", first)
	}
	replaced, err = controller.ReplaceNext("🐈", "🐶")
	if err != nil || !replaced {
		t.Fatalf("second ReplaceNext() replaced = %v, err = %v", replaced, err)
	}
	second := controller.Snapshot().Document
	if second.Text != "one 🐶 one 🐶" {
		t.Fatalf("second ReplaceNext() text = %q", second.Text)
	}
	replaced, err = controller.ReplaceNext("🐈", "🐶")
	if err != nil || replaced || controller.Snapshot().Document.Text != second.Text {
		t.Fatalf("third ReplaceNext() = %v, %v", replaced, err)
	}
	if contents, err := os.ReadFile(path); err != nil || string(contents) != original {
		t.Fatalf("disk before SaveDocument() = %q, %v; want original text", contents, err)
	}
	if err := controller.SaveDocument(context.Background()); err != nil {
		t.Fatal(err)
	}
	if controller.Snapshot().Document.Dirty {
		t.Fatal("SaveDocument() left the document dirty")
	}
	if contents, err := os.ReadFile(path); err != nil || string(contents) != "one 🐶 one 🐶" {
		t.Fatalf("disk after SaveDocument() = %q, %v", contents, err)
	}
}

func TestSameTextEditorSyncPreservesReplaceNextCursor(t *testing.T) {
	root := t.TempDir()
	writeSearchFixture(t, root, "note.txt", []byte("cat cat"))
	controller := openSearchController(t, root)
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	if replaced, err := controller.ReplaceNext("cat", "catcat"); err != nil || !replaced {
		t.Fatalf("first ReplaceNext() = %v, %v", replaced, err)
	}
	if err := controller.EditDocument(controller.Snapshot().Document.Text); err != nil {
		t.Fatal(err)
	}
	if replaced, err := controller.ReplaceNext("cat", "catcat"); err != nil || !replaced {
		t.Fatalf("second ReplaceNext() = %v, %v", replaced, err)
	}
	if got := controller.Snapshot().Document.Text; got != "catcat catcat" {
		t.Fatalf("same-text editor sync reset replacement cursor: %q", got)
	}
}

func TestReplaceAllInFileUsesLiteralUnicodeAndLeavesNoMatchUnchanged(t *testing.T) {
	root := t.TempDir()
	writeSearchFixture(t, root, "note.txt", []byte("猫 café 猫\n猫"))
	controller := openSearchController(t, root)
	if err := controller.OpenDocument(context.Background(), "note.txt"); err != nil {
		t.Fatal(err)
	}
	count, err := controller.ReplaceAll("猫", "猫科🙂")
	if err != nil {
		t.Fatal(err)
	}
	document := controller.Snapshot().Document
	if count != 3 || document.Text != "猫科🙂 café 猫科🙂\n猫科🙂" || !document.Dirty {
		t.Fatalf("ReplaceAll() = %#v, count %d, err %v", document, count, err)
	}
	count, err = controller.ReplaceAll("not present", "x")
	if err != nil || count != 0 || !reflect.DeepEqual(controller.Snapshot().Document, document) {
		t.Fatalf("no-match ReplaceAll() = %#v, count %d, err %v", controller.Snapshot().Document, count, err)
	}
}

func TestSearchProjectReturnsGroupedRealFileAndUnsavedMatchesAndSkips(t *testing.T) {
	root := t.TempDir()
	writeSearchFixture(t, root, "clean.txt", []byte("cat\n猫 cat"))
	writeSearchFixture(t, root, "dirty.txt", []byte("keep cat"))
	writeSearchFixture(t, root, "sub/nested.txt", []byte("cat"))
	writeSearchFixture(t, root, "binary.dat", []byte{0xff, 0xfe})
	writeSearchFixture(t, root, "large.txt", bytes.Repeat([]byte("a"), 8*1024*1024+1))
	controller := openSearchController(t, root)
	if err := controller.OpenDocument(context.Background(), "dirty.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.ReplaceNext("keep", "KEEP"); err != nil {
		t.Fatal(err)
	}

	results, cancel, err := controller.SearchProject("cat")
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	var result app.ProjectSearchResult
	select {
	case result = <-results:
	case <-time.After(5 * time.Second):
		t.Fatal("SearchProject did not complete")
	}
	if result.Cancelled || result.Err != nil {
		t.Fatalf("SearchProject result = %#v", result)
	}
	var paths []string
	var counts []int
	for _, file := range result.Files {
		paths = append(paths, file.Path)
		counts = append(counts, len(file.Matches))
	}
	if !reflect.DeepEqual(paths, []string{"clean.txt", "dirty.txt", "sub/nested.txt"}) || !reflect.DeepEqual(counts, []int{2, 1, 1}) {
		t.Fatalf("SearchProject paths/counts = %v/%v", paths, counts)
	}
	if got := result.Files[1].Matches[0]; got.Line != 1 || got.Column != 6 || got.Offset != 5 {
		t.Fatalf("unsaved-buffer match = %#v", got)
	}
	var skipped []string
	for _, skip := range result.Skipped {
		skipped = append(skipped, skip.Path)
		if skip.Reason == "" {
			t.Fatalf("empty skip reason: %#v", skip)
		}
	}
	if !reflect.DeepEqual(skipped, []string{"binary.dat", "large.txt"}) {
		t.Fatalf("SearchProject skipped = %v", skipped)
	}
}

func TestNewSearchAndReplacementCancelStaleBackgroundSearch(t *testing.T) {
	root := t.TempDir()
	writeSearchFixture(t, root, "large-but-supported.txt", bytes.Repeat([]byte("猫"), 2*1024*1024))
	controller := openSearchController(t, root)
	receive := func(results <-chan app.ProjectSearchResult) app.ProjectSearchResult {
		t.Helper()
		select {
		case result := <-results:
			return result
		case <-time.After(5 * time.Second):
			t.Fatal("background search did not return a terminal result")
			return app.ProjectSearchResult{}
		}
	}

	first, cancelFirst, err := controller.SearchProject("not present")
	if err != nil {
		t.Fatal(err)
	}
	defer cancelFirst()
	second, cancelSecond, err := controller.SearchProject("not present")
	if err != nil {
		t.Fatal(err)
	}
	defer cancelSecond()
	if result := receive(first); !result.Cancelled || result.Err != nil {
		t.Fatalf("superseded search = %#v; want cancellation", result)
	}
	if result := receive(second); result.Cancelled || result.Err != nil {
		t.Fatalf("current search = %#v", result)
	}
	third, cancelThird, err := controller.SearchProject("not present")
	if err != nil {
		t.Fatal(err)
	}
	defer cancelThird()
	if _, err := controller.ReplaceProject("not present", "x"); err != nil {
		t.Fatal(err)
	}
	if result := receive(third); !result.Cancelled || result.Err != nil {
		t.Fatalf("search superseded by replacement = %#v; want cancellation", result)
	}
}

func TestReplaceProjectSavesCleanFilesButKeepsDirtyOpenEditsUnsaved(t *testing.T) {
	root := t.TempDir()
	for path, contents := range map[string]string{"clean.txt": "cat cat", "dirty.txt": "keep cat", "plain.txt": "cat"} {
		writeSearchFixture(t, root, path, []byte(contents))
	}
	controller := openSearchController(t, root)
	if err := controller.OpenDocument(context.Background(), "dirty.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.ReplaceNext("keep", "KEEP"); err != nil {
		t.Fatal(err)
	}

	result, err := controller.ReplaceProject("cat", "dog")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Failed) != 0 {
		t.Fatalf("ReplaceProject failures = %#v", result.Failed)
	}
	var paths []string
	var counts, saved []int
	for _, file := range result.Files {
		paths = append(paths, file.Path)
		counts = append(counts, file.Replacements)
		if file.Saved {
			saved = append(saved, 1)
		} else {
			saved = append(saved, 0)
		}
	}
	if !reflect.DeepEqual(paths, []string{"clean.txt", "dirty.txt", "plain.txt"}) || !reflect.DeepEqual(counts, []int{2, 1, 1}) || !reflect.DeepEqual(saved, []int{1, 0, 1}) {
		t.Fatalf("ReplaceProject files = %#v", result.Files)
	}
	if matches, err := controller.FindText("KEEP dog"); err != nil || len(matches) != 1 {
		t.Fatalf("dirty unsaved replacement matches = %#v, %v", matches, err)
	}
	if contents, err := os.ReadFile(filepath.Join(root, "dirty.txt")); err != nil || string(contents) != "keep cat" {
		t.Fatalf("dirty disk after ReplaceProject = %q, %v", contents, err)
	}
	for _, path := range []string{"clean.txt", "plain.txt"} {
		want := "dog"
		if path == "clean.txt" {
			want = "dog dog"
		}
		if contents, err := os.ReadFile(filepath.Join(root, path)); err != nil || string(contents) != want {
			t.Fatalf("%s disk = %q, %v; want %q", path, contents, err, want)
		}
	}
	if err := controller.SaveDocument(context.Background()); err != nil {
		t.Fatal(err)
	}
	if contents, err := os.ReadFile(filepath.Join(root, "dirty.txt")); err != nil || string(contents) != "KEEP dog" {
		t.Fatalf("dirty disk after SaveDocument = %q, %v", contents, err)
	}
}

func TestProjectSearchAndReplaceDoNotTouchGitMetadata(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("system Git is unavailable")
	}
	root := t.TempDir()
	runGit := func(args ...string) string {
		t.Helper()
		command := exec.Command("git", args...)
		command.Dir = root
		output, err := command.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
		return string(output)
	}
	runGit("init", "--quiet")
	runGit("config", "user.name", "bygit test")
	runGit("config", "user.email", "bygit@example.invalid")
	writeSearchFixture(t, root, "note.txt", []byte("cat"))
	writeSearchFixture(t, root, ".git/description", []byte("cat metadata"))
	runGit("add", "note.txt")
	runGit("commit", "--quiet", "-m", "initial")

	controller := openSearchController(t, root)
	results, cancel, err := controller.SearchProject("cat")
	if err != nil {
		t.Fatal(err)
	}
	result := <-results
	defer cancel()
	if len(result.Files) != 1 || result.Files[0].Path != "note.txt" || len(result.Skipped) != 0 {
		t.Fatalf("Project search crossed Git metadata: %#v", result)
	}
	replaced, err := controller.ReplaceProject("cat", "dog")
	if err != nil {
		t.Fatal(err)
	}
	if len(replaced.Files) != 1 || replaced.Files[0].Path != "note.txt" {
		t.Fatalf("Project replacement crossed Git metadata: %#v", replaced)
	}
	if contents, err := os.ReadFile(filepath.Join(root, ".git", "description")); err != nil || string(contents) != "cat metadata" {
		t.Fatalf("Git metadata was modified: %q, %v", contents, err)
	}
	if status := runGit("status", "--short"); status != " M note.txt\n" {
		t.Fatalf("git status after replacement = %q", status)
	}
}

func TestReplaceProjectReportsPerFileFailureAndContinues(t *testing.T) {
	root := t.TempDir()
	good := filepath.Join(root, "a-good.txt")
	bad := filepath.Join(root, "b-bad.txt")
	for _, path := range []string{good, bad} {
		writeSearchFixture(t, root, filepath.Base(path), []byte("cat"))
	}
	if err := os.Chmod(bad, 0o400); err != nil {
		t.Fatal(err)
	}
	controller := openSearchController(t, root)
	result, err := controller.ReplaceProject("cat", "dog")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Failed) == 0 {
		t.Skip("filesystem did not enforce read-only permissions (possibly running as root)")
	}
	if len(result.Files) != 1 || result.Files[0].Path != "a-good.txt" || !result.Files[0].Saved {
		t.Fatalf("successful replacements = %#v", result.Files)
	}
	if len(result.Failed) != 1 || result.Failed[0].Path != "b-bad.txt" || result.Failed[0].Err == nil {
		t.Fatalf("failed replacements = %#v", result.Failed)
	}
	if contents, err := os.ReadFile(good); err != nil || string(contents) != "dog" {
		t.Fatalf("successful disk contents = %q, %v", contents, err)
	}
	if contents, err := os.ReadFile(bad); err != nil || string(contents) != "cat" {
		t.Fatalf("failed disk contents = %q, %v", contents, err)
	}
}

func TestOpenDocumentRejectsOversizedFileWithActionableProtectionError(t *testing.T) {
	root := t.TempDir()
	contents := bytes.Repeat([]byte("a"), 8*1024*1024+1)
	writeSearchFixture(t, root, "large.txt", contents)
	controller := openSearchController(t, root)
	err := controller.OpenDocument(context.Background(), "large.txt")
	var protection *app.TextTooLargeError
	if !errors.As(err, &protection) {
		t.Fatalf("OpenDocument() error = %v, want TextTooLargeError", err)
	}
	if protection.Path != "large.txt" || protection.Size != int64(len(contents)) || protection.Limit != 8*1024*1024 {
		t.Fatalf("protection error = %#v", protection)
	}
}
