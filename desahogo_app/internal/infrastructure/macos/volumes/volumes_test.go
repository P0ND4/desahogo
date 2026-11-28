//go:build darwin

package volumes

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/recommendation"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/volume"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/macos/syscmd"
)

const diskutilT7 = `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0">
<dict>
	<key>BusProtocol</key><string>USB</string>
	<key>Internal</key><false/>
	<key>RemovableMediaOrExternalDevice</key><true/>
	<key>SMARTDeviceSpecificKeysMayVaryNotGuaranteed</key>
	<dict><key>Internal</key><true/><key>TEMPERATURE</key><integer>300</integer></dict>
	<key>VolumeName</key><string>Samsung T7</string>
	<key>Writable</key><true/>
</dict>
</plist>`

const tmutilDestinations = `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0">
<dict>
	<key>Destinations</key>
	<array>
		<dict><key>Kind</key><string>Local</string><key>MountPoint</key><string>/Volumes/Backups</string></dict>
		<dict><key>Kind</key><string>Network</string><key>MountPoint</key><string>/Volumes/NAS TM</string></dict>
	</array>
</dict>
</plist>`

func TestPlistValuesReadsTopLevelScalarsOnly(t *testing.T) {
	got := plistValues([]byte(diskutilT7))
	want := map[string]string{
		"BusProtocol": "USB", "Internal": "false", "RemovableMediaOrExternalDevice": "true",
		"VolumeName": "Samsung T7", "Writable": "true",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestPlistStringsCollectsEveryValueOfAKey(t *testing.T) {
	got := plistStrings([]byte(tmutilDestinations), "MountPoint")
	if !reflect.DeepEqual(got, []string{"/Volumes/Backups", "/Volumes/NAS TM"}) {
		t.Fatalf("got %v", got)
	}
}

func TestApplyDiskutilFacts(t *testing.T) {
	var v volume.VolumeInfo
	applyDiskutil(&v, plistValues([]byte(diskutilT7)))
	if !v.External || !v.Removable || v.DiskImage || v.Name != "Samsung T7" {
		t.Fatalf("volume = %+v", v)
	}
	var img volume.VolumeInfo
	applyDiskutil(&img, map[string]string{"BusProtocol": "Disk Image", "Internal": "false"})
	if !img.DiskImage {
		t.Fatal("disk images must be detected")
	}
}

// scriptedRunner answers commands by name.
type scriptedRunner struct {
	out   map[string]string
	calls []string
}

func (r *scriptedRunner) LookPath(name string) (string, error) { return "/usr/sbin/" + name, nil }
func (r *scriptedRunner) Run(_ context.Context, cmd recommendation.Command) (ports.CommandOutput, error) {
	r.calls = append(r.calls, cmd.Name)
	out, ok := r.out[cmd.Name]
	if !ok {
		return ports.CommandOutput{}, errors.New("failed")
	}
	return ports.CommandOutput{Stdout: out}, nil
}

func TestInspectAFolderOnTheStartupDiskIsNotAVolume(t *testing.T) {
	dir := t.TempDir()
	r := &scriptedRunner{out: map[string]string{"diskutil": diskutilT7, "tmutil": tmutilDestinations}}
	v, err := Volumes{Runner: r}.Inspect(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if !v.StartupDisk {
		t.Fatalf("a plain folder must count as the startup disk: %+v", v)
	}
	if volume.EligibleVolume(filepath.Dir(dir), v) {
		t.Fatal("a plain folder must never be a destination")
	}
	if len(r.calls) != 0 {
		t.Fatalf("no commands should run for a non-mount: %v", r.calls)
	}
}

func TestTimeMachineMarkers(t *testing.T) {
	dir := t.TempDir()
	if isTimeMachine(dir, nil) {
		t.Fatal("empty folder is not a backup")
	}
	if !isTimeMachine("/Volumes/Backups", []string{"/Volumes/Backups"}) {
		t.Fatal("tmutil destinations are backups")
	}
	if err := os.Mkdir(filepath.Join(dir, "Backups.backupdb"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !isTimeMachine(dir, nil) {
		t.Fatal("HFS+ Time Machine folder must be detected")
	}
}

func TestDiskutilUsesItsFixedLocation(t *testing.T) {
	c := syscmd.Command(context.Background(), "diskutil", "info")
	if c.Path != "/usr/sbin/diskutil" || c.Err != nil {
		t.Fatalf("path = %q (%v)", c.Path, c.Err)
	}
}
