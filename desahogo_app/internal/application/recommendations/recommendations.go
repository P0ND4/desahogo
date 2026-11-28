package recommendations

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/cleanup"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/recommendation"
)

// Errors returned by RecommendationsService.Apply.
var (
	ErrUnknownRecommendation     = errors.New("unknown recommendation")
	ErrNotAnalyzed               = errors.New("recommendation needs a fresh analysis")
	ErrRecommendationUnavailable = errors.New("recommendation is not available")
	ErrPathNotRecommended        = errors.New("path is not part of the recommendation")
	ErrApplyRunning              = errors.New("a recommendation is already being applied")
	// ErrNotTrashRecommendation: the Trash-only entry points refuse command recommendations.
	ErrNotTrashRecommendation = errors.New("recommendation does not move items to the Trash")
)

// Reason codes explaining why a recommendation is not available (or not actionable).
const (
	ReasonNotInstalled     = "not_installed"
	ReasonDaemonNotRunning = "daemon_not_running"
	ReasonNothingToClean   = "nothing_to_clean"
	ReasonNoPermission     = "no_permission"
	ReasonNoSnapshots      = "no_snapshots"
	// ReasonServerNotRunning: the tool is installed but its background server is not running.
	ReasonServerNotRunning = "server_not_running"
	ReasonTimeout          = "timeout"
	ReasonFailed           = "failed"
)

// Failure reasons for trash items re-checked right before they move.
const (
	ReasonMissingSinceAnalysis = "missing since the analysis"
	ReasonChangedSinceAnalysis = "changed since the analysis"
	ReasonNoLongerMatches      = "no longer matches the recommendation"
	ReasonAppRunning           = "the app is running; quit it first"
)

// Item notes: codes the interface explains next to an item.
const (
	// NoteNewestRuntime: the newest simulator runtime of its platform, unselected by default.
	NoteNewestRuntime = "newest_runtime"
	// NoteEmulator: an Android emulator (virtual device), unselected by default.
	NoteEmulator = "emulator"
	// NoteRedownload: the packages are downloaded again by the next build.
	NoteRedownload = "redownload"
	// NoteAppRunning: the app using this cache is open, so it starts unselected.
	NoteAppRunning = "app_running"
)

// RecommendationItem is one file or folder a recommendation affects.
type RecommendationItem struct {
	Path       string `json:"path"`
	Name       string `json:"name"`
	Bytes      int64  `json:"bytes"`
	ModifiedMs int64  `json:"modifiedMs"`
	// Group puts related items together: a project folder, a tool or an app name.
	Group string `json:"group"`
	// LastUsedMs is when the item (or its project) was last used, when known.
	LastUsedMs int64 `json:"lastUsedMs"`
	// Command is the exact command that removes this item, for per-item commands.
	Command string `json:"command"`
	// Deselected items start unselected; the user opts in.
	Deselected bool `json:"deselected"`
	// Note is a code (Note*) explaining something about the item.
	Note string `json:"note"`
}

// Recommendation is one suggested action and what it would free.
type Recommendation struct {
	ID   recommendation.RecommendationID   `json:"id"`
	Kind recommendation.RecommendationKind `json:"kind"`
	// Bytes is the estimated space freed. Time Machine reports PurgeableBytes instead.
	Bytes int64                `json:"bytes"`
	Items []RecommendationItem `json:"items"`
	// Commands are the exact command lines run by a command recommendation.
	Commands []string `json:"commands"`
	// Selectable recommendations act only on the items the user selects.
	Selectable bool `json:"selectable"`
	Permanent  bool `json:"permanent"`
	NeedsAdmin bool `json:"needsAdmin"`
	Available  bool `json:"available"`
	// Actionable is false when the recommendation is informational only.
	Actionable bool `json:"actionable"`
	// Reason is a code (Reason*) set when not available or not actionable.
	Reason string `json:"reason"`
	// Detail is the raw error behind Reason, if any.
	Detail         string   `json:"detail"`
	Snapshots      []string `json:"snapshots"`
	PurgeableBytes int64    `json:"purgeableBytes"`
}

