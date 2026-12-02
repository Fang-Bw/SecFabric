package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func buildReferenceWorkspaces(ctx context.Context, work string, prepared map[string]map[string]string) error {
	paths := map[string]bool{}
	for _, evidence := range prepared {
		for key, relative := range evidence {
			if strings.HasPrefix(key, "workspace:") {
				paths[relative] = true
			}
		}
	}
	ordered := []string{}
	for path := range paths {
		ordered = append(ordered, path)
	}
	sort.Strings(ordered)
	for _, relative := range ordered {
		directory := filepath.Join(work, "reference", filepath.FromSlash(relative))
		manifest, err := readManifest(filepath.Join(directory, "package.json"))
		if err != nil {
			return err
		}
		if err := runOfflineWorkspaceNPM(ctx, directory, "install", "--ignore-scripts", "--package-lock=false", "--no-audit", "--no-fund"); err != nil {
			return err
		}
		scripts, _ := manifest["scripts"].(map[string]any)
		if build, ok := scripts["build"].(string); ok && build != "" {
			if err := runOfflineWorkspaceNPM(ctx, directory, "run", "build", "--ignore-scripts"); err != nil {
				return err
			}
		}
	}
	return nil
}

func runOfflineWorkspaceNPM(ctx context.Context, directory string, args ...string) error {
	command, err := isolatedReferenceCommand(ctx, "npm", args...)
	if err != nil {
		return err
	}
	command.Dir = directory
	command.Env = referenceRuntimeEnvironment("npm_config_audit=false")
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("offline reference workspace preparation failed (prepare its declared dependencies first): %w: %s", err, output)
	}
	return nil
}

func referenceNeedsStop(work, service string) (bool, error) {
	manifest, err := readManifest(filepath.Join(work, "reference", "services", service, "service.json"))
	if os.IsNotExist(err) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	runtime, _ := manifest["runtime"].(map[string]any)
	switch runtime["mode"] {
	case nil, "", "long-running":
		return true, nil
	case "on-demand":
		return false, nil
	default:
		return false, fmt.Errorf("unsupported reference runtime mode")
	}
}

func (g *gateway) referenceSource(service string) string {
	if _, err := os.Stat(filepath.Join(g.work, "bundles", service, "package.json")); err == nil {
		return filepath.Join(g.work, "bundles", service) + "//services/" + service
	}
	return filepath.Join(g.work, "reference", "services", service)
}
