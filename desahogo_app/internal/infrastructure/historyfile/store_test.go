package historyfile

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/category"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/history"
)

func snapshotAt(t time.Time, free int64) history.Snapshot {
	return history.Snapshot{
		SnapshotSummary: history.SnapshotSummary{ID: history.SnapshotID(t), TakenAt: t.UTC(), DiskTotal: 1000, DiskFree: free, ScannedBytes: 10},
		Categories:      map[category.CategoryID]int64{category.CategoryCaches: 5},
		Folders:         []history.FolderSize{{Path: "/Users/you/Library", Bytes: 7}},
	}
}

func mode(t *testing.T, p string) os.FileMode {
	t.Helper()
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	return fi.Mode().Perm()
}

func TestSaveAndLoadSnapshotsPrivately(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Desahogo", "history")
	s := Store{Dir: dir}
	t0 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	for i := 0; i < 3; i++ {
		if err := s.SaveSnapshot(snapshotAt(t0.Add(time.Duration(i)*time.Hour), int64(100+i))); err != nil {
			t.Fatal(err)
		}
	}
	if m := mode(t, dir); m != 0o700 {
		t.Fatalf("dir mode = %o", m)
	}
	sums, err := s.ListSnapshots()
	if err != nil {
		t.Fatal(err)
	}
	if len(sums) != 3 || sums[0].DiskFree != 100 || sums[2].DiskFree != 102 {
		t.Fatalf("summaries = %+v", sums)
	}
	full, err := s.LoadSnapshot(sums[1].ID)
	if err != nil {
		t.Fatal(err)
	}
	if full.Categories[category.CategoryCaches] != 5 || len(full.Folders) != 1 || full.Folders[0].Bytes != 7 {
		t.Fatalf("snapshot = %+v", full)
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if m := mode(t, filepath.Join(dir, e.Name())); m != 0o600 {
			t.Errorf("%s mode = %o", e.Name(), m)
		}
		if filepath.Ext(e.Name()) != ".json" || e.Name()[0] == '.' {
			t.Errorf("leftover file %s", e.Name())
		}
	}
}

func TestLoadSnapshotRejectsUnsafeIDs(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	for _, id := range []string{"../settings", "", "20261101T100000000Z/../x"} {
		if _, err := s.LoadSnapshot(id); err == nil {
			t.Errorf("id %q accepted", id)
		}
	}
	if _, err := s.LoadSnapshot("20261101T100000000Z"); err == nil {
		t.Errorf("missing snapshot loaded")
	}
}

func TestCorruptSnapshotsAreSkipped(t *testing.T) {
	dir := t.TempDir()
	s := Store{Dir: dir}
	t0 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	if err := s.SaveSnapshot(snapshotAt(t0, 1)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "snapshot-20261102T100000000Z.json"), []byte("{oops"), 0o600); err != nil {
		t.Fatal(err)
	}
	sums, err := s.ListSnapshots()
	if err != nil || len(sums) != 1 || sums[0].DiskFree != 1 {
		t.Fatalf("summaries = %+v, %v", sums, err)
	}
}

func TestPruneSnapshotsKeepsTheNewestAndOnlyTouchesOwnFiles(t *testing.T) {
	dir := t.TempDir()
	s := Store{Dir: dir}
	t0 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	for i := 0; i < 5; i++ {
		if err := s.SaveSnapshot(snapshotAt(t0.Add(time.Duration(i)*time.Hour), int64(i))); err != nil {
			t.Fatal(err)
		}
	}
	foreign := []string{"notes.txt", "snapshot-old.json", "snapshot-20201101T100000000Z.json.bak", "free-space.json"}
	for _, f := range foreign {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("keep"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// A folder with a matching name is not a snapshot file.
	if err := os.Mkdir(filepath.Join(dir, "snapshot-20001101T100000000Z.json"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := s.PruneSnapshots(2); err != nil {
		t.Fatal(err)
	}
	sums, _ := s.ListSnapshots()
	if len(sums) != 2 || sums[0].DiskFree != 3 || sums[1].DiskFree != 4 {
		t.Fatalf("kept = %+v", sums)
	}
	for _, f := range append(foreign, "snapshot-20001101T100000000Z.json") {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("%s was touched: %v", f, err)
		}
	}
}

func TestSamplesRoundTripAndMissingFileIsEmpty(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "history")
	s := Store{Dir: dir}
	got, err := s.LoadSamples()
	if err != nil || len(got) != 0 {
		t.Fatalf("empty samples = %+v, %v", got, err)
	}
	at := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	in := []history.FreeSample{{At: at, Free: 5, Total: 10}, {At: at.Add(time.Hour), Free: 4, Total: 10}}
	if err := s.SaveSamples(in); err != nil {
		t.Fatal(err)
	}
	got, err = s.LoadSamples()
	if err != nil || len(got) != 2 || !got[1].At.Equal(in[1].At) || got[1].Free != 4 {
		t.Fatalf("samples = %+v, %v", got, err)
	}
	if m := mode(t, filepath.Join(dir, samplesFile)); m != 0o600 {
		t.Fatalf("samples mode = %o", m)
	}
	if err := os.WriteFile(filepath.Join(dir, samplesFile), []byte("nope"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := s.LoadSamples(); err != nil || len(got) != 0 {
		t.Fatalf("corrupt samples = %+v, %v", got, err)
	}
}

func TestDefaultDir(t *testing.T) {
	got := DefaultDir("/Users/you")
	want := "/Users/you/Library/Application Support/Desahogo/history"
	if got != want {
		t.Fatalf("dir = %q", got)
	}
}