// RecommendationsReport is the result of an analysis.
type RecommendationsReport struct {
	Recommendations []Recommendation `json:"recommendations"`
	// TotalBytes adds up every available, actionable estimate.
	TotalBytes   int64 `json:"totalBytes"`
	AnalyzedAtMs int64 `json:"analyzedAtMs"`
}

// RecommendationResult summarizes an applied recommendation.
type RecommendationResult struct {
	FreedBytes int64                `json:"freedBytes"`
	Items      int                  `json:"items"`
	Failures   []ports.CleanFailure `json:"failures"`
	Ran        []string             `json:"ran"`
	UsedAdmin  bool                 `json:"usedAdmin"`
}

// RecommendationsDeps groups the collaborators of RecommendationsService.
type RecommendationsDeps struct {
	Home   string
	Runner ports.CommandRunner
	Admin  ports.AdminRunner
	FS     ports.FileSystem
	// Files reads project manifests (package.json and the like). Optional:
	// without it, nothing that depends on a manifest's content is offered.
	Files ports.FileReader
	Meter ports.SizeMeter
	// LargeFiles walks the home folder looking for large old files.
	LargeFiles ports.Walker
	Purgeable  ports.PurgeableSpace
	Bin        ports.TrashBin
	// Processes, when set, tells which apps are running (app caches are not
	// offered while their app is open).
	Processes ports.ProcessLister
	Now       func() time.Time
	// Timeouts for read-only command probes, file system detectors and applied actions.
	CommandTimeout time.Duration
	FileTimeout    time.Duration
	ApplyTimeout   time.Duration
}

// RecommendationsService finds what can be cleaned and applies it. Analysis is
// read-only; actions run only fixed commands or move items to the Trash.
type RecommendationsService struct {
	deps RecommendationsDeps
	mu   sync.Mutex
	// last is the analysis the app shows (Analyze); auto is the automatic
	// cleanup's own (AnalyzeTrash), so a run never changes what the app shows.
	last    map[recommendation.RecommendationID]Recommendation
	auto    map[recommendation.RecommendationID]Recommendation
	applyMu sync.Mutex
}

// NewRecommendationsService wires the recommendations use case.
func NewRecommendationsService(d RecommendationsDeps) *RecommendationsService {
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.CommandTimeout <= 0 {
		d.CommandTimeout = 20 * time.Second
	}
	if d.FileTimeout <= 0 {
		d.FileTimeout = 90 * time.Second
	}
	if d.ApplyTimeout <= 0 {
		d.ApplyTimeout = 15 * time.Minute
	}
	return &RecommendationsService{deps: d}
}

// unavailableError marks a detector result that cannot be offered.
type unavailableError struct{ reason, detail string }

func (e unavailableError) Error() string { return e.reason + ": " + e.detail }

func unavailable(reason, detail string) error { return unavailableError{reason, detail} }

type detector struct {
	id      recommendation.RecommendationID
	timeout time.Duration
	run     func(ctx context.Context) (Recommendation, error)
}

func (s *RecommendationsService) detectors() []detector {
	c, f := s.deps.CommandTimeout, s.deps.FileTimeout
	return []detector{
		{recommendation.RecDocker, c, s.detectDocker},
		{recommendation.RecHomebrew, c, s.detectHomebrew},
		{recommendation.RecSimulators, c, s.detectSimulators},
		{recommendation.RecDeviceSupport, f, s.detectDeviceSupport},
		{recommendation.RecXcodeArchives, f, s.detectArchives},
		{recommendation.RecOldDownloads, f, s.detectOldDownloads},
		{recommendation.RecLargeOldFiles, f, s.detectLargeOldFiles},
		{recommendation.RecTimeMachine, c, s.detectTimeMachine},
		{recommendation.RecForgottenProjects, f, s.detectForgottenProjects},
		{recommendation.RecSimRuntimes, c, s.detectSimRuntimes},
		{recommendation.RecAndroid, f, s.detectAndroid},
		{recommendation.RecOllama, c, s.detectOllama},
		{recommendation.RecLMStudio, f, s.detectLMStudio},
		{recommendation.RecPackageCaches, f, s.detectPackageCaches},
		{recommendation.RecConda, f, s.detectConda},
		{recommendation.RecAppCaches, f, s.detectAppCaches},
	}
}

