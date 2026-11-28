package desktop

import (
	"errors"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/scan"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/history"
)

type emptyHistoryStore struct{ scan.HistoryStore }

func (emptyHistoryStore) ListSnapshots() ([]history.SnapshotSummary, error) { return nil, nil }
func (emptyHistoryStore) LoadSamples() ([]history.FreeSample, error)        { return nil, nil }

func TestHistoryReturnsEmptyListsBeforeAnyScan(t *testing.T) {
	h := scan.NewHistoryService(scan.HistoryDeps{Store: emptyHistoryStore{}, Home: "/Users/you"})
	a := New(Deps{History: h})
	ov, err := a.GetHistory()
	if err != nil {
		t.Fatal(err)
	}
	if ov.Snapshots == nil || ov.Samples == nil || len(ov.Snapshots) != 0 || ov.Home != "/Users/you" {
		t.Fatalf("overview = %+v", ov)
	}
	if _, err := a.CompareSnapshots("", ""); !errors.Is(err, scan.ErrNotEnoughSnapshots) {
		t.Fatalf("CompareSnapshots: %v", err)
	}
}

func TestHistoryWithoutServiceFailsSafely(t *testing.T) {
	a := New(Deps{})
	if _, err := a.GetHistory(); !errors.Is(err, ErrHistoryDisabled) {
		t.Fatalf("GetHistory: %v", err)
	}
	if _, err := a.CompareSnapshots("", ""); !errors.Is(err, ErrHistoryDisabled) {
		t.Fatalf("CompareSnapshots: %v", err)
	}
}
