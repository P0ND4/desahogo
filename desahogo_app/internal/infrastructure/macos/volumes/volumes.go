//go:build darwin

package volumes

import (
	"bytes"
	"context"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/recommendation"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/volume"
)

// Constants from <sys/mount.h> and <unistd.h>, which package syscall lacks.
const (
	mntReadOnly = 0x00000001 // MNT_RDONLY
	mntLocal    = 0x00001000 // MNT_LOCAL
	mntRootFS   = 0x00004000 // MNT_ROOTFS
	writeOK     = 0x2        // W_OK
)

// networkFileSystems are statfs type names of remote shares.
var networkFileSystems = map[string]bool{"smbfs": true, "afpfs": true, "nfs": true, "webdav": true}

// Volumes implements application.VolumeInspector with statfs(2) and the
// read-only `diskutil info -plist` and `tmutil destinationinfo -X`.
type Volumes struct {
	Runner ports.CommandRunner
}

var _ ports.VolumeInspector = Volumes{}

// Inspect reports what the system knows about the volume mounted at mount. A
// folder that is not a mount point reports StartupDisk, so it is never offered.
func (v Volumes) Inspect(ctx context.Context, mount string) (volume.VolumeInfo, error) {
	mount = filepath.Clean(mount)
	info := volume.VolumeInfo{Name: filepath.Base(mount), Mount: mount}
	var st, root syscall.Statfs_t
	if err := syscall.Statfs(mount, &st); err != nil {
		return info, err
	}
	if err := syscall.Statfs("/", &root); err != nil {
		return info, err
	}
	if cString(st.Mntonname[:]) != mount || st.Fsid == root.Fsid || st.Flags&mntRootFS != 0 {
		info.StartupDisk = true
		return info, nil
	}
	info.FSType = cString(st.Fstypename[:])
	bs := int64(st.Bsize)
	info.Total, info.Free = int64(st.Blocks)*bs, int64(st.Bavail)*bs
	info.Writable = st.Flags&mntReadOnly == 0 && syscall.Access(mount, writeOK) == nil
	info.Network = st.Flags&mntLocal == 0 || networkFileSystems[info.FSType]

	if !info.Network {
		out, err := v.Runner.Run(ctx, recommendation.Command{Name: "diskutil", Args: []string{"info", "-plist", mount}})
		if err == nil {
			applyDiskutil(&info, plistValues([]byte(out.Stdout)))
		}
	}
	var backups []string
	if out, err := v.Runner.Run(ctx, recommendation.Command{Name: "tmutil", Args: []string{"destinationinfo", "-X"}}); err == nil {
		backups = plistStrings([]byte(out.Stdout), "MountPoint")
	}
	info.TimeMachine = isTimeMachine(mount, backups)
	return info, nil
}

// applyDiskutil copies the device facts diskutil reports. Without them a
// local volume is neither external nor removable, so it is not offered.
func applyDiskutil(v *volume.VolumeInfo, facts map[string]string) {
	v.External = facts["Internal"] == "false"
	v.Removable = facts["RemovableMediaOrExternalDevice"] == "true" || facts["RemovableMedia"] == "true"
	v.DiskImage = strings.EqualFold(facts["BusProtocol"], "Disk Image")
	if name := facts["VolumeName"]; name != "" {
		v.Name = name
	}
}

// isTimeMachine reports whether mount holds Time Machine backups: a current
// backup destination, or an HFS+ backup folder.
func isTimeMachine(mount string, destinations []string) bool {
	for _, d := range destinations {
		if filepath.Clean(d) == mount {
			return true
		}
	}
	if info, err := os.Lstat(filepath.Join(mount, "Backups.backupdb")); err == nil && info.IsDir() {
		return true
	}
	return false
}

// plistValues reads the scalar values of a plist's top-level dictionary as
// strings ("true"/"false" for booleans). Nested dictionaries and arrays are skipped.
func plistValues(data []byte) map[string]string {
	out := map[string]string{}
	d := xml.NewDecoder(bytes.NewReader(data))
	d.Strict = false
	inDict := false
	key := ""
	for {
		tok, err := d.Token()
		if err != nil {
			return out
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if !inDict {
				inDict = t.Name.Local == "dict"
				continue
			}
			switch t.Name.Local {
			case "key":
				var s string
				if d.DecodeElement(&s, &t) != nil {
					return out
				}
				key = s
			case "dict", "array":
				if d.Skip() != nil {
					return out
				}
				key = ""
			case "true", "false":
				if key != "" {
					out[key] = t.Name.Local
				}
				_ = d.Skip()
				key = ""
			default:
				var s string
				if d.DecodeElement(&s, &t) != nil {
					return out
				}
				if key != "" {
					out[key] = s
				}
				key = ""
			}
		case xml.EndElement:
			if inDict && t.Name.Local == "dict" {
				return out
			}
		}
	}
}

// plistStrings returns every string value stored under name, at any depth.
func plistStrings(data []byte, name string) []string {
	var out []string
	d := xml.NewDecoder(bytes.NewReader(data))
	d.Strict = false
	wanted := false
	for {
		tok, err := d.Token()
		if err != nil {
			return out
		}
		t, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		if t.Name.Local == "key" {
			var s string
			if d.DecodeElement(&s, &t) != nil {
				return out
			}
			wanted = s == name
			continue
		}
		if wanted && t.Name.Local == "string" {
			var s string
			if d.DecodeElement(&s, &t) == nil {
				out = append(out, s)
			}
		}
		wanted = false
	}
}

func cString(b []int8) string {
	n := 0
	for n < len(b) && b[n] != 0 {
		n++
	}
	buf := make([]byte, n)
	for i := 0; i < n; i++ {
		buf[i] = byte(b[i])
	}
	return string(buf)
}
