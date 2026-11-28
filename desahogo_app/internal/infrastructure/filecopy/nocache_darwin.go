//go:build darwin

package filecopy

import (
	"os"
	"syscall"
	"time"
)

// noCache sets F_NOCACHE so written data does not stay in the page cache and
// the verification reads what reached the drive.
func noCache(fd uintptr) {
	_, _, _ = syscall.Syscall(syscall.SYS_FCNTL, fd, syscall.F_NOCACHE, 1)
}

// accessTime is when the file was last read, as the file system tracks it.
func accessTime(info os.FileInfo) time.Time {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return time.Unix(st.Atimespec.Sec, st.Atimespec.Nsec)
	}
	return info.ModTime()
}
