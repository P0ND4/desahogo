package domain

import (
	"slices"
	"testing"
	"time"
)

func newYork(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("no time zone database:", err)
	}
	return loc
}

func TestDefaultAutoCleanIsOffWeeklySundayAtTenWithRegenerableCaches(t *testing.T) {
	s := DefaultSettings().AutoClean
	if s.Enabled || s.Frequency != AutoCleanWeekly || s.Weekday != 0 || s.Hour != 10 || s.Minute != 0 || s.Day != 1 {
		t.Fatalf("defaults = %+v", s)
	}
	want := []string{"user_caches", "user_logs", "xcode_derived", "simulator_cache"}
	if !slices.Equal(s.Sources, want) {
		t.Fatalf("default sources = %v, want %v", s.Sources, want)
	}
}

func TestAutoCleanAllowlistHoldsOnlyTrashSources(t *testing.T) {
	quick := map[string]bool{}
	for _, q := range QuickCleanTargets("/Users/you") {
		quick[q.ID] = true
	}
	for _, src := range AutoCleanSources() {
		switch src.Kind {
		case SourceQuickClean:
			if !quick[src.ID] {
				t.Errorf("%s is not a quick clean target", src.ID)
			}
		case SourceRecommendation:
			if KindOf(RecommendationID(src.ID)) != KindTrash || HasItemCommands(RecommendationID(src.ID)) {
				t.Errorf("%s is not a Trash recommendation", src.ID)
			}
		default:
			t.Errorf("%s has kind %q", src.ID, src.Kind)
		}
	}
}

func TestAutoCleanRejectsEveryCommandRecommendation(t *testing.T) {
	for _, id := range AllRecommendationIDs() {
		if KindOf(id) == KindTrash {
			continue
		}
		if _, ok := AutoCleanSourceByID(string(id)); ok {
			t.Errorf("command recommendation %s is allowed", id)
		}
	}
}

func TestAutoCleanKeepsUserContentOut(t *testing.T) {
	for _, id := range []RecommendationID{RecOldDownloads, RecLargeOldFiles, RecXcodeArchives, RecAndroid, RecLMStudio} {
		if _, ok := AutoCleanSourceByID(string(id)); ok {
			t.Errorf("user content %s is allowed", id)
		}
	}
	for _, src := range AutoCleanSources() {
		if src.Kind == SourceRecommendation && src.Default {
			t.Errorf("recommendation %s is selected by default; it must be opt-in", src.ID)
		}
	}
}

func TestAutoCleanNormalizedDropsUnknownAndPermanentAndClamps(t *testing.T) {
	s := AutoCleanSettings{
		Frequency: "hourly", Weekday: 9, Day: 31, Hour: -1, Minute: 75,
		Sources: []string{"docker_prune", "npm_cache", "unknown", "brew_cleanup", "npm_cache", "app_caches",
			"time_machine_snapshots", "simulator_runtimes", "ollama_models", "conda_clean"},
	}.Normalized()
	if s.Frequency != AutoCleanWeekly || s.Weekday != 6 || s.Day != MaxAutoCleanDay || s.Hour != 0 || s.Minute != 59 {
		t.Fatalf("normalized = %+v", s)
	}
	if !slices.Equal(s.Sources, []string{"npm_cache", "app_caches"}) {
		t.Fatalf("sources = %v", s.Sources)
	}
	if got := (AutoCleanSettings{Sources: nil}).Normalized().Sources; got == nil || len(got) != 0 {
		t.Fatalf("nil sources normalized to %#v, want empty", got)
	}
}

func at(loc *time.Location, y int, m time.Month, d, h, min int) time.Time {
	return time.Date(y, m, d, h, min, 0, 0, loc)
}

