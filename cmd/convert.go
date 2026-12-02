package cmd

import (
	"fmt"
	"os"
	"strings"

	conv "github.com/JimWen/secfabric/internal/convert"
	"github.com/JimWen/secfabric/internal/convert/flocks"
	"github.com/JimWen/secfabric/internal/convert/octobus"
	"github.com/JimWen/secfabric/internal/convert/openapi"
	"github.com/spf13/cobra"
)

func convertCommand() *cobra.Command {
	command := &cobra.Command{Use: "convert", Short: "Convert external definitions into validated, offline-tested SFP packages"}
	command.AddCommand(convertFileCommand(flocks.Converter{}), convertFileCommand(openapi.Converter{}), convertOctobusCommand())
	return command
}
func outputFlags(command *cobra.Command, out *string, force *bool) {
	command.Flags().StringVarP(out, "output", "o", "", "New package output directory")
	command.Flags().BoolVar(force, "force", false, "Replace an existing output only after successful validation and offline tests")
	_ = command.MarkFlagRequired("output")
}
func convertFileCommand(converter conv.Converter) *cobra.Command {
	var out, report string
	var options conv.Options
	command := &cobra.Command{Use: converter.Name() + " <source>", Short: "Convert " + converter.Name() + " to SFP", Args: cobra.ExactArgs(1)}
	outputFlags(command, &out, &options.Force)
	if converter.Name() == "flocks" {
		command.Flags().StringVar(&report, "report", "", "Optional statistics JSON outside the package, in docs/conversion or outside a repository")
	}
	if converter.Name() == "openapi" {
		command.Flags().StringVar(&options.Name, "name", "", "SFP package name")
		command.Flags().StringVar(&options.Vendor, "vendor", "", "Device vendor")
		command.Flags().StringVar(&options.Product, "product", "", "Device product")
		_ = command.MarkFlagRequired("name")
	}
	command.RunE = func(cmd *cobra.Command, args []string) error {
		if _, err := conv.ReportPath(report, out); err != nil {
			return err
		}
		source := conv.Source{Path: args[0]}
		if converter.Name() == "openapi" && (strings.HasPrefix(args[0], "http://") || strings.HasPrefix(args[0], "https://")) {
			source.URL = args[0]
			source.Path = ""
		}
		p, r, err := converter.Convert(cmd.Context(), source, options)
		if err != nil {
			return err
		}
		if err = conv.Write(cmd.Context(), p, r, out, options.Force); err != nil {
			return err
		}
		if err = conv.WriteReport(report, out, r); err != nil {
			return err
		}
		cmd.Printf("%s: %d/%d source entries converted, %d generated cases; %s\n", p.Metadata.Name, r.Summary.Converted, r.Summary.SourceEntries, r.Summary.GeneratedCases, out)
		return nil
	}
	return command
}
func convertOctobusCommand() *cobra.Command {
	var out, base, tokenEnv string
	var options conv.Options
	command := &cobra.Command{Use: "octobus", Short: "Convert documented OpenAPI services from a local OctoBus instance", Args: cobra.NoArgs}
	outputFlags(command, &out, &options.Force)
	command.Flags().StringVar(&base, "url", "", "OctoBus base URL")
	command.Flags().StringVar(&options.Capset, "capset", "", "Capset name")
	command.Flags().StringVar(&tokenEnv, "token-env", "", "Environment variable containing a capset bearer token")
	command.Flags().StringVar(&options.Service, "service", "", "Convert only this full service name")
	_ = command.MarkFlagRequired("url")
	_ = command.MarkFlagRequired("capset")
	command.RunE = func(cmd *cobra.Command, args []string) error {
		token := ""
		if tokenEnv != "" {
			var ok bool
			token, ok = os.LookupEnv(tokenEnv)
			if !ok || token == "" {
				return fmt.Errorf("token environment variable is unset or empty")
			}
		}
		results, err := (octobus.Converter{}).ConvertAll(cmd.Context(), conv.Source{URL: base, Token: token}, options)
		if err != nil {
			return err
		}
		if len(results) == 1 {
			err = conv.Write(cmd.Context(), results[0].Package, results[0].Report, out, options.Force)
		} else {
			err = conv.WriteAll(cmd.Context(), results, out, options.Force)
		}
		if err != nil {
			return err
		}
		cmd.Printf("Converted %d services to %s; local use only, not redistributable.\n", len(results), out)
		return nil
	}
	return command
}
