package catalog_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestR16aCatalogUsesCanonicalVendorsAndGroupOrder(t *testing.T) {
	entries, err := catalog.Entries()
	require.NoError(t, err)
	titles := map[string]map[string]string{}
	var groupOrder, vendorRank int
	groups := []string{}
	for _, entry := range entries {
		require.True(t, entry.Installable, entry.ID)
		raw, err := json.Marshal(entry)
		require.NoError(t, err)
		var public struct {
			Group struct {
				ID    string
				Order int
			}
			VendorRank int
		}
		require.NoError(t, json.Unmarshal(raw, &public))
		require.NotEmpty(t, public.Group.ID, entry.ID)
		require.Positive(t, public.VendorRank, entry.ID)
		if public.Group.Order != groupOrder {
			require.Greater(t, public.Group.Order, groupOrder)
			groups = append(groups, public.Group.ID)
			groupOrder, vendorRank = public.Group.Order, 0
		}
		require.GreaterOrEqual(t, public.VendorRank, vendorRank)
		vendorRank = public.VendorRank
		if title, ok := titles[entry.Vendor.ID]; ok {
			require.Equal(t, title, entry.Vendor.Title)
		}
		titles[entry.Vendor.ID] = entry.Vendor.Title
		switch entry.Name {
		case "qihoo-epp-v10-0-0-08331":
			require.Equal(t, "qihoo360", entry.Vendor.ID)
		case "ailpha-platform", "das-apt", "das-gateway-v3", "das-dbaudit":
			require.Equal(t, "dbappsecurity", entry.Vendor.ID)
		case "qiming-tianqing-waf":
			require.Equal(t, "venus", entry.Vendor.ID)
		case "leadsec-waf":
			require.Equal(t, "网御星云（Leadsec）", entry.Vendor.Title["zh"])
		case "leadsec-tam":
			require.Contains(t, entry.Readme, "# 网御星云 TAM")
			require.NotContains(t, entry.Readme, "天融信")
		case "anyi-cloud-native-security":
			require.Contains(t, entry.Readme, "# 安易科技 DISS")
			require.Equal(t, "安易科技（AneSec）", entry.Vendor.Title["zh"])
		}
	}
	require.Equal(t, []string{"security", "cloud", "open-source", "operations", "intelligence", "demo"}, groups)
	require.Equal(t, "奇安信（QiAnXin）", titles["qianxin"]["zh"])
	require.Equal(t, "深信服（Sangfor）", titles["sangfor"]["zh"])
	require.Equal(t, "Fortinet", titles["fortinet"]["zh"])
}

func TestR16aMetadataOnlyDeferredServicesAreAbsent(t *testing.T) {
	f := testutil.Setup(t)
	s := catalog.New(f.DB, registry.New(f.DB, f.Auth, true))
	page, err := s.List(f.Context, catalog.Filter{Keyword: "geyecloud__atd_v2-3-6"})
	require.NoError(t, err)
	require.Empty(t, page.Items)
	_, err = s.Get(f.Context, "geyecloud__atd_v2-3-6")
	require.Error(t, err)
	_, err = s.Install(f.Context, "geyecloud__atd_v2-3-6")
	require.Error(t, err)
	files, err := catalog.GeneratedFiles()
	require.NoError(t, err)
	for name, contents := range files {
		require.NotContains(t, string(contents), "geyecloud__atd_v2-3-6", name)
	}
}

func TestR16aCatalogDisplaysProductAndDatasetNames(t *testing.T) {
	entries, err := catalog.Entries()
	require.NoError(t, err)
	for _, e := range entries {
		switch e.Name {
		case "qianxin-skyeye-v4-0-14-0-sp2":
			require.Equal(t, "天眼 SkyEye v4.0.14.0 SP2", e.DisplayName["zh"])
		case "sangfor-af-v8-0-85":
			require.Equal(t, "下一代防火墙 AF v8.0.85", e.DisplayName["zh"])
		case "jumpserver-bastionhost-v4-10-16":
			require.Equal(t, "堡垒机 JumpServer v4.10.16", e.DisplayName["zh"])
		}
		for _, d := range e.Datasets {
			raw, err := json.Marshal(d)
			require.NoError(t, err)
			var labels struct {
				KindTitle      map[string]string
				DataTypeTitles map[string]map[string]string
			}
			require.NoError(t, json.Unmarshal(raw, &labels))
			require.NotEmpty(t, labels.KindTitle["zh"], e.Name+"/"+d.ID)
			for _, subtype := range d.DataTypes {
				require.NotEmpty(t, labels.DataTypeTitles[subtype]["zh"], e.Name+"/"+d.ID+"/"+subtype)
			}
		}
	}
}

func TestR16aInventoriesHaveOrderedGroups(t *testing.T) {
	files, err := catalog.GeneratedFiles()
	require.NoError(t, err)
	for _, name := range []string{"packages", "datasets", "capabilities", "mocks", "vendors"} {
		doc := string(files["docs/catalog/"+name+".md"])
		previous := -1
		for _, group := range []string{"安全厂商", "云厂商", "开源与通用数据源", "运维与流程（CMDB / ITSM）", "公共情报服务", "内置演示"} {
			index := strings.Index(doc, "## "+group)
			require.Greater(t, index, previous, name+"/"+group)
			previous = index
		}
	}
}
func TestR16aCatalogFiltersByGroup(t *testing.T) {
	f := testutil.Setup(t)
	s := catalog.New(f.DB, registry.New(f.DB, f.Auth, true))
	page, err := s.List(f.Context, catalog.Filter{Group: "intelligence", PageSize: 200})
	require.NoError(t, err)
	require.NotEmpty(t, page.Items)
	for _, item := range page.Items {
		require.Equal(t, "intelligence", item.Group.ID)
	}
}

func TestR16aInstalledDetailIncludesNamedCapabilities(t *testing.T) {
	f := testutil.Setup(t)
	registry := registry.New(f.DB, f.Auth, true)
	s := catalog.New(f.DB, registry)
	installed, err := s.Install(f.Context, "demo-firewall")
	require.NoError(t, err)
	detail, err := registry.Get(f.Context, installed.Package.ID)
	require.NoError(t, err)
	raw, err := json.Marshal(detail)
	require.NoError(t, err)
	var public struct {
		Support struct {
			Capabilities []struct {
				ID    string
				Title map[string]string
				Kind  string
			}
		}
	}
	require.NoError(t, json.Unmarshal(raw, &public))
	require.NotEmpty(t, public.Support.Capabilities)
	for _, c := range public.Support.Capabilities {
		require.NotEmpty(t, c.Title["zh"])
		require.Contains(t, []string{"readonly", "mutation"}, c.Kind)
	}
}
