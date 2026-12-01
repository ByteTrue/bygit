package app_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"bygit/internal/app"
)

func newUpdateCheckController(t *testing.T, updates *app.UpdateConfig, version string, browser app.Browser, system app.System) *app.Controller {
	t.Helper()
	controller, err := app.NewControllerWithOptions(app.Options{
		ConfigDir: t.TempDir(),
		Version:   version,
		Updates:   updates,
		Browser:   browser,
		System:    system,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = controller.Close() })
	return controller
}

func TestCheckForUpdatesFindsNewerRelease(t *testing.T) {
	var requests atomic.Int32
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if got := r.Header.Get("Accept"); got != "application/vnd.github+json" {
			t.Errorf("Accept = %q", got)
		}
		if got := r.UserAgent(); got != "bygit-update-check" {
			t.Errorf("User-Agent = %q", got)
		}
		fmt.Fprintf(w, `{"tag_name":"v0.2.0","html_url":%q,"published_at":"2026-04-01T12:00:00Z"}`, server.URL+"/releases/tag/v0.2.0")
	}))
	t.Cleanup(server.Close)

	browser := &recordingBrowser{}
	controller := newUpdateCheckController(t, &app.UpdateConfig{Feed: server.URL, Timeout: 2 * time.Second}, "0.1.0-dev", browser, nil)
	if err := controller.CheckForUpdates(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := requests.Load(); got != 1 {
		t.Fatalf("update feed requests = %d, want 1", got)
	}
	state := controller.Snapshot()
	check := state.UpdateCheck
	if check == nil || check.Status != app.UpdateAvailable {
		t.Fatalf("update check = %+v, want available", check)
	}
	if check.CurrentVersion != "0.1.0-dev" || check.LatestVersion != "v0.2.0" {
		t.Fatalf("versions = current %q latest %q", check.CurrentVersion, check.LatestVersion)
	}
	wantURL := server.URL + "/releases/tag/v0.2.0"
	if check.ReleaseURL != wantURL {
		t.Fatalf("release URL = %q, want %q", check.ReleaseURL, wantURL)
	}
	if check.PublishedAt.IsZero() || check.Failure != "" {
		t.Fatalf("update check = %+v", check)
	}
	if state.AppVersion != "0.1.0-dev" {
		t.Fatalf("app version = %q", state.AppVersion)
	}

	if err := controller.OpenReleasePage(); err != nil {
		t.Fatal(err)
	}
	if len(browser.urls) != 1 || browser.urls[0] != wantURL {
		t.Fatalf("browser URLs = %v, want [%s]", browser.urls, wantURL)
	}
	if got := requests.Load(); got != 1 {
		t.Fatalf("opening the release page made another feed request: %d", got)
	}
}

