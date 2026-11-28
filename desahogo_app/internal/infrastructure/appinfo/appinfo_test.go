package appinfo

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/recommendation"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/execrun"
)

const infoXML = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleDocumentTypes</key>
	<array><dict><key>CFBundleTypeName</key><string>Nested &amp; ignored</string></dict></array>
	<key>CFBundleIdentifier</key>
	<string>com.foo.Bar</string>
	<key>CFBundleName</key>
	<string>Bar</string>
	<key>CFBundleDisplayName</key>
	<string>Bar &amp; Co</string>
	<key>LSRequiresNativeExecution</key>
	<true/>
	<key>CFBundleShortVersionString</key>
	<string>2.4.1</string>
	<key>BuildDate</key>
	<date>2026-01-02T03:04:05Z</date>
</dict>
</plist>
`

var system = execrun.Runner{Dirs: []string{"/usr/bin", "/bin"}}

func writeBundle(t *testing.T, plist []byte) string {
	t.Helper()
	app := filepath.Join(t.TempDir(), "Bar.app")
	if err := os.MkdirAll(filepath.Join(app, "Contents"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(app, "Contents", "Info.plist"), plist, 0o644); err != nil {
		t.Fatal(err)
	}
	return app
}

func wantBar(t *testing.T, got ports.BundleInfo) {
	t.Helper()
	want := ports.BundleInfo{ID: "com.foo.Bar", Name: "Bar", DisplayName: "Bar & Co", Version: "2.4.1"}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseInfoReadsTopLevelStrings(t *testing.T) {
	info, err := ParseInfo([]byte(infoXML))
	if err != nil {
		t.Fatal(err)
	}
	wantBar(t, info)
	if _, err := ParseInfo([]byte("not a plist")); err == nil {
		t.Fatal("garbage must fail")
	}
}

func TestReadBundleXMLDoesNotRunCommands(t *testing.T) {
	app := writeBundle(t, []byte(infoXML))
	info, err := BundleReader{Runner: execrun.Runner{}}.ReadBundle(context.Background(), app)
	if err != nil {
		t.Fatal(err)
	}
	wantBar(t, info)
}

func TestReadBundleBinaryPlist(t *testing.T) {
	if _, err := system.LookPath("plutil"); err != nil {
		t.Skip("plutil not available")
	}
	src := filepath.Join(t.TempDir(), "Info.plist")
	if err := os.WriteFile(src, []byte(infoXML), 0o644); err != nil {
		t.Fatal(err)
	}
	bin, err := system.Run(context.Background(), recommendation.Command{Name: "plutil", Args: []string{"-convert", "binary1", "-o", "-", src}})
	if err != nil || !strings.HasPrefix(bin.Stdout, "bplist") {
		t.Fatalf("fixture: %v", err)
	}
	app := writeBundle(t, []byte(bin.Stdout))
	info, err := BundleReader{Runner: system}.ReadBundle(context.Background(), app)
	if err != nil {
		t.Fatal(err)
	}
	wantBar(t, info)
}

func TestReadBundleMissingPlistFails(t *testing.T) {
	if _, err := (BundleReader{Runner: system}).ReadBundle(context.Background(), t.TempDir()); err == nil {
		t.Fatal("expected an error")
	}
}

func TestParseExecutables(t *testing.T) {
	out := "/sbin/launchd\n  /Applications/Bar.app/Contents/MacOS/Bar  \n\n/usr/libexec/logd\n"
	got := parseExecutables(out)
	if strings.Join(got, "|") != "/sbin/launchd|/Applications/Bar.app/Contents/MacOS/Bar|/usr/libexec/logd" {
		t.Fatalf("got %q", got)
	}
}

func TestParseLastUsed(t *testing.T) {
	paths := []string{"/A.app", "/B.app", "/C.app"}
	got := parseLastUsed(paths, "2026-11-28 04:41:19 +0000\x00(null)\x002025-01-02 03:04:05 +0000")
	if len(got) != 2 || !got["/A.app"].Equal(time.Date(2026, 11, 28, 4, 41, 19, 0, time.UTC)) {
		t.Fatalf("got %v", got)
	}
	if _, ok := got["/B.app"]; ok {
		t.Fatal("(null) is unknown")
	}
	if got := parseLastUsed(paths, "2026-11-28 04:41:19 +0000"); len(got) != 0 {
		t.Fatalf("a count mismatch must be ignored: %v", got)
	}
}
