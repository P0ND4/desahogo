// Package settingsfile stores Desahogo's settings as a private JSON file.
package settingsfile

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
)

// DefaultPath is where the settings live for a user's home folder.
func DefaultPath(home string) string {
	return filepath.Join(home, "Library", "Application Support", "Desahogo", "settings.json")
}

// Store implements application.SettingsStore.
type Store struct {
	Path string
}

var _ application.SettingsStore = Store{}

// Load reads the settings. A missing or unreadable-as-JSON file yields the
// defaults; fields absent from the file keep their default values.
func (s Store) Load() (domain.Settings, error) {
	data, err := os.ReadFile(s.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return domain.DefaultSettings(), nil
	}
	if err != nil {
		return domain.DefaultSettings(), err
	}
	settings := domain.DefaultSettings()
	if err := json.Unmarshal(data, &settings); err != nil {
		return domain.DefaultSettings(), nil
	}
	return settings.Normalized(), nil
}

// Save writes the settings atomically: a private temporary file in the same
// folder is renamed over the old one, so a crash never leaves half a file.
func (s Store) Save(settings domain.Settings) error {
	data, err := json.MarshalIndent(settings.Normalized(), "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.Path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".settings-*.json")
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(tmp.Name())
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), s.Path); err != nil {
		return err
	}
	committed = true
	return nil
}
