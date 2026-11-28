package settingsfile

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
)

func newStore(t *testing.T) Store {
	return Store{Path: filepath.Join(t.TempDir(), "Application Support", "Desahogo", "settings.json")}
}

func TestLoadMissingFileReturnsDefaults(t *testing.T) {
	got, err := newStore(t).Load()
	if err != nil || got != domain.DefaultSettings() {
		t.Fatalf("Load() = %+v, %v; want defaults", got, err)
	}
}

func TestLoadCorruptFileReturnsDefaults(t *testing.T) {
	s := newStore(t)
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{"{not json", "", "[1,2]", `"text"`} {
		if err := os.WriteFile(s.Path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := s.Load()
		if err != nil || got != domain.DefaultSettings() {
			t.Fatalf("Load(%q) = %+v, %v; want defaults", body, got, err)
		}
	}
}

func TestLoadKeepsDefaultsForMissingFieldsAndClamps(t *testing.T) {
	s := newStore(t)
	_ = os.MkdirAll(filepath.Dir(s.Path), 0o700)
	if err := os.WriteFile(s.Path, []byte(`{"thresholdGB": 400, "alertsEnabled": false}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	want := domain.Settings{ThresholdGB: 100, AlertsEnabled: false, ShowInMenuBar: true, KeepInMenuBar: false}
	if got != want {
		t.Fatalf("Load() = %+v, want %+v", got, want)
	}
}

func TestSaveRoundTripsWithPrivatePermissions(t *testing.T) {
	s := newStore(t)
	want := domain.Settings{ThresholdGB: 25, AlertsEnabled: false, ShowInMenuBar: false, KeepInMenuBar: true}
	if err := s.Save(want); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load()
	if err != nil || got != want {
		t.Fatalf("Load() after Save = %+v, %v; want %+v", got, err, want)
	}
	info, err := os.Stat(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("file mode = %o, want 600", perm)
	}
	dir, err := os.Stat(filepath.Dir(s.Path))
	if err != nil {
		t.Fatal(err)
	}
	if perm := dir.Mode().Perm(); perm != 0o700 {
		t.Fatalf("dir mode = %o, want 700", perm)
	}
}

func TestSaveReplacesAtomicallyWithoutLeftovers(t *testing.T) {
	s := newStore(t)
	if err := s.Save(domain.DefaultSettings()); err != nil {
		t.Fatal(err)
	}
	// An existing world-readable file is replaced by a private one.
	if err := os.Chmod(s.Path, 0o644); err != nil {
		t.Fatal(err)
	}
	next := domain.Settings{ThresholdGB: 42, AlertsEnabled: true, ShowInMenuBar: true}
	if err := s.Save(next); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Dir(s.Path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "settings.json" {
		t.Fatalf("directory holds %v, want only settings.json", entries)
	}
	info, _ := os.Stat(s.Path)
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("replaced file mode = %o", info.Mode().Perm())
	}
	if got, _ := s.Load(); got != next {
		t.Fatalf("Load() = %+v, want %+v", got, next)
	}
}

func TestSaveFailsWhenTheDirectoryCannotBeCreated(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s := Store{Path: filepath.Join(blocker, "settings.json")}
	if err := s.Save(domain.DefaultSettings()); err == nil {
		t.Fatal("want an error")
	}
}

func TestDefaultPath(t *testing.T) {
	if got := DefaultPath("/Users/ana"); got != "/Users/ana/Library/Application Support/Desahogo/settings.json" {
		t.Fatalf("DefaultPath = %q", got)
	}
}
