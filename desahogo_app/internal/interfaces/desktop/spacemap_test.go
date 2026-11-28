package desktop

import (
	"errors"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/scan"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/category"
)

func TestExploreFolderWithoutServiceFailsSafely(t *testing.T) {
	a := New(Deps{})
	if _, err := a.ExploreFolder("/"); !errors.Is(err, ErrSpaceMapDisabled) {
		t.Fatalf("ExploreFolder: %v", err)
	}
}

func TestExploreFolderBeforeAScanReportsIt(t *testing.T) {
	a := New(Deps{SpaceMap: scan.NewSpaceMapService(category.NewClassifier("/Users/ana"), 80)})
	if _, err := a.ExploreFolder("/"); !errors.Is(err, scan.ErrSpaceMapUnavailable) {
		t.Fatalf("ExploreFolder: %v", err)
	}
}
