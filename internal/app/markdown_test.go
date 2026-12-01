package app_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui/markdown/parser"
)

type recordingBrowser struct {
	urls []string
}

func (b *recordingBrowser) OpenURL(url string) error {
	b.urls = append(b.urls, url)
	return nil
}

func TestMarkdownLocalLinksOutsideProjectAreBlockedAndReported(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "project")
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o700); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(base, "outside.md")
	if err := os.WriteFile(outside, []byte("# Outside\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "guide.md"), []byte("# Guide\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	browser := &recordingBrowser{}
	controller := app.NewControllerWithStateDir(t.TempDir(), browser)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenMarkdown("docs/guide.md"); err != nil {
		t.Fatal(err)
	}

	for _, destination := range []string{"../../outside.md", outside} {
		if err := controller.OpenMarkdownLink(destination); !errors.Is(err, app.ErrPathEscape) {
			t.Errorf("OpenMarkdownLink(%q) error = %v, want ErrPathEscape", destination, err)
		}
		if controller.MarkdownState().Notice == "" {
			t.Errorf("OpenMarkdownLink(%q) did not produce a notice", destination)
		}
	}
	if state := controller.MarkdownState(); state.Path != "docs/guide.md" {
		t.Fatalf("blocked navigation changed document to %q", state.Path)
	}
	if len(browser.urls) != 0 {
		t.Fatalf("local links reached browser: %v", browser.urls)
	}
}

func TestMarkdownLocalLinkOpensDocumentInsideProject(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "guide.md"), []byte("[next](../OTHER.md#details)\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "OTHER.md"), []byte("# Other\n\n## Details\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir(), nil)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenMarkdown("docs/guide.md"); err != nil {
		t.Fatal(err)
	}
	if err := controller.SetMarkdownMode(app.MarkdownPreview); err != nil {
		t.Fatal(err)
	}

	if err := controller.OpenMarkdownLink("../OTHER.md#details"); err != nil {
		t.Fatalf("OpenMarkdownLink: %v", err)
	}
	state := controller.MarkdownState()
	if state.Path != "OTHER.md" || state.Source != "# Other\n\n## Details\n" || state.Mode != app.MarkdownPreview || state.Anchor != "details" {
		t.Fatalf("state after local navigation = %+v", state)
	}
}

func TestMarkdownDangerousLinksAreBlockedAndReported(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("# Untrusted\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	browser := &recordingBrowser{}
	controller := app.NewControllerWithStateDir(t.TempDir(), browser)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenMarkdown("README.md"); err != nil {
		t.Fatal(err)
	}

	for _, destination := range []string{
		"javascript:alert(1)",
		"data:text/html,<script>alert(1)</script>",
		"file:///etc/passwd",
		"vbscript:msgbox(1)",
	} {
		t.Run(destination, func(t *testing.T) {
			if err := controller.OpenMarkdownLink(destination); !errors.Is(err, app.ErrUnsafeLink) {
				t.Fatalf("OpenMarkdownLink error = %v, want ErrUnsafeLink", err)
			}
			if notice := controller.MarkdownState().Notice; notice == "" {
				t.Fatal("blocked link did not produce a user-visible notice")
			}
		})
	}
	if len(browser.urls) != 0 {
		t.Fatalf("dangerous links reached browser: %v", browser.urls)
	}
}

func TestMarkdownExternalLinksOpenOnlyOnExplicitCommand(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("[web](https://example.com/docs) [mail](mailto:team@example.com)\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	browser := &recordingBrowser{}
	controller := app.NewControllerWithStateDir(t.TempDir(), browser)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenMarkdown("README.md"); err != nil {
		t.Fatal(err)
	}
	if len(browser.urls) != 0 {
		t.Fatalf("rendering opened external URLs: %v", browser.urls)
	}

	if err := controller.OpenMarkdownLink("https://example.com/docs"); err != nil {
		t.Fatalf("OpenMarkdownLink(https): %v", err)
	}
	if err := controller.OpenMarkdownLink("mailto:team@example.com"); err != nil {
		t.Fatalf("OpenMarkdownLink(mailto): %v", err)
	}
	if got := len(browser.urls); got != 2 {
		t.Fatalf("browser opened %d URLs, want 2: %v", got, browser.urls)
	}
}

func TestMarkdownImagesRejectActiveAndFileSchemes(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("# Untrusted\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir(), nil)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenMarkdown("README.md"); err != nil {
		t.Fatal(err)
	}

	for _, destination := range []string{
		"data:image/svg+xml,<svg xmlns='http://www.w3.org/2000/svg'/>",
		"file:///etc/passwd",
		"javascript:alert(1)",
		"vbscript:msgbox(1)",
	} {
		if _, err := controller.LoadMarkdownImage(destination); !errors.Is(err, app.ErrUnsafeLink) {
			t.Errorf("LoadMarkdownImage(%q) error = %v, want ErrUnsafeLink", destination, err)
		}
	}
}

func TestMarkdownSymlinkEscapeIsBlocked(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "project")
	outside := filepath.Join(base, "outside")
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outside, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "secret.png"), []byte("outside"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "assets")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("![secret](assets/secret.png)\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir(), nil)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenMarkdown("README.md"); err != nil {
		t.Fatal(err)
	}

	if _, err := controller.LoadMarkdownImage("assets/secret.png"); !errors.Is(err, app.ErrPathEscape) {
		t.Fatalf("LoadMarkdownImage error = %v, want ErrPathEscape", err)
	}
}

