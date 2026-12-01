package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
)

func TestMessageCatalogueHasMatchingNonEmptyKeys(t *testing.T) {
	if len(englishMessages) != len(simplifiedChineseMessages) {
		t.Fatalf("catalogue sizes differ: English %d, Simplified Chinese %d", len(englishMessages), len(simplifiedChineseMessages))
	}
	for key, value := range englishMessages {
		if value == "" {
			t.Errorf("English value for %q is empty", key)
		}
		if chinese, ok := simplifiedChineseMessages[key]; !ok {
			t.Errorf("Simplified Chinese catalogue is missing %q", key)
		} else if chinese == "" {
			t.Errorf("Simplified Chinese value for %q is empty", key)
		}
	}
	for key := range simplifiedChineseMessages {
		if _, ok := englishMessages[key]; !ok {
			t.Errorf("English catalogue is missing %q", key)
		}
	}
}

func TestMessageCatalogueHasNoUnusedKeys(t *testing.T) {
	root := filepath.Join("..", "..")
	var source strings.Builder
	for _, directory := range []string{"internal/app", "internal/desktop"} {
		entries, err := os.ReadDir(filepath.Join(root, directory))
		if err != nil {
			t.Fatalf("read %s: %v", directory, err)
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || name == "messages.go" {
				continue
			}
			data, err := os.ReadFile(filepath.Join(root, directory, name))
			if err != nil {
				t.Fatalf("read %s/%s: %v", directory, name, err)
			}
			source.Write(data)
		}
	}
	for key := range englishMessages {
		if !strings.Contains(source.String(), string(key)) {
			t.Errorf("message key %s is not referenced by production code", key)
		}
	}
}

func TestRepresentativeSimplifiedChineseUISurfacesAreCJK(t *testing.T) {
	zh := MessagesFor(SimplifiedChinese)
	en := MessagesFor(English)
	for _, surface := range []struct {
		name string
		key  MessageKey
	}{
		{"notification", KeyFetchedAllRemotes},
		{"confirmation impact", KeyDeleteLocalTagImpact},
		{"menu label", KeyFile},
		{"command palette name", KeyCheckForUpdates},
	} {
		got := zh.Text(surface.key)
		if got == "" {
			t.Errorf("%s %s is empty", surface.name, surface.key)
			continue
		}
		if got == string(surface.key) {
			t.Errorf("%s %s fell back to its key", surface.name, surface.key)
		}
		if got == en.Text(surface.key) {
			t.Errorf("%s %s is not translated: %q", surface.name, surface.key, got)
		}
		if !containsHan(got) {
			t.Errorf("%s %s = %q, want Chinese text", surface.name, surface.key, got)
		}
	}
}

func containsHan(text string) bool {
	for _, r := range text {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

func TestTextFallsBackToVisibleKeyAndZeroMessagesUseEnglish(t *testing.T) {
	if got := Text(SimplifiedChinese, MessageKey("KeyDefinitelyMissing")); got != "KeyDefinitelyMissing" {
		t.Fatalf("missing key = %q, want KeyDefinitelyMissing", got)
	}
	var messages Messages
	if got := messages.Text(KeyPreferences); got != "Preferences" {
		t.Fatalf("zero Messages Preferences = %q, want English", got)
	}
	if got := MessagesFor(SimplifiedChinese).Text(KeyPreferences); got != "偏好设置" {
		t.Fatalf("Simplified Chinese Preferences = %q, want 偏好设置", got)
	}
}
