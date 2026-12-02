package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/spf13/cobra"
)

func packageClassifyCommand() *cobra.Command {
	var suggest bool
	command := &cobra.Command{Use: "classify <dir|file.sfpkg>", Short: "Report readonly interface coverage and optional review suggestions", Args: cobra.ExactArgs(1)}
	command.Flags().BoolVar(&suggest, "suggest", false, "Include suggested entries without modifying files or confirming review")
	command.RunE = func(cmd *cobra.Command, args []string) error {
		p, validation := pkgspec.Load(args[0])
		if len(validation.Errors) > 0 {
			return fmt.Errorf("package validation failed: %s", validation.String())
		}
		if p == nil {
			return fmt.Errorf("package could not be loaded")
		}
		result := struct {
			pkgspec.ClassificationReport
			Suggestions []pkgspec.InterfaceClassification `json:"suggestions,omitempty"`
		}{ClassificationReport: pkgspec.Classify(p)}
		if suggest {
			result.Suggestions = pkgspec.SuggestInterfaces(p)
		}
		encoder := json.NewEncoder(cmd.OutOrStdout())
		encoder.SetIndent("", "  ")
		return encoder.Encode(result)
	}
	return command
}
