package application_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"bygit/internal/application"
)

func TestOpenTextDoesNotDiscardAnAlreadyOpenUnsavedDocument(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("before"), 0o600); err != nil {
		t.Fatal(err)
	}
	controller := application.NewController()
	if err := controller.OpenProject(root); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.OpenText("note.txt"); err != nil {
		t.Fatal(err)
	}
	edited, replaced, err := controller.ReplaceNext("note.txt", "before", "after")
	if err != nil || !replaced {
		t.Fatalf("ReplaceNext() replaced = %v, err = %v", replaced, err)
	}
	reopened, err := controller.OpenText("note.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(reopened, edited) {
		t.Fatalf("OpenText() = %#v; want existing dirty document %#v", reopened, edited)
	}
}

func TestUpdateTextFeedsEditorEditsThroughControllerAndSave(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	if err := os.WriteFile(path, []byte("before"), 0o600); err != nil {
		t.Fatal(err)
	}
	controller := application.NewController()
	if err := controller.OpenProject(root); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.OpenText("note.txt"); err != nil {
		t.Fatal(err)
	}
	updated, err := controller.UpdateText("note.txt", "猫🙂\nafter")
	if err != nil {
		t.Fatal(err)
	}
	if !updated.Dirty || updated.Text != "猫🙂\nafter" {
		t.Fatalf("UpdateText() = %#v", updated)
	}
	matches, err := controller.FindText("note.txt", "🙂")
	if err != nil || len(matches) != 1 || matches[0].Line != 1 || matches[0].Column != 2 {
		t.Fatalf("FindText() after UpdateText = %#v, %v", matches, err)
	}
	if contents, err := os.ReadFile(path); err != nil || string(contents) != "before" {
		t.Fatalf("disk before SaveText = %q, %v", contents, err)
	}
	if _, err := controller.SaveText("note.txt"); err != nil {
		t.Fatal(err)
	}
	if contents, err := os.ReadFile(path); err != nil || string(contents) != "猫🙂\nafter" {
		t.Fatalf("disk after SaveText = %q, %v", contents, err)
	}
}

func TestReplaceNextAdvancesThroughUnsavedTextAndSaveWritesDisk(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.txt")
	original := "one 🐈 one 🐈"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	controller := application.NewController()
	if err := controller.OpenProject(root); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.OpenText("note.txt"); err != nil {
		t.Fatal(err)
	}

	first, replaced, err := controller.ReplaceNext("note.txt", "🐈", "🐶")
	if err != nil || !replaced {
		t.Fatalf("first ReplaceNext() replaced = %v, err = %v", replaced, err)
	}
	if first.Text != "one 🐶 one 🐈" || !first.Dirty {
		t.Fatalf("first ReplaceNext() document = %#v", first)
	}
	second, replaced, err := controller.ReplaceNext("note.txt", "🐈", "🐶")
	if err != nil || !replaced {
		t.Fatalf("second ReplaceNext() replaced = %v, err = %v", replaced, err)
	}
	if second.Text != "one 🐶 one 🐶" {
		t.Fatalf("second ReplaceNext() text = %q", second.Text)
	}
	third, replaced, err := controller.ReplaceNext("note.txt", "🐈", "🐶")
	if err != nil || replaced || third.Text != second.Text {
		t.Fatalf("third ReplaceNext() = %#v, %v, %v", third, replaced, err)
	}
	if contents, err := os.ReadFile(path); err != nil || string(contents) != original {
		t.Fatalf("disk before SaveText() = %q, %v; want original text", contents, err)
	}

	saved, err := controller.SaveText("note.txt")
	if err != nil {
		t.Fatal(err)
	}
	if saved.Dirty {
		t.Fatal("SaveText() left the document dirty")
	}
	if contents, err := os.ReadFile(path); err != nil || string(contents) != "one 🐶 one 🐶" {
		t.Fatalf("disk after SaveText() = %q, %v", contents, err)
	}
}

func TestReplaceAllInFileUsesLiteralUnicodeAndLeavesNoMatchUnchanged(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("猫 café 猫\n猫"), 0o600); err != nil {
		t.Fatal(err)
	}
	controller := application.NewController()
	if err := controller.OpenProject(root); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.OpenText("note.txt"); err != nil {
		t.Fatal(err)
	}

	document, count, err := controller.ReplaceAll("note.txt", "猫", "猫科🙂")
	if err != nil {
		t.Fatal(err)
	}
	if count != 3 || document.Text != "猫科🙂 café 猫科🙂\n猫科🙂" || !document.Dirty {
		t.Fatalf("ReplaceAll() = %#v, count %d, err %v", document, count, err)
	}
	unchanged, count, err := controller.ReplaceAll("note.txt", "not present", "x")
	if err != nil || count != 0 || !reflect.DeepEqual(unchanged, document) {
		t.Fatalf("no-match ReplaceAll() = %#v, count %d, err %v", unchanged, count, err)
	}
}

