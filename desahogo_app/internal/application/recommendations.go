package application

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
)

// Errors returned by RecommendationsService.Apply.
var (
	ErrUnknownRecommendation     = errors.New("unknown recommendation")
	ErrNotAnalyzed               = errors.New("recommendation needs a fresh analysis")
	ErrRecommendationUnavailable = errors.New("recommendation is not available")
	ErrPathNotRecommended        = errors.New("path is not part of the recommendation")
	ErrNothingSelected           = errors.New("no items selected")
	ErrApplyRunning              = errors.New("a recommendation is already being applied")
)

// Reason codes explaining why a recommendation is not available (or not actionable).
const (
	ReasonNotInstalled     = "not_installed"
	ReasonDaemonNotRunning = "daemon_not_running"
	ReasonNothingToClean   = "nothing_to_clean"
	ReasonNoPermission     = "no_permission"
	ReasonNoSnapshots      = "no_snapshots"
	ReasonTimeout          = "timeout"
	ReasonFailed           = "failed"
)

// Failure reasons for trash items re-checked right before they move.
const (
	ReasonMissingSinceAnalysis = "missing since the analysis"
	ReasonChangedSinceAnalysis = "changed since the analysis"
	ReasonNoLongerMatches      = "no longer matches the recommendation"
)

// RecommendationItem is one file or folder a recommendation affects.
type RecommendationItem struct {
	Path       string `json:"path"`
	Name       string `json:"name"`
	Bytes      int64  `json:"bytes"`
	ModifiedMs int64  `json:"modifiedMs"`
}

// Recommendation is one suggested action and what it would free.
type Recommendation struct {
	ID   domain.RecommendationID   `json:"id"`
	Kind domain.RecommendationKind `json:"kind"`
	// Bytes is the estimated space freed. Time Machine reports PurgeableBytes instead.
	Bytes int64                `json:"bytes"`
	Items []RecommendationItem `json:"items"`
	// Commands are the exact command lines run by a command recommendation.
	Commands   []string `json:"commands"`
	Permanent  bool     `json:"permanent"`
	NeedsAdmin bool     `json:"needsAdmin"`
	Available  bool     `json:"available"`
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
	FreedBytes int64          `json:"freedBytes"`
	Items      int            `json:"items"`
	Failures   []CleanFailure `json:"failures"`
	Ran        []string       `json:"ran"`
	UsedAdmin  bool           `json:"usedAdmin"`
}

// RecommendationsDeps groups the collaborators of RecommendationsService.
type RecommendationsDeps struct {
	Home   string
	Runner CommandRunner
	Admin  AdminRunner
	FS     FileSystem
	Meter  SizeMeter
	// LargeFiles walks the home folder looking for large old files.
	LargeFiles Walker
	Purgeable  PurgeableSpace
	Bin        TrashBin
	Now        func() time.Time
	// Timeouts for read-only command probes, file system detectors and applied actions.
	CommandTimeout time.Duration
	FileTimeout    time.Duration
	ApplyTimeout   time.Duration
}

// RecommendationsService finds what can be cleaned and applies it. Analysis is
// read-only; actions run only fixed commands or move items to the Trash.
type RecommendationsService struct {
	deps    RecommendationsDeps
	mu      sync.Mutex
	last    map[domain.RecommendationID]Recommendation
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
	id      domain.RecommendationID
	timeout time.Duration
	run     func(ctx context.Context) (Recommendation, error)
}

func (s *RecommendationsService) detectors() []detector {
	c, f := s.deps.CommandTimeout, s.deps.FileTimeout
	return []detector{
		{domain.RecDocker, c, s.detectDocker},
		{domain.RecHomebrew, c, s.detectHomebrew},
		{domain.RecSimulators, c, s.detectSimulators},
		{domain.RecDeviceSupport, f, s.detectDeviceSupport},
		{domain.RecXcodeArchives, f, s.detectArchives},
		{domain.RecOldDownloads, f, s.detectOldDownloads},
		{domain.RecLargeOldFiles, f, s.detectLargeOldFiles},
		{domain.RecTimeMachine, c, s.detectTimeMachine},
	}
}

// Analyze runs every detector concurrently. A failing or slow detector becomes
// an unavailable recommendation; it never fails the analysis.
func (s *RecommendationsService) Analyze(ctx context.Context) (RecommendationsReport, error) {
	ds := s.detectors()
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
		return RecommendationsReport{}, err
	}

	sort.SliceStable(recs, func(i, j int) bool { return recs[i].Bytes > recs[j].Bytes })
	rep := RecommendationsReport{Recommendations: recs, AnalyzedAtMs: s.deps.Now().UnixMilli()}
	last := make(map[domain.RecommendationID]Recommendation, len(recs))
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

type detectorResult struct {
	rec Recommendation
	err error
}

