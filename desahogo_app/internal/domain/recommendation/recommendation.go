package recommendation

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// RecommendationID identifies one recommendation. The frontend only ever sends
// these IDs back; every command is built here from a fixed allowlist.
type RecommendationID string

// Every recommendation Desahogo knows about.
const (
	RecDocker        RecommendationID = "docker_prune"
	RecHomebrew      RecommendationID = "brew_cleanup"
	RecSimulators    RecommendationID = "simulators_unavailable"
	RecDeviceSupport RecommendationID = "xcode_device_support"
	RecXcodeArchives RecommendationID = "xcode_archives"
	RecOldDownloads  RecommendationID = "old_downloads"
	RecLargeOldFiles RecommendationID = "large_old_files"
	RecTimeMachine   RecommendationID = "time_machine_snapshots"

	RecForgottenProjects RecommendationID = "forgotten_projects"
	RecSimRuntimes       RecommendationID = "simulator_runtimes"
	RecAndroid           RecommendationID = "android_emulators"
	RecOllama            RecommendationID = "ollama_models"
	RecLMStudio          RecommendationID = "lmstudio_models"
	RecPackageCaches     RecommendationID = "package_caches"
	RecConda             RecommendationID = "conda_clean"
	RecAppCaches         RecommendationID = "app_caches"
)

// RecommendationKind says how a recommendation frees space.
type RecommendationKind string

const (
	// KindCommand runs an official cleanup command. It deletes permanently.
	KindCommand RecommendationKind = "command"
	// KindTrash moves user-selected items to the Trash.
	KindTrash RecommendationKind = "trash"
)

// Thresholds used by the file-based recommendations.
const (
	OldDownloadsAge   = 90 * 24 * time.Hour
	OldArchivesAge    = 180 * 24 * time.Hour
	LargeOldFilesAge  = 180 * 24 * time.Hour
	LargeFileMinBytes = 500 * 1000 * 1000
)

// AllRecommendationIDs lists every recommendation in a stable order.
func AllRecommendationIDs() []RecommendationID {
	return []RecommendationID{RecDocker, RecHomebrew, RecSimulators, RecDeviceSupport, RecXcodeArchives,
		RecOldDownloads, RecLargeOldFiles, RecTimeMachine, RecForgottenProjects, RecSimRuntimes, RecAndroid,
		RecOllama, RecLMStudio, RecPackageCaches, RecConda, RecAppCaches}
}

// KindOf returns how a recommendation frees space.
func KindOf(id RecommendationID) RecommendationKind {
	switch id {
	case RecDeviceSupport, RecXcodeArchives, RecOldDownloads, RecLargeOldFiles, RecForgottenProjects, RecAndroid,
		RecLMStudio, RecPackageCaches, RecAppCaches:
		return KindTrash
	default:
		return KindCommand
	}
}

// Command is an executable and its argument array. It is never run through a shell.
type Command struct {
	Name string
	Args []string
	// Env holds extra KEY=VALUE pairs added to the environment.
	Env []string
}

// Display is the command line shown to the user before it runs.
func (c Command) Display() string {
	return strings.Join(append([]string{c.Name}, c.Args...), " ")
}

var brewEnv = []string{"HOMEBREW_NO_AUTO_UPDATE=1", "HOMEBREW_NO_ENV_HINTS=1"}

// BrewEnv returns the environment Homebrew runs with (no auto update, no hints).
func BrewEnv() []string { return append([]string(nil), brewEnv...) }

// ActionCommand returns the fixed cleanup command of a command recommendation.
// Time Machine snapshots use DeleteSnapshotCommand and recommendations with
// per-item commands use ItemCommand instead.
func ActionCommand(id RecommendationID) (Command, bool) {
	switch id {
	case RecDocker:
		return Command{Name: "docker", Args: []string{"system", "prune", "-f"}}, true
	case RecHomebrew:
		return Command{Name: "brew", Args: []string{"cleanup"}, Env: BrewEnv()}, true
	case RecSimulators:
		return Command{Name: "xcrun", Args: []string{"simctl", "delete", "unavailable"}}, true
	case RecConda:
		return Command{Name: "conda", Args: []string{"clean", "--all", "--yes"}}, true
	}
	return Command{}, false
}

// ErrInvalidSnapshotDate is returned for a snapshot date that is not YYYY-MM-DD-HHMMSS.
var ErrInvalidSnapshotDate = errors.New("invalid snapshot date")

var snapshotDateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-\d{6}$`)

// IsValidSnapshotDate reports whether s is a Time Machine snapshot date.
func IsValidSnapshotDate(s string) bool { return snapshotDateRe.MatchString(s) }

// DeleteSnapshotCommand deletes one local Time Machine snapshot by date.
func DeleteSnapshotCommand(date string) (Command, error) {
	if !IsValidSnapshotDate(date) {
		return Command{}, fmt.Errorf("%w: %q", ErrInvalidSnapshotDate, date)
	}
	return Command{Name: "tmutil", Args: []string{"deletelocalsnapshots", date}}, nil
}

// snapshotPermissionMarkers are tmutil messages meaning the user may not delete
// a snapshot but an administrator could. A Full Disk Access refusal is not one:
// running as root does not grant it.
var snapshotPermissionMarkers = []string{
	"must be run as root",
	"requires root privileges",
	"insufficient privileges",
	"operation not permitted",
	"permission denied",
}

// IsSnapshotPermissionRefusal reports whether tmutil output says the delete was
// refused for lack of privileges, the only case worth an administrator prompt.
func IsSnapshotPermissionRefusal(output string) bool {
	o := strings.ToLower(output)
	if strings.Contains(o, "full disk access") {
		return false
	}
	for _, m := range snapshotPermissionMarkers {
		if strings.Contains(o, m) {
			return true
		}
	}
	return false
}

// AdminDeleteSnapshotsScript is the shell script run with administrator
// privileges when macOS refuses to delete snapshots as the user. It contains
// only fixed text and validated dates.
func AdminDeleteSnapshotsScript(dates []string) (string, error) {
	if len(dates) == 0 {
		return "", fmt.Errorf("%w: no dates", ErrInvalidSnapshotDate)
	}
	parts := make([]string, 0, len(dates))
	for _, d := range dates {
		if !IsValidSnapshotDate(d) {
			return "", fmt.Errorf("%w: %q", ErrInvalidSnapshotDate, d)
		}
		parts = append(parts, "/usr/bin/tmutil deletelocalsnapshots "+d)
	}
	return strings.Join(parts, "; "), nil
}

var tmSnapshotRe = regexp.MustCompile(`^com\.apple\.TimeMachine\.(\d{4}-\d{2}-\d{2}-\d{6})(?:\.local)?$`)

// ParseTimeMachineSnapshots extracts the dates of the local Time Machine
// snapshots in `tmutil listlocalsnapshots /` output. Other snapshots (macOS
// updates) are ignored.
func ParseTimeMachineSnapshots(out string) []string {
	dates := []string{}
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		if m := tmSnapshotRe.FindStringSubmatch(strings.TrimSpace(sc.Text())); m != nil {
			dates = append(dates, m[1])
		}
	}
	return dates
}

var sizeRe = regexp.MustCompile(`^([0-9]+(?:\.[0-9]+)?)\s*([kKMGTP]?i?B)`)

func parseSize(s string, base float64) int64 {
	m := sizeRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return 0
	}
	v, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0
	}
	exp := strings.Index("BKMGTP", strings.ToUpper(m[2][:1]))
	if exp < 0 {
		exp = 0
	}
	for i := 0; i < exp; i++ {
		v *= base
	}
	return int64(v + 0.5)
}

// ParseDockerSize parses Docker's decimal sizes such as "10.81GB (98%)".
func ParseDockerSize(s string) int64 { return parseSize(s, 1000) }

// SumDockerSizes adds one Docker size per line.
func SumDockerSizes(out string) int64 {
	var total int64
	for _, line := range strings.Split(out, "\n") {
		total += ParseDockerSize(line)
	}
	return total
}

// ParseDockerDiskUsage estimates what `docker system prune -f` frees from
// `docker system df --format '{{json .}}'`: stopped containers and build cache.
// Unused tagged images and volumes are not removed without -a/--volumes.
func ParseDockerDiskUsage(out string) (int64, error) {
	var total int64
	rows := 0
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var row struct{ Type, Reclaimable string }
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			return 0, fmt.Errorf("unexpected docker output: %w", err)
		}
		rows++
		switch row.Type {
		case "Containers", "Build Cache":
			total += ParseDockerSize(row.Reclaimable)
		}
	}
	if rows == 0 {
		return 0, errors.New("empty docker output")
	}
	return total, nil
}

var brewFreeRe = regexp.MustCompile(`would free approximately ([0-9.]+\s*[KMGT]?B)`)

// ParseBrewDryRun reads the "would free approximately X" line of
// `brew cleanup --dry-run`. Homebrew uses binary units. No line means 0.
func ParseBrewDryRun(out string) int64 {
	m := brewFreeRe.FindStringSubmatch(out)
	if m == nil {
		return 0
	}
	return parseSize(m[1], 1024)
}

// Simulator is an iOS simulator device.
type Simulator struct {
	UDID string
	Name string
}

var udidRe = regexp.MustCompile(`^[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}$`)

// IsValidUDID reports whether s is a simulator UDID (and therefore a safe folder name).
func IsValidUDID(s string) bool { return udidRe.MatchString(s) }

// ParseUnavailableSimulators reads `xcrun simctl list devices unavailable -j`.
// Entries without a valid UDID are dropped.
func ParseUnavailableSimulators(out string) ([]Simulator, error) {
	var doc struct {
		Devices map[string][]struct {
			UDID string `json:"udid"`
			Name string `json:"name"`
		} `json:"devices"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		return nil, fmt.Errorf("unexpected simctl output: %w", err)
	}
	sims := []Simulator{}
	for _, list := range doc.Devices {
		for _, d := range list {
			if IsValidUDID(d.UDID) {
				sims = append(sims, Simulator{UDID: d.UDID, Name: d.Name})
			}
		}
	}
	return sims, nil
}

// IsStale reports whether an item was neither modified nor opened within age.
func IsStale(modified, accessed, now time.Time, age time.Duration) bool {
	last := modified
	if accessed.After(last) {
		last = accessed
	}
	return now.Sub(last) >= age
}

// ExcludedFromLargeFiles reports whether a file must be skipped by the large
// old files recommendation: outside the home, in ~/Library, in hidden folders,
// node_modules, or inside app and photo library bundles.
func ExcludedFromLargeFiles(home, path string) bool {
	h := filepath.Clean(home)
	p := filepath.Clean(path)
	if !strings.HasPrefix(p, h+"/") {
		return true
	}
	rel := p[len(h)+1:]
	if rel == "Library" || strings.HasPrefix(rel, "Library/") {
		return true
	}
	for _, part := range strings.Split(rel, "/") {
		if strings.HasPrefix(part, ".") || part == "node_modules" ||
			strings.HasSuffix(part, ".app") || strings.HasSuffix(part, ".photoslibrary") {
			return true
		}
	}
	return false
}