func TestMarkdownNestedRemoteImageIsBlockedAndReported(t *testing.T) {
	root := t.TempDir()
	beacon := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer beacon.Close()
	path := filepath.Join(root, "guide.md")
	if err := os.WriteFile(path, []byte("> - ![remote]("+beacon.URL+"/beacon.png)\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenMarkdown("guide.md"); err != nil {
		t.Fatal(err)
	}
	warnings := controller.MarkdownState().Warnings
	if len(warnings) != 1 || !strings.Contains(warnings[0].Message, "remote content is disabled") {
		t.Fatalf("warnings = %+v, want nested remote image warning", warnings)
	}
	if _, err := controller.LoadMarkdownImage(beacon.URL + "/beacon.png"); !errors.Is(err, app.ErrRemoteContent) {
		t.Fatalf("LoadMarkdownImage error = %v, want ErrRemoteContent", err)
	}
}

func TestMarkdownParentEscapeIsBlockedAndReported(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "project")
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o700); err != nil {
		t.Fatal(err)
	}
	destination := "../../secret.png"
	if err := os.WriteFile(filepath.Join(base, "secret.png"), []byte("outside"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "guide.md"), []byte("![secret]("+destination+")\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir(), nil)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenMarkdown("docs/guide.md"); err != nil {
		t.Fatal(err)
	}

	if contents, err := controller.LoadMarkdownImage(destination); !errors.Is(err, app.ErrPathEscape) {
		t.Fatalf("LoadMarkdownImage = %q, %v; want ErrPathEscape", contents, err)
	}
	state := controller.MarkdownState()
	if len(state.Warnings) != 1 || state.Warnings[0].Destination != destination {
		t.Fatalf("warnings = %+v, want path escape warning", state.Warnings)
	}
}

func TestMarkdownRemoteImageIsBlockedWithoutBeaconRequest(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	root := t.TempDir()
	destination := server.URL + "/beacon.png"
	source := "![tracking pixel](" + destination + ")\n"
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir(), nil)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenMarkdown("README.md"); err != nil {
		t.Fatal(err)
	}

	if _, err := controller.LoadMarkdownImage(destination); !errors.Is(err, app.ErrRemoteContent) {
		t.Fatalf("LoadMarkdownImage error = %v, want ErrRemoteContent", err)
	}
	if got := requests.Load(); got != 0 {
		t.Fatalf("remote beacon received %d requests, want zero", got)
	}
	state := controller.MarkdownState()
	if len(state.Warnings) != 1 || state.Warnings[0].Destination != destination {
		t.Fatalf("warnings = %+v, want blocked remote image", state.Warnings)
	}
}

func TestMarkdownLocalImagesLoadOnlyInsideProject(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "assets"), 0o700); err != nil {
		t.Fatal(err)
	}
	payload := []byte("local image bytes")
	path := filepath.Join(root, "assets", "pixel name.png")
	if err := os.WriteFile(path, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "guide.md"), []byte("![pixel](../assets/pixel%20name.png)\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir())
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenMarkdown("docs/guide.md"); err != nil {
		t.Fatal(err)
	}

	for _, destination := range []string{"../assets/pixel%20name.png", filepath.ToSlash(path)} {
		contents, err := controller.LoadMarkdownImage(destination)
		if err != nil || string(contents) != string(payload) {
			t.Errorf("LoadMarkdownImage(%q) = %q, %v; want local payload", destination, contents, err)
		}
	}
	if warnings := controller.MarkdownState().Warnings; len(warnings) != 0 {
		t.Fatalf("valid local image produced warnings: %+v", warnings)
	}
}

func TestMarkdownEncodedAndAbsoluteEscapesAreBlockedAndReported(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "project")
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o700); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(base, "secret.png")
	if err := os.WriteFile(outside, []byte("outside"), 0o600); err != nil {
		t.Fatal(err)
	}
	encoded := "%2e%2e/%2e%2e/secret.png"
	for _, destination := range []string{encoded, filepath.ToSlash(outside)} {
		t.Run(destination, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(root, "docs", "guide.md"), []byte("![secret]("+destination+")\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			controller := app.NewControllerWithStateDir(t.TempDir())
			if err := controller.OpenProject(context.Background(), root); err != nil {
				t.Fatal(err)
			}
			if err := controller.OpenMarkdown("docs/guide.md"); err != nil {
				t.Fatal(err)
			}
			if _, err := controller.LoadMarkdownImage(destination); !errors.Is(err, app.ErrPathEscape) {
				t.Fatalf("LoadMarkdownImage error = %v, want ErrPathEscape", err)
			}
			warnings := controller.MarkdownState().Warnings
			if len(warnings) != 1 || warnings[0].Destination != destination {
				t.Fatalf("warnings = %+v, want escape warning", warnings)
			}
		})
	}
}

