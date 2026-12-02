package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
)

// This is the only online preparation path. It executes the package manager
// against exact fixture declarations, with all package lifecycle scripts off.
// Reference sources are neither loaded nor executed during registry access.
func prepareDependencyCache(ctx context.Context, directories []string, cache string) error {
	if len(directories) == 0 {
		return fmt.Errorf("supply package directories to prepare dependencies")
	}
	specs := map[string]bool{}
	for _, directory := range directories {
		cases, err := loadCases(directory)
		if err != nil {
			return err
		}
		for _, c := range cases {
			for name, version := range c.Reference.RuntimeDependencies {
				specs[name+"@"+version] = true
			}
		}
	}
	ordered := []string{}
	for spec := range specs {
		ordered = append(ordered, spec)
	}
	sort.Strings(ordered)
	work, err := parityWorkspace()
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	if err := os.MkdirAll(cache, 0700); err != nil {
		return err
	}
	for index, spec := range ordered {
		directory := filepath.Join(work, fmt.Sprintf("dependency-%d", index))
		if err := os.Mkdir(directory, 0700); err != nil {
			return err
		}
		if err := writeJSONFile(filepath.Join(directory, "package.json"), map[string]any{"private": true}); err != nil {
			return err
		}
		// Cache each declared package's dependency graph without inventing peer
		// versions. Required peers must be pinned by the fixture as well; the
		// real offline install still validates the complete service manifest.
		command := exec.CommandContext(ctx, "npm", "install", "--ignore-scripts", "--legacy-peer-deps", "--no-audit", "--no-fund", "--package-lock=false", "--no-save", "--cache", cache, "--", spec)
		command.Dir = directory
		command.Env = append(os.Environ(), "npm_config_offline=false", "npm_config_ignore_scripts=true")
		if output, err := command.CombinedOutput(); err != nil {
			return fmt.Errorf("dependency cache preparation for %s: %w: %s", spec, err, output)
		}
		fmt.Printf("cached %s\n", spec)
	}
	return nil
}
