package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/spf13/cobra"
)

func packageCommand() *cobra.Command {
	root := &cobra.Command{Use: "pkg", Short: "Validate, test and pack SecFabric packages"}
	root.AddCommand(packageScaffoldCommand(), packageClassifyCommand(), packageImportCommand(), packageValidateCommand(), packageTestCommand(), packagePackCommand(), packageDebugOpCommand(), packageCaptureCommand())
	return root
}
func packageValidateCommand() *cobra.Command {
	var jsonOutput bool
	command := &cobra.Command{Use: "validate <dir|file.sfpkg>", Args: cobra.ExactArgs(1)}
	command.Flags().BoolVar(&jsonOutput, "json", false, "Print machine-readable JSON")
	command.RunE = func(cmd *cobra.Command, args []string) error {
		_, report := pkgspec.Load(args[0])
		return outputValidation(cmd, report, jsonOutput)
	}
	return command
}
func outputValidation(cmd *cobra.Command, report pkgspec.Report, jsonOutput bool) error {
	if jsonOutput {
		if err := json.NewEncoder(cmd.OutOrStdout()).Encode(report); err != nil {
			return err
		}
	} else {
		printValidation(cmd, report)
	}
	if len(report.Errors) > 0 {
		return fmt.Errorf("package validation failed")
	}
	return nil
}
func printValidation(cmd *cobra.Command, report pkgspec.Report) {
	for _, issue := range report.Errors {
		cmd.Printf("ERROR %s\n", issue.String())
	}
	for _, issue := range report.Warnings {
		cmd.Printf("WARNING %s\n", issue.String())
	}
	cmd.Printf("%d error(s), %d warning(s)\n", len(report.Errors), len(report.Warnings))
}
func packageTestCommand() *cobra.Command {
	var jsonOutput bool
	var live bool
	var envFile, productVersion string
	var name string
	command := &cobra.Command{Use: "test <dir|file.sfpkg>", Args: cobra.ExactArgs(1)}
	command.Flags().BoolVar(&jsonOutput, "json", false, "Print machine-readable JSON")
	command.Flags().StringVar(&name, "case", "", "Run a named case")
	command.Flags().BoolVar(&live, "live", false, "Run bounded readonly device checks")
	command.Flags().StringVar(&envFile, "env-file", "", "Private local device environment file")
	command.Flags().StringVar(&productVersion, "product-version", "", "Product version for live evidence")
	command.RunE = func(cmd *cobra.Command, args []string) error {
		if live {
			if name != "" {
				return fmt.Errorf("--case is only supported for offline tests")
			}
			return runLiveTests(cmd, args[0], envFile, productVersion)
		}
		if envFile != "" || productVersion != "" {
			return fmt.Errorf("live flags require --live")
		}
		return runPackageTests(cmd, args[0], name, jsonOutput)
	}
	return command
}
func runPackageTests(cmd *cobra.Command, source, name string, jsonOutput bool) error {
	p, validation := pkgspec.Load(source)
	if len(validation.Errors) > 0 {
		return outputValidation(cmd, validation, jsonOutput)
	}
	report := pkgtest.Run(cmd.Context(), p, name)
	if jsonOutput {
		if err := json.NewEncoder(cmd.OutOrStdout()).Encode(report); err != nil {
			return err
		}
	} else {
		printPackageTests(cmd, report)
	}
	if !report.Success {
		return fmt.Errorf("package tests failed")
	}
	return nil
}
func printPackageTests(cmd *cobra.Command, report pkgtest.Report) {
	for _, result := range report.Cases {
		cmd.Printf("%s: %s", result.Name, result.Status)
		if result.Message != "" {
			cmd.Printf(" (%s)", result.Message)
		}
		cmd.Println()
	}
}
func packagePackCommand() *cobra.Command {
	var output string
	command := &cobra.Command{Use: "pack <dir>", Args: cobra.ExactArgs(1)}
	command.Flags().StringVarP(&output, "output", "o", "", "Destination .sfpkg file (must not exist)")
	command.RunE = func(cmd *cobra.Command, args []string) error {
		if output == "" {
			return fmt.Errorf("output path is required (-o)")
		}
		if err := pkgspec.Pack(args[0], output); err != nil {
			return err
		}
		cmd.Printf("Packed %s\n", output)
		return nil
	}
	return command
}

func packageImportCommand() *cobra.Command {
	return &cobra.Command{Use: "import <dir|file.sfpkg>", Short: "Import an immutable package into the configured metadata store", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		c, err := loadConfig(cmd)
		if err != nil {
			return err
		}
		db, err := dal.Open(c.Database())
		if err != nil {
			return err
		}
		defer closeDB(db)
		result, err := registry.New(db, auth.New(db, c.Auth(), nil), c.Packages.RunTestsOnImport).ImportSystem(cmd.Context(), args[0])
		if err != nil {
			printValidation(cmd, result.Validation)
			if result.TestsRun {
				printPackageTests(cmd, result.Tests)
			}
			return err
		}
		return json.NewEncoder(cmd.OutOrStdout()).Encode(result)
	}}
}
