package pkgspec

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
)

const (
	MaxFileBytes    int64 = 2 * 1024 * 1024
	MaxPackageBytes int64 = 20 * 1024 * 1024
	MaxFiles              = 500
)

type fileReader struct {
	files  map[string][]byte
	seen   map[string]bool
	total  int64
	count  int
	report *Report
}

func safePath(name string) bool {
	if name == "" || strings.HasPrefix(name, "/") || strings.ContainsAny(name, "\\\x00:") {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if part == ".." || part == "." || part == "" {
			return false
		}
	}
	return true
}
func accepted(name string) bool {
	if (strings.HasPrefix(name, "tests/live/report-") || strings.HasPrefix(name, "tests/lab/report-")) && strings.Count(name, "/") == 2 && strings.HasSuffix(name, ".json") {
		return true
	}
	if strings.HasPrefix(name, "upstream/") {
		return !strings.HasPrefix(strings.TrimPrefix(name, "upstream/"), "upstream/") && accepted(strings.TrimPrefix(name, "upstream/"))
	}
	switch name {
	case "interfaces.yaml", "package.yaml", "connector.yaml", "capabilities.yaml", "datasets.yaml", "README.md", "LICENSE", "NOTICE", "CONVERSION_REPORT.md", "conversion-report.json":
		return true
	}
	if strings.HasPrefix(name, "operations/") && strings.Count(name, "/") == 1 && strings.HasSuffix(name, ".yaml") {
		return true
	}
	return strings.HasPrefix(name, "tests/") && strings.HasSuffix(name, ".yaml")
}
func (r *fileReader) add(name string, size int64, src io.Reader) error {
	if !safePath(name) {
		return fmt.Errorf("unsafe archive path")
	}
	if r.seen[name] {
		return fmt.Errorf("duplicate path %s", name)
	}
	r.seen[name] = true
	r.count++
	r.total += size
	if size < 0 || size > MaxFileBytes || r.total > MaxPackageBytes || r.count > MaxFiles {
		return fmt.Errorf("package size or file count limit exceeded at %s", name)
	}
	if !accepted(name) {
		r.report.Warnings = append(r.report.Warnings, Issue{name, "$", "ignored", "unrecognized file ignored"})
		return nil
	}
	b, err := io.ReadAll(io.LimitReader(src, MaxFileBytes+1))
	if err != nil {
		return err
	}
	if int64(len(b)) != size {
		return fmt.Errorf("file size changed at %s", name)
	}
	r.files[name] = b
	return nil
}
func (r *fileReader) directory(root string) error {
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("non-regular file rejected: %s", p)
		}
		if stat, ok := info.Sys().(*syscall.Stat_t); ok && stat.Nlink > 1 {
			return fmt.Errorf("hard link rejected: %s", p)
		}
		name, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		opened, err := f.Stat()
		if err != nil {
			return err
		}
		if !os.SameFile(info, opened) {
			return fmt.Errorf("file changed while opening: %s", name)
		}
		return r.add(filepath.ToSlash(name), info.Size(), f)
	})
}
func (r *fileReader) archive(name string) error {
	f, err := os.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if err = r.entry(h, tr); err != nil {
			return err
		}
	}
	// Consume the trailer so a bad gzip checksum is not silently accepted.
	_, err = io.Copy(io.Discard, io.LimitReader(gz, MaxPackageBytes+1))
	return err
}
func (r *fileReader) entry(h *tar.Header, tr io.Reader) error {
	name := strings.TrimSuffix(h.Name, "/")
	if !safePath(name) {
		return fmt.Errorf("unsafe archive path")
	}
	if h.Typeflag == tar.TypeDir {
		return nil
	}
	if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA {
		return fmt.Errorf("archive entry is not a regular file: %s", name)
	}
	return r.add(name, h.Size, tr)
}
func sortedFiles(files map[string][]byte) []string {
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
func digest(files map[string][]byte) string {
	h := sha256.New()
	for _, n := range sortedFiles(files) {
		_, _ = io.WriteString(h, n)
		_, _ = h.Write([]byte{0})
		_, _ = h.Write(files[n])
	}
	return hex.EncodeToString(h.Sum(nil))
}
func Pack(source, destination string) error {
	p, r := Load(source)
	if len(r.Errors) > 0 {
		return fmt.Errorf("package validation failed: %s", r.String())
	}
	f, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	err = writeArchive(f, p.Files)
	closeErr := f.Close()
	if err != nil {
		_ = os.Remove(destination)
		return err
	}
	return closeErr
}
func writeArchive(w io.Writer, files map[string][]byte) error {
	gz := gzip.NewWriter(w)
	tw := tar.NewWriter(gz)
	for _, name := range sortedFiles(files) {
		b := files[name]
		if err := tw.WriteHeader(&tar.Header{Name: path.Clean(name), Mode: 0644, Size: int64(len(b))}); err != nil {
			return err
		}
		if _, err := tw.Write(b); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}
