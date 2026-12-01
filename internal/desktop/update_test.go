package desktop

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"bygit/internal/app"
	"github.com/egoist/mygo/ui"
)

type desktopRecordingBrowser struct {
	urls []string
}

func (b *desktopRecordingBrowser) OpenURL(url string) error {
	b.urls = append(b.urls, url)
	return nil
}

func TestCheckForUpdatesCommandShowsUnconfiguredBanner(t *testing.T) {
	controller, err := app.NewControllerWithOptions(app.Options{
		ConfigDir: t.TempDir(),
		System:    desktopTestSystem{locale: "zh-Hans-CN"},
		Updates:   &app.UpdateConfig{Feed: "", Timeout: time.Second},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = controller.Close() })
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1000, 700)
	tt.Frame()

	shell.ExecuteCommand(app.CommandShowAll)
	tt.Frame()
	if !tt.HasText("检查更新…") {
		t.Fatalf("command palette lacks Check for Updates: %v", tt.Texts())
	}
	tt.Click("检查更新…")
	tt.Frame()
	if !tt.HasText("未配置更新源") {
		t.Fatalf("unconfigured update banner missing: %v", tt.Texts())
	}
}

func TestCheckForUpdatesBannerOpensReleasePage(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"tag_name":"v0.2.0","html_url":%q,"published_at":"2026-04-01T12:00:00Z"}`, server.URL+"/releases/tag/v0.2.0")
	}))
	t.Cleanup(server.Close)
	browser := &desktopRecordingBrowser{}
	controller, err := app.NewControllerWithOptions(app.Options{
		ConfigDir: t.TempDir(),
		System:    desktopTestSystem{locale: "en-US"},
		Browser:   browser,
		Version:   "0.1.0",
		Updates:   &app.UpdateConfig{Feed: server.URL, Timeout: 2 * time.Second},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = controller.Close() })
	shell := newShell(controller)
	shell.run = func(fn func()) { fn() }
	shell.update = func(fn func()) { fn() }
	tt := ui.NewTester(shell.view, 1000, 700)
	shell.ExecuteCommand(app.CommandCheckUpdates)
	tt.Frame()

	want := "ByGit v0.2.0 is available (current 0.1.0)."
	releaseURL := server.URL + "/releases/tag/v0.2.0"
	if !tt.HasText(want) || !tt.HasText(releaseURL) {
		t.Fatalf("newer release banner missing: %v", tt.Texts())
	}
	tt.Click("Open Release Page")
	if len(browser.urls) != 1 || browser.urls[0] != releaseURL {
		t.Fatalf("browser URLs = %v, want [%s]", browser.urls, releaseURL)
	}
	tt.Click("Close")
	tt.Frame()
	if tt.HasText(want) {
		t.Fatalf("dismissed update banner is still visible: %v", tt.Texts())
	}
}