func TestNextRunAcrossFrequencies(t *testing.T) {
	loc := time.UTC
	// 2026-11-25 is a Wednesday.
	now := at(loc, 2026, 11, 25, 12, 0)
	cases := []struct {
		name string
		s    AutoCleanSettings
		want time.Time
	}{
		{"daily later today", AutoCleanSettings{Frequency: AutoCleanDaily, Hour: 18}, at(loc, 2026, 11, 25, 18, 0)},
		{"daily tomorrow", AutoCleanSettings{Frequency: AutoCleanDaily, Hour: 10}, at(loc, 2026, 11, 26, 10, 0)},
		{"weekly sunday", AutoCleanSettings{Frequency: AutoCleanWeekly, Weekday: 0, Hour: 10}, at(loc, 2026, 11, 29, 10, 0)},
		{"weekly today later", AutoCleanSettings{Frequency: AutoCleanWeekly, Weekday: 3, Hour: 13, Minute: 30}, at(loc, 2026, 11, 25, 13, 30)},
		{"weekly today passed", AutoCleanSettings{Frequency: AutoCleanWeekly, Weekday: 3, Hour: 9}, at(loc, 2026, 12, 2, 9, 0)},
		{"monthly this month", AutoCleanSettings{Frequency: AutoCleanMonthly, Day: 28, Hour: 10}, at(loc, 2026, 11, 28, 10, 0)},
		{"monthly next month", AutoCleanSettings{Frequency: AutoCleanMonthly, Day: 1, Hour: 10}, at(loc, 2026, 12, 1, 10, 0)},
		{"monthly across the year", AutoCleanSettings{Frequency: AutoCleanMonthly, Day: 3}, at(loc, 2026, 12, 3, 0, 0)},
	}
	for _, c := range cases {
		if got := c.s.NextRun(now); !got.Equal(c.want) {
			t.Errorf("%s: NextRun = %v, want %v", c.name, got, c.want)
		}
	}
	dec := at(loc, 2026, 12, 10, 0, 0)
	if got := (AutoCleanSettings{Frequency: AutoCleanMonthly, Day: 3}).NextRun(dec); !got.Equal(at(loc, 2027, 1, 3, 0, 0)) {
		t.Errorf("monthly in December: %v", got)
	}
}

func TestNextRunIsStrictlyAfterAScheduledTime(t *testing.T) {
	s := AutoCleanSettings{Frequency: AutoCleanWeekly, Weekday: 0, Hour: 10}
	sunday := at(time.UTC, 2026, 11, 29, 10, 0)
	if got := s.NextRun(sunday); !got.Equal(sunday.AddDate(0, 0, 7)) {
		t.Fatalf("NextRun at the scheduled time = %v", got)
	}
	if got := s.PreviousRun(sunday); !got.Equal(sunday) {
		t.Fatalf("PreviousRun at the scheduled time = %v", got)
	}
}

func TestScheduleKeepsLocalWallTimeAcrossDST(t *testing.T) {
	loc := newYork(t)
	s := AutoCleanSettings{Frequency: AutoCleanWeekly, Weekday: 0, Hour: 10}
	// Fall back on Sunday 2026-11-01: the next run is still 10:00 local.
	before := at(loc, 2026, 10, 26, 9, 0)
	next := s.NextRun(before)
	if next.Hour() != 10 || next.Day() != 1 || next.Month() != 11 {
		t.Fatalf("NextRun across fall back = %v", next)
	}
	if after := s.NextRun(next); after.Hour() != 10 || after.Day() != 8 {
		t.Fatalf("NextRun after fall back = %v", after)
	}
	// Spring forward on Sunday 2026-03-08 skips 02:00-03:00: a 02:30 run happens at 03:30.
	s = AutoCleanSettings{Frequency: AutoCleanDaily, Hour: 2, Minute: 30}
	got := s.NextRun(at(loc, 2026, 3, 7, 12, 0))
	if got.Day() != 8 || got.Hour() != 3 || got.Minute() != 30 {
		t.Fatalf("NextRun on the skipped hour = %v", got)
	}
	if next := s.NextRun(got); next.Day() != 9 || next.Hour() != 2 || next.Minute() != 30 {
		t.Fatalf("NextRun the day after = %v", next)
	}
}

