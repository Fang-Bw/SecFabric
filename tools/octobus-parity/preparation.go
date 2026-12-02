package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Preparation is explicit report evidence and changes only the temporary copy.
// It fills missing runtime declarations, never overrides pinned dependencies or
// changes reference implementation/protobuf files.
func prepareReferenceDependencies(work string, cases []Case) (map[string]map[string]string, error) {
	prepared := map[string]map[string]string{}
	for _, c := range cases {
		if len(c.Reference.RuntimeDependencies) == 0 {
			continue
		}
		if err := validateDependencies(c.Reference); err != nil {
			return nil, err
		}
		additions := prepared[c.Reference.Service]
		if additions == nil {
			additions = map[string]string{}
			prepared[c.Reference.Service] = additions
		}
		for name, version := range c.Reference.RuntimeDependencies {
			if existing := additions[name]; existing != "" && existing != version {
				return nil, fmt.Errorf("conflicting reference dependency declarations")
			}
			additions[name] = version
		}
	}
	for service, dependencies := range prepared {
		path := filepath.Join(work, "reference", "services", service, "package.json")
		if err := addMissingDependencies(path, dependencies); err != nil {
			return nil, err
		}
	}
	if err := prepareReferenceBinRenames(work, cases, prepared); err != nil {
		return nil, err
	}
	if err := prepareReferenceFiles(work, cases, prepared); err != nil {
		return nil, err
	}
	return prepared, nil
}

type BinRename struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func prepareReferenceBinRenames(work string, cases []Case, prepared map[string]map[string]string) error {
	seen := map[string]BinRename{}
	for _, c := range cases {
		rename := c.Reference.RuntimeBinRename
		if rename == nil {
			continue
		}
		if err := validateDependencies(c.Reference); err != nil {
			return err
		}
		service := c.Reference.Service
		if previous, ok := seen[service]; ok && previous != *rename {
			return fmt.Errorf("conflicting reference bin rename declarations")
		}
		seen[service] = *rename
		path := filepath.Join(work, "reference", "services", service, "package.json")
		if err := renameReferenceBin(path, *rename); err != nil {
			return err
		}
		if prepared[service] == nil {
			prepared[service] = map[string]string{}
		}
		prepared[service]["bin-rename:"+rename.From] = rename.To
	}
	return nil
}

// Rename only a sole declared launcher in the temporary manifest. The launcher
// path, source files and protobuf definitions remain byte-for-byte unchanged.
func renameReferenceBin(path string, rename BinRename) error {
	names := regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)
	if !names.MatchString(rename.From) || !names.MatchString(rename.To) || rename.From == rename.To {
		return fmt.Errorf("bin rename requires two distinct safe names")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var manifest map[string]any
	if err := json.Unmarshal(data, &manifest); err != nil {
		return err
	}
	bins, ok := manifest["bin"].(map[string]any)
	if !ok || len(bins) != 1 {
		return fmt.Errorf("bin rename requires exactly one existing launcher")
	}
	launcher, found := bins[rename.From]
	if !found {
		launcher, found = bins[rename.To]
	}
	target, valid := launcher.(string)
	if !found || !valid {
		return fmt.Errorf("bin rename source is not the existing launcher")
	}
	if err := validateBinLauncher(filepath.Dir(path), target); err != nil {
		return err
	}
	manifest["bin"] = map[string]any{rename.To: target}
	return writeJSONFile(path, manifest)
}

func validateBinLauncher(directory, launcher string) error {
	if !strings.HasPrefix(launcher, "bin/") || filepath.Clean(launcher) != launcher || strings.Contains(launcher, "\\") || strings.Count(launcher, "/") != 1 {
		return fmt.Errorf("bin rename requires a safe existing bin launcher")
	}
	parent, err := os.Lstat(filepath.Join(directory, "bin"))
	if err != nil || !parent.IsDir() {
		return fmt.Errorf("bin launcher directory must be a real directory")
	}
	info, err := os.Lstat(filepath.Join(directory, launcher))
	if err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("bin launcher must be an existing regular file")
	}
	return nil
}
func validateDependencies(call Call) error {
	service := regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)
	name := regexp.MustCompile(`^(@[a-z0-9_.-]+/)?[a-z0-9_.-]+$`)
	version := regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
	if !service.MatchString(call.Service) {
		return fmt.Errorf("unsafe reference service")
	}
	for key, value := range call.RuntimeDependencies {
		if !name.MatchString(key) || !version.MatchString(value) {
			return fmt.Errorf("runtime dependencies require registry package names and exact versions")
		}
	}
	return nil
}
func addMissingDependencies(path string, additions map[string]string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var manifest map[string]any
	if err := json.Unmarshal(data, &manifest); err != nil {
		return err
	}
	dependencies, ok := manifest["dependencies"].(map[string]any)
	if !ok && manifest["dependencies"] != nil {
		return fmt.Errorf("invalid reference dependency manifest")
	}
	if dependencies == nil {
		dependencies = map[string]any{}
	}
	for name, version := range additions {
		if existing, ok := dependencies[name]; ok && existing != version && !registryVersionRange(existing) {
			return fmt.Errorf("cannot override reference dependency %s", name)
		}
		dependencies[name] = version
	}
	manifest["dependencies"] = dependencies
	return writeJSONFile(path, manifest)
}

func registryVersionRange(value any) bool {
	text, ok := value.(string)
	return ok && (strings.HasPrefix(text, "^") || strings.HasPrefix(text, "~") || text == "*")
}
