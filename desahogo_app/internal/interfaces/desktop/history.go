package desktop

import (
	"errors"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/scan"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/history"
)

// ErrHistoryDisabled is returned when the app was built without the history.
var ErrHistoryDisabled = errors.New("the history is not available")

// GetHistory lists the recorded scans and the free space series.
func (a *App) GetHistory() (scan.HistoryOverview, error) {
	if a.deps.History == nil {
		return scan.HistoryOverview{}, ErrHistoryDisabled
	}
	return a.deps.History.History()
}

// CompareSnapshots reports what grew and shrank between two recorded scans.
// An empty toID means the latest scan; an empty fromID the default baseline.
func (a *App) CompareSnapshots(fromID, toID string) (history.GrowthReport, error) {
	if a.deps.History == nil {
		return history.GrowthReport{}, ErrHistoryDisabled
	}
	return a.deps.History.Compare(fromID, toID)
}
