package desktop

import (
	"errors"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
)

func TestExploreFolderWithoutServiceFailsSafely(t *testing.T) {
	a := New(Deps{})
	if _, err := a.ExploreFolder("/"); !errors.Is(err, ErrSpaceMapDisabled) {
		t.Fatalf("ExploreFolder: %v", err)
	}
}

func TestExploreFolderBeforeAScanReportsIt(t *testing.T) {
	a := New(Deps{SpaceMap: application.NewSpaceMapService(domain.NewClassifier("/Users/ana"), 80)})
	if _, err := a.ExploreFolder("/"); !errors.Is(err, application.ErrSpaceMapUnavailable) {
		t.Fatalf("ExploreFolder: %v", err)
	}
}
