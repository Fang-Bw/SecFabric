package registry

import (
	"testing"

	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestDataExtensionConflictsPreserveContracts(t *testing.T) {
	makePackage := func(typ string) *pkgspec.Package {
		return &pkgspec.Package{DataExtensions: []datakind.Kind{{Key: "event", Fields: []datakind.Field{{Key: "x-demo.score", Type: typ, Tier: "core", Title: datakind.Localized{"zh": "评分", "en": "Score"}}}}}}
	}
	require.False(t, dataExtensionsConflict(makePackage("NUMBER"), makePackage("NUMBER")))
	require.True(t, dataExtensionsConflict(makePackage("NUMBER"), makePackage("STRING")))
	a, b := makePackage("NUMBER"), makePackage("NUMBER")
	a.DataExtensions[0].Key = "asset"
	require.False(t, dataExtensionsConflict(a, b))
	a.DataExtensions[0].Fields[0].Type = "STRING"
	require.True(t, dataExtensionsConflict(a, b))
}
