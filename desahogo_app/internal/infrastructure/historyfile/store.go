// Package historyfile keeps Desahogo's scan snapshots and free space samples
// as private JSON files in one folder that belongs to the app.
package historyfile

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/scan"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/history"
)

const (
	snapshotPrefix = "snapshot-"
	snapshotSuffix = ".json"
	samplesFile    = "free-space.json"
)

// snapshotFile matches the only file names this store ever creates or deletes.
var snapshotFile = regexp.MustCompile(`^snapshot-[0-9]{8}T[0-9]{9}Z\.json$`)

// ErrInvalidSnapshotID is returned for an ID that is not one SnapshotID makes.
var ErrInvalidSnapshotID = errors.New("invalid snapshot id")

// DefaultDir is where the history lives for a user's home folder.
func DefaultDir(home string) string {
	return filepath.Join(home, "Library", "Application Support", "Desahogo", "history")
}

// Store implements application.HistoryStore.
type Store struct {
	Dir string
}

var _ scan.HistoryStore = Store{}

func (s Store) snapshotPath(id string) (string, error) {
	if !history.ValidSnapshotID(id) {
		return "", fmt.Errorf("%w: %q", ErrInvalidSnapshotID, id)
	}
	return filepath.Join(s.Dir, snapshotPrefix+id+snapshotSuffix), nil
}

// SaveSnapshot writes one snapshot file atomically.
func (s Store) SaveSnapshot(snap history.Snapshot) error {
	p, err := s.snapshotPath(snap.ID)
	if err != nil {
		return err
	}
	data, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	return writeAtomic(p, data)
}

// snapshotNames lists the snapshot files, oldest first. Anything else in the
// folder, including folders and links with a matching name, is ignored.
func (s Store) snapshotNames() ([]string, error) {
	entries, err := os.ReadDir(s.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.Type().IsRegular() && snapshotFile.MatchString(e.Name()) {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

// ListSnapshots returns the headers of every readable snapshot, oldest first.
// Unreadable or corrupt files are skipped.
func (s Store) ListSnapshots() ([]history.SnapshotSummary, error) {
	names, err := s.snapshotNames()
	if err != nil {
		return nil, err
	}
	out := make([]history.SnapshotSummary, 0, len(names))
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(s.Dir, name))
		if err != nil {
			continue
		}
		var sum history.SnapshotSummary
		if json.Unmarshal(data, &sum) != nil || sum.ID != idOf(name) {
			continue
		}
		out = append(out, sum)
	}
	return out, nil
}

func idOf(name string) string {
	return strings.TrimSuffix(strings.TrimPrefix(name, snapshotPrefix), snapshotSuffix)
}

// LoadSnapshot reads one full snapshot.
func (s Store) LoadSnapshot(id string) (history.Snapshot, error) {
	p, err := s.snapshotPath(id)
	if err != nil {
		return history.Snapshot{}, err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return history.Snapshot{}, err
	}
	var snap history.Snapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return history.Snapshot{}, err
	}
	if snap.ID != id {
		return history.Snapshot{}, fmt.Errorf("%w: file holds %q", ErrInvalidSnapshotID, snap.ID)
	}
	return snap, nil
}

// PruneSnapshots deletes the oldest snapshot files beyond keep.
func (s Store) PruneSnapshots(keep int) error {
	names, err := s.snapshotNames()
	if err != nil {
		return err
	}
	if keep < 0 {
		keep = 0
	}
	var errs []error
	for _, name := range names[:max(0, len(names)-keep)] {
		if err := os.Remove(filepath.Join(s.Dir, name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// LoadSamples reads the free space samples. A missing or corrupt file is empty.
func (s Store) LoadSamples() ([]history.FreeSample, error) {
	data, err := os.ReadFile(filepath.Join(s.Dir, samplesFile))
	if errors.Is(err, fs.ErrNotExist) {
		return []history.FreeSample{}, nil
	}
	if err != nil {
		return []history.FreeSample{}, err
	}
	var samples []history.FreeSample
	if json.Unmarshal(data, &samples) != nil {
		return []history.FreeSample{}, nil
	}
	return samples, nil
}

// SaveSamples replaces the free space samples atomically.
func (s Store) SaveSamples(samples []history.FreeSample) error {
	if samples == nil {
		samples = []history.FreeSample{}
	}
	data, err := json.Marshal(samples)
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(s.Dir, samplesFile), data)
}

// writeAtomic writes a private temporary file in the history folder and
// renames it over p, so a crash never leaves half a file.
func writeAtomic(p string, data []byte) error {
	dir := filepath.Dir(p)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".history-*.tmp")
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
	if err := os.Rename(tmp.Name(), p); err != nil {
		return err
	}
	committed = true
	return nil
}
