//go:build darwin

package system

import (
	"context"
	"os"
	"path/filepath"
	"syscall"

	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/macos/syscmd"
)

// DiskStats implements application.DiskStats with statfs(2).
type DiskStats struct{}

// Usage returns the total and available bytes of the container holding path.
func (DiskStats) Usage(path string) (int64, int64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, 0, err
	}
	bs := int64(st.Bsize)
	return int64(st.Blocks) * bs, int64(st.Bavail) * bs, nil
}

// Permissions implements application.Permissions.
type Permissions struct {
	Home string
}

// fullDiskAccessProbes are files only readable with Full Disk Access.
func (p Permissions) probes() []string {
	return []string{
		filepath.Join(p.Home, "Library/Application Support/com.apple.TCC/TCC.db"),
		filepath.Join(p.Home, "Library/Safari"),
		filepath.Join(p.Home, "Library/Mail"),
	}
}

// HasFullDiskAccess reports whether the app can read TCC-protected locations.
func (p Permissions) HasFullDiskAccess() bool {
	for _, probe := range p.probes() {
		f, err := os.Open(probe)
		if err == nil {
			_ = f.Close()
			return true
		}
		if os.IsPermission(err) {
			return false
		}
	}
	// No probe exists (fresh account): nothing proves the permission is missing.
	return true
}

// OpenFullDiskAccessSettings opens System Settings on the Full Disk Access pane.
func (Permissions) OpenFullDiskAccessSettings() error {
	return syscmd.Command(context.Background(), "open", "x-apple.systempreferences:com.apple.preference.security?Privacy_AllFiles").Run()
}

// OpenURL opens a URL such as a System Settings pane with /usr/bin/open.
func OpenURL(url string) error {
	return syscmd.Command(context.Background(), "open", url).Run()
}

// RevealInFinder selects a path in a Finder window.
func RevealInFinder(path string) error {
	return syscmd.Command(context.Background(), "open", "-R", path).Run()
}
