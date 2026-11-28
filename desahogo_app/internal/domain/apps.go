package domain

import (
	"strings"
	"unicode/utf8"
)

// SelfBundleID is Desahogo's own bundle identifier; the uninstaller never lists it.
const SelfBundleID = "io.github.p0nd4.desahogo"

// minAppNameLen is the shortest app name used to match leftovers by name, so
// very short names never match unrelated folders.
const minAppNameLen = 3

// IsUninstallableBundle reports whether an app with this bundle identifier may
// be offered for removal: it must look like a reverse-DNS identifier and must
// not belong to Apple or to Desahogo itself.
func IsUninstallableBundle(bundleID string) bool {
	if !strings.Contains(bundleID, ".") {
		return false
	}
	id := strings.ToLower(bundleID)
	return !strings.HasPrefix(id, "com.apple.") && id != SelfBundleID
}

// AppNames returns the distinct (case-insensitive) names an app is known by,
// in order, dropping empty and too-short ones.
func AppNames(candidates ...string) []string {
	out := []string{}
	for _, c := range candidates {
		c = strings.TrimSpace(c)
		if utf8.RuneCountInString(c) < minAppNameLen {
			continue
		}
		dup := false
		for _, o := range out {
			dup = dup || strings.EqualFold(o, c)
		}
		if !dup {
			out = append(out, c)
		}
	}
	return out
}

// LeftoverKind groups leftovers by the Library folder they live in.
type LeftoverKind string

// Leftover kinds.
const (
	LeftoverSupport         LeftoverKind = "support"
	LeftoverCaches          LeftoverKind = "caches"
	LeftoverPreferences     LeftoverKind = "preferences"
	LeftoverContainers      LeftoverKind = "containers"
	LeftoverGroupContainers LeftoverKind = "groupContainers"
	LeftoverSavedState      LeftoverKind = "savedState"
	LeftoverWebData         LeftoverKind = "webData"
	LeftoverLogs            LeftoverKind = "logs"
	LeftoverLaunchAgents    LeftoverKind = "launchAgents"
)

// LeftoverRule says which entries of a folder inside ~/Library belong to an app.
type LeftoverRule struct {
	// Dir is relative to ~/Library.
	Dir   string
	Kind  LeftoverKind
	match func(entry, id string, names []string) bool
}

// Matches reports whether a direct child of the rule's folder belongs to the
// app with this bundle identifier and names. Matching is exact and
// case-insensitive, never by substring.
func (r LeftoverRule) Matches(entry, bundleID string, names []string) bool {
	if entry == "" || bundleID == "" {
		return false
	}
	return r.match(entry, bundleID, names)
}

// LeftoverMatch says how a leftover was tied to its app.
type LeftoverMatch string

const (
	// MatchBundleID means the entry is named after the app's bundle identifier.
	MatchBundleID LeftoverMatch = "bundleId"
	// MatchName means only the app's name matched. Vendors often share folders
	// named after a product or company, so these are only possible leftovers.
	MatchName LeftoverMatch = "name"
)

// Match is Matches plus how the entry matched: by bundle ID whenever the
// identifier alone is enough, by name otherwise.
func (r LeftoverRule) Match(entry, bundleID string, names []string) (LeftoverMatch, bool) {
	if !r.Matches(entry, bundleID, names) {
		return "", false
	}
	if r.match(entry, bundleID, nil) {
		return MatchBundleID, true
	}
	return MatchName, true
}

func eq(a, b string) bool { return strings.EqualFold(a, b) }

func isID(suffix string) func(string, string, []string) bool {
	return func(e, id string, _ []string) bool { return eq(e, id+suffix) }
}

func isIDOrName(e, id string, names []string) bool {
	if eq(e, id) {
		return true
	}
	for _, n := range names {
		if eq(e, n) {
			return true
		}
	}
	return false
}

// trimFold removes prefix and suffix (case-insensitive) and reports whether both were there.
func trimFold(s, prefix, suffix string) (string, bool) {
	if len(s) < len(prefix)+len(suffix) || !eq(s[:len(prefix)], prefix) || !eq(s[len(s)-len(suffix):], suffix) {
		return "", false
	}
	return s[len(prefix) : len(s)-len(suffix)], true
}

// byHost matches <id>.<host-uuid>.plist, where the host part has no dots.
func byHost(e, id string, _ []string) bool {
	host, ok := trimFold(e, id+".", ".plist")
	return ok && host != "" && !strings.Contains(host, ".")
}

// groupContainer matches <id> or <prefix>.<id>, where the prefix (a team ID
// or "group") has no dots.
func groupContainer(e, id string, _ []string) bool {
	if eq(e, id) {
		return true
	}
	prefix, ok := trimFold(e, "", "."+id)
	return ok && prefix != "" && !strings.Contains(prefix, ".")
}

// launchAgent matches <id>.plist and <id>.<label>.plist.
func launchAgent(e, id string, _ []string) bool {
	if eq(e, id+".plist") {
		return true
	}
	label, ok := trimFold(e, id+".", ".plist")
	return ok && label != ""
}

// LeftoverRules lists every place inside ~/Library where apps leave data.
func LeftoverRules() []LeftoverRule {
	return []LeftoverRule{
		{"Application Support", LeftoverSupport, isIDOrName},
		{"Caches", LeftoverCaches, isIDOrName},
		{"Preferences", LeftoverPreferences, isID(".plist")},
		{"Preferences/ByHost", LeftoverPreferences, byHost},
		{"Containers", LeftoverContainers, isID("")},
		{"Group Containers", LeftoverGroupContainers, groupContainer},
		{"Saved Application State", LeftoverSavedState, isID(".savedState")},
		{"HTTPStorages", LeftoverWebData, func(e, id string, _ []string) bool {
			return eq(e, id) || eq(e, id+".binarycookies")
		}},
		{"WebKit", LeftoverWebData, isID("")},
		{"Cookies", LeftoverWebData, isID(".binarycookies")},
		{"Logs", LeftoverLogs, isIDOrName},
		{"LaunchAgents", LeftoverLaunchAgents, launchAgent},
	}
}
