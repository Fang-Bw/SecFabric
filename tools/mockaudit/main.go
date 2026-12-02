// mockaudit executes the embedded catalog against isolated registered simulators.
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"github.com/JimWen/secfabric/internal/mockaudit"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"syscall"
)

func main() {
	check := flag.Bool("check", false, "Rerun the audit and fail on generated report drift without writing")
	output := flag.String("output", "docs/catalog", "Generated report directory")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, *output, *check); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(ctx context.Context, dir string, check bool) error {
	report, err := mockaudit.RunRegistered(ctx, ".")
	if err != nil {
		return err
	}
	files, err := report.Files()
	if err != nil {
		return err
	}
	if err = syncFiles(dir, files, check); err != nil {
		return err
	}
	s := report.Summary()
	fmt.Printf("%d packages; %d checks; %d ok; %d expected not applicable; %d gaps across %d packages\n", s.Packages, s.Checks, s.OK, s.NotApplicable, s.Gaps, s.AffectedPackages)
	return nil
}
func syncFiles(dir string, files map[string][]byte, check bool) error {
	names := []string{}
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		path := filepath.Join(dir, name)
		if check {
			old, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(old, files[name]) {
				return fmt.Errorf("%s has drift; run make mock-audit", path)
			}
			continue
		}
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
		if err := os.WriteFile(path, files[name], 0644); err != nil {
			return err
		}
	}
	return nil
}
