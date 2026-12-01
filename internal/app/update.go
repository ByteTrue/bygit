package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	defaultUpdateTimeout    = 8 * time.Second
	maxReleaseResponseBytes = 1 << 20
	updateRequestUserAgent  = "bygit-update-check"
	updateRequestAccept     = "application/vnd.github+json"
)

// UpdateConfig controls the explicit, user-triggered update check. An empty
// Feed is a supported state: the command reports that no update source is
// configured and performs no request.
type UpdateConfig struct {
	Feed    string
	Timeout time.Duration
	Fetcher UpdateFetcher
}

// UpdateStatus is the outcome of the most recent explicit update check.
type UpdateStatus string

const (
	UpdateChecking      UpdateStatus = "checking"
	UpdateAvailable     UpdateStatus = "available"
	UpdateUpToDate      UpdateStatus = "up-to-date"
	UpdateFailed        UpdateStatus = "failed"
	UpdateNotConfigured UpdateStatus = "not-configured"
	UpdateCancelled     UpdateStatus = "cancelled"
)

// UpdateCheck is the user-visible result of an update check. It deliberately
// contains no download or installation state: bygit only notifies.
type UpdateCheck struct {
	Status         UpdateStatus
	CurrentVersion string
	LatestVersion  string
	ReleaseURL     string
	PublishedAt    time.Time
	Failure        string
}

// UpdateRelease is the subset of the GitHub releases feed that bygit uses.
type UpdateRelease struct {
	TagName     string    `json:"tag_name"`
	HTMLURL     string    `json:"html_url"`
	PublishedAt time.Time `json:"published_at"`
}

// UpdateFetcher is the seam that tests replace with an httptest server.
type UpdateFetcher interface {
	Latest(ctx context.Context, feed string) (UpdateRelease, error)
}

type httpUpdateFetcher struct {
	client *http.Client
}

func (f httpUpdateFetcher) Latest(ctx context.Context, feed string) (UpdateRelease, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, feed, nil)
	if err != nil {
		return UpdateRelease{}, fmt.Errorf("check for updates: %w", err)
	}
	request.Header.Set("Accept", updateRequestAccept)
	request.Header.Set("User-Agent", updateRequestUserAgent)
	client := f.client
	if client == nil {
		client = http.DefaultClient
	}
	response, err := client.Do(request)
	if err != nil {
		return UpdateRelease{}, fmt.Errorf("check for updates: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return UpdateRelease{}, fmt.Errorf("check for updates: HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxReleaseResponseBytes+1))
	if err != nil {
		return UpdateRelease{}, fmt.Errorf("check for updates: %w", err)
	}
	if len(body) > maxReleaseResponseBytes {
		return UpdateRelease{}, errors.New("check for updates: release response is too large")
	}
	var release UpdateRelease
	if err := json.Unmarshal(body, &release); err != nil {
		return UpdateRelease{}, fmt.Errorf("check for updates: malformed release response: %w", err)
	}
	release.TagName = strings.TrimSpace(release.TagName)
	release.HTMLURL = strings.TrimSpace(release.HTMLURL)
	if release.TagName == "" {
		return UpdateRelease{}, errors.New("check for updates: release response is missing tag_name")
	}
	parsed, err := url.Parse(release.HTMLURL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return UpdateRelease{}, errors.New("check for updates: release response has an invalid html_url")
	}
	return release, nil
}

var (
	ErrUpdateFeedNotConfigured = errors.New("update feed is not configured")
	ErrUpdateCheckInProgress   = errors.New("an update check is already running")
	ErrUpdateCheckCancelled    = errors.New("update check cancelled")
	ErrUpdateTimeout           = errors.New("update check timed out")
	ErrNoReleasePage           = errors.New("release page is unavailable")
)

