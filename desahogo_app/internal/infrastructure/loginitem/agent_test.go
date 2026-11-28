package loginitem

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const program = "/Applications/Desahogo.app/Contents/MacOS/Desahogo"

func newAgent(t *testing.T, exe string) (Agent, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "LaunchAgents")
	return Agent{Dir: dir, Program: func() (string, error) { return exe, nil }}, dir
}

func TestPlistRunsTheAppHiddenAtLogin(t *testing.T) {
	got := string(Plist(program))
	want := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>io.github.p0nd4.desahogo</string>
	<key>ProgramArguments</key>
	<array>
		<string>/Applications/Desahogo.app/Contents/MacOS/Desahogo</string>
		<string>--background</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>LimitLoadToSessionType</key>
	<string>Aqua</string>
	<key>ProcessType</key>
	<string>Interactive</string>
</dict>
</plist>
`
	if got != want {
		t.Fatalf("plist =\n%s\nwant\n%s", got, want)
	}
	if strings.Contains(got, "KeepAlive") {
		t.Fatal("the agent must not be kept alive: quitting must stay quit")
	}
}

func TestPlistEscapesThePath(t *testing.T) {
	got := string(Plist(`/Users/a&b/<Apps>/"Desahogo".app/Contents/MacOS/Desahogo`))
	if !strings.Contains(got, `<string>/Users/a&amp;b/&lt;Apps&gt;/&#34;Desahogo&#34;.app/Contents/MacOS/Desahogo</string>`) {
		t.Fatalf("path not escaped:\n%s", got)
	}
}

func TestEnableWritesTheExactFileAtomicallyAndIsIdempotent(t *testing.T) {
	a, dir := newAgent(t, program)
	for range 2 {
		if err := a.SetEnabled(true); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "io.github.p0nd4.desahogo.plist" {
		t.Fatalf("LaunchAgents holds %v", entries)
	}
	info, _ := os.Stat(a.Path())
	if info.Mode().Perm() != 0o644 {
		t.Fatalf("plist mode = %o, want 644", info.Mode().Perm())
	}
	data, _ := os.ReadFile(a.Path())
	if string(data) != string(Plist(program)) {
		t.Fatalf("plist content =\n%s", data)
	}
	if !a.Enabled() {
		t.Fatal("Enabled() = false after enabling")
	}
}

func TestEnableRefreshesTheProgramPathWhenTheAppMoved(t *testing.T) {
	a, _ := newAgent(t, "/Users/ana/Downloads/Desahogo.app/Contents/MacOS/Desahogo")
	if err := a.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	a.Program = func() (string, error) { return program, nil }
	if err := a.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(a.Path())
	if string(data) != string(Plist(program)) {
		t.Fatalf("plist not refreshed:\n%s", data)
	}
}

func TestDisableRemovesOnlyItsOwnFileAndIsIdempotent(t *testing.T) {
	a, dir := newAgent(t, program)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	others := []string{"com.example.other.plist", "io.github.p0nd4.desahogo.plist.bak", "io.github.p0nd4.desahogo-helper.plist"}
	for _, name := range others {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("keep"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := a.SetEnabled(false); err != nil {
			t.Fatal(err)
		}
	}
	if a.Enabled() {
		t.Fatal("Enabled() = true after disabling")
	}
	for _, name := range others {
		if data, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(data) != "keep" {
			t.Fatalf("%s was touched: %q, %v", name, data, err)
		}
	}
}

func TestDisableWithoutTheFolderSucceeds(t *testing.T) {
	a, dir := newAgent(t, program)
	if err := a.SetEnabled(false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("disabling created %s", dir)
	}
}

func TestEnableFailsWithoutAProgramAndWritesNothing(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "LaunchAgents")
	a := Agent{Dir: dir, Program: func() (string, error) { return "", errors.New("no executable") }}
	if err := a.SetEnabled(true); err == nil {
		t.Fatal("want an error")
	}
	rel := Agent{Dir: dir, Program: func() (string, error) { return "Desahogo", nil }}
	if err := rel.SetEnabled(true); err == nil {
		t.Fatal("a relative program path must be refused")
	}
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("nothing must be written")
	}
}

func TestDefaultDir(t *testing.T) {
	if got := DefaultDir("/Users/ana"); got != "/Users/ana/Library/LaunchAgents" {
		t.Fatalf("DefaultDir = %q", got)
	}
}
