// Package autocleanlog keeps the automatic cleanup state and run log as a
// private JSON file in the app folder.
package autocleanlog

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	autocleanapp "github.com/P0ND4/desahogo/desahogo_app/internal/application/autoclean"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/autoclean"
)

// DefaultPath is where the run log lives for a user's home folder.
func DefaultPath(home string) string {
	return filepath.Join(home, "Library", "Application Support", "Desahogo", "autoclean.json")
}

// Store implements application.AutoCleanStore.
type Store struct {
	Path string
}

var _ autocleanapp.AutoCleanStore = Store{}

// Load reads the log. A missing or corrupt file is an empty log.
func (s Store) Load() (autoclean.AutoCleanLog, error) {
	data, err := os.ReadFile(s.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return autoclean.AutoCleanLog{Runs: []autoclean.AutoCleanRun{}}, nil
	}
	if err != nil {
		return autoclean.AutoCleanLog{}, err
	}
	var l autoclean.AutoCleanLog
	if json.Unmarshal(data, &l) != nil {
		return autoclean.AutoCleanLog{Runs: []autoclean.AutoCleanRun{}}, nil
	}
	if l.Runs == nil {
		l.Runs = []autoclean.AutoCleanRun{}
	}
	return l, nil
}

// Save writes the log atomically, keeping only the newest runs: a private
// temporary file in the same folder is renamed over the old one.
func (s Store) Save(l autoclean.AutoCleanLog) error {
	if len(l.Runs) > autoclean.AutoCleanKeepRuns {
		l.Runs = l.Runs[len(l.Runs)-autoclean.AutoCleanKeepRuns:]
	}
	if l.Runs == nil {
		l.Runs = []autoclean.AutoCleanRun{}
	}
	data, err := json.Marshal(l)
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.Path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".autoclean-*.tmp")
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