// CheckForUpdates performs one explicit update check. It never starts on its
// own: callers must reach it through the Check for Updates command.
func (c *Controller) CheckForUpdates(ctx context.Context) error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return errors.New("check for updates: controller is closed")
	}
	if c.updateCancel != nil || (c.state.UpdateCheck != nil && c.state.UpdateCheck.Status == UpdateChecking) {
		c.mu.Unlock()
		return ErrUpdateCheckInProgress
	}
	feed := strings.TrimSpace(c.update.Feed)
	version := c.version
	if feed == "" {
		c.state.UpdateCheck = &UpdateCheck{Status: UpdateNotConfigured, CurrentVersion: version}
		c.signalLocked()
		c.mu.Unlock()
		return ErrUpdateFeedNotConfigured
	}
	fetcher := c.update.Fetcher
	if fetcher == nil {
		fetcher = httpUpdateFetcher{}
	}
	timeout := c.update.Timeout
	if timeout <= 0 {
		timeout = defaultUpdateTimeout
	}
	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	stop := context.AfterFunc(c.ctx, cancel)
	c.updateCancel = cancel
	c.state.UpdateCheck = &UpdateCheck{Status: UpdateChecking, CurrentVersion: version}
	c.signalLocked()
	c.mu.Unlock()

	release, fetchErr := fetcher.Latest(requestCtx, feed)
	requestErr := requestCtx.Err()
	stop()
	cancel()

	c.mu.Lock()
	c.updateCancel = nil
	check := &UpdateCheck{CurrentVersion: version}
	if fetchErr != nil {
		switch {
		case errors.Is(requestErr, context.DeadlineExceeded):
			check.Status = UpdateFailed
			check.Failure = ErrUpdateTimeout.Error()
		case errors.Is(fetchErr, context.Canceled), errors.Is(requestErr, context.Canceled):
			check.Status = UpdateCancelled
		default:
			check.Status = UpdateFailed
			check.Failure = strings.TrimPrefix(fetchErr.Error(), "check for updates: ")
		}
		c.state.UpdateCheck = check
		c.signalLocked()
		c.mu.Unlock()
		if check.Status == UpdateCancelled {
			return ErrUpdateCheckCancelled
		}
		if check.Status == UpdateFailed && check.Failure == ErrUpdateTimeout.Error() {
			return fmt.Errorf("check for updates: %w", ErrUpdateTimeout)
		}
		return fetchErr
	}

	check.LatestVersion = release.TagName
	check.ReleaseURL = release.HTMLURL
	check.PublishedAt = release.PublishedAt
	current, currentOK := parseNumericVersion(version)
	latest, latestOK := parseNumericVersion(release.TagName)
	if !latestOK {
		check.Status = UpdateFailed
		check.Failure = fmt.Sprintf("release version %q is not numeric semver", release.TagName)
		c.state.UpdateCheck = check
		c.signalLocked()
		c.mu.Unlock()
		return fmt.Errorf("check for updates: %s", check.Failure)
	}
	if !currentOK {
		current = numericVersion{}
	}
	if latest.newerThan(current) {
		check.Status = UpdateAvailable
	} else {
		check.Status = UpdateUpToDate
	}
	c.state.UpdateCheck = check
	c.signalLocked()
	c.mu.Unlock()
	return nil
}

// CancelUpdateCheck cancels the in-flight request, if any.
func (c *Controller) CancelUpdateCheck() {
	c.mu.Lock()
	cancel := c.updateCancel
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// DismissUpdateCheck clears the update notification.
func (c *Controller) DismissUpdateCheck() {
	c.mu.Lock()
	c.state.UpdateCheck = nil
	c.signalLocked()
	c.mu.Unlock()
}

// OpenReleasePage opens the checked release page in the system browser. It
// reuses the existing Browser seam and never downloads or installs anything.
func (c *Controller) OpenReleasePage() error {
	c.mu.RLock()
	releaseURL := ""
	if c.state.UpdateCheck != nil {
		releaseURL = c.state.UpdateCheck.ReleaseURL
	}
	browser := c.browser
	c.mu.RUnlock()
	parsed, err := url.Parse(releaseURL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return ErrNoReleasePage
	}
	if browser == nil {
		return errors.New("system browser is unavailable")
	}
	return browser.OpenURL(releaseURL)
}

type numericVersion struct {
	Major int
	Minor int
	Patch int
}

func (v numericVersion) newerThan(other numericVersion) bool {
	if v.Major != other.Major {
		return v.Major > other.Major
	}
	if v.Minor != other.Minor {
		return v.Minor > other.Minor
	}
	return v.Patch > other.Patch
}

// parseNumericVersion parses "0.1.0", "v0.1.0", "0.1.0-dev" and "dev".
// Pre-release and build suffixes are ignored, as are a "v" prefix.
func parseNumericVersion(value string) (numericVersion, bool) {
	value = strings.TrimSpace(value)
	if strings.EqualFold(value, "dev") {
		return numericVersion{}, true
	}
	value = strings.TrimPrefix(strings.TrimPrefix(value, "v"), "V")
	if i := strings.IndexAny(value, "-+"); i >= 0 {
		value = value[:i]
	}
	parts := strings.Split(value, ".")
	if len(parts) != 3 {
		return numericVersion{}, false
	}
	numbers := make([]int, 3)
	for i, part := range parts {
		if part == "" {
			return numericVersion{}, false
		}
		number, err := strconv.Atoi(part)
		if err != nil || number < 0 {
			return numericVersion{}, false
		}
		numbers[i] = number
	}
	return numericVersion{Major: numbers[0], Minor: numbers[1], Patch: numbers[2]}, true
}
