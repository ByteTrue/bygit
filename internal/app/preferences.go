package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
)

// ErrInvalidPreferences reports a typography value outside the supported range.
var ErrInvalidPreferences = errors.New("invalid preferences")

const (
	DefaultEditorFontSize   = 13
	DefaultEditorLineHeight = 1.5
)

// Preferences are application-global and shared by every Project and window.
type Preferences struct {
	EditorFontSize   int     `json:"editorFontSize"`
	EditorLineHeight float64 `json:"editorLineHeight"`
}

func (p Preferences) validate() error {
	if p.EditorFontSize < 10 || p.EditorFontSize > 32 {
		return fmt.Errorf("%w: editor font size must be between 10 and 32 points", ErrInvalidPreferences)
	}
	if math.IsNaN(p.EditorLineHeight) || math.IsInf(p.EditorLineHeight, 0) || p.EditorLineHeight < 1.2 || p.EditorLineHeight > 2 {
		return fmt.Errorf("%w: editor line height must be between 1.2 and 2.0", ErrInvalidPreferences)
	}
	return nil
}

func defaultPreferences() Preferences {
	return Preferences{EditorFontSize: DefaultEditorFontSize, EditorLineHeight: DefaultEditorLineHeight}
}

func loadPreferences(configDir string) (Preferences, error) {
	data, err := os.ReadFile(filepath.Join(configDir, "preferences.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return defaultPreferences(), nil
	}
	if err != nil {
		return Preferences{}, fmt.Errorf("read preferences: %w", err)
	}
	var preferences Preferences
	if err := json.Unmarshal(data, &preferences); err != nil {
		return Preferences{}, fmt.Errorf("decode preferences: %w", err)
	}
	return preferences, nil
}

func savePreferences(configDir string, preferences Preferences) error {
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		return fmt.Errorf("create preferences directory: %w", err)
	}
	data, err := json.MarshalIndent(preferences, "", "  ")
	if err != nil {
		return fmt.Errorf("encode preferences: %w", err)
	}
	data = append(data, '\n')
	temporary, err := os.CreateTemp(configDir, ".preferences-*.json")
	if err != nil {
		return fmt.Errorf("create temporary preferences: %w", err)
	}
	temporaryName := temporary.Name()
	defer os.Remove(temporaryName)
	if err := temporary.Chmod(0o600); err != nil {
		temporary.Close()
		return fmt.Errorf("secure temporary preferences: %w", err)
	}
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return fmt.Errorf("write temporary preferences: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return fmt.Errorf("sync temporary preferences: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close temporary preferences: %w", err)
	}
	if err := os.Rename(temporaryName, filepath.Join(configDir, "preferences.json")); err != nil {
		return fmt.Errorf("replace preferences: %w", err)
	}
	return nil
}
