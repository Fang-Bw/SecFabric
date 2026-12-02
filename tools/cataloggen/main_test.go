package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAlertSeverityInventoryAndDrift(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, run(false))
	const name = "docs/catalog/alert-severity.md"
	data, err := os.ReadFile(name)
	require.NoError(t, err)
	document := string(data)
	require.Contains(t, document, "demo-hids")
	require.Contains(t, document, "| alert | 已映射 / mapped |")
	require.Contains(t, document, "| alert-brutecrack | 未映射 / unmapped |")
	require.NotContains(t, document, "asset-host")
	require.NoError(t, run(true))
	require.NoError(t, os.WriteFile(name, []byte("stale inventory"), 0600))
	require.ErrorContains(t, run(true), name+" has drift")
}

func TestAlertSeverityInventoryMatchesRepository(t *testing.T) {
	expected, err := alertSeverityInventory()
	require.NoError(t, err)
	actual, err := os.ReadFile("../../docs/catalog/alert-severity.md")
	require.NoError(t, err, "run make catalog")
	require.Equal(t, string(expected), string(actual), "run make catalog")
}
