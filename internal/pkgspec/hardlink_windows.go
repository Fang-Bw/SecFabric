//go:build windows

package pkgspec

import "io/fs"

// Windows FileInfo.Sys() does not expose POSIX Stat_t.Nlink; archive import
// still enforces tar header type and regular-file checks.
func isHardLink(_ fs.FileInfo) bool {
	return false
}
