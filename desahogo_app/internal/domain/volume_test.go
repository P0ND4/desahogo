package domain

import (
	"reflect"
	"testing"
)

func externalDrive() VolumeInfo {
	return VolumeInfo{
		Name: "Samsung T7", Mount: "/Volumes/Samsung T7", FSType: "apfs",
		Writable: true, Removable: true, Total: 1000, Free: 600,
	}
}

func TestEligibleVolumeAcceptsExternalRemovableAndNetworkDrives(t *testing.T) {
	ext := externalDrive()
	if !EligibleVolume(VolumesRoot, ext) {
		t.Fatal("external drive should be eligible")
	}
	notRemovable := externalDrive()
	notRemovable.Removable = false
	notRemovable.External = true
	if !EligibleVolume(VolumesRoot, notRemovable) {
		t.Fatal("an external, non-removable disk should be eligible")
	}
	nas := VolumeInfo{Name: "NAS", Mount: "/Volumes/NAS", FSType: "smbfs", Writable: true, Network: true}
	if !EligibleVolume(VolumesRoot, nas) {
		t.Fatal("writable network share should be eligible")
	}
}

func TestEligibleVolumeExcludesStartupDiskTimeMachineReadOnlyAndImages(t *testing.T) {
	cases := map[string]func(v *VolumeInfo){
		"startup disk":     func(v *VolumeInfo) { v.StartupDisk = true },
		"time machine":     func(v *VolumeInfo) { v.TimeMachine = true },
		"read-only":        func(v *VolumeInfo) { v.Writable = false },
		"disk image":       func(v *VolumeInfo) { v.DiskImage = true },
		"internal disk":    func(v *VolumeInfo) { v.Removable, v.External = false, false },
		"outside /Volumes": func(v *VolumeInfo) { v.Mount = "/System/Volumes/Data" },
		"/Volumes itself":  func(v *VolumeInfo) { v.Mount = "/Volumes" },
		"nested mount":     func(v *VolumeInfo) { v.Mount = "/Volumes/A/B" },
		"hidden mount":     func(v *VolumeInfo) { v.Mount = "/Volumes/.timemachine" },
	}
	for name, change := range cases {
		v := externalDrive()
		change(&v)
		if EligibleVolume(VolumesRoot, v) {
			t.Errorf("%s: should not be eligible", name)
		}
	}
}

func TestVolumeWarningsByFileSystem(t *testing.T) {
	cases := map[string][]string{
		"apfs":  nil,
		"hfs":   nil,
		"exfat": {VolumeWarningNoMacMetadata},
		"msdos": {VolumeWarningNoLargeFiles, VolumeWarningNoMacMetadata},
		"MSDOS": {VolumeWarningNoLargeFiles, VolumeWarningNoMacMetadata},
		"smbfs": {VolumeWarningNetwork},
	}
	for fs, want := range cases {
		if got := VolumeWarnings(fs); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %v, want %v", fs, got, want)
		}
	}
}

func TestMaxFileBytes(t *testing.T) {
	if got := MaxFileBytes("msdos"); got != 4<<30-1 {
		t.Fatalf("msdos = %d", got)
	}
	if got := MaxFileBytes("exfat"); got != 0 {
		t.Fatalf("exfat = %d, want 0 (no limit)", got)
	}
}

func TestMoveDestinationNameAddsSuffixOnCollision(t *testing.T) {
	taken := map[string]bool{"/Volumes/T7/movie.mp4": true, "/Volumes/T7/movie (2).mp4": true}
	exists := func(p string) bool { return taken[p] }
	if got := MoveDestination("/Volumes/T7", "/Users/a/movie.mp4", exists); got != "/Volumes/T7/movie (3).mp4" {
		t.Fatalf("got %q", got)
	}
	if got := MoveDestination("/Volumes/T7", "/Users/a/Fotos", exists); got != "/Volumes/T7/Fotos" {
		t.Fatalf("got %q", got)
	}
	taken["/Volumes/T7/Fotos"] = true
	if got := MoveDestination("/Volumes/T7", "/Users/a/Fotos", exists); got != "/Volumes/T7/Fotos (2)" {
		t.Fatalf("got %q", got)
	}
	taken["/Volumes/T7/.bashrc"] = true
	if got := MoveDestination("/Volumes/T7", "/Users/a/.bashrc", exists); got != "/Volumes/T7/.bashrc (2)" {
		t.Fatalf("dotfile: got %q", got)
	}
}

func TestPathsOverlap(t *testing.T) {
	if !PathsOverlap("/Volumes/T7", "/Volumes/T7/a") || !PathsOverlap("/Volumes/T7/a", "/Volumes/T7") {
		t.Fatal("nested paths overlap")
	}
	if !PathsOverlap("/Volumes/t7/A", "/Volumes/T7") {
		t.Fatal("comparison must be case-insensitive")
	}
	if PathsOverlap("/Volumes/T7", "/Volumes/T70") || PathsOverlap("/Users/a/x", "/Volumes/T7") {
		t.Fatal("siblings do not overlap")
	}
}

func TestMoveSpaceNeededAddsMargin(t *testing.T) {
	if got := MoveSpaceNeeded(10 << 30); got != 10<<30+(10<<30)/20 {
		t.Fatalf("got %d", got)
	}
	if got := MoveSpaceNeeded(1 << 20); got != 1<<20+moveMinMargin {
		t.Fatalf("small move margin: got %d", got)
	}
}
