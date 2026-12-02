package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkglive"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/spf13/cobra"
)

func runLiveTests(cmd *cobra.Command, source, envFile, version string) error {
	if envFile == "" {
		return errors.New("--live requires --env-file")
	}
	info, err := os.Lstat(source)
	if err != nil || !info.IsDir() {
		return errors.New("live tests require a package directory")
	}
	p, validation := pkgspec.Load(source)
	if len(validation.Errors) > 0 {
		return errors.New("live package validation failed; validate the package offline")
	}
	d, err := pkglive.ReadEnvironment(envFile)
	if err != nil {
		return err
	}
	if version == "" {
		version = p.Metadata.ProductVersions
	}
	cache := filepath.Join(".cache", "live", p.Metadata.Name)
	if err = os.MkdirAll(cache, 0700); err != nil {
		return errors.New("cannot create private live cache")
	}
	report, err := pkglive.RunObserved(cmd.Context(), p, d, version, func(index int, result executor.Result) error {
		raw, err := json.Marshal(result)
		if err != nil {
			return err
		}
		path := filepath.Join(cache, fmt.Sprintf("case-%03d.json", index))
		if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
			return errors.New("cache destination is not regular")
		}
		return os.WriteFile(path, raw, 0600)
	})
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return errors.New("cannot encode live report")
	}
	dir := filepath.Join(source, "tests", "live")
	if err = os.MkdirAll(dir, 0755); err != nil {
		return errors.New("cannot create live report directory")
	}
	path := filepath.Join(dir, "report-"+report.ProductVersion+".json")
	// O_EXCL prevents following an existing symlink. Replace a regular report
	// only after validating its type; never write raw device records here.
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() {
			return errors.New("live report destination is not regular")
		}
		if err = os.Remove(path); err != nil {
			return errors.New("cannot replace live report")
		}
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return errors.New("cannot create live report")
	}
	_, writeErr := f.Write(append(raw, '\n'))
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		return errors.New("cannot persist live report")
	}
	if err = json.NewEncoder(cmd.OutOrStdout()).Encode(report); err != nil {
		return err
	}
	if !report.Success {
		return errors.New("live tests failed; see value-free report")
	}
	return nil
}
