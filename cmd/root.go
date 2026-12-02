// Package cmd implements the standalone SecFabric command line.
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Build metadata can be replaced with -ldflags -X at release time.
var Version = "dev"
var Commit = "unknown"
var BuildTime = "unknown"

const defaultConfig = "internal/app/restful/etc/secfabric.yaml"

func Execute() error { return NewRoot().Execute() }
func NewRoot() *cobra.Command {
	root := &cobra.Command{Use: "secfabric", Short: "Security device capability orchestration", SilenceUsage: true, SilenceErrors: true}
	root.PersistentFlags().String("config", defaultConfig, "Configuration YAML file")
	root.AddCommand(mockCommand(), auditCommand(), healthcheckCommand(), convertCommand(), demoCommand(), packageCommand(), serveCommand(), migrateCommand(), adminCommand(), &cobra.Command{Use: "version", Short: "Print build version", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		_, err := fmt.Fprintf(cmd.OutOrStdout(), "secfabric %s commit=%s built=%s\n", Version, Commit, BuildTime)
		return err
	}})
	return root
}
