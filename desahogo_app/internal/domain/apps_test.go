package domain

import "testing"

func TestIsUninstallableBundle(t *testing.T) {
	cases := map[string]bool{
		"com.foo.Bar":              true,
		"org.videolan.vlc":         true,
		"":                         false,
		"com.apple.Safari":         false,
		"COM.APPLE.dt.Xcode":       false,
		"io.github.p0nd4.desahogo": false,
		"nodots":                   false,
		"com.apple":                true, // not the com.apple. prefix
	}
	for id, want := range cases {
		if got := IsUninstallableBundle(id); got != want {
			t.Errorf("IsUninstallableBundle(%q) = %v, want %v", id, got, want)
		}
	}
}

func TestAppNamesKeepsOnlyDistinctUsableNames(t *testing.T) {
	got := AppNames("Visual Studio Code", "Code", "code", "", "VS")
	want := []string{"Visual Studio Code", "Code"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

// matches reports the leftover kind an entry of dir matches, or "".
func matches(dir, entry, id string, names ...string) LeftoverKind {
	for _, r := range LeftoverRules() {
		if r.Dir == dir && r.Matches(entry, id, names) {
			return r.Kind
		}
	}
	return ""
}

func TestLeftoverRulesMatchExactlyByBundleIDOrName(t *testing.T) {
	id := "com.foo.Bar"
	cases := []struct {
		dir, entry string
		want       LeftoverKind
	}{
		{"Application Support", "com.foo.Bar", LeftoverSupport},
		{"Application Support", "Bar", LeftoverSupport},
		{"Application Support", "bar", LeftoverSupport}, // case-insensitive
		{"Application Support", "Bar Helper", ""},
		{"Application Support", "com.foo.BarBaz", ""},
		{"Application Support", "com.foo", ""},
		{"Caches", "com.foo.Bar", LeftoverCaches},
		{"Caches", "Bar", LeftoverCaches},
		{"Caches", "com.foo.Bar.ShipIt", ""},
		{"Preferences", "com.foo.Bar.plist", LeftoverPreferences},
		{"Preferences", "com.foo.BarBaz.plist", ""},
		{"Preferences", "Bar.plist", ""},
		{"Preferences/ByHost", "com.foo.Bar.0A1B2C3D-1111-2222-3333-444455556666.plist", LeftoverPreferences},
		{"Preferences/ByHost", "com.foo.BarBaz.0A1B2C3D.plist", ""},
		{"Preferences/ByHost", "com.foo.Bar.helper.0A1B2C3D.plist", ""},
		{"Containers", "com.foo.Bar", LeftoverContainers},
		{"Containers", "com.foo.BarBaz", ""},
		{"Group Containers", "ABCDE12345.com.foo.Bar", LeftoverGroupContainers},
		{"Group Containers", "group.com.foo.Bar", LeftoverGroupContainers},
		{"Group Containers", "com.foo.Bar", LeftoverGroupContainers},
		{"Group Containers", "ABCDE12345.com.foo.BarBaz", ""},
		{"Group Containers", "x.y.com.foo.Bar", ""},
		{"Group Containers", "ABCDE12345.xcom.foo.Bar", ""},
		{"Saved Application State", "com.foo.Bar.savedState", LeftoverSavedState},
		{"HTTPStorages", "com.foo.Bar", LeftoverWebData},
		{"HTTPStorages", "com.foo.Bar.binarycookies", LeftoverWebData},
		{"WebKit", "com.foo.Bar", LeftoverWebData},
		{"Cookies", "com.foo.Bar.binarycookies", LeftoverWebData},
		{"Logs", "Bar", LeftoverLogs},
		{"Logs", "com.foo.Bar", LeftoverLogs},
		{"LaunchAgents", "com.foo.Bar.plist", LeftoverLaunchAgents},
		{"LaunchAgents", "com.foo.Bar.updater.plist", LeftoverLaunchAgents},
		{"LaunchAgents", "com.foo.BarBaz.plist", ""},
		{"LaunchAgents", "com.foo.Bar.updater", ""},
		{"Keychains", "com.foo.Bar", ""}, // no rule outside the listed folders
	}
	for _, c := range cases {
		if got := matches(c.dir, c.entry, id, "Bar"); got != c.want {
			t.Errorf("%s/%s = %q, want %q", c.dir, c.entry, got, c.want)
		}
	}
}

func TestLeftoverRulesNeverMatchEmptyIdentity(t *testing.T) {
	if got := matches("Application Support", "", ""); got != "" {
		t.Fatalf("empty entry matched %q", got)
	}
	if got := matches("Preferences", ".plist", ""); got != "" {
		t.Fatalf("empty id matched %q", got)
	}
	if got := matches("Application Support", "Notes Helper", "com.x.Notes", "Notes"); got != "" {
		t.Fatalf("name prefix matched %q", got)
	}
}

func TestLeftoverRulesTellWhetherTheBundleIDOrOnlyTheNameMatched(t *testing.T) {
	id, names := "com.microsoft.VSCode", []string{"Code", "Visual Studio Code"}
	rules := map[string]LeftoverRule{}
	for _, r := range LeftoverRules() {
		rules[r.Dir] = r
	}
	cases := []struct {
		dir, entry string
		want       LeftoverMatch
		ok         bool
	}{
		{"Application Support", "com.microsoft.VSCode", MatchBundleID, true},
		{"Application Support", "Code", MatchName, true},
		{"Caches", "code", MatchName, true},
		{"Caches", "com.microsoft.vscode", MatchBundleID, true},
		{"Logs", "Visual Studio Code", MatchName, true},
		{"Preferences", "com.microsoft.VSCode.plist", MatchBundleID, true},
		{"Containers", "com.microsoft.VSCode", MatchBundleID, true},
		{"Application Support", "Code Helper", "", false},
	}
	for _, c := range cases {
		got, ok := rules[c.dir].Match(c.entry, id, names)
		if got != c.want || ok != c.ok {
			t.Errorf("%s/%s = %q, %v; want %q, %v", c.dir, c.entry, got, ok, c.want, c.ok)
		}
	}
}
