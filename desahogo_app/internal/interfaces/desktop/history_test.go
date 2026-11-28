package desktop

import (
	"errors"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
)

type emptyHistoryStore struct{ application.HistoryStore }

func (emptyHistoryStore) ListSnapshots() ([]domain.SnapshotSummary, error) { return nil, nil }
func (emptyHistoryStore) LoadSamples() ([]domain.FreeSample, error)        { return nil, nil }

func TestHistoryReturnsEmptyListsBeforeAnyScan(t *testing.T) {
	h := application.NewHistoryService(application.HistoryDeps{Store: emptyHistoryStore{}, Home: "/Users/you"})
	a := New(Deps{History: h})
	ov, err := a.GetHistory()
	if err != nil {
		t.Fatal(err)
	}
	if ov.Snapshots == nil || ov.Samples == nil || len(ov.Snapshots) != 0 || ov.Home != "/Users/you" {
		t.Fatalf("overview = %+v", ov)
	}
	if _, err := a.CompareSnapshots("", ""); !errors.Is(err, application.ErrNotEnoughSnapshots) {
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