func TestAutoCleanDueRules(t *testing.T) {
	loc := time.UTC
	s := AutoCleanSettings{Enabled: true, Frequency: AutoCleanWeekly, Weekday: 0, Hour: 10}
	sunday := at(loc, 2026, 11, 29, 10, 0)
	armed := sunday.AddDate(0, 0, -20)
	cases := []struct {
		name          string
		s             AutoCleanSettings
		last, armedAt time.Time
		now           time.Time
		want          bool
	}{
		{"just after the time", s, sunday.AddDate(0, 0, -7), armed, sunday.Add(time.Minute), true},
		{"before the time", s, sunday.AddDate(0, 0, -7), armed, sunday.Add(-time.Minute), false},
		{"already ran this period", s, sunday.Add(2 * time.Minute), armed, sunday.Add(3 * time.Hour), false},
		{"catch up 6 days late", s, sunday.AddDate(0, 0, -7), armed, sunday.AddDate(0, 0, 6), true},
		{"weekly catch up just before the next run", s, time.Time{}, armed, sunday.AddDate(0, 0, 7).Add(-time.Minute), true},
		{"monthly too late to catch up", AutoCleanSettings{Enabled: true, Frequency: AutoCleanMonthly, Day: 1, Hour: 10},
			time.Time{}, at(loc, 2026, 10, 1, 0, 0), at(loc, 2026, 11, 8, 10, 0), false},
		{"monthly catch up 6 days late", AutoCleanSettings{Enabled: true, Frequency: AutoCleanMonthly, Day: 1, Hour: 10},
			time.Time{}, at(loc, 2026, 10, 1, 0, 0), at(loc, 2026, 11, 7, 9, 0), true},
		{"disabled", AutoCleanSettings{Frequency: AutoCleanWeekly, Hour: 10}, time.Time{}, armed, sunday.Add(time.Minute), false},
		{"armed after the time", s, time.Time{}, sunday.Add(time.Hour), sunday.Add(2 * time.Hour), false},
		{"never ran, armed before", s, time.Time{}, armed, sunday.Add(time.Minute), true},
	}
	for _, c := range cases {
		if got := AutoCleanDue(c.s, c.last, c.armedAt, c.now); got != c.want {
			t.Errorf("%s: due = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestAutoCleanDueOncePerPeriodAfterCatchUp(t *testing.T) {
	s := AutoCleanSettings{Enabled: true, Frequency: AutoCleanDaily, Hour: 10}
	armed := at(time.UTC, 2026, 11, 1, 0, 0)
	// App opens three days after a missed run: catch up once.
	open := at(time.UTC, 2026, 11, 20, 9, 0)
	last := at(time.UTC, 2026, 11, 17, 10, 1)
	if !AutoCleanDue(s, last, armed, open) {
		t.Fatal("missed run not caught up")
	}
	ranAt := open.Add(time.Minute)
	for _, now := range []time.Time{ranAt.Add(time.Minute), ranAt.Add(30 * time.Minute)} {
		if AutoCleanDue(s, ranAt, armed, now) {
			t.Fatalf("due again at %v in the same period", now)
		}
	}
	if !AutoCleanDue(s, ranAt, armed, at(time.UTC, 2026, 11, 20, 10, 5)) {
		t.Fatal("next period not due")
	}
}

func TestSameScheduleIgnoresIrrelevantFields(t *testing.T) {
	a := AutoCleanSettings{Enabled: true, Frequency: AutoCleanDaily, Hour: 9, Weekday: 2, Day: 5}
	b := a
	b.Weekday, b.Day, b.Sources = 4, 9, []string{"user_logs"}
	if !a.SameSchedule(b) {
		t.Fatal("daily schedules differ only in unused fields")
	}
	b.Hour = 8
	if a.SameSchedule(b) {
		t.Fatal("different hour is the same schedule")
	}
}

func TestAutoCleanLogKeepsTheNewestRuns(t *testing.T) {
	var l AutoCleanLog
	for i := range AutoCleanKeepRuns + 5 {
		l = l.Append(AutoCleanRun{AtMs: int64(i)})
	}
	if len(l.Runs) != AutoCleanKeepRuns || l.Runs[0].AtMs != 5 || l.Runs[len(l.Runs)-1].AtMs != AutoCleanKeepRuns+4 {
		t.Fatalf("runs kept: %d, first %d", len(l.Runs), l.Runs[0].AtMs)
	}
}

func TestAutoCleanNeverAllowsUserContentCommandsOrLookalikeIDs(t *testing.T) {
	bad := []string{"docker_prune", "brew_cleanup", "simulators_unavailable", "xcode_archives", "old_downloads",
		"large_old_files", "time_machine_snapshots", "simulator_runtimes", "android_emulators", "ollama_models",
		"lmstudio_models", "conda_clean", "duplicates", "", "../user_caches", "USER_CACHES", "user_caches ", "trash"}
	for _, id := range bad {
		if _, ok := AutoCleanSourceByID(id); ok {
			t.Errorf("%q is allowed", id)
		}
	}
	s := AutoCleanSettings{Enabled: true, Sources: append(bad, "user_caches", "user_caches")}.Normalized()
	if len(s.Sources) != 1 || s.Sources[0] != "user_caches" {
		t.Fatalf("normalized sources = %v, want [user_caches]", s.Sources)
	}
	for _, src := range AutoCleanSources() {
		if src.Kind == SourceRecommendation && (KindOf(RecommendationID(src.ID)) != KindTrash || HasItemCommands(RecommendationID(src.ID))) {
			t.Errorf("%s does not only move items to the Trash", src.ID)
		}
	}
}

func TestAutoCleanRunsOncePerPeriodAndCatchesUpOnlyWithinTheWindow(t *testing.T) {
	loc := time.FixedZone("x", 0)
	weekly := AutoCleanSettings{Enabled: true, Frequency: AutoCleanWeekly, Weekday: 0, Hour: 10}
	sunday := time.Date(2026, 11, 29, 10, 0, 0, 0, loc)
	armed := sunday.Add(-30 * 24 * time.Hour)
	if AutoCleanDue(weekly, sunday.Add(-7*24*time.Hour+time.Minute), armed, sunday.Add(-time.Minute)) {
		t.Fatal("due before the scheduled time")
	}
	if !AutoCleanDue(weekly, time.Time{}, armed, sunday) {
		t.Fatal("not due at the scheduled time")
	}
	if AutoCleanDue(weekly, sunday.Add(time.Minute), armed, sunday.Add(time.Hour)) {
		t.Fatal("due twice in the same period")
	}
	if AutoCleanDue(weekly, time.Time{}, sunday.Add(time.Second), sunday.Add(time.Hour)) {
		t.Fatal("due for a time before the schedule was armed")
	}
	monthly := AutoCleanSettings{Enabled: true, Frequency: AutoCleanMonthly, Day: 1, Hour: 10}
	longAgo := armed.Add(-90 * 24 * time.Hour)
	if AutoCleanDue(monthly, time.Time{}, longAgo, time.Date(2026, 11, 9, 10, 0, 1, 0, loc)) {
		t.Fatal("caught up a run missed by more than the catch-up window")
	}
	if !AutoCleanDue(monthly, time.Time{}, longAgo, time.Date(2026, 11, 7, 10, 0, 0, 0, loc)) {
		t.Fatal("did not catch up a run missed within the window")
	}
	// Tampered settings never panic.
	_ = AutoCleanDue(AutoCleanSettings{Enabled: true, Frequency: "bogus", Weekday: 99, Day: -5, Hour: 99, Minute: -1},
		time.Time{}, time.Time{}, sunday)
}