func TestCheckForUpdatesUpToDate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"tag_name":"1.9.0","html_url":"https://example.test/releases/1.9.0","published_at":"2026-03-01T00:00:00Z"}`)
	}))
	t.Cleanup(server.Close)

	controller := newUpdateCheckController(t, &app.UpdateConfig{Feed: server.URL, Timeout: 2 * time.Second}, "v1.10.0", nil, nil)
	if err := controller.CheckForUpdates(context.Background()); err != nil {
		t.Fatal(err)
	}
	check := controller.Snapshot().UpdateCheck
	if check == nil || check.Status != app.UpdateUpToDate {
		t.Fatalf("update check = %+v, want up-to-date", check)
	}
	if check.LatestVersion != "1.9.0" || check.CurrentVersion != "v1.10.0" {
		t.Fatalf("versions = current %q latest %q", check.CurrentVersion, check.LatestVersion)
	}
}

func TestCheckForUpdatesReportsHTTPFailures(t *testing.T) {
	for _, status := range []int{http.StatusForbidden, http.StatusNotFound, http.StatusTooManyRequests, http.StatusInternalServerError} {
		t.Run(fmt.Sprintf("HTTP %d", status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				fmt.Fprint(w, `{"message":"API rate limit exceeded for this request"}`)
			}))
			t.Cleanup(server.Close)

			controller := newUpdateCheckController(t, &app.UpdateConfig{Feed: server.URL, Timeout: 2 * time.Second}, "0.1.0", nil, nil)
			if err := controller.CheckForUpdates(context.Background()); err == nil {
				t.Fatal("check for updates succeeded, want HTTP error")
			}
			check := controller.Snapshot().UpdateCheck
			if check == nil || check.Status != app.UpdateFailed {
				t.Fatalf("update check = %+v, want failed", check)
			}
			want := fmt.Sprintf("HTTP %d", status)
			if !strings.Contains(check.Failure, want) {
				t.Fatalf("failure = %q, want %q", check.Failure, want)
			}
			if strings.Contains(check.Failure, "rate limit exceeded") {
				t.Fatalf("failure leaked the response body: %q", check.Failure)
			}
		})
	}
}

func TestCheckForUpdatesRejectsMalformedJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"tag_name":`)
	}))
	t.Cleanup(server.Close)

	controller := newUpdateCheckController(t, &app.UpdateConfig{Feed: server.URL, Timeout: 2 * time.Second}, "0.1.0", nil, nil)
	err := controller.CheckForUpdates(context.Background())
	if err == nil {
		t.Fatal("check for updates succeeded, want malformed JSON error")
	}
	check := controller.Snapshot().UpdateCheck
	if check == nil || check.Status != app.UpdateFailed || !strings.Contains(check.Failure, "malformed release response") {
		t.Fatalf("update check = %+v", check)
	}
}

func TestCheckForUpdatesTimesOut(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	t.Cleanup(server.Close)

	controller := newUpdateCheckController(t, &app.UpdateConfig{Feed: server.URL, Timeout: 50 * time.Millisecond}, "0.1.0", nil, nil)
	started := time.Now()
	err := controller.CheckForUpdates(context.Background())
	if !errors.Is(err, app.ErrUpdateTimeout) {
		t.Fatalf("check for updates error = %v, want timeout", err)
	}
	if elapsed := time.Since(started); elapsed > 3*time.Second {
		t.Fatalf("timeout took %v", elapsed)
	}
	check := controller.Snapshot().UpdateCheck
	if check == nil || check.Status != app.UpdateFailed || check.Failure != app.ErrUpdateTimeout.Error() {
		t.Fatalf("update check = %+v", check)
	}
}

