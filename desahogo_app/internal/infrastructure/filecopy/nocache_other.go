//go:build !darwin

package filecopy

import (
	"os"
	"time"
)

func noCache(uintptr) {}

func accessTime(info os.FileInfo) time.Time { return info.ModTime() }
