package desktop

import (
	"errors"
	"testing"
)

func TestRecommendationBindingsWithoutServiceFailSafely(t *testing.T) {
	a := New(Deps{})
	if _, err := a.GetRecommendations(); !errors.Is(err, ErrRecommendationsDisabled) {
		t.Fatalf("err = %v", err)
	}
	if _, err := a.ApplyRecommendation("docker_prune", nil); !errors.Is(err, ErrRecommendationsDisabled) {
		t.Fatalf("err = %v", err)
	}
}
