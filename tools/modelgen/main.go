// Command modelgen derives metadata models exclusively from the migrated schema.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/JimWen/secfabric/internal/dal"
	"gorm.io/gen"
	"gorm.io/gorm"
)

func main() {
	if err := generate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func generate() error {
	dir, err := os.MkdirTemp("", "secfabric-modelgen-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	db, err := dal.Open(dal.Config{Dialect: "sqlite", DSN: filepath.Join(dir, "metadata.db")})
	if err != nil {
		return err
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}
	defer pool.Close()
	generator := gen.NewGenerator(gen.Config{OutPath: "internal/dal/query", ModelPkgPath: "internal/dal/model", Mode: gen.WithDefaultQuery | gen.WithQueryInterface, FieldNullable: true})
	generator.UseDB(db)
	generator.WithDataTypeMap(map[string]func(gorm.ColumnType) string{
		"INTEGER":  func(gorm.ColumnType) string { return "int64" },
		"TEXT":     func(gorm.ColumnType) string { return "string" },
		"DATETIME": func(gorm.ColumnType) string { return "time.Time" },
		"BLOB":     func(gorm.ColumnType) string { return "[]byte" },
		"BOOLEAN":  func(gorm.ColumnType) string { return "bool" },
	})
	for _, table := range []struct{ table, model string }{
		{"sf_user", "User"}, {"sf_role", "Role"}, {"sf_role_binding", "RoleBinding"},
		{"sf_session", "Session"}, {"sf_api_token", "APIToken"}, {"sf_audit_log", "AuditLog"},
		{"sf_protected_target", "ProtectedTarget"}, {"sf_change", "Change"}, {"sf_change_target", "ChangeTarget"}, {"sf_approval", "Approval"}, {"sf_webhook", "Webhook"}, {"sf_webhook_delivery", "WebhookDelivery"},
		{"sf_dispatch_rule", "DispatchRule"}, {"sf_dispatch_record", "DispatchRecord"},
		{"sf_saved_query", "SavedQuery"}, {"sf_query_history", "QueryHistory"},
		{"sf_setting", "Setting"}, {"sf_lease", "Lease"},
		{"sf_package", "PackageRecord"}, {"sf_package_operation", "PackageOperation"}, {"sf_package_binding", "PackageBinding"}, {"sf_device", "Device"},
	} {
		generator.ApplyBasic(generator.GenerateModelAs(table.table, table.model, gen.FieldRename("ts", "TS")))
	}
	generator.Execute()
	return nil
}
