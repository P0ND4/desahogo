package settings

import (
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/autoclean"
	"slices"
	"testing"
)

func TestDefaultSettings(t *testing.T) {
	s := DefaultSettings()
	if s.ThresholdGB != 10 || !s.AlertsEnabled || !s.ShowInMenuBar || !s.KeepInMenuBar || s.OpenAtLogin {
		t.Fatalf("defaults = %+v", s)
	}
}

func TestEqualComparesOpenAtLogin(t *testing.T) {
	a, b := DefaultSettings(), DefaultSettings()
	b.OpenAtLogin = true
	if a.Equal(b) {
		t.Fatal("settings differing only in OpenAtLogin must not be equal")
	}
}

func TestNormalizedClampsTheThreshold(t *testing.T) {
	cases := map[int]int{-5: 1, 0: 1, 1: 1, 10: 10, 100: 100, 101: 100, 5000: 100}
	for in, want := range cases {
		s := DefaultSettings()
		s.ThresholdGB = in
		if got := s.Normalized().ThresholdGB; got != want {
			t.Errorf("threshold %d normalized to %d, want %d", in, got, want)
		}
	}
}

func TestNormalizedKeepsTheSwitches(t *testing.T) {
	s := Settings{ThresholdGB: 20, AlertsEnabled: false, ShowInMenuBar: false, KeepInMenuBar: true,
		AutoClean: autoclean.DefaultAutoCleanSettings()}
	if got := s.Normalized(); !got.Equal(s) {
		t.Fatalf("normalized = %+v, want %+v", got, s)
	}
}

func TestThresholdBytesUsesDecimalGigabytes(t *testing.T) {
	s := Settings{ThresholdGB: 10}
	if got := s.ThresholdBytes(); got != 10_000_000_000 {
		t.Fatalf("threshold bytes = %d", got)
	}
}

func TestStatusItemVisibleWhenShownOrKeptInMenuBar(t *testing.T) {
	cases := []struct {
		show, keep, want bool
	}{{true, false, true}, {false, true, true}, {false, false, false}, {true, true, true}}
	for _, c := range cases {
		s := Settings{ShowInMenuBar: c.show, KeepInMenuBar: c.keep}
		if got := s.StatusItemVisible(); got != c.want {
			t.Errorf("show=%v keep=%v visible=%v, want %v", c.show, c.keep, got, c.want)
		}
	}
}

func TestIsLowSpace(t *testing.T) {
	s := DefaultSettings()
	if !IsLowSpace(9_999_999_999, s) || IsLowSpace(10_000_000_000, s) {
		t.Fatal("low space must mean strictly below the threshold")
	}
}

const gb = int64(1_000_000_000)

func TestAlarmNotifiesOncePerCrossing(t *testing.T) {
	s := DefaultSettings()
	var a LowSpaceAlarm
	steps := []struct {
		free int64
		want bool
	}{
		{50 * gb, false},
		{9 * gb, true},   // crossed below
		{8 * gb, false},  // still below: no repeat
		{11 * gb, false}, // above threshold but inside the margin: not re-armed
		{9 * gb, false},
		{12 * gb, false}, // threshold + 2 GB re-arms
		{9 * gb, true},
	}
	for i, st := range steps {
		if got := a.Observe(st.free, s); got != st.want {
			t.Fatalf("step %d free=%d: notify=%v, want %v", i, st.free, got, st.want)
		}
	}
}

func TestAlarmStartsArmedBelowThreshold(t *testing.T) {
	var a LowSpaceAlarm
	if !a.Observe(3*gb, DefaultSettings()) {
		t.Fatal("first observation below the threshold must notify")
	}
}

func TestAlarmNeverNotifiesWhenAlertsAreOff(t *testing.T) {
	s := DefaultSettings()
	s.AlertsEnabled = false
	var a LowSpaceAlarm
	for _, free := range []int64{50 * gb, 1 * gb, 50 * gb, 2 * gb} {
		if a.Observe(free, s) {
			t.Fatalf("notified with alerts off at free=%d", free)
		}
	}
	// Turning alerts on while still below notifies on the next check.
	s.AlertsEnabled = true
	if !a.Observe(2*gb, s) {
		t.Fatal("enabling alerts while below the threshold must notify")
	}
}

func TestDefaultAutoCleanIsOffWeeklySundayAtTenWithRegenerableCaches(t *testing.T) {
	s := DefaultSettings().AutoClean
	if s.Enabled || s.Frequency != autoclean.AutoCleanWeekly || s.Weekday != 0 || s.Hour != 10 || s.Minute != 0 || s.Day != 1 {
		t.Fatalf("defaults = %+v", s)
	}
	want := []string{"user_caches", "user_logs", "xcode_derived", "simulator_cache"}
	if !slices.Equal(s.Sources, want) {
		t.Fatalf("default sources = %v, want %v", s.Sources, want)
	}
}
