package desktop

import (
	"errors"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
)

// ErrSpaceMapDisabled is returned when the app was built without the space map.
var ErrSpaceMapDisabled = errors.New("the space map is not available")

// ExploreFolder returns a folder of the last full scan with its largest
// children. It reads the in-memory index only, never the disk.
func (a *App) ExploreFolder(path string) (application.SpaceFolder, error) {
	if a.deps.SpaceMap == nil {
		return application.SpaceFolder{}, ErrSpaceMapDisabled
	}
	return a.deps.SpaceMap.Explore(path)
}

// forgetInSpaceMap drops a trashed folder from the space map, if it is one.
func (a *App) forgetInSpaceMap(path string) {
	if a.deps.SpaceMap != nil {
		_, _ = a.deps.SpaceMap.Forget(path)
	}
}
