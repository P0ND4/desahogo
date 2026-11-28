// Package application contains Desahogo's use cases. It depends on the domain
// and on the ports declared here; infrastructure provides the adapters.
package application

import (
	"context"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
)

// FileRecord is one regular file found by a Walker.
type FileRecord struct {
	Path string
	// Size is the space the file occupies on disk (allocated blocks).
	Size int64
}

// Walker traverses file trees. Implementations must call emit and onError
// from a single goroutine, never concurrently, and must not follow symlinks.
type Walker interface {
	Walk(ctx context.Context, roots []string, emit func(FileRecord), onError func(path string, err error)) error
}

// SizeMeter measures the on-disk size of a file or folder tree.
type SizeMeter interface {
	Size(ctx context.Context, path string) (int64, error)
}

// TrashBin moves items to the macOS Trash and empties it.
type TrashBin interface {
	Trash(path string) error
	Empty() error
}

// DiskStats reports the capacity of the volume holding a path.
type DiskStats interface {
	Usage(path string) (total, free int64, err error)
}

// Permissions inspects and requests the macOS privacy permissions the scan needs.
type Permissions interface {
	HasFullDiskAccess() bool
	OpenFullDiskAccessSettings() error
}

// CommandOutput is what a command printed.
type CommandOutput struct {
	Stdout string
	Stderr string
}

// CommandRunner runs allowlisted commands as the user, never through a shell.
type CommandRunner interface {
	// LookPath reports where an executable is installed.
	LookPath(name string) (string, error)
	// Run executes cmd and stops it when ctx ends. A non-zero exit is an error.
	Run(ctx context.Context, cmd domain.Command) (CommandOutput, error)
}

// AdminRunner runs a fixed shell script with administrator privileges, after
// macOS asks the user for their password.
type AdminRunner interface {
	RunScriptAsAdmin(ctx context.Context, script string) error
}

// DirEntry is one child of a directory.
type DirEntry struct {
	Name      string
	IsDir     bool
	IsSymlink bool
}

// FileMeta describes a file or folder without following symlinks.
type FileMeta struct {
	IsDir bool
	// Size is the allocated size of a file; 0 for folders (use a SizeMeter).
	Size     int64
	Modified time.Time
	// Accessed is the last time the file was opened, as tracked by the file system.
	Accessed time.Time
}

// FileSystem lists folders and reads file metadata. It never modifies anything.
type FileSystem interface {
	ReadDir(path string) ([]DirEntry, error)
	Stat(path string) (FileMeta, error)
}

// PurgeableSpace reports space macOS can free on demand on the volume holding
// path (local snapshots, iCloud caches and other purgeable data).
type PurgeableSpace interface {
	Purgeable(path string) (int64, error)
}
