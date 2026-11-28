package autoclean

import (
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/recommendation"
	"time"
)

// AutoCleanFrequency is how often the automatic cleanup runs.
type AutoCleanFrequency string

// Frequencies of the automatic cleanup.
const (
	AutoCleanDaily   AutoCleanFrequency = "daily"
	AutoCleanWeekly  AutoCleanFrequency = "weekly"
	AutoCleanMonthly AutoCleanFrequency = "monthly"
)

// Limits of the automatic cleanup schedule.
const (
	// MaxAutoCleanDay is the last day of the month a monthly run can pick, so
	// every month has it.
	MaxAutoCleanDay = 28
	// AutoCleanCatchUp is how late a missed run may still happen, once, when the
	// app opens after the scheduled time.
	AutoCleanCatchUp = 7 * 24 * time.Hour
	// AutoCleanKeepRuns is how many run records the run log keeps.
	AutoCleanKeepRuns = 100
)

// AutoCleanSourceKind tells which use case cleans a source.
type AutoCleanSourceKind string

// Kinds of automatic cleanup sources.
const (
	// SourceQuickClean is a quick clean target: its contents go to the Trash.
	SourceQuickClean AutoCleanSourceKind = "quick_clean"
	// SourceRecommendation is a Trash recommendation: its analyzed items go to the Trash.
	SourceRecommendation AutoCleanSourceKind = "recommendation"
)

// AutoCleanSource is one thing the automatic cleanup may clean.
type AutoCleanSource struct {
	ID   string              `json:"id"`
	Kind AutoCleanSourceKind `json:"kind"`
	// Default sources are selected until the user changes the selection.
	Default bool `json:"default"`
}

// autoCleanSources is the only list of sources the automatic cleanup may ever
// touch. Every entry moves to the Trash data that rebuilds itself. Permanent
// or command recommendations (docker prune, brew cleanup, simulators,
// snapshots, ollama, conda) are never here, and neither is user content such
// as old downloads, large old files, Xcode archives, emulators or models.
var autoCleanSources = []AutoCleanSource{
	{"user_caches", SourceQuickClean, true},
	{"user_logs", SourceQuickClean, true},
	{"xcode_derived", SourceQuickClean, true},
	{"simulator_cache", SourceQuickClean, true},
	{"npm_cache", SourceQuickClean, false},
	{"gradle_cache", SourceQuickClean, false},
	{string(recommendation.RecPackageCaches), SourceRecommendation, false},
	{string(recommendation.RecAppCaches), SourceRecommendation, false},
	{string(recommendation.RecDeviceSupport), SourceRecommendation, false},
	{string(recommendation.RecForgottenProjects), SourceRecommendation, false},
}

// AutoCleanSources lists every source the automatic cleanup may clean.
func AutoCleanSources() []AutoCleanSource {
	return append([]AutoCleanSource(nil), autoCleanSources...)
}

// AutoCleanSourceByID returns an allowed source. Anything else, including
// every permanent action, is not allowed.
func AutoCleanSourceByID(id string) (AutoCleanSource, bool) {
	for _, s := range autoCleanSources {
		if s.ID == id {
			// A recommendation source must still be a Trash recommendation.
			if s.Kind == SourceRecommendation && recommendation.KindOf(recommendation.RecommendationID(id)) != recommendation.KindTrash {
				return AutoCleanSource{}, false
			}
			return s, true
		}
	}
	return AutoCleanSource{}, false
}

// AutoCleanSettings are the user's choices for the automatic cleanup.
type AutoCleanSettings struct {
	Enabled   bool               `json:"enabled"`
	Frequency AutoCleanFrequency `json:"frequency"`
	// Weekday of weekly runs: 0 is Sunday.
	Weekday int `json:"weekday"`
	// Day of the month of monthly runs, 1 to MaxAutoCleanDay.
	Day    int `json:"day"`
	Hour   int `json:"hour"`
	Minute int `json:"minute"`
	// Sources are the IDs of the selected sources.
	Sources []string `json:"sources"`
}

// DefaultAutoCleanSettings: off, weekly on Sunday at 10:00, regenerable caches selected.
func DefaultAutoCleanSettings() AutoCleanSettings {
	s := AutoCleanSettings{Frequency: AutoCleanWeekly, Weekday: int(time.Sunday), Day: 1, Hour: 10, Sources: []string{}}
	for _, src := range autoCleanSources {
		if src.Default {
			s.Sources = append(s.Sources, src.ID)
		}
	}
	return s
}

// Normalized fixes an unknown frequency, clamps the schedule and keeps only
// allowed, distinct sources.
func (s AutoCleanSettings) Normalized() AutoCleanSettings {
	switch s.Frequency {
	case AutoCleanDaily, AutoCleanWeekly, AutoCleanMonthly:
	default:
		s.Frequency = AutoCleanWeekly
	}
	s.Weekday = min(max(s.Weekday, 0), 6)
	s.Day = min(max(s.Day, 1), MaxAutoCleanDay)
	s.Hour = min(max(s.Hour, 0), 23)
	s.Minute = min(max(s.Minute, 0), 59)
	s.Sources = SafeAutoCleanSources(s.Sources)
	return s
}

