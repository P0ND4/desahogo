package settings

import (
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/autoclean"
	"slices"
)

// Limits and defaults of the low-space alert threshold, in decimal gigabytes
// (as Finder counts them).
const (
	MinThresholdGB     = 1
	MaxThresholdGB     = 100
	DefaultThresholdGB = 10
	BytesPerGB         = int64(1000 * 1000 * 1000)
	// RearmMarginBytes is how far above the threshold free space must climb
	// before a new crossing can alert again.
	RearmMarginBytes = 2 * BytesPerGB
)

// Settings are the user's preferences for the menu bar item and alerts.
type Settings struct {
	ThresholdGB   int  `json:"thresholdGB"`
	AlertsEnabled bool `json:"alertsEnabled"`
	ShowInMenuBar bool `json:"showInMenuBar"`
	// KeepInMenuBar hides the window instead of quitting when it is closed.
	KeepInMenuBar bool `json:"keepInMenuBar"`
	// OpenAtLogin starts Desahogo hidden in the menu bar when the user logs in.
	OpenAtLogin bool `json:"openAtLogin"`
	// AutoClean schedules the automatic cleanup (Trash-only sources).
	AutoClean autoclean.AutoCleanSettings `json:"autoClean"`
}

// DefaultSettings are used on first launch and when the saved file is unreadable.
func DefaultSettings() Settings {
	return Settings{ThresholdGB: DefaultThresholdGB, AlertsEnabled: true, ShowInMenuBar: true,
		KeepInMenuBar: true, AutoClean: autoclean.DefaultAutoCleanSettings()}
}

// Normalized returns the settings with the threshold clamped to its limits and
// the automatic cleanup limited to allowed sources.
func (s Settings) Normalized() Settings {
	s.ThresholdGB = min(max(s.ThresholdGB, MinThresholdGB), MaxThresholdGB)
	s.AutoClean = s.AutoClean.Normalized()
	return s
}

// Equal reports whether two settings hold the same values.
func (s Settings) Equal(o Settings) bool {
	a, b := s.AutoClean, o.AutoClean
	return s.ThresholdGB == o.ThresholdGB && s.AlertsEnabled == o.AlertsEnabled &&
		s.ShowInMenuBar == o.ShowInMenuBar && s.KeepInMenuBar == o.KeepInMenuBar && s.OpenAtLogin == o.OpenAtLogin &&
		a.SameSchedule(b) && a.Weekday == b.Weekday && a.Day == b.Day && slices.Equal(a.Sources, b.Sources)
}

// ThresholdBytes is the alert threshold in bytes.
func (s Settings) ThresholdBytes() int64 { return int64(s.ThresholdGB) * BytesPerGB }

// StatusItemVisible reports whether the menu bar item is shown. Keeping the app
// in the menu bar always shows it, or a closed window could not be reopened.
func (s Settings) StatusItemVisible() bool { return s.ShowInMenuBar || s.KeepInMenuBar }

// IsLowSpace reports whether free space is below the alert threshold.
func IsLowSpace(free int64, s Settings) bool { return free < s.ThresholdBytes() }

// LowSpaceAlarm decides when to alert about low space: once per crossing below
// the threshold, re-armed only after free space rises above threshold plus
// RearmMarginBytes. The zero value is armed.
type LowSpaceAlarm struct {
	fired bool
}

// Observe records a free space reading and reports whether to alert now.
// With alerts off it never alerts and does not consume the crossing.
func (a *LowSpaceAlarm) Observe(free int64, s Settings) bool {
	if free >= s.ThresholdBytes()+RearmMarginBytes {
		a.fired = false
	}
	if !s.AlertsEnabled || a.fired || !IsLowSpace(free, s) {
		return false
	}
	a.fired = true
	return true
}
