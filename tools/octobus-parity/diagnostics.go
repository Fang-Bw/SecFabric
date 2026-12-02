package main

import (
	"io/fs"
	"os"
	"path/filepath"
)

// Keep only bounded runtime log files, never reference implementation files.
func copyRuntimeLogs(work, output string, cases []Case) error {
	state := filepath.Join(work, "state")
	if _, err := os.Stat(state); os.IsNotExist(err) {
		return nil
	}
	return filepath.WalkDir(state, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if entry.Name() != "stderr.log" && entry.Name() != "stdout.log" {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		data := []byte("Runtime log exceeded the 8 MiB diagnostic bound; omitted.\n")
		if info.Size() <= 8<<20 {
			data, err = os.ReadFile(path)
			if err != nil {
				return err
			}
		}
		relative, err := filepath.Rel(work, path)
		if err != nil {
			return err
		}
		target := filepath.Join(output, relative)
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return err
		}
		return os.WriteFile(target, redactLog(data, cases), 0600)
	})
}
