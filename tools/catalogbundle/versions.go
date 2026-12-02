package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"sort"

	"golang.org/x/mod/semver"
)

const versionLockPath = "packages/versions.lock"

type versionRecord struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Digest  string `json:"digest"`
}

var packageName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// prepareVersionLock uses Package.Digest, computed by the same flattening loader
// as registry imports. History is append-only, including removed packages.
// All records are checked before the caller writes any generated output.
func prepareVersionLock(current []versionRecord, check bool) ([]byte, error) {
	previous, err := os.ReadFile(versionLockPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	history := []versionRecord{}
	if err == nil {
		if err := json.Unmarshal(previous, &history); err != nil {
			return nil, fmt.Errorf("%s: %w", versionLockPath, err)
		}
		if history == nil {
			return nil, fmt.Errorf("%s must contain a JSON array", versionLockPath)
		}
	}
	merged, err := mergeVersions(history, current)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", versionLockPath, err)
	}
	data, err := json.MarshalIndent(merged, "", "  ")
	if err != nil {
		return nil, err
	}
	data = append(data, '\n')
	if check && !bytes.Equal(previous, data) {
		return nil, fmt.Errorf("%s has drift; run make catalog", versionLockPath)
	}
	return data, nil
}

func mergeVersions(history, current []versionRecord) ([]versionRecord, error) {
	known := map[string]string{}
	latest := map[string]string{}
	for _, record := range history {
		key := record.Name + "@" + record.Version
		if err := validateVersionRecord(record); err != nil {
			return nil, err
		}
		if _, exists := known[key]; exists {
			return nil, fmt.Errorf("duplicate record %s", key)
		}
		known[key] = record.Digest
		if semver.Compare("v"+record.Version, "v"+latest[record.Name]) > 0 {
			latest[record.Name] = record.Version
		}
	}
	seen := map[string]bool{}
	for _, record := range current {
		if seen[record.Name] {
			return nil, fmt.Errorf("duplicate catalog identity %s", record.Name)
		}
		seen[record.Name] = true
		key := record.Name + "@" + record.Version
		if digest, exists := known[key]; exists {
			if digest != record.Digest {
				return nil, fmt.Errorf("%s content changed; increment the package version (locked records cannot be overwritten)", key)
			}
			continue
		}
		if previous := latest[record.Name]; previous != "" && semver.Compare("v"+record.Version, "v"+previous) <= 0 {
			return nil, fmt.Errorf("%s must be newer than %s; increment the package version", key, previous)
		}
		history = append(history, record)
	}
	sort.Slice(history, func(i, j int) bool {
		if history[i].Name != history[j].Name {
			return history[i].Name < history[j].Name
		}
		return history[i].Version < history[j].Version
	})
	return history, nil
}

func validateVersionRecord(record versionRecord) error {
	digest, err := hex.DecodeString(record.Digest)
	if !packageName.MatchString(record.Name) || !semver.IsValid("v"+record.Version) || err != nil || len(digest) != 32 {
		return fmt.Errorf("invalid name, version or SHA-256 digest in record %q@%q", record.Name, record.Version)
	}
	return nil
}
