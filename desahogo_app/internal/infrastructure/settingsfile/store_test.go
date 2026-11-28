package settingsfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/autoclean"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/settings"
)

func newStore(t *testing.T) Store {
	return Store{Path: filepath.Join(t.TempDir(), "Application Support", "Desahogo", "settings.json")}
}

func TestLoadMissingFileReturnsDefaults(t *testing.T) {
	got, err := newStore(t).Load()
	if err != nil || !got.Equal(settings.DefaultSettings()) {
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
		if err != nil || !got.Equal(settings.DefaultSettings()) {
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
	want := settings.Settings{ThresholdGB: 100, AlertsEnabled: false, ShowInMenuBar: true, KeepInMenuBar: true,
		AutoClean: autoclean.DefaultAutoCleanSettings()}
	if !got.Equal(want) {
		t.Fatalf("Load() = %+v, want %+v", got, want)
	}
}

func TestSaveRoundTripsWithPrivatePermissions(t *testing.T) {
	s := newStore(t)
	want := settings.Settings{ThresholdGB: 25, AlertsEnabled: false, ShowInMenuBar: false, KeepInMenuBar: true,
		AutoClean: autoclean.DefaultAutoCleanSettings()}
	if err := s.Save(want); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load()
	if err != nil || !got.Equal(want) {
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
	if err := s.Save(settings.DefaultSettings()); err != nil {
		t.Fatal(err)
	}
	// An existing world-readable file is replaced by a private one.
	if err := os.Chmod(s.Path, 0o644); err != nil {
		t.Fatal(err)
	}
	next := settings.Settings{ThresholdGB: 42, AlertsEnabled: true, ShowInMenuBar: true,
		AutoClean: autoclean.DefaultAutoCleanSettings()}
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
	if got, _ := s.Load(); !got.Equal(next) {
		t.Fatalf("Load() = %+v, want %+v", got, next)
	}
}

func TestSaveFailsWhenTheDirectoryCannotBeCreated(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s := Store{Path: filepath.Join(blocker, "settings.json")}
	if err := s.Save(settings.DefaultSettings()); err == nil {
		t.Fatal("want an error")
	}
}

func TestDefaultPath(t *testing.T) {
	if got := DefaultPath("/Users/ana"); got != "/Users/ana/Library/Application Support/Desahogo/settings.json" {
		t.Fatalf("DefaultPath = %q", got)
	}
}

func TestAutoCleanSourcesDropPermanentAndUnknownIDsOnLoadAndSave(t *testing.T) {
	s := newStore(t)
	_ = os.MkdirAll(filepath.Dir(s.Path), 0o700)
	raw := `{"autoClean": {"enabled": true, "frequency": "hourly", "hour": 30,
		"sources": ["docker_prune", "user_logs", "brew_cleanup", "time_machine_snapshots", "nope", "old_downloads", "user_logs"]}}`
	if err := os.WriteFile(s.Path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	ac := got.AutoClean
	if !ac.Enabled || ac.Frequency != autoclean.AutoCleanWeekly || ac.Hour != 23 || len(ac.Sources) != 1 || ac.Sources[0] != "user_logs" {
		t.Fatalf("loaded auto clean = %+v", ac)
	}

	bad := settings.DefaultSettings()
	bad.AutoClean.Sources = []string{"ollama_models", "conda_clean", "simulators_unavailable", "npm_cache"}
	if err := s.Save(bad); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"ollama_models", "conda_clean", "simulators_unavailable"} {
		if strings.Contains(string(data), id) {
			t.Fatalf("saved file holds permanent source %s:\n%s", id, data)
		}
	}
	if !strings.Contains(string(data), "npm_cache") {
		t.Fatalf("saved file lost npm_cache:\n%s", data)
	}
}

func TestLoadWithoutAutoCleanKeepsItsDefaults(t *testing.T) {
	s := newStore(t)
	_ = os.MkdirAll(filepath.Dir(s.Path), 0o700)
	if err := os.WriteFile(s.Path, []byte(`{"thresholdGB": 12}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got, _ := s.Load()
	if !got.Equal(settings.Settings{ThresholdGB: 12, AlertsEnabled: true, ShowInMenuBar: true, KeepInMenuBar: true,
		AutoClean: autoclean.DefaultAutoCleanSettings()}) {
		t.Fatalf("Load() = %+v", got)
	}
}

func writeRaw(t *testing.T, s Store, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.Path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadMigratesOldFilesToKeepRunningInTheMenuBar(t *testing.T) {
	// Files written before version 2 always held keepInMenuBar (false was the
	// old default), so that false is not a choice and becomes on.
	s := newStore(t)
	writeRaw(t, s, `{"thresholdGB": 20, "alertsEnabled": true, "showInMenuBar": false, "keepInMenuBar": false}`)
	got, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !got.KeepInMenuBar || got.OpenAtLogin || got.ThresholdGB != 20 || got.ShowInMenuBar {
		t.Fatalf("migrated settings = %+v", got)
	}
}

func TestLoadKeepsAnExplicitOffFromVersion2(t *testing.T) {
	s := newStore(t)
	writeRaw(t, s, `{"version": 2, "keepInMenuBar": false, "openAtLogin": true}`)
	got, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.KeepInMenuBar || !got.OpenAtLogin {
		t.Fatalf("Load() = %+v, want keep off and open at login on", got)
	}
}

func TestSaveWritesTheVersionSoAnOffChoiceSurvives(t *testing.T) {
	s := newStore(t)
	off := settings.DefaultSettings()
	off.KeepInMenuBar = false
	if err := s.Save(off); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"version": 2`) || !strings.Contains(string(data), `"openAtLogin": false`) {
		t.Fatalf("saved file lacks version or openAtLogin:\n%s", data)
	}
	got, err := s.Load()
	if err != nil || !got.Equal(off) {
		t.Fatalf("Load() = %+v, %v; want %+v", got, err, off)
	}
}
