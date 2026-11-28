package desktop

import (
	"errors"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
)

// ErrHistoryDisabled is returned when the app was built without the history.
var ErrHistoryDisabled = errors.New("the history is not available")

// GetHistory lists the recorded scans and the free space series.
func (a *App) GetHistory() (application.HistoryOverview, error) {
	if a.deps.History == nil {
		return application.HistoryOverview{}, ErrHistoryDisabled
	}
	return a.deps.History.History()
}

// CompareSnapshots reports what grew and shrank between two recorded scans.
// An empty toID means the latest scan; an empty fromID the default baseline.
func (a *App) CompareSnapshots(fromID, toID string) (domain.GrowthReport, error) {
	if a.deps.History == nil {
		return domain.GrowthReport{}, ErrHistoryDisabled
	}
	return a.deps.History.Compare(fromID, toID)
}