// Analyze runs every detector concurrently. A failing or slow detector becomes
// an unavailable recommendation; it never fails the analysis.
func (s *RecommendationsService) Analyze(ctx context.Context) (RecommendationsReport, error) {
	recs, err := s.runDetectors(ctx, s.detectors())
	if err != nil {
		return RecommendationsReport{}, err
	}

	sort.SliceStable(recs, func(i, j int) bool { return recs[i].Bytes > recs[j].Bytes })
	rep := RecommendationsReport{Recommendations: recs, AnalyzedAtMs: s.deps.Now().UnixMilli()}
	last := make(map[recommendation.RecommendationID]Recommendation, len(recs))
	for _, r := range recs {
		last[r.ID] = r
		if r.Available && r.Actionable {
			rep.TotalBytes += r.Bytes
		}
	}
	s.mu.Lock()
	s.last = last
	s.mu.Unlock()
	return rep, nil
}

// AnalyzeTrash runs only the detectors of the given Trash recommendations;
// command recommendations are ignored and none of their probes run. The
// results are kept apart from the app's analysis, so ApplyAnalyzedTrash checks
// paths against them and the app's analysis stays as the user saw it.
func (s *RecommendationsService) AnalyzeTrash(ctx context.Context, ids []recommendation.RecommendationID) ([]Recommendation, error) {
	want := map[recommendation.RecommendationID]bool{}
	for _, id := range ids {
		want[id] = recommendation.KindOf(id) == recommendation.KindTrash
	}
	var ds []detector
	for _, d := range s.detectors() {
		if want[d.id] {
			ds = append(ds, d)
		}
	}
	recs, err := s.runDetectors(ctx, ds)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	if s.auto == nil {
		s.auto = map[recommendation.RecommendationID]Recommendation{}
	}
	for _, r := range recs {
		s.auto[r.ID] = r
	}
	s.mu.Unlock()
	return recs, nil
}

