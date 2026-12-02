package convert

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ReportPath keeps development records outside packages and, inside a checkout,
// confines them to docs/conversion. Resolve existing symlinks before checking.
func ReportPath(destination, output string) (string, error) {
	if destination == "" {
		return "", nil
	}
	path, err := resolvedPath(destination)
	if err != nil {
		return "", err
	}
	out, err := resolvedPath(output)
	if err != nil {
		return "", err
	}
	if within(out, path) {
		return "", fmt.Errorf("conversion report must be outside the package")
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for _, start := range []string{filepath.Dir(path), cwd} {
		root := checkoutRoot(start)
		if root != "" && within(root, path) && !within(filepath.Join(root, "docs", "conversion"), path) {
			return "", fmt.Errorf("conversion reports in a repository must be under docs/conversion")
		}
	}
	return path, nil
}

func resolvedPath(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	parent := absolute
	suffix := []string{}
	for {
		resolved, err := filepath.EvalSymlinks(parent)
		if err == nil {
			for i := len(suffix) - 1; i >= 0; i-- {
				resolved = filepath.Join(resolved, suffix[i])
			}
			return resolved, nil
		}
		if !os.IsNotExist(err) {
			return "", err
		}
		next := filepath.Dir(parent)
		if next == parent {
			return "", err
		}
		suffix = append(suffix, filepath.Base(parent))
		parent = next
	}
}
func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
func checkoutRoot(start string) string {
	for dir := start; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir
		}
		if filepath.Dir(dir) == dir {
			return ""
		}
	}
}

// WriteReport publishes only statistics and source coordinates, never extracted
// prose, fixture payloads, source files or local absolute paths.
func WriteReport(destination, output string, r *Report) error {
	path, err := ReportPath(destination, output)
	if err != nil || path == "" {
		return err
	}
	r.Recount()
	sources := []string{r.Source}
	seen := map[string]bool{r.Source: true}
	for _, ref := range r.SourceRefs {
		if !seen[ref] {
			sources = append(sources, ref)
			seen[ref] = true
		}
	}
	sort.Strings(sources)
	data, err := json.MarshalIndent(struct {
		Summary Summary  `json:"summary"`
		Sources []string `json:"sources"`
	}{r.Summary, sources}, "", "  ")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".secfabric-report-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(append(data, '\n'))
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}
