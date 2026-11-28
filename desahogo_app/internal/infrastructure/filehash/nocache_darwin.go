//go:build darwin

package filehash

import "syscall"

// noCache sets F_NOCACHE so hashing many files does not evict the page cache.
func noCache(fd int) {
	_, _, _ = syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), syscall.F_NOCACHE, 1)
}
