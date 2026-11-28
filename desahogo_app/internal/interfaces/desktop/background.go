package desktop

import (
	"log"
	"slices"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/settings"
)

// BackgroundArg is the launch argument of the login item.
const BackgroundArg = "--background"

// StartsInBackground reports whether the app starts hidden in the menu bar:
// it was launched with BackgroundArg and the menu bar item is shown, without
// which a hidden app could only be reopened from Finder.
func StartsInBackground(args []string, s settings.Settings) bool {
	return slices.Contains(args, BackgroundArg) && s.StatusItemVisible()
}

// syncLoginItem registers or removes the login item at startup, so a moved
// app is still found at the next login.
func (a *App) syncLoginItem(enabled bool) {
	if a.deps.LoginItem == nil {
		return
	}
	if err := a.deps.LoginItem.SetEnabled(enabled); err != nil {
		log.Printf("login item: %v", err)
	}
}