func TestReplaceProjectSavesCleanFilesButKeepsDirtyOpenEditsUnsaved(t *testing.T) {
	root := t.TempDir()
	for path, contents := range map[string]string{
		"clean.txt": "cat cat",
		"dirty.txt": "keep cat",
		"plain.txt": "cat",
	} {
		if err := os.WriteFile(filepath.Join(root, path), []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	controller := application.NewController()
	if err := controller.OpenProject(root); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"clean.txt", "dirty.txt"} {
		if _, err := controller.OpenText(path); err != nil {
			t.Fatal(err)
		}
	}
	if _, replaced, err := controller.ReplaceNext("dirty.txt", "keep", "KEEP"); err != nil || !replaced {
		t.Fatalf("make unsaved edit: replaced %v, err %v", replaced, err)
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
	if !reflect.DeepEqual(paths, []string{"clean.txt", "dirty.txt", "plain.txt"}) ||
		!reflect.DeepEqual(counts, []int{2, 1, 1}) || !reflect.DeepEqual(saved, []int{1, 0, 1}) {
		t.Fatalf("ReplaceProject files = %#v", result.Files)
	}
	if matches, err := controller.FindText("dirty.txt", "KEEP dog"); err != nil || len(matches) != 1 {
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
	if _, err := controller.SaveText("dirty.txt"); err != nil {
		t.Fatal(err)
	}
	if contents, err := os.ReadFile(filepath.Join(root, "dirty.txt")); err != nil || string(contents) != "KEEP dog" {
		t.Fatalf("dirty disk after SaveText = %q, %v", contents, err)
	}
}

func TestReplaceProjectReportsPerFileFailureAndContinues(t *testing.T) {
	root := t.TempDir()
	good := filepath.Join(root, "a-good.txt")
	bad := filepath.Join(root, "b-bad.txt")
	for _, path := range []string{good, bad} {
		if err := os.WriteFile(path, []byte("cat"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(bad, 0o400); err != nil {
		t.Fatal(err)
	}
	controller := application.NewController()
	if err := controller.OpenProject(root); err != nil {
		t.Fatal(err)
	}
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

func TestSearchProjectReturnsGroupedRealFileAndUnsavedMatchesAndSkips(t *testing.T) {
	root := t.TempDir()
	writeFixture := func(path string, contents []byte) {
		t.Helper()
		fullPath := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, contents, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeFixture("clean.txt", []byte("cat\n猫 cat"))
	writeFixture("dirty.txt", []byte("keep cat"))
	writeFixture("sub/nested.txt", []byte("cat"))
	writeFixture("binary.dat", []byte{0xff, 0xfe})
	writeFixture("large.txt", bytes.Repeat([]byte("a"), 8*1024*1024+1))

	controller := application.NewController()
	if err := controller.OpenProject(root); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.OpenText("dirty.txt"); err != nil {
		t.Fatal(err)
	}
	if _, replaced, err := controller.ReplaceNext("dirty.txt", "keep", "KEEP"); err != nil || !replaced {
		t.Fatalf("make unsaved edit: replaced %v, err %v", replaced, err)
	}

	results, cancel, err := controller.SearchProject("cat")
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	var result application.ProjectSearchResult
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
	contents := bytes.Repeat([]byte("猫"), 2*1024*1024)
	if err := os.WriteFile(filepath.Join(root, "large-but-supported.txt"), contents, 0o600); err != nil {
		t.Fatal(err)
	}
	controller := application.NewController()
	if err := controller.OpenProject(root); err != nil {
		t.Fatal(err)
	}
	receive := func(results <-chan application.ProjectSearchResult) application.ProjectSearchResult {
		t.Helper()
		select {
		case result := <-results:
			return result
		case <-time.After(5 * time.Second):
			t.Fatal("background search did not return a terminal result")
			return application.ProjectSearchResult{}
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

func TestOpenTextRejectsOversizedFileWithActionableProtectionError(t *testing.T) {
	root := t.TempDir()
	contents := bytes.Repeat([]byte("a"), 8*1024*1024+1)
	if err := os.WriteFile(filepath.Join(root, "large.txt"), contents, 0o600); err != nil {
		t.Fatal(err)
	}
	controller := application.NewController()
	if err := controller.OpenProject(root); err != nil {
		t.Fatal(err)
	}

	_, err := controller.OpenText("large.txt")
	var protection *application.TextTooLargeError
	if !errors.As(err, &protection) {
		t.Fatalf("OpenText() error = %v, want TextTooLargeError", err)
	}
	if protection.Path != "large.txt" || protection.Size != int64(len(contents)) || protection.Limit != 8*1024*1024 {
		t.Fatalf("protection error = %#v", protection)
	}
}

func TestFindTextSupportsUnicodeAndReportsPositions(t *testing.T) {
	root := t.TempDir()
	text := "zero\n中文🙂 café\n中文🙂\n"
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}

	controller := application.NewController()
	if err := controller.OpenProject(root); err != nil {
		t.Fatal(err)
	}
	document, err := controller.OpenText("note.txt")
	if err != nil {
		t.Fatal(err)
	}
	if document.Text != text || document.Dirty {
		t.Fatalf("OpenText() = %#v, want the real file contents and a clean document", document)
	}

	matches, err := controller.FindText("note.txt", "中文🙂")
	if err != nil {
		t.Fatal(err)
	}
	want := []application.Match{
		{Path: "note.txt", Offset: 5, Length: 10, Line: 2, Column: 1},
		{Path: "note.txt", Offset: 22, Length: 10, Line: 3, Column: 1},
	}
	if !reflect.DeepEqual(matches, want) {
		t.Fatalf("FindText() = %#v, want %#v", matches, want)
	}
}
