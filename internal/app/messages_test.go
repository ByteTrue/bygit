package app

import "testing"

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

func TestTextFallsBackToVisibleKeyAndZeroMessagesUseEnglish(t *testing.T) {
	if got := Text(SimplifiedChinese, MessageKey("KeyMissing")); got != "KeyMissing" {
		t.Fatalf("missing key = %q, want KeyMissing", got)
	}
	var messages Messages
	if got := messages.Text(KeyPreferences); got != "Preferences" {
		t.Fatalf("zero Messages Preferences = %q, want English", got)
	}
	if got := MessagesFor(SimplifiedChinese).Text(KeyPreferences); got != "偏好设置" {
		t.Fatalf("Simplified Chinese Preferences = %q, want 偏好设置", got)
	}
}
