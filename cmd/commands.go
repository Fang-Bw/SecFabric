package cmd

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/app/restful"
	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal"
	"github.com/JimWen/secfabric/internal/demo"
	"github.com/spf13/cobra"
	"gorm.io/gorm"
)

func loadConfig(cmd *cobra.Command) (restful.Config, error) {
	path, err := cmd.Flags().GetString("config")
	if err != nil {
		return restful.Config{}, err
	}
	executable, err := os.Executable()
	if err != nil {
		return restful.Config{}, err
	}
	return restful.LoadConfig(resolveConfigPath(path, cmd.Flags().Changed("config"), executable))
}

func resolveConfigPath(path string, explicit bool, executable string) string {
	if explicit || path != defaultConfig {
		return path
	}
	if _, err := os.Stat(path); err == nil {
		return path
	}
	bundled := filepath.Join(filepath.Dir(executable), "secfabric.yaml")
	if _, err := os.Stat(bundled); err == nil {
		return bundled
	}
	return path
}
func closeDB(db *gorm.DB) {
	if pool, err := db.DB(); err == nil {
		_ = pool.Close()
	}
}
func serveCommand() *cobra.Command { return serverCommand(false) }
func demoCommand() *cobra.Command  { return serverCommand(true) }
func serverCommand(demonstration bool) *cobra.Command {
	use, description := "serve", "Run the administration server"
	options := demo.Options{Devices: 3, FaultDevice: 3, DataSources: true}
	if demonstration {
		use, description = "demo", "Start loopback firewalls and the SecFabric console"
	}
	command := &cobra.Command{Use: use, Short: description, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		if !demonstration {
			return runServer(cmd, nil)
		}
		if err := options.Validate(); err != nil {
			return err
		}
		return runServer(cmd, &options)
	}}
	if demonstration {
		command.Flags().BoolVar(&options.Vendors, "vendors", false, "Start vendor mocks with demo device specifications and install their packages")
		command.Flags().BoolVar(&options.DataSources, "data-sources", true, "Start the five data sources and one fault source")
		command.Flags().IntVar(&options.Devices, "devices", 3, "Number of loopback demo firewalls (1-1000)")
		command.Flags().IntVar(&options.FaultDevice, "fault-device", 3, "One-based unavailable device index; 0 disables faults")
	}
	return command
}
func runServer(cmd *cobra.Command, demoOptions *demo.Options) error {
	c, err := loadConfig(cmd)
	if err != nil {
		return err
	}
	db, err := dal.Open(c.Database())
	if err != nil {
		return errors.New("Open metadata database failed")
	}
	defer closeDB(db)
	service := auth.New(db, c.Auth(), nil)
	_, err = service.Bootstrap(cmd.Context(), os.Getenv("SF_BOOTSTRAP_ADMIN_PASSWORD"), func(password string) { cmd.Printf("Initial admin password (shown once): %s\n", password) })
	if err != nil {
		return err
	}
	app, err := restful.New(c, db)
	if err != nil {
		return err
	}
	defer app.Close()
	if err := app.Services.Catalog.Bootstrap(cmd.Context(), c.Catalog.AutoInstallBuiltin); err != nil {
		return err
	}
	if demoOptions != nil {
		simulation, err := demo.StartWithOptions(cmd.Context(), app.Services.Registry, app.Services.Devices, app.Services.Executor, *demoOptions)
		if err != nil {
			return err
		}
		defer simulation.Close()
		cmd.Println(demoInstructions(demoOptions.DataSources))
		if demoOptions.Vendors {
			cmd.Println(simulation.VendorInstructions())
		}
	}
	app.StartBackground(cmd.Context())
	listenerNotice(cmd, c.Host)
	cmd.Printf("SecFabric listening on http://%s:%d\n", c.Host, c.Port)
	app.Server.StartWithOpts(func(s *http.Server) {
		s.ReadHeaderTimeout = 5 * time.Second
		s.ReadTimeout = 30 * time.Second
		s.WriteTimeout = 125 * time.Second
		s.IdleTimeout = 60 * time.Second
		s.MaxHeaderBytes = 16 << 10
	})
	return nil
}
func migrateCommand() *cobra.Command {
	return &cobra.Command{Use: "migrate up|down|version", Short: "Manage embedded metadata migrations", Args: cobra.ExactValidArgs(1), ValidArgs: []string{"up", "down", "version"}, RunE: func(cmd *cobra.Command, args []string) error {
		c, err := loadConfig(cmd)
		if err != nil {
			return err
		}
		database := c.Database()
		database.DisableMigrations = true
		db, err := dal.Open(database)
		if err != nil {
			return errors.New("Open metadata database failed")
		}
		defer closeDB(db)
		version, err := dal.Migrate(db, args[0])
		if err != nil {
			return errors.New("Metadata migration failed")
		}
		cmd.Printf("version=%d dirty=%t\n", version.Version, version.Dirty)
		return nil
	}}
}
func adminCommand() *cobra.Command {
	admin := &cobra.Command{Use: "admin", Short: "Administer local recovery accounts"}
	create := &cobra.Command{Use: "create", Short: "Create an administrator (random password unless --password-stdin)", Args: cobra.NoArgs, RunE: createAdmin}
	create.Flags().String("username", "", "Administrator username")
	create.Flags().Bool("password-stdin", false, "Read a password from standard input (at most 1024 bytes)")
	_ = create.MarkFlagRequired("username")
	admin.AddCommand(create)
	return admin
}
func createAdmin(cmd *cobra.Command, args []string) error {
	username, err := cmd.Flags().GetString("username")
	if err != nil {
		return err
	}
	useStdin, err := cmd.Flags().GetBool("password-stdin")
	if err != nil {
		return err
	}
	password, err := readPassword(cmd.InOrStdin(), useStdin)
	if err != nil {
		return err
	}
	c, err := loadConfig(cmd)
	if err != nil {
		return err
	}
	db, err := dal.Open(c.Database())
	if err != nil {
		return errors.New("Open metadata database failed")
	}
	defer closeDB(db)
	user, generated, err := auth.New(db, c.Auth(), nil).CreateAdmin(cmd.Context(), username, password)
	if err != nil {
		return err
	}
	cmd.Printf("Created administrator %s (id=%d); password change required.\n", user.Username, user.ID)
	if generated != "" {
		cmd.Printf("Temporary password: %s\n", generated)
	}
	return nil
}
func readPassword(reader io.Reader, enabled bool) (string, error) {
	if !enabled {
		return "", nil
	}
	raw, err := io.ReadAll(io.LimitReader(reader, 1027))
	if err != nil {
		return "", errors.New("Read password from standard input failed")
	}
	password := strings.TrimSuffix(strings.TrimSuffix(string(raw), "\n"), "\r")
	if len(password) == 0 || len(password) > 1024 {
		return "", fmt.Errorf("Password from standard input must contain 1–1024 bytes")
	}
	return password, nil
}

func demoInstructions(dataSources bool) string {
	notice := "Demo administrator: admin. 打开 数据查询 › 能力查询 → 选择 blocklist.read / Open Data queries › Capability query → select blocklist.read"
	if dataSources {
		notice += "\n数据查询 › 数据检索 / Data queries › Data search → /data-search → event/process_start, 最近 1 小时 / Last 1 hour: host_ip=10.20.0.10 pname=curl"
	}
	return notice
}
