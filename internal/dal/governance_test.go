package dal_test

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestGovernanceMigrationTablesAndRollbackContext(t *testing.T) {
	db := openDB(t, true)
	for _, table := range []string{"sf_protected_target", "sf_change", "sf_change_target", "sf_approval", "sf_webhook", "sf_webhook_delivery"} {
		require.True(t, db.Migrator().HasTable(table), table)
	}
	for _, column := range []string{"cap_input", "apply_steps", "rollback_results", "package_name", "package_version", "verified", "output"} {
		require.True(t, db.Migrator().HasColumn("sf_change_target", column), column)
	}
}
