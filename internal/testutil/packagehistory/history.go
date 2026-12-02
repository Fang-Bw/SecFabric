// Package packagehistory provides frozen, authored release evidence to tests.
// It is not used by the server or catalog generation.
package packagehistory

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/mod/semver"
)

type Record struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Digest  string `json:"digest"`
}

// Root locates the repository containing the running test, including disposable
// copies. There is deliberately no environment override that can bypass checks.
func Root(t testing.TB) string {
	t.Helper()
	dir, err := os.Getwd()
	require.NoError(t, err)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		next := filepath.Dir(dir)
		require.NotEqual(t, dir, next, "repository root not found")
		dir = next
	}
}

func fixture(t testing.TB, name, checksum string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(Root(t), "internal/testutil/packagehistory/testdata", name))
	require.NoError(t, err)
	require.Equal(t, checksum, fmt.Sprintf("%x", sha256.Sum256(data)), "historical evidence must not be refreshed")
	return data
}

var archives sync.Map

func archive(t testing.TB) *zip.Reader {
	t.Helper()
	root := Root(t)
	if cached, ok := archives.Load(root); ok {
		return cached.(*zip.Reader)
	}
	data := fixture(t, "catalog-r16c0.zip", "69a5548969a39ef1bf5d038b5756fcb7f5b87ea52db6ce0796464c8cebde6915")
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	require.NoError(t, err)
	archives.Store(root, r)
	return r
}

func Roots(t testing.TB) []string {
	t.Helper()
	var roots []string
	for _, file := range archive(t).File {
		if strings.Count(file.Name, "/") == 2 && strings.HasSuffix(file.Name, "/package.yaml") {
			roots = append(roots, strings.TrimSuffix(file.Name, "/package.yaml"))
		}
	}
	sort.Strings(roots)
	return roots
}

// Files reads the published snapshot, never today's package directory. Historical
// byte/field assertions use these files; current behavior is tested separately.
func Files(t testing.TB, path string) map[string][]byte {
	t.Helper()
	path = strings.TrimPrefix(path, "packages/")
	files := map[string][]byte{}
	for _, file := range archive(t).File {
		if !strings.HasPrefix(file.Name, path+"/") {
			continue
		}
		r, err := file.Open()
		require.NoError(t, err)
		data, err := io.ReadAll(r)
		require.NoError(t, err)
		require.NoError(t, r.Close())
		files[strings.TrimPrefix(file.Name, path+"/")] = data
	}
	require.Contains(t, files, "package.yaml", path)
	return files
}

func ReadFile(t testing.TB, path string) []byte {
	t.Helper()
	r, err := archive(t).Open(strings.TrimPrefix(path, "packages/"))
	require.NoError(t, err)
	data, err := io.ReadAll(r)
	require.NoError(t, err)
	require.NoError(t, r.Close())
	return data
}

func HistoricalRecords(t testing.TB) []Record {
	t.Helper()
	data := fixture(t, "versions-r16c0.json", "0bfe1518736c4cde692b1da2532670c9f77a8519b682cd2276a55cf9255fbcfc")
	var records []Record
	require.NoError(t, json.Unmarshal(data, &records))
	return records
}

func CurrentRecords(t testing.TB) []Record {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(Root(t), "packages/versions.lock"))
	require.NoError(t, err)
	var records []Record
	require.NoError(t, json.Unmarshal(data, &records))
	return records
}

// RequireCurrent replaces a frozen "latest == release" assertion: the release
// and every preceding digest stay exact; today's identity must be the newest
// locked version and its effective bytes must match that lock.
func RequireCurrent(t testing.TB, name, version, digest, minimum string) {
	t.Helper()
	require.NoError(t, CheckRelease(HistoricalRecords(t), CurrentRecords(t), Record{name, version, digest}, minimum))
}

func recordIndex(records []Record) (map[string]string, map[string]string, error) {
	byID, latest := map[string]string{}, map[string]string{}
	for _, record := range records {
		key := record.Name + "@" + record.Version
		digest, err := hex.DecodeString(record.Digest)
		if record.Name == "" || !semver.IsValid("v"+record.Version) || err != nil || len(digest) != 32 {
			return nil, nil, fmt.Errorf("invalid historical record %s", key)
		}
		if _, exists := byID[key]; exists {
			return nil, nil, fmt.Errorf("duplicate historical record %s", key)
		}
		byID[key] = record.Digest
		if semver.Compare("v"+record.Version, "v"+latest[record.Name]) > 0 {
			latest[record.Name] = record.Version
		}
	}
	return byID, latest, nil
}

// CheckRelease compares semantic versions (1.0.10 > 1.0.9), not the lexical
// ordering used to serialize versions.lock. New records can only extend history.
func CheckRelease(baseline, history []Record, current Record, minimum string) error {
	old, prior, err := recordIndex(baseline)
	if err != nil {
		return err
	}
	locked, latest, err := recordIndex(history)
	if err != nil {
		return err
	}
	for key, digest := range old {
		if locked[key] != digest {
			return fmt.Errorf("historical digest changed or missing: %s", key)
		}
	}
	for _, record := range history {
		key := record.Name + "@" + record.Version
		if _, exists := old[key]; !exists && prior[record.Name] != "" && semver.Compare("v"+record.Version, "v"+prior[record.Name]) <= 0 {
			return fmt.Errorf("release %s does not extend locked history", key)
		}
	}
	if !semver.IsValid("v"+minimum) || locked[current.Name+"@"+minimum] == "" {
		return fmt.Errorf("historical release %s@%s missing", current.Name, minimum)
	}
	if semver.Compare("v"+current.Version, "v"+minimum) < 0 || current.Version != latest[current.Name] {
		return fmt.Errorf("current release %s@%s rolled back from %s", current.Name, current.Version, latest[current.Name])
	}
	if current.Digest == "" || locked[current.Name+"@"+current.Version] != current.Digest {
		return fmt.Errorf("current release %s@%s is unlocked or content changed", current.Name, current.Version)
	}
	return nil
}
