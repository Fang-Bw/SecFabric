//go:build !windows

package pkgspec

import (
	"io/fs"
	"syscall"
)

func isHardLink(info fs.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && stat.Nlink > 1
}