func (s *RecommendationsService) runDetector(parent context.Context, d detector) Recommendation {
	base := Recommendation{ID: d.id, Kind: domain.KindOf(d.id), Items: []RecommendationItem{}, Commands: []string{},
		Snapshots: []string{}, Permanent: domain.KindOf(d.id) == domain.KindCommand}
	if cmd, ok := domain.ActionCommand(d.id); ok {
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
	rid := domain.RecommendationID(id)
	known := false
	for _, k := range domain.AllRecommendationIDs() {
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
	rec, ok := s.last[rid]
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
	case rec.Kind == domain.KindTrash:
		res, err = s.applyTrash(ctx, rec, paths)
	case len(paths) > 0:
		return RecommendationResult{}, fmt.Errorf("%w: %s takes no paths", ErrPathNotRecommended, id)
	case rid == domain.RecTimeMachine:
		res, err = s.applySnapshots(ctx, rec)
	default:
		res, err = s.applyCommand(ctx, rec)
	}
	if err != nil {
		return RecommendationResult{}, err
	}
	s.mu.Lock()
	delete(s.last, rid) // the estimate is stale: a new analysis is required
	s.mu.Unlock()
	return res, nil
}

func (s *RecommendationsService) applyTrash(ctx context.Context, rec Recommendation, paths []string) (RecommendationResult, error) {
	if len(paths) == 0 {
		return RecommendationResult{}, ErrNothingSelected
	}
	byPath := make(map[string]RecommendationItem, len(rec.Items))
	for _, it := range rec.Items {
		byPath[it.Path] = it
	}
	selected := make([]RecommendationItem, 0, len(paths))
	seen := map[string]bool{}
	for _, p := range paths {
		clean := filepath.Clean(p)
		it, ok := byPath[clean]
		if !ok || clean != p {
			return RecommendationResult{}, fmt.Errorf("%w: %s", ErrPathNotRecommended, p)
		}
		if !domain.IsSafeToTrash(s.deps.Home, clean) {
			return RecommendationResult{}, fmt.Errorf("%w: %s", ErrUnsafePath, p)
		}
		if !seen[clean] {
			seen[clean] = true
			selected = append(selected, it)
		}
	}

	res := RecommendationResult{Failures: []CleanFailure{}, Ran: []string{}}
	for _, it := range selected {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		if reason := s.recheck(rec.ID, it); reason != "" {
			res.Failures = append(res.Failures, CleanFailure{Path: it.Path, Reason: reason})
			continue
		}
		if err := s.deps.Bin.Trash(it.Path); err != nil {
			res.Failures = append(res.Failures, CleanFailure{Path: it.Path, Reason: err.Error()})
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
func (s *RecommendationsService) recheck(id domain.RecommendationID, it RecommendationItem) string {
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
	case domain.RecOldDownloads:
		accessed := meta.Accessed
		if meta.IsDir {
			accessed = time.Time{} // same rule as the detector
		}
		matches = domain.IsStale(meta.Modified, accessed, now, domain.OldDownloadsAge)
	case domain.RecXcodeArchives:
		matches = meta.IsDir && now.Sub(meta.Modified) >= domain.OldArchivesAge
	case domain.RecLargeOldFiles:
		matches = !meta.IsDir && now.Sub(meta.Modified) >= domain.LargeOldFilesAge
	}
	if !matches {
		return ReasonNoLongerMatches
	}
	return ""
}

func (s *RecommendationsService) applyCommand(ctx context.Context, rec Recommendation) (RecommendationResult, error) {
	cmd, ok := domain.ActionCommand(rec.ID)
	if !ok {
		return RecommendationResult{}, fmt.Errorf("%w: %s", ErrUnknownRecommendation, rec.ID)
	}
	ctx, cancel := context.WithTimeout(ctx, s.deps.ApplyTimeout)
	defer cancel()
	if out, err := s.deps.Runner.Run(ctx, cmd); err != nil {
		return RecommendationResult{}, fmt.Errorf("%s: %s", cmd.Display(), firstLine(out.Stderr, err))
	}
	return RecommendationResult{FreedBytes: rec.Bytes, Items: 1, Failures: []CleanFailure{}, Ran: []string{cmd.Display()}}, nil
}

// applySnapshots deletes each snapshot as the user, then retries the ones macOS
// refused for lack of privileges in a single administrator prompt.
func (s *RecommendationsService) applySnapshots(ctx context.Context, rec Recommendation) (RecommendationResult, error) {
	cmds := make([]domain.Command, 0, len(rec.Snapshots))
	for _, d := range rec.Snapshots {
		cmd, err := domain.DeleteSnapshotCommand(d)
		if err != nil {
			return RecommendationResult{}, err
		}
		cmds = append(cmds, cmd)
	}
	ctx, cancel := context.WithTimeout(ctx, s.deps.ApplyTimeout)
	defer cancel()

	res := RecommendationResult{Failures: []CleanFailure{}, Ran: []string{}}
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
		if ctx.Err() == nil && domain.IsSnapshotPermissionRefusal(out.Stderr+"\n"+out.Stdout) {
			refused = append(refused, rec.Snapshots[i])
			continue
		}
		msg := out.Stderr
		if strings.TrimSpace(msg) == "" {
			msg = out.Stdout
		}
		res.Failures = append(res.Failures, CleanFailure{Path: rec.Snapshots[i], Reason: firstLine(msg, err)})
	}
	if len(refused) == 0 {
		return res, nil
	}
	script, err := domain.AdminDeleteSnapshotsScript(refused)
	if err != nil {
		return RecommendationResult{}, err
	}
	if err := s.deps.Admin.RunScriptAsAdmin(ctx, script); err != nil {
		for _, d := range refused {
			res.Failures = append(res.Failures, CleanFailure{Path: d, Reason: err.Error()})
		}
		return res, nil
	}
	res.UsedAdmin = true
	res.Items += len(refused)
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
