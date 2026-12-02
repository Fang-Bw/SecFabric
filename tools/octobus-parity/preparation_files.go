package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

func referenceServices(cases []Case) []string {
	seen := map[string]bool{}
	for _, c := range cases {
		if c.ReferenceUnavailable == "" && c.Reference.Service != "" {
			seen[c.Reference.Service] = true
		}
	}
	result := []string{}
	for name := range seen {
		result = append(result, name)
	}
	sort.Strings(result)
	return result
}

func readManifest(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var manifest map[string]any
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, err
	}
	if manifest == nil {
		return nil, fmt.Errorf("reference manifest must be an object")
	}
	return manifest, nil
}

func prepareReferenceFiles(work string, cases []Case, evidence map[string]map[string]string) error {
	root := filepath.Join(work, "reference")
	for _, service := range referenceServices(cases) {
		if evidence[service] == nil {
			evidence[service] = map[string]string{}
		}
		directory := filepath.Join(root, "services", service)
		if err := resolveWorkspaceDependencies(root, directory, evidence[service], map[string]bool{}); err != nil {
			return err
		}
		files, err := relativeRuntimeFiles(root, directory)
		if err != nil {
			return err
		}
		if len(files) == 0 {
			continue
		}
		if err := bundleReferenceFiles(work, service, files); err != nil {
			return err
		}
		evidence[service]["import-root"] = "bundles/" + service + "//services/" + service
		for _, path := range files {
			evidence[service]["relative-file:"+filepath.ToSlash(path)] = "copied unchanged"
		}
	}
	return nil
}

func resolveWorkspaceDependencies(root, directory string, evidence map[string]string, visited map[string]bool) error {
	if visited[directory] {
		return nil
	}
	visited[directory] = true
	path := filepath.Join(directory, "package.json")
	manifest, err := readManifest(path)
	if err != nil {
		return err
	}
	changed, err := pinWorkspaceManifest(manifest, evidence)
	if err != nil {
		return err
	}
	deps, _ := manifest["dependencies"].(map[string]any)
	for name, value := range deps {
		version, ok := value.(string)
		if !ok || !strings.HasPrefix(version, "workspace:") {
			continue
		}
		target, err := findWorkspacePackage(root, name)
		if err != nil {
			return err
		}
		if err := resolveWorkspaceDependencies(root, target, evidence, visited); err != nil {
			return err
		}
		deps[name], changed = "file:"+target, true
		relative, _ := filepath.Rel(root, target)
		evidence["workspace:"+name] = filepath.ToSlash(relative)
	}
	if changed {
		return writeJSONFile(path, manifest)
	}
	return nil
}

func pinWorkspaceManifest(manifest map[string]any, pins map[string]string) (bool, error) {
	changed := false
	for _, group := range []string{"dependencies", "devDependencies"} {
		deps, _ := manifest[group].(map[string]any)
		for name, version := range deps {
			pin := pins[name]
			if pin == "" || pin == version {
				continue
			}
			if !registryVersionRange(version) {
				return false, fmt.Errorf("cannot override reference workspace dependency %s", name)
			}
			deps[name], changed = pin, true
		}
	}
	return changed, nil
}

func findWorkspacePackage(root, name string) (string, error) {
	var matches []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("reference workspace must not contain symlinks")
		}
		if entry.IsDir() || entry.Name() != "package.json" {
			return nil
		}
		manifest, err := readManifest(path)
		if err != nil {
			return err
		}
		if manifest["name"] == name {
			matches = append(matches, filepath.Dir(path))
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if len(matches) != 1 {
		return "", fmt.Errorf("workspace dependency %s must identify one package in the reference checkout", name)
	}
	return matches[0], nil
}

// Inspect only literal relative module imports. Preserve their reference-root
// layout, including transitive helpers, instead of rewriting implementation.
var relativeImport = regexp.MustCompile(`(?:from\s+|import\s*\(?\s*|require\s*\(\s*)["'](\.{1,2}/[^"'\r\n]+)["']`)

func relativeRuntimeFiles(root, directory string) ([]string, error) {
	seen := map[string]bool{}
	external := map[string]bool{}
	err := filepath.WalkDir(directory, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		return collectRelativeFiles(root, directory, path, seen, external)
	})
	files := []string{}
	for path := range external {
		files = append(files, path)
	}
	sort.Strings(files)
	return files, err
}

func collectRelativeFiles(root, directory, path string, seen, external map[string]bool) error {
	if seen[path] {
		return nil
	}
	seen[path] = true
	if err := validateReferenceFile(root, path); err != nil {
		return err
	}
	if !strings.HasPrefix(path, directory+string(filepath.Separator)) {
		relative, _ := filepath.Rel(root, path)
		external[relative] = true
	}
	if ext := filepath.Ext(path); ext != ".js" && ext != ".mjs" && ext != ".cjs" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	for _, match := range relativeImport.FindAllSubmatch(data, -1) {
		target := filepath.Clean(filepath.Join(filepath.Dir(path), string(match[1])))
		if err := collectRelativeFiles(root, directory, target, seen, external); err != nil {
			return err
		}
	}
	return nil
}

func validateReferenceFile(root, path string) error {
	relative, err := filepath.Rel(root, path)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return fmt.Errorf("relative reference import escapes the copied checkout")
	}
	current := root
	for _, part := range strings.Split(relative, string(filepath.Separator)) {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("relative reference imports must not use symlinks")
		}
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("relative reference import must name a regular file")
	}
	return nil
}

func bundleReferenceFiles(work, service string, files []string) error {
	root := filepath.Join(work, "reference")
	servicePath := filepath.Join("services", service)
	bundle := filepath.Join(work, "bundles", service)
	if err := copyReference(filepath.Join(root, servicePath), filepath.Join(bundle, servicePath)); err != nil {
		return err
	}
	for _, path := range files {
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			return err
		}
		target := filepath.Join(bundle, path)
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return err
		}
		if err := os.WriteFile(target, data, 0600); err != nil {
			return err
		}
	}
	manifest, err := readManifest(filepath.Join(root, servicePath, "package.json"))
	if err != nil {
		return err
	}
	bins, _ := manifest["bin"].(map[string]any)
	for name, value := range bins {
		launcher, ok := value.(string)
		if !ok || validateBinLauncher(filepath.Join(root, servicePath), launcher) != nil {
			return fmt.Errorf("relative-file bundle requires safe bin launchers")
		}
		bins[name] = filepath.ToSlash(filepath.Join(servicePath, launcher))
	}
	return writeJSONFile(filepath.Join(bundle, "package.json"), map[string]any{
		"name": service + "-parity-runtime", "version": "0.0.0", "private": true,
		"type": manifest["type"], "bin": bins, "dependencies": manifest["dependencies"],
	})
}
