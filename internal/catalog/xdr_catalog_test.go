package catalog_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestCatalogListAndInstallWithActiveXDRProvider(t *testing.T) {
	kinds, err := datakind.LoadXDRBaseline()
	require.NoError(t, err)
	raw, err := json.Marshal(kinds)
	require.NoError(t, err)
	snap := filepath.Join(t.TempDir(), "xdr-snapshot.json")
	require.NoError(t, os.WriteFile(snap, raw, 0o600))

	provider, err := datakind.NewXDRProvider(context.Background(), datakind.XDRConfig{
		Enabled:      true,
		DSN:          "postgres://127.0.0.1:1/unreachable?connect_timeout=1",
		SnapshotPath: snap,
	}, nil)
	require.NoError(t, err)
	datakind.SetActiveProvider(provider)
	t.Cleanup(func() { datakind.ClearActiveProvider(provider) })

	f := testutil.Setup(t)
	reg := registry.New(f.DB, f.Auth, true)
	svc := catalog.New(f.DB, reg)

	page, err := svc.List(f.Context, catalog.Filter{Page: 1, PageSize: 20})
	require.NoError(t, err)
	require.NotEmpty(t, page.Items)

	epp, err := svc.Get(f.Context, "qihoo-epp-openapi")
	require.NoError(t, err)
	require.Equal(t, 7, epp.DatasetCount)

	installedEPP, err := svc.Install(f.Context, "qihoo-epp-openapi")
	require.NoError(t, err)
	require.Equal(t, "qihoo-epp-openapi", installedEPP.Package.Name)

	installedDemo, err := svc.Install(f.Context, "demo-firewall")
	require.NoError(t, err)
	require.Equal(t, "demo-firewall", installedDemo.Package.Name)

	// 验证目录中无数据集包（如 nsfocus-rsas-v6-0r04f04）及含内置 baseline 数据集的包在 XDR 模式下均可正常安装。
	installedNoDataset, err := svc.Install(f.Context, "nsfocus-rsas-v6-0r04f04")
	require.NoError(t, err)
	require.Equal(t, "nsfocus-rsas-v6-0r04f04", installedNoDataset.Package.Name)

	all, err := svc.List(f.Context, catalog.Filter{Page: 1, PageSize: 200, HasDatasets: "true"})
	require.NoError(t, err)
	var builtinBaselinePkg string
	for _, item := range all.Items {
		for _, ds := range item.Datasets {
			if ds.Kind == "baseline" && len(ds.DataTypes) == 0 {
				builtinBaselinePkg = item.ID
				break
			}
		}
		if builtinBaselinePkg != "" {
			break
		}
	}
	if builtinBaselinePkg != "" {
		installedBase, err := svc.Install(f.Context, builtinBaselinePkg)
		require.NoError(t, err)
		require.Equal(t, builtinBaselinePkg, installedBase.Package.Name)
	}
}