func (s *RecommendationsService) runDetectors(ctx context.Context, ds []detector) ([]Recommendation, error) {
	recs := make([]Recommendation, len(ds))
	var wg sync.WaitGroup
	for i, d := range ds {
		wg.Add(1)
		go func() {
			defer wg.Done()
			recs[i] = s.runDetector(ctx, d)
		}()
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return recs, nil
}

type detectorResult struct {
	rec Recommendation
	err error
}

func (s *RecommendationsService) runDetector(parent context.Context, d detector) Recommendation {
	base := Recommendation{ID: d.id, Kind: recommendation.KindOf(d.id), Items: []RecommendationItem{}, Commands: []string{},
		Snapshots: []string{}, Permanent: recommendation.KindOf(d.id) == recommendation.KindCommand,
		Selectable: recommendation.KindOf(d.id) == recommendation.KindTrash || recommendation.HasItemCommands(d.id)}
	if cmd, ok := recommendation.ActionCommand(d.id); ok {
		base.Commands = []string{cmd.Display()}
	}

	ctx, cancel := context.WithTimeout(parent, d.timeout)
	defer cancel()
	done := make(chan detectorResult, 1)
	go func() {
		defer func() {
			if p := recover(); p != nil {
				done <- detectorResult{err: unavailable(ReasonFailed, fmt.Sprint(p))}
			}
		}()
		rec, err := d.run(ctx)
		done <- detectorResult{rec, err}
	}()

	var res detectorResult
	select {
	case res = <-done:
	case <-ctx.Done():
		res = detectorResult{err: ctx.Err()}
	}
	if res.err == nil && ctx.Err() != nil {
		res.err = ctx.Err()
	}
	if res.err != nil {
		base.Available = false
		var u unavailableError
		switch {
		case errors.As(res.err, &u):
			base.Reason, base.Detail = u.reason, u.detail
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			base.Reason, base.Detail = ReasonTimeout, "took longer than "+d.timeout.String()
		default:
			base.Reason, base.Detail = ReasonFailed, res.err.Error()
		}
		return base
	}

	r := res.rec
	base.Bytes, base.NeedsAdmin, base.Reason = r.Bytes, r.NeedsAdmin, r.Reason
	base.Snapshots, base.PurgeableBytes = nonNil(r.Snapshots), r.PurgeableBytes
	if r.Items != nil {
		base.Items = r.Items
	}
	if r.Commands != nil {
		base.Commands = r.Commands
	}
	base.Available, base.Actionable = true, r.Reason == ""
	return base
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// Apply runs a recommendation found by the last analysis. Trash recommendations
// move only the given paths, which must belong to that analysis; command
// recommendations take no paths and run their fixed command.
func (s *RecommendationsService) Apply(ctx context.Context, id string, paths []string) (RecommendationResult, error) {
	return s.apply(ctx, &s.last, id, paths)
}

// apply runs a recommendation of the analysis held in snap and then drops it
// from that analysis.
func (s *RecommendationsService) apply(ctx context.Context, snap *map[recommendation.RecommendationID]Recommendation,
	id string, paths []string) (RecommendationResult, error) {
	rid := recommendation.RecommendationID(id)
	known := false
	for _, k := range recommendation.AllRecommendationIDs() {
		known = known || k == rid
	}
	if !known {
		return RecommendationResult{}, fmt.Errorf("%w: %q", ErrUnknownRecommendation, id)
	}
	if !s.applyMu.TryLock() {
		return RecommendationResult{}, ErrApplyRunning
	}
	defer s.applyMu.Unlock()

	s.mu.Lock()
	rec, ok := (*snap)[rid]
	s.mu.Unlock()
	if !ok {
		return RecommendationResult{}, fmt.Errorf("%w: %s", ErrNotAnalyzed, id)
	}
	if !rec.Available || !rec.Actionable {
		return RecommendationResult{}, fmt.Errorf("%w: %s", ErrRecommendationUnavailable, id)
	}

	var (
		res RecommendationResult
		err error
	)
	switch {
	case rec.Kind == recommendation.KindTrash:
		res, err = s.applyTrash(ctx, rec, paths)
	case recommendation.HasItemCommands(rid):
		res, err = s.applyItemCommands(ctx, rec, paths)
	case len(paths) > 0:
		return RecommendationResult{}, fmt.Errorf("%w: %s takes no paths", ErrPathNotRecommended, id)
	case rid == recommendation.RecTimeMachine:
		res, err = s.applySnapshots(ctx, rec)
	default:
		res, err = s.applyCommand(ctx, rec)
	}
	if err != nil {
		return RecommendationResult{}, err
	}
	s.mu.Lock()
	delete(*snap, rid) // the estimate is stale: a new analysis is required
	s.mu.Unlock()
	return res, nil
}

// ApplyTrash applies a Trash recommendation only: it moves the given analyzed
// items to the Trash with the same checks as Apply, and refuses every command
// recommendation before anything runs.
func (s *RecommendationsService) ApplyTrash(ctx context.Context, id string, paths []string) (RecommendationResult, error) {
	return s.applyTrashFrom(ctx, &s.last, id, paths)
}

// ApplyAnalyzedTrash is ApplyTrash against the analysis of AnalyzeTrash, for
// the automatic cleanup. The app's analysis is not used or changed.
func (s *RecommendationsService) ApplyAnalyzedTrash(ctx context.Context, id string, paths []string) (RecommendationResult, error) {
	return s.applyTrashFrom(ctx, &s.auto, id, paths)
}

func (s *RecommendationsService) applyTrashFrom(ctx context.Context, snap *map[recommendation.RecommendationID]Recommendation,
	id string, paths []string) (RecommendationResult, error) {
	rid := recommendation.RecommendationID(id)
	if recommendation.KindOf(rid) != recommendation.KindTrash || recommendation.HasItemCommands(rid) {
		return RecommendationResult{}, fmt.Errorf("%w: %s", ErrNotTrashRecommendation, id)
	}
	return s.apply(ctx, snap, id, paths)
}

// selectItems returns the analyzed items matching keys, in order and without
// duplicates. Every key must be an item of the analysis, exactly.
func selectItems(rec Recommendation, keys []string) ([]RecommendationItem, error) {
	if len(keys) == 0 {
		return nil, ports.ErrNothingSelected
	}
	byKey := make(map[string]RecommendationItem, len(rec.Items))
	for _, it := range rec.Items {
		byKey[it.Path] = it
	}
	selected := make([]RecommendationItem, 0, len(keys))
	seen := map[string]bool{}
	for _, k := range keys {
		it, ok := byKey[k]
		if !ok {
			return nil, fmt.Errorf("%w: %s", ErrPathNotRecommended, k)
		}
		if !seen[k] {
			seen[k] = true
			selected = append(selected, it)
		}
	}
	return selected, nil
}

func (s *RecommendationsService) applyTrash(ctx context.Context, rec Recommendation, paths []string) (RecommendationResult, error) {
	for _, p := range paths {
		if filepath.Clean(p) != p {
			return RecommendationResult{}, fmt.Errorf("%w: %s", ErrPathNotRecommended, p)
		}
	}
	selected, err := selectItems(rec, paths)
	if err != nil {
		return RecommendationResult{}, err
	}
	for _, it := range selected {
		if !cleanup.IsSafeToTrash(s.deps.Home, it.Path) {
			return RecommendationResult{}, fmt.Errorf("%w: %s", ports.ErrUnsafePath, it.Path)
		}
	}

	res := RecommendationResult{Failures: []ports.CleanFailure{}, Ran: []string{}}
	for _, it := range selected {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		if reason := s.recheck(rec.ID, it); reason != "" {
			res.Failures = append(res.Failures, ports.CleanFailure{Path: it.Path, Reason: reason})
			continue
		}
		if err := s.deps.Bin.Trash(it.Path); err != nil {
			res.Failures = append(res.Failures, ports.CleanFailure{Path: it.Path, Reason: err.Error()})
			continue
		}
		res.FreedBytes += it.Bytes
		res.Items++
	}
	return res, nil
}

// recheck looks at an item again right before it moves to the Trash. It
// returns a failure reason when the item is gone, was modified since the
// analysis, or no longer meets the recommendation's criteria; "" means go.
func (s *RecommendationsService) recheck(id recommendation.RecommendationID, it RecommendationItem) string {
	meta, err := s.deps.FS.Stat(it.Path)
	if err != nil {
		return ReasonMissingSinceAnalysis
	}
	if meta.Modified.UnixMilli() != it.ModifiedMs {
		return ReasonChangedSinceAnalysis
	}
	now := s.deps.Now()
	matches := true
	switch id {
	case recommendation.RecOldDownloads:
		accessed := meta.Accessed
		if meta.IsDir {
			accessed = time.Time{} // same rule as the detector
		}
		matches = recommendation.IsStale(meta.Modified, accessed, now, recommendation.OldDownloadsAge)
	case recommendation.RecXcodeArchives:
		matches = meta.IsDir && now.Sub(meta.Modified) >= recommendation.OldArchivesAge
	case recommendation.RecLargeOldFiles:
		matches = !meta.IsDir && now.Sub(meta.Modified) >= recommendation.LargeOldFilesAge
	case recommendation.RecForgottenProjects:
		matches = s.stillForgotten(it.Path)
	case recommendation.RecAppCaches:
		if s.appRunning(context.Background(), it.Group) {
			return ReasonAppRunning
		}
	}
	if !matches {
		return ReasonNoLongerMatches
	}
	return ""
}

func (s *RecommendationsService) applyCommand(ctx context.Context, rec Recommendation) (RecommendationResult, error) {
	cmd, ok := recommendation.ActionCommand(rec.ID)
	if !ok {
		return RecommendationResult{}, fmt.Errorf("%w: %s", ErrUnknownRecommendation, rec.ID)
	}
	ctx, cancel := context.WithTimeout(ctx, s.deps.ApplyTimeout)
	defer cancel()
	if out, err := s.deps.Runner.Run(ctx, cmd); err != nil {
		return RecommendationResult{}, fmt.Errorf("%s: %s", cmd.Display(), firstLine(out.Stderr, err))
	}
	return RecommendationResult{FreedBytes: rec.Bytes, Items: 1, Failures: []ports.CleanFailure{}, Ran: []string{cmd.Display()}}, nil
}

// applySnapshots deletes each snapshot as the user, then retries the ones macOS
// refused for lack of privileges in a single administrator prompt.
func (s *RecommendationsService) applySnapshots(ctx context.Context, rec Recommendation) (RecommendationResult, error) {
	cmds := make([]recommendation.Command, 0, len(rec.Snapshots))
	for _, d := range rec.Snapshots {
		cmd, err := recommendation.DeleteSnapshotCommand(d)
		if err != nil {
			return RecommendationResult{}, err
		}
		cmds = append(cmds, cmd)
	}
	ctx, cancel := context.WithTimeout(ctx, s.deps.ApplyTimeout)
	defer cancel()

	res := RecommendationResult{Failures: []ports.CleanFailure{}, Ran: []string{}}
	var refused []string
	for i, cmd := range cmds {
		res.Ran = append(res.Ran, cmd.Display())
		out, err := s.deps.Runner.Run(ctx, cmd)
		if err == nil {
			res.Items++
			continue
		}
		// Only a privilege refusal is worth an administrator prompt; anything
		// else (snapshot already gone, timeout) is reported as is.
		if ctx.Err() == nil && recommendation.IsSnapshotPermissionRefusal(out.Stderr+"\n"+out.Stdout) {
			refused = append(refused, rec.Snapshots[i])
			continue
		}
		msg := out.Stderr
		if strings.TrimSpace(msg) == "" {
			msg = out.Stdout
		}
		res.Failures = append(res.Failures, ports.CleanFailure{Path: rec.Snapshots[i], Reason: firstLine(msg, err)})
	}
	if len(refused) == 0 {
		return res, nil
	}
	script, err := recommendation.AdminDeleteSnapshotsScript(refused)
	if err != nil {
		return RecommendationResult{}, err
	}
	if err := s.deps.Admin.RunScriptAsAdmin(ctx, script); err != nil {
		for _, d := range refused {
			res.Failures = append(res.Failures, ports.CleanFailure{Path: d, Reason: err.Error()})
		}
		return res, nil
	}
	res.UsedAdmin = true
	res.Items += len(refused)
	return res, nil
}

// applyItemCommands runs the fixed command of each selected item, one by one.
// Commands are rebuilt from validated keys; nothing comes from the frontend.
func (s *RecommendationsService) applyItemCommands(ctx context.Context, rec Recommendation, keys []string) (RecommendationResult, error) {
	selected, err := selectItems(rec, keys)
	if err != nil {
		return RecommendationResult{}, err
	}
	cmds := make([]recommendation.Command, 0, len(selected))
	for _, it := range selected {
		cmd, err := recommendation.ItemCommand(rec.ID, it.Path)
		if err != nil {
			return RecommendationResult{}, err
		}
		cmds = append(cmds, cmd)
	}
	ctx, cancel := context.WithTimeout(ctx, s.deps.ApplyTimeout)
	defer cancel()
	res := RecommendationResult{Failures: []ports.CleanFailure{}, Ran: []string{}}
	for i, cmd := range cmds {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		res.Ran = append(res.Ran, cmd.Display())
		out, err := s.deps.Runner.Run(ctx, cmd)
		if err != nil {
			msg := out.Stderr
			if strings.TrimSpace(msg) == "" {
				msg = out.Stdout
			}
			res.Failures = append(res.Failures, ports.CleanFailure{Path: selected[i].Path, Reason: firstLine(msg, err)})
			continue
		}
		res.FreedBytes += selected[i].Bytes
		res.Items++
	}
	return res, nil
}

func firstLine(stderr string, err error) string {
	for _, l := range strings.Split(stderr, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			return l
		}
	}
	return err.Error()
}
