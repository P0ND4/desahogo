package desktop

import (
	"errors"
	"testing"
)

func TestUninstallerBindingsWithoutServiceFailSafely(t *testing.T) {
	a := New(Deps{})
	if _, err := a.ListApps(); !errors.Is(err, ErrUninstallerDisabled) {
		t.Fatalf("ListApps: %v", err)
	}
	if _, err := a.MeasureApps(); !errors.Is(err, ErrUninstallerDisabled) {
		t.Fatalf("MeasureApps: %v", err)
	}
	if _, err := a.GetAppLeftovers("/Applications/Bar.app"); !errors.Is(err, ErrUninstallerDisabled) {
		t.Fatalf("GetAppLeftovers: %v", err)
	}
	if _, err := a.UninstallApp("/Applications/Bar.app", nil); !errors.Is(err, ErrUninstallerDisabled) {
		t.Fatalf("UninstallApp: %v", err)
	}
}
