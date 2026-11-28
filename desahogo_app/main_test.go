package main

import (
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/loginitem"
	"github.com/P0ND4/desahogo/desahogo_app/internal/interfaces/desktop"
)

// The login item must launch the app with the argument it starts hidden on.
func TestLoginItemUsesTheBackgroundArgument(t *testing.T) {
	if loginitem.BackgroundArg != desktop.BackgroundArg {
		t.Fatalf("login item passes %q, the app expects %q", loginitem.BackgroundArg, desktop.BackgroundArg)
	}
}