// SafeAutoCleanSources keeps the allowed IDs, in order, without duplicates.
func SafeAutoCleanSources(ids []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, id := range ids {
		if _, ok := AutoCleanSourceByID(id); ok && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// SameSchedule reports whether two settings run at the same times.
func (s AutoCleanSettings) SameSchedule(o AutoCleanSettings) bool {
	if s.Enabled != o.Enabled || s.Frequency != o.Frequency || s.Hour != o.Hour || s.Minute != o.Minute {
		return false
	}
	switch s.Frequency {
	case AutoCleanWeekly:
		return s.Weekday == o.Weekday
	case AutoCleanMonthly:
		return s.Day == o.Day
	}
	return true
}

// occurrence is the scheduled time in the period that holds day d (local).
func (s AutoCleanSettings) occurrence(d time.Time) time.Time {
	y, m, day := d.Date()
	loc := d.Location()
	switch s.Frequency {
	case AutoCleanDaily:
	case AutoCleanMonthly:
		day = s.Day
	default:
		day -= (int(d.Weekday()) - s.Weekday + 7) % 7
	}
	return wallTime(y, m, day, s.Hour, s.Minute, loc)
}

// wallTime is the local time h:min on a day. A wall time skipped by a DST
// change (02:30 on spring forward) becomes the same distance past the gap
// (03:30), so the run still happens that day, never before the chosen time.
func wallTime(y int, m time.Month, d, h, min int, loc *time.Location) time.Time {
	t := time.Date(y, m, d, h, min, 0, 0, loc)
	if t.Hour() == h && t.Minute() == min {
		return t
	}
	_, before := t.Zone()
	_, after := t.Add(3 * time.Hour).Zone()
	if after > before {
		t = t.Add(time.Duration(after-before) * time.Second)
	}
	return t
}

// step moves a time one period, by calendar days, keeping the wall time.
func (s AutoCleanSettings) step(t time.Time, n int) time.Time {
	switch s.Frequency {
	case AutoCleanDaily:
		return t.AddDate(0, 0, n)
	case AutoCleanMonthly:
		y, m, _ := t.Date()
		return wallTime(y, m+time.Month(n), s.Day, s.Hour, s.Minute, t.Location())
	default:
		return t.AddDate(0, 0, 7*n)
	}
}

// PreviousRun is the latest scheduled time at or before t, in t's location.
func (s AutoCleanSettings) PreviousRun(t time.Time) time.Time {
	s = s.Normalized()
	occ := s.occurrence(t)
	if occ.After(t) {
		occ = s.occurrence(s.step(occ, -1))
	}
	return occ
}

// NextRun is the first scheduled time strictly after t, in t's location.
func (s AutoCleanSettings) NextRun(t time.Time) time.Time {
	s = s.Normalized()
	return s.occurrence(s.step(s.PreviousRun(t), 1))
}

// AutoCleanDue reports whether the automatic cleanup should run now. It runs
// at most once per period: only when the latest scheduled time is after the
// last run and after the schedule was armed (enabled or changed), and only
// while that time is less than AutoCleanCatchUp ago.
func AutoCleanDue(s AutoCleanSettings, lastRun, armedAt, now time.Time) bool {
	if !s.Enabled {
		return false
	}
	prev := s.PreviousRun(now)
	return prev.After(lastRun) && prev.After(armedAt) && now.Sub(prev) < AutoCleanCatchUp
}

// AutoCleanTrigger tells what started a run.
type AutoCleanTrigger string

// Triggers of an automatic cleanup run.
const (
	TriggerScheduled AutoCleanTrigger = "scheduled"
	TriggerManual    AutoCleanTrigger = "manual"
)

// AutoCleanSourceResult is what one source freed in a run.
type AutoCleanSourceResult struct {
	ID         string `json:"id"`
	FreedBytes int64  `json:"freedBytes"`
	Items      int    `json:"items"`
	Failures   int    `json:"failures"`
	// Skipped is a reason code when the source did not run (nothing to clean, unavailable).
	Skipped string `json:"skipped"`
}

// AutoCleanRun records one automatic cleanup run.
type AutoCleanRun struct {
	AtMs       int64                   `json:"atMs"`
	Trigger    AutoCleanTrigger        `json:"trigger"`
	FreedBytes int64                   `json:"freedBytes"`
	Items      int                     `json:"items"`
	Failures   int                     `json:"failures"`
	Sources    []AutoCleanSourceResult `json:"sources"`
}

// AutoCleanLog is the persisted state of the automatic cleanup.
type AutoCleanLog struct {
	// LastRunMs is when the last run finished; ArmedAtMs when the schedule was
	// last enabled or changed. Scheduled times before either never run.
	LastRunMs int64          `json:"lastRunMs"`
	ArmedAtMs int64          `json:"armedAtMs"`
	Runs      []AutoCleanRun `json:"runs"`
}

// Append adds a run, keeping only the newest AutoCleanKeepRuns.
func (l AutoCleanLog) Append(r AutoCleanRun) AutoCleanLog {
	runs := append(append([]AutoCleanRun{}, l.Runs...), r)
	if len(runs) > AutoCleanKeepRuns {
		runs = runs[len(runs)-AutoCleanKeepRuns:]
	}
	l.Runs = runs
	return l
}
