// Package application contains Desahogo's use cases. It depends on the domain
// and on the ports declared here; infrastructure provides the adapters.
package application

import "context"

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
