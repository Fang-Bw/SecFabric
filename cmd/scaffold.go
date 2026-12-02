package cmd

import (
	"fmt"

	"github.com/JimWen/secfabric/internal/scaffold"
	"github.com/spf13/cobra"
)

func packageScaffoldCommand() *cobra.Command {
	var o scaffold.Options
	c := &cobra.Command{Use: "scaffold", Short: "Create independent package and mock authoring templates", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		path, err := scaffold.Create(".", o)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "Created %s; fill the templates and run pkg validate / pkg test before catalog generation.\n", path)
		return err
	}}
	c.Flags().StringVar(&o.Category, "category", "", "Catalog category")
	c.Flags().StringVar(&o.Vendor, "vendor", "", "Vendor identifier")
	c.Flags().StringVar(&o.Product, "product", "", "Product identifier")
	c.Flags().StringVar(&o.Version, "version", "", "Product version (package version starts at 0.1.0)")
	c.Flags().StringVar(&o.Octobus, "octobus", "", "Reference service name; only writes provenance and comparison placeholders")
	return c
}
