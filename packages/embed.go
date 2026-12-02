// Package packages embeds the compressed redistributable source catalog.
// Standard package files are loaded by the same SFP validator used for disk imports.
package packages

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"io/fs"
	"sort"
	"strings"
	"sync"
)

//go:embed vendors.yaml
var vendorSource []byte

// VendorSource returns canonical publishing identities and group order.
func VendorSource() []byte { return bytes.Clone(vendorSource) }

//go:embed tags.yaml
var tagSource []byte

// TagSource returns the controlled catalog tags and their display titles.
func TagSource() []byte { return bytes.Clone(tagSource) }

//go:embed deferred.yaml
var deferredSource []byte

// DeferredSource returns the independent, metadata-only catalog registrations.
func DeferredSource() []byte { return bytes.Clone(deferredSource) }

//go:embed catalog.zip
var archive []byte

var index = sync.OnceValues(func() (*zip.Reader, error) {
	return zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
})

func Roots() ([]string, error) {
	reader, err := index()
	if err != nil {
		return nil, err
	}
	roots := []string{}
	for _, f := range reader.File {
		if strings.Count(f.Name, "/") == 2 && strings.HasSuffix(f.Name, "/package.yaml") {
			roots = append(roots, strings.TrimSuffix(f.Name, "/package.yaml"))
		}
	}
	sort.Strings(roots)
	return roots, nil
}

// Files expands only the requested package and returns independent byte slices.
func Files(root string) (map[string][]byte, error) {
	if !fs.ValidPath(root) {
		return nil, fmt.Errorf("invalid catalog path")
	}
	reader, err := index()
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	for _, f := range reader.File {
		if !strings.HasPrefix(f.Name, root+"/") {
			continue
		}
		data, err := read(f)
		if err != nil {
			return nil, err
		}
		out[strings.TrimPrefix(f.Name, root+"/")] = data
	}
	if _, ok := out["package.yaml"]; !ok {
		return nil, fmt.Errorf("catalog package %q: %w", root, fs.ErrNotExist)
	}
	return out, nil
}
func read(f *zip.File) ([]byte, error) {
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}
