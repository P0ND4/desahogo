package volume

import (
	"fmt"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/cleanup"
	"path/filepath"
	"strings"
)

// VolumesRoot is where macOS mounts every volume but the startup disk.
const VolumesRoot = "/Volumes"

// Warnings about a destination volume's file system.
const (
	// VolumeWarningNoLargeFiles: files of 4 GB or more do not fit (FAT32).
	VolumeWarningNoLargeFiles = "no_large_files"
	// VolumeWarningNoMacMetadata: tags, extended attributes and some
	// permissions are lost (exFAT, FAT32).
	VolumeWarningNoMacMetadata = "no_mac_metadata"
	// VolumeWarningNetwork: a network share; copies are slower and depend on
	// the connection.
	VolumeWarningNetwork = "network"
)

// VolumeInfo is what the system reports about a mounted volume.
type VolumeInfo struct {
	Name   string
	Mount  string
	FSType string
	Total  int64
	Free   int64
	// Writable is true when the volume is mounted read-write and the user can
	// write to its root.
	Writable bool
	// StartupDisk is true for the volume macOS runs from (or any volume on the
	// same device, such as its firmlinked Data volume).
	StartupDisk bool
	// External and Removable describe the device; Network a remote share.
	External  bool
	Removable bool
	Network   bool
	// DiskImage is true for a mounted .dmg or other disk image.
	DiskImage bool
	// TimeMachine is true for a Time Machine backup volume.
	TimeMachine bool
}

// Volume is a destination the user can move files to.
type Volume struct {
	Name       string   `json:"name"`
	Mount      string   `json:"mount"`
	FSType     string   `json:"fsType"`
	TotalBytes int64    `json:"totalBytes"`
	FreeBytes  int64    `json:"freeBytes"`
	Network    bool     `json:"network"`
	Warnings   []string `json:"warnings"`
}

// EligibleVolume reports whether files may be moved to v: a writable external,
// removable or network volume mounted directly under root (VolumesRoot in the
// app), never the startup disk, a Time Machine backup or a disk image.
func EligibleVolume(root string, v VolumeInfo) bool {
	m := filepath.Clean(v.Mount)
	if filepath.Dir(m) != filepath.Clean(root) || strings.HasPrefix(filepath.Base(m), ".") {
		return false
	}
	if !v.Writable || v.StartupDisk || v.TimeMachine || v.DiskImage {
		return false
	}
	return v.External || v.Removable || v.Network
}

// VolumeWarnings lists what a file system cannot keep, by its type name.
func VolumeWarnings(fsType string) []string {
	switch strings.ToLower(fsType) {
	case "msdos", "fat32", "vfat":
		return []string{VolumeWarningNoLargeFiles, VolumeWarningNoMacMetadata}
	case "exfat":
		return []string{VolumeWarningNoMacMetadata}
	case "smbfs", "afpfs", "nfs", "webdav":
		return []string{VolumeWarningNetwork}
	}
	return nil
}

// MaxFileBytes is the largest file a file system holds; 0 means no practical limit.
func MaxFileBytes(fsType string) int64 {
	switch strings.ToLower(fsType) {
	case "msdos", "fat32", "vfat":
		return 4<<30 - 1
	}
	return 0
}

// NewVolume builds the destination shown to the user.
func NewVolume(v VolumeInfo) Volume {
	w := VolumeWarnings(v.FSType)
	if w == nil {
		w = []string{}
	}
	return Volume{Name: v.Name, Mount: v.Mount, FSType: v.FSType, TotalBytes: v.Total, FreeBytes: v.Free,
		Network: v.Network, Warnings: w}
}

// moveMinMargin is the free space always left on the destination.
const moveMinMargin = 256 << 20

// MoveSpaceNeeded is the free space a move of the given bytes requires: the
// bytes plus 5% (at least 256 MB) for file system overhead.
func MoveSpaceNeeded(bytes int64) int64 {
	return bytes + max(bytes/20, moveMinMargin)
}

// MoveDestination is where src lands inside dir: its own name, or "name (2)",
// "name (3)"… before the extension when that name is taken.
func MoveDestination(dir, src string, exists func(path string) bool) string {
	base := filepath.Base(src)
	dst := filepath.Join(dir, base)
	if !exists(dst) {
		return dst
	}
	ext := filepath.Ext(base)
	if ext == base { // ".bashrc": no extension
		ext = ""
	}
	stem := strings.TrimSuffix(base, ext)
	for n := 2; ; n++ {
		dst = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", stem, n, ext))
		if !exists(dst) {
			return dst
		}
	}
}

// PathsOverlap reports whether a and b are the same path or one is inside the
// other, compared as APFS does by default.
func PathsOverlap(a, b string) bool {
	x, y := cleanup.FoldPath(filepath.Clean(a)), cleanup.FoldPath(filepath.Clean(b))
	return x == y || strings.HasPrefix(x, y+"/") || strings.HasPrefix(y, x+"/")
}