func TestCheckForUpdatesCanBeCancelled(t *testing.T) {
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	}))
	t.Cleanup(server.Close)

	controller := newUpdateCheckController(t, &app.UpdateConfig{Feed: server.URL, Timeout: 5 * time.Second}, "0.1.0", nil, nil)
	done := make(chan error, 1)
	go func() { done <- controller.CheckForUpdates(context.Background()) }()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("update check did not reach the feed")
	}
	controller.CancelUpdateCheck()
	select {
	case err := <-done:
		if !errors.Is(err, app.ErrUpdateCheckCancelled) {
			t.Fatalf("check for updates error = %v, want cancelled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("cancelled update check did not return")
	}
	check := controller.Snapshot().UpdateCheck
	if check == nil || check.Status != app.UpdateCancelled {
		t.Fatalf("update check = %+v, want cancelled", check)
	}
}

type countingUpdateFetcher struct {
	calls atomic.Int32
}

func (f *countingUpdateFetcher) Latest(context.Context, string) (app.UpdateRelease, error) {
	f.calls.Add(1)
	return app.UpdateRelease{}, errors.New("unexpected update request")
}

func TestCheckForUpdatesWithEmptyFeedDoesNotRequest(t *testing.T) {
	fetcher := &countingUpdateFetcher{}
	controller := newUpdateCheckController(t, &app.UpdateConfig{Feed: "  ", Timeout: time.Second, Fetcher: fetcher}, "0.1.0-dev", nil, &fakeSystem{locale: "zh-Hans-CN"})
	err := controller.CheckForUpdates(context.Background())
	if !errors.Is(err, app.ErrUpdateFeedNotConfigured) {
		t.Fatalf("check for updates error = %v, want not configured", err)
	}
	if got := fetcher.calls.Load(); got != 0 {
		t.Fatalf("empty feed made %d fetch calls", got)
	}
	state := controller.Snapshot()
	if state.UpdateCheck == nil || state.UpdateCheck.Status != app.UpdateNotConfigured {
		t.Fatalf("update check = %+v, want not-configured", state.UpdateCheck)
	}
	if state.Messages.Text(app.KeyUpdateFeedNotConfigured) != "未配置更新源" {
		t.Fatalf("Chinese unconfigured text = %q", state.Messages.Text(app.KeyUpdateFeedNotConfigured))
	}
	if state.UpdateCheck.CurrentVersion != "0.1.0-dev" {
		t.Fatalf("current version = %q", state.UpdateCheck.CurrentVersion)
	}
}

func TestUpdateCheckNeverRunsOnStartupOrProjectOpen(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		fmt.Fprint(w, `{"tag_name":"v0.1.0","html_url":"https://example.test/releases/v0.1.0","published_at":"2026-01-01T00:00:00Z"}`)
	}))
	t.Cleanup(server.Close)

	controller := newUpdateCheckController(t, &app.UpdateConfig{Feed: server.URL, Timeout: 2 * time.Second}, "0.1.0", nil, nil)
	if got := requests.Load(); got != 0 {
		t.Fatalf("startup made %d update feed requests", got)
	}
	root := t.TempDir()
	if err := controller.OpenProject(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	controller.Snapshot()
	time.Sleep(50 * time.Millisecond)
	if got := requests.Load(); got != 0 {
		t.Fatalf("opening a project made %d update feed requests", got)
	}
	effect, err := controller.ExecuteCommand(app.CommandCheckUpdates)
	if err != nil || effect != app.CheckForUpdates {
		t.Fatalf("Check for Updates command = %q, %v", effect, err)
	}
	if got := requests.Load(); got != 0 {
		t.Fatalf("executing the command made %d update feed requests before the explicit check", got)
	}
	if err := controller.CheckForUpdates(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := requests.Load(); got != 1 {
		t.Fatalf("explicit check made %d update feed requests, want 1", got)
	}
}

func TestCheckForUpdatesCommandIsLocalizedInThePalette(t *testing.T) {
	controller := newUpdateCheckController(t, &app.UpdateConfig{Feed: "", Timeout: time.Second}, "0.1.0", nil, &fakeSystem{locale: "zh-Hans-CN"})
	commands := controller.Commands("检查更新")
	if len(commands) != 1 || commands[0].ID != app.CommandCheckUpdates || commands[0].Title != "检查更新…" {
		t.Fatalf("matching commands = %+v", commands)
	}
	effect, err := controller.ExecuteCommand(app.CommandCheckUpdates)
	if err != nil || effect != app.CheckForUpdates {
		t.Fatalf("Check for Updates command = %q, %v", effect, err)
	}
}

func TestParseNumericVersions(t *testing.T) {
	for _, test := range []struct {
		current string
		latest  string
		newer   bool
	}{
		{current: "0.1.0-dev", latest: "v0.2.0", newer: true},
		{current: "v1.9.0", latest: "1.10.0", newer: true},
		{current: "dev", latest: "0.1.0", newer: true},
		{current: "0.1.0", latest: "v0.1.0", newer: false},
		{current: "1.2.3", latest: "1.2.3-rc.1", newer: false},
		{current: "1.2.3", latest: "1.2.2", newer: false},
	} {
		t.Run(test.current+" -> "+test.latest, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprintf(w, `{"tag_name":%q,"html_url":"https://example.test/release","published_at":"2026-01-01T00:00:00Z"}`, test.latest)
			}))
			t.Cleanup(server.Close)
			controller := newUpdateCheckController(t, &app.UpdateConfig{Feed: server.URL, Timeout: 2 * time.Second}, test.current, nil, nil)
			if err := controller.CheckForUpdates(context.Background()); err != nil {
				t.Fatal(err)
			}
			check := controller.Snapshot().UpdateCheck
			want := app.UpdateUpToDate
			if test.newer {
				want = app.UpdateAvailable
			}
			if check == nil || check.Status != want {
				t.Fatalf("status = %+v, want %s", check, want)
			}
		})
	}
}
