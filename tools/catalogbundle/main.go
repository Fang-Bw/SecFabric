// catalogbundle compresses the redistributable source tree deterministically.
package main

import (
	"archive/zip"
	"bytes"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/pkgspec"
	packagedata "github.com/JimWen/secfabric/packages"
)

func main() {
	check := flag.Bool("check", false, "Check embedded catalog drift")
	flag.Parse()
	if err := run(*check); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(check bool) error {
	tags, err := catalog.ParseTagRegistry(packagedata.TagSource())
	if err != nil {
		return err
	}
	vendors, err := catalog.ParseVendorRegistry(packagedata.VendorSource())
	if err != nil {
		return err
	}
	paths, err := filepath.Glob("packages/*/*/package.yaml")
	if err != nil {
		return err
	}
	names := []string{}
	fileBytes := map[string][]byte{}
	versions := []versionRecord{}
	for _, manifest := range paths {
		dir := filepath.Dir(manifest)
		pkgFiles := map[string][]byte{}
		err = filepath.WalkDir(dir, func(name string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("catalog symlink: %s", name)
			}
			if !entry.IsDir() {
				raw, readErr := os.ReadFile(name)
				if readErr != nil {
					return readErr
				}
				// 统一转换为 LF 再计算摘要与打包，避免 Windows core.autocrlf 检出 CRLF 破坏跨平台确定性摘要。
				normalized := bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n"))
				rel := strings.TrimPrefix(filepath.ToSlash(name), filepath.ToSlash(dir)+"/")
				pkgFiles[rel] = normalized
				fileBytes[name] = normalized
				names = append(names, name)
			}
			return nil
		})
		if err != nil {
			return err
		}
		pkg, report := pkgspec.FromFiles(pkgFiles)
		if len(report.Errors) > 0 {
			return fmt.Errorf("catalog %s: %s", manifest, report.String())
		}
		if err := pkgspec.RequireCompleteClassification(pkg); err != nil {
			return fmt.Errorf("catalog %s: %w", manifest, err)
		}
		if pkg.Catalog == nil {
			return fmt.Errorf("catalog %s requires metadata", manifest)
		}
		if _, _, err := vendors.Resolve(pkg.Catalog.Vendor); err != nil {
			return fmt.Errorf("catalog %s: %w", manifest, err)
		}
		if _, err := tags.Resolve(pkg.Catalog.Tags); err != nil {
			return fmt.Errorf("catalog %s: %w", manifest, err)
		}
		versions = append(versions, versionRecord{pkg.Metadata.Name, pkg.Metadata.Version, pkg.Digest})
	}
	if len(paths) == 0 {
		return fmt.Errorf("no catalog packages found")
	}
	lock, err := prepareVersionLock(versions, check)
	if err != nil {
		return err
	}
	sort.Strings(names)
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	for _, name := range names {
		data := fileBytes[name]
		header := &zip.FileHeader{Name: strings.TrimPrefix(filepath.ToSlash(name), "packages/"), Method: zip.Deflate}
		header.SetMode(0644)
		dst, err := writer.CreateHeader(header)
		if err != nil {
			return err
		}
		if _, err = dst.Write(data); err != nil {
			return err
		}
	}
	if err = writer.Close(); err != nil {
		return err
	}
	if _, err = packagedata.CompressedBudget(buf.Bytes()); err != nil {
		return err
	}
	const output = "packages/catalog.zip"
	if check {
		old, err := os.ReadFile(output)
		if err != nil {
			return err
		}
		if !bytes.Equal(old, buf.Bytes()) {
			return fmt.Errorf("%s has drift; run make catalog", output)
		}
		return nil
	}
	if err := os.WriteFile(output, buf.Bytes(), 0644); err != nil {
		return err
	}
	return os.WriteFile(versionLockPath, lock, 0644)
}
