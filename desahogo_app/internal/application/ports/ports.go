// Package application contains Desahogo's use cases. It depends on the domain
// and on the ports declared here; infrastructure provides the adapters.
package ports

import (
	"context"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/recommendation"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/volume"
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

// FinderTrash moves an item to the Trash through Finder, which asks for the
// administrator password when the item belongs to another user (root-owned
// apps installed by a .pkg).
type FinderTrash interface {
	TrashWithFinder(ctx context.Context, path string) error
}

// TrashBin moves items to the macOS Trash and empties it.
type TrashBin interface {
	Trash(path string) error
	Empty() error
}

// LoginItem opens Desahogo hidden in the menu bar when the user logs in.
type LoginItem interface {
	// SetEnabled registers (refreshing the app's current location) or
	// unregisters the login item; both are idempotent.
	SetEnabled(enabled bool) error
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
	Run(ctx context.Context, cmd recommendation.Command) (CommandOutput, error)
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
	Size int64
	// Length is the logical length of a file's content; 0 for folders.
	Length   int64
	Modified time.Time
	// Accessed is the last time the file was opened, as tracked by the file system.
	Accessed time.Time
}

// FileSystem lists folders and reads file metadata. It never modifies anything.
type FileSystem interface {
	ReadDir(path string) ([]DirEntry, error)
	Stat(path string) (FileMeta, error)
}

// FileReader reads small files, such as a project's package.json. It never
// follows symlinks and never modifies anything.
type FileReader interface {
	// ReadFile returns the content of a regular file of at most max bytes.
	ReadFile(path string, max int64) ([]byte, error)
}

// PurgeableSpace reports space macOS can free on demand on the volume holding
// path (local snapshots, iCloud caches and other purgeable data).
type PurgeableSpace interface {
	Purgeable(path string) (int64, error)
}

// FileEntry is one regular file found by a FileLister.
type FileEntry struct {
	Path string
	// Size is the logical length of the file's content.
	Size int64
	// Allocated is the space its blocks take on disk.
	Allocated int64
	Modified  time.Time
}

// FileLister lists regular files of at least minSize bytes under roots.
// Implementations must call emit and onError from a single goroutine, must
// never follow symlinks, must not descend into folders where skipDir returns
// true, and must emit each hardlinked inode once.
type FileLister interface {
	List(ctx context.Context, roots []string, minSize int64, skipDir func(path string) bool,
		emit func(FileEntry), onError func(path string, err error)) error
}

// Digest is a SHA-256 hash.
type Digest [32]byte

// ContentHasher reads file contents to compare them. It is safe for concurrent
// use, never follows symlinks and never modifies files.
type ContentHasher interface {
	// Sample hashes the first and the last n bytes of a file of the given size.
	Sample(path string, size, n int64) (Digest, error)
	// Full streams the whole file through SHA-256, reporting bytes read to progress.
	Full(ctx context.Context, path string, progress func(n int64)) (Digest, error)
}

// CloneInspector reports how much of a file is not shared with APFS clones.
type CloneInspector interface {
	// PrivateSize returns the bytes only this file uses; ok is false when unknown.
	PrivateSize(path string) (size int64, ok bool)
}

// BundleInfo is what an app bundle's Info.plist says about it.
type BundleInfo struct {
	ID          string
	Name        string
	DisplayName string
	Version     string
}

// BundleReader reads the Info.plist of an app bundle. It never modifies anything.
type BundleReader interface {
	ReadBundle(ctx context.Context, appPath string) (BundleInfo, error)
}

// ProcessLister reports the executable paths of the running processes.
type ProcessLister interface {
	Executables(ctx context.Context) ([]string, error)
}

// AppUsage reports when apps were last opened. Unknown apps are left out.
type AppUsage interface {
	LastUsed(ctx context.Context, appPaths []string) map[string]time.Time
}

// VolumeInspector reports what the system knows about a mounted volume. It
// never modifies anything.
type VolumeInspector interface {
	Inspect(ctx context.Context, mount string) (volume.VolumeInfo, error)
}

// CopyPlan is what copying a file or folder tree involves.
type CopyPlan struct {
	// Bytes is the logical length of every regular file.
	Bytes int64
	Files int
	// LargestFile is the length of the biggest regular file.
	LargestFile int64
	// Fingerprint identifies the tree as it is now: every entry's path and
	// type, and each file's size and modification time.
	Fingerprint Digest
}

// CopyProgress is reported while one tree is copied; counters are cumulative
// for that tree.
type CopyProgress struct {
	BytesCopied   int64
	BytesVerified int64
	CurrentPath   string
}

// CopyReport summarizes a verified copy.
type CopyReport struct {
	Files int
	Bytes int64
	// Fingerprint identifies the source tree that was copied, like CopyPlan's.
	Fingerprint Digest
	// Warnings lists items that were skipped or not fully preserved.
	Warnings []CleanFailure
}

// TreeCopier copies a file or folder tree to a new path and proves the copy
// is complete. It never modifies or removes the source.
type TreeCopier interface {
	// Plan measures src without modifying anything.
	Plan(ctx context.Context, src string) (CopyPlan, error)
	// Copy creates dst, which must not exist, and verifies the size and the
	// SHA-256 of every regular file against the source. On any error or
	// cancellation it removes what it created and nothing else.
	Copy(ctx context.Context, src, dst string, progress func(CopyProgress)) (CopyReport, error)
}
