package autocleanlog

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/autoclean"
)

func newStore(t *testing.T) Store {
	return Store{Path: filepath.Join(t.TempDir(), "Application Support", "Desahogo", "autoclean.json")}
}

func TestLoadMissingOrCorruptFileIsEmpty(t *testing.T) {
	s := newStore(t)
	l, err := s.Load()
	if err != nil || l.LastRunMs != 0 || len(l.Runs) != 0 {
		t.Fatalf("Load() = %+v, %v", l, err)
	}
	_ = os.MkdirAll(filepath.Dir(s.Path), 0o700)
	if err := os.WriteFile(s.Path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if l, err := s.Load(); err != nil || len(l.Runs) != 0 || l.ArmedAtMs != 0 {
		t.Fatalf("Load() corrupt = %+v, %v", l, err)
	}
}

func TestSaveRoundTripsPrivatelyAndAtomically(t *testing.T) {
	s := newStore(t)
	want := autoclean.AutoCleanLog{LastRunMs: 5, ArmedAtMs: 3, Runs: []autoclean.AutoCleanRun{{
		AtMs: 5, Trigger: autoclean.TriggerScheduled, FreedBytes: 3_200_000_000, Items: 4, Failures: 1,
		Sources: []autoclean.AutoCleanSourceResult{{ID: "user_logs", FreedBytes: 3_200_000_000, Items: 4, Failures: 1}},
	}}}
	if err := s.Save(autoclean.AutoCleanLog{}); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(s.Path, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(want); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load()
	if err != nil || got.LastRunMs != 5 || got.ArmedAtMs != 3 || len(got.Runs) != 1 ||
		got.Runs[0].Sources[0].ID != "user_logs" || got.Runs[0].FreedBytes != 3_200_000_000 {
		t.Fatalf("Load() = %+v, %v", got, err)
	}
	info, _ := os.Stat(s.Path)
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("file mode = %o", info.Mode().Perm())
	}
	dir, _ := os.Stat(filepath.Dir(s.Path))
	if dir.Mode().Perm() != 0o700 {
		t.Fatalf("dir mode = %o", dir.Mode().Perm())
	}
	entries, _ := os.ReadDir(filepath.Dir(s.Path))
	if len(entries) != 1 || entries[0].Name() != "autoclean.json" {
		t.Fatalf("directory holds %v", entries)
	}
}

func TestSaveKeepsOnlyTheNewestRuns(t *testing.T) {
	s := newStore(t)
	l := autoclean.AutoCleanLog{}
	for i := range autoclean.AutoCleanKeepRuns + 20 {
		l.Runs = append(l.Runs, autoclean.AutoCleanRun{AtMs: int64(i)})
	}
	if err := s.Save(l); err != nil {
		t.Fatal(err)
	}
	got, _ := s.Load()
	if len(got.Runs) != autoclean.AutoCleanKeepRuns || got.Runs[0].AtMs != 20 {
		t.Fatalf("kept %d runs, first %d", len(got.Runs), got.Runs[0].AtMs)
	}
}

func TestSaveFailsWhenTheFolderCannotBeCreated(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := (Store{Path: filepath.Join(blocker, "autoclean.json")}).Save(autoclean.AutoCleanLog{}); err == nil {
		t.Fatal("Save succeeded under a file")
	}
}
