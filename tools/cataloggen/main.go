// cataloggen writes the index and public documentation from embedded SFP sources.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/JimWen/secfabric/internal/catalog"
)

func main() {
	check := flag.Bool("check", false, "Check generated inventory drift")
	flag.Parse()
	if err := run(*check); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(check bool) error {
	files, err := catalog.GeneratedFiles()
	if err != nil {
		return err
	}
	severity, err := alertSeverityInventory()
	if err != nil {
		return err
	}
	files["docs/catalog/alert-severity.md"] = severity
	names := []string{}
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if check {
			old, err := os.ReadFile(name)
			if err != nil || !bytes.Equal(old, files[name]) {
				return fmt.Errorf("%s has drift; run make catalog", name)
			}
			continue
		}
		if err = os.MkdirAll(filepath.Dir(name), 0755); err != nil {
			return err
		}
		if err = os.WriteFile(name, files[name], 0644); err != nil {
			return err
		}
	}
	return nil
}
