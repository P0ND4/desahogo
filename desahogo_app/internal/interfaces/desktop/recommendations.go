package desktop

import (
	"context"
	"errors"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
)

// ErrRecommendationsDisabled is returned when the app was built without the service.
var ErrRecommendationsDisabled = errors.New("recommendations are not available")

func (a *App) context() context.Context {
	if a.ctx == nil {
		return context.Background()
	}
	return a.ctx
}

// GetRecommendations analyzes what can be cleaned. It only runs read-only probes.
func (a *App) GetRecommendations() (application.RecommendationsReport, error) {
	if a.deps.Recommendations == nil {
		return application.RecommendationsReport{}, ErrRecommendationsDisabled
	}
	end, err := a.deps.Guard.BeginManual()
	if err != nil {
		return application.RecommendationsReport{}, err
	}
	defer end()
	return a.deps.Recommendations.Analyze(a.context())
}

// ApplyRecommendation runs one recommendation by ID. For Trash recommendations,
// paths selects which of the analyzed items move to the Trash; the backend
// rejects any path it did not find itself. Command recommendations take no paths.
func (a *App) ApplyRecommendation(id string, paths []string) (application.RecommendationResult, error) {
	if a.deps.Recommendations == nil {
		return application.RecommendationResult{}, ErrRecommendationsDisabled
	}
	end, err := a.deps.Guard.BeginDestructive()
	if err != nil {
		return application.RecommendationResult{}, err
	}
	defer end()
	defer a.refreshStatus()
	return a.deps.Recommendations.Apply(a.context(), id, paths)
}