func TestMarkdownRawHTMLRemainsInertNativeContent(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	root := t.TempDir()
	source := "<script>alert('project code')</script>\n\n<form action=\"" + server.URL + "\"><input value=\"do not submit\"></form>\n\n<img src=\"" + server.URL + "/beacon.png\">\n"
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir(), nil)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenMarkdown("README.md"); err != nil {
		t.Fatal(err)
	}

	document := controller.MarkdownState().Document
	rawHTML, images := false, 0
	for i := 0; i < document.Len(); i++ {
		if document.Block(i).Kind == parser.HTMLBlock {
			rawHTML = true
		}
		switch document.Block(i).Kind {
		case parser.Paragraph, parser.Heading, parser.TableCell:
			for _, inline := range document.Inlines(i) {
				if inline.Kind == parser.HTML {
					rawHTML = true
				}
				if inline.Kind == parser.Image {
					images++
				}
			}
		}
	}
	if !rawHTML || images != 0 {
		t.Fatalf("raw HTML = %v, active Markdown images = %d; want inert raw HTML", rawHTML, images)
	}
	if got := requests.Load(); got != 0 {
		t.Fatalf("raw HTML generated %d remote requests", got)
	}
}

func TestMarkdownPreviewParsesCommonMarkAndGFMDocument(t *testing.T) {
	root := t.TempDir()
	source := "# Title\n\n- [x] completed task\n\n| Name | Value |\n| :--- | ---: |\n| answer | 42 |\n\n```go\nfmt.Println(42)\n```\n\n![diagram](assets/diagram.png)\n"
	if err := os.WriteFile(filepath.Join(root, "GUIDE.md"), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	controller := app.NewControllerWithStateDir(t.TempDir(), nil)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if err := controller.OpenMarkdown("GUIDE.md"); err != nil {
		t.Fatal(err)
	}

	document := controller.MarkdownState().Document
	if document == nil {
		t.Fatal("Markdown Preview has no parsed document")
	}
	var heading, task, table, code, image bool
	for i := 0; i < document.Len(); i++ {
		block := document.Block(i)
		switch block.Kind {
		case parser.Heading:
			heading = block.Level == 1
		case parser.Item:
			task = block.Task == parser.Checked
		case parser.Table:
			table = true
		case parser.CodeBlock:
			code = block.Fenced && block.Language() == "go"
		case parser.Paragraph:
			for _, inline := range document.Inlines(i) {
				if inline.Kind == parser.Image && inline.Dest == "assets/diagram.png" {
					image = true
				}
			}
		}
	}
	if !heading || !task || !table || !code || !image {
		t.Fatalf("parsed heading=%v task=%v table=%v code=%v image=%v", heading, task, table, code, image)
	}
}

func TestMarkdownSourceIsEditableAndSharedAcrossViewModes(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "README.md")
	if err := os.WriteFile(path, []byte("# Original\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	controller := app.NewControllerWithStateDir(t.TempDir(), nil)
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatalf("OpenProject: %v", err)
	}
	if err := controller.OpenMarkdown("README.md"); err != nil {
		t.Fatalf("OpenMarkdown: %v", err)
	}

	state := controller.MarkdownState()
	if state.Mode != app.MarkdownSource {
		t.Fatalf("initial mode = %q, want %q", state.Mode, app.MarkdownSource)
	}
	if state.Source != "# Original\n" || !state.Editable {
		t.Fatalf("initial state = %+v, want editable source", state)
	}

	if err := controller.EditMarkdown("# Changed\n\nShared source.\n"); err != nil {
		t.Fatalf("EditMarkdown: %v", err)
	}
	for _, mode := range []app.MarkdownMode{app.MarkdownPreview, app.MarkdownSplit, app.MarkdownSource} {
		if err := controller.SetMarkdownMode(mode); err != nil {
			t.Fatalf("SetMarkdownMode(%q): %v", mode, err)
		}
		state = controller.MarkdownState()
		if state.Mode != mode || state.Source != "# Changed\n\nShared source.\n" || !state.Editable || !state.Dirty {
			t.Errorf("state in %q mode = %+v", mode, state)
		}
	}

	if err := controller.SaveMarkdown(); err != nil {
		t.Fatalf("SaveMarkdown: %v", err)
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "# Changed\n\nShared source.\n" || controller.MarkdownState().Dirty {
		t.Fatalf("saved contents = %q, state = %+v", contents, controller.MarkdownState())
	}
}
