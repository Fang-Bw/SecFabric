package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"sigs.k8s.io/yaml"
)

func reassessReports(directories []string) error {
	if len(directories) == 0 {
		return fmt.Errorf("supply package directories to reassess")
	}
	for _, directory := range directories {
		if err := reassessReport(directory); err != nil {
			return err
		}
	}
	return nil
}
func reassessReport(directory string) error {
	directory = filepath.Clean(directory)
	p, validation := pkgspec.Load(directory)
	if len(validation.Errors) > 0 {
		return fmt.Errorf("invalid package %s", filepath.Base(directory))
	}
	path := filepath.Join(directory, "tests/parity/report.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var report RunReport
	if err = decodeJSON(bytes.NewReader(data), &report); err != nil {
		return err
	}
	assessRequests(p, &report)
	// Keep canonical map ordering used by writeReport so reassessment adds
	// evidence without reordering every recorded request and difference.
	value, err := jsonValue(report)
	if err != nil {
		return err
	}
	data, err = json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	if err = os.WriteFile(path, append(data, '\n'), 0644); err != nil {
		return err
	}
	manifest := filepath.Join(directory, "package.yaml")
	data, err = os.ReadFile(manifest)
	if err != nil {
		return err
	}
	var content map[string]any
	if err = yaml.Unmarshal(data, &content); err != nil {
		return err
	}
	catalog, ok := content["catalog"].(map[string]any)
	if ok && (catalog["verification"] == "octobus-parity" || catalog["verification"] == "octobus-request" || catalog["verification"] == "octobus-impl") {
		catalog["verification"] = report.Verification
		data, err = json.MarshalIndent(content, "", "  ")
		if err != nil {
			return err
		}
		if err = os.WriteFile(manifest, append(data, '\n'), 0644); err != nil {
			return err
		}
	}
	fmt.Printf("%s: %s (all mapped requests: %t)\n", filepath.Base(directory), report.Verification, report.AllMappedRequestsEqual)
	return nil
}
