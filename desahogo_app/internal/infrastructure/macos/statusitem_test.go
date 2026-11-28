//go:build darwin

package macos

import (
	"testing"
	"time"
)

func TestStatusActionsReachTheHandler(t *testing.T) {
	got := make(chan string, 4)
	SetStatusActionHandler(func(a string) { got <- a })
	defer SetStatusActionHandler(nil)
	for i, want := range []string{StatusActionOpen, StatusActionQuickClean, StatusActionScan, StatusActionQuit} {
		dispatchStatusAction(i)
		select {
		case a := <-got:
			if a != want {
				t.Fatalf("action %d = %q, want %q", i, a, want)
			}
		case <-time.After(time.Second):
			t.Fatalf("action %d never reached the handler", i)
		}
	}
}

func TestUnknownStatusActionsAreIgnored(t *testing.T) {
	called := make(chan string, 1)
	SetStatusActionHandler(func(a string) { called <- a })
	defer SetStatusActionHandler(nil)
	dispatchStatusAction(-1)
	dispatchStatusAction(9)
	select {
	case a := <-called:
		t.Fatalf("unexpected action %q", a)
	case <-time.After(50 * time.Millisecond):
	}
}
