package convert

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// WriteAll publishes a service collection as a single directory transaction.
// A failure in any package preserves the previous complete collection.
func WriteAll(ctx context.Context, results []Result, out string, force bool) error {
	if len(results) == 0 {
		return fmt.Errorf("at least one converted package is required")
	}
	return writeOutput(ctx, out, force, func(stage string) error {
		if _, err := os.Stat(out); err == nil {
			if err = os.CopyFS(stage, os.DirFS(out)); err != nil {
				return err
			}
		}
		return writeResults(ctx, results, stage)
	})
}

func writeResults(ctx context.Context, results []Result, stage string) error {
	seen := map[string]bool{}
	for _, result := range results {
		p, err := Finalize(ctx, result.Package, result.Report)
		if err != nil {
			return err
		}
		name := p.Metadata.Name
		if seen[name] {
			return fmt.Errorf("duplicate output package name: %s", name)
		}
		seen[name] = true
		if err = Write(ctx, p, result.Report, filepath.Join(stage, name), true); err != nil {
			return err
		}
	}
	return nil
}
