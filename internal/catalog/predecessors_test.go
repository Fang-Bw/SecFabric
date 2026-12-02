package catalog

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
	"golang.org/x/mod/semver"
)

// Reviewed against all three S1 rename/merge tables and R15's converted aliases.
// Keep this inventory independent of production mapping so omissions fail tests.
var expectedPredecessors = map[string][]string{
	"chaitin-muyun-v3":                  {"chaitin-muyun-api-v3"},
	"chaitin-safeline-v1-0-0":           {"chaitin-safeline-waf-v1-0-0", "chaitin-safeline-waf"},
	"huaweicloud-waf":                   {"huaweicloud-waf-v39"},
	"qianxin-ngsoc-v4-15-1":             {"ngsoc-v4-15-1"},
	"qianxin-secgate3600-v3-6-6-0":      {"secgate3600-v3-6-6-0", "qianxin-secgate3600-address", "qianxin-secgate3600-policy"},
	"qianxin-secgate3600-web":           {"qianxin-secgate3600-http-x"},
	"qianxin-skyeye-v4-0-14-0-sp2":      {"skyeye-v4-0-14-0-sp2"},
	"qihoo360-firewall-v5-5":            {"360-fw-v5-5"},
	"qihoo360-waf-v5-5":                 {"360-waf-v5-5"},
	"sangfor-af-v8-0-85":                {"sangfor-af"},
	"sangfor-edr":                       {"sangfor-edr-webcli"},
	"sangfor-sip":                       {"sangfor-sip-v92"},
	"sangfor-xdr-apps-api":              {"sangfor-xdr"},
	"threatbook-onesec-v2-8-2":          {"onesec-v2-8-2"},
	"threatbook-onesig-v2-5-3-20250710": {"onesig-v2-5-3-d20250710"},
	"threatbook-onesig-v2-5-3-20260321": {"onesig-v2-5-3-d20260321"},
	"threatbook-tdp":                    {"threatbook-tdp-host"},
	"threatbook-tdp-v3-3-10":            {"tdp-v3-3-10"},
}

func TestR15cPredecessorInventory(t *testing.T) {
	require.Equal(t, expectedPredecessors, predecessorNames)
}

func TestR15cEveryPredecessorOffersExplicitUpgrade(t *testing.T) {
	raw, err := os.ReadFile("../../packages/versions.lock")
	require.NoError(t, err)
	var locked []struct{ Name, Version string }
	require.NoError(t, json.Unmarshal(raw, &locked))
	highest := map[string]string{}
	for _, record := range locked {
		if semver.Compare("v"+record.Version, "v"+highest[record.Name]) > 0 {
			highest[record.Name] = record.Version
		}
	}
	// These converted identities were not independently published in the lock.
	// Version facts read from 8465da8:packages/<old-path>/upstream/package.yaml.
	for _, name := range []string{"chaitin-safeline-waf-v1-0-0", "ngsoc-v4-15-1",
		"skyeye-v4-0-14-0-sp2", "sangfor-sip-v92", "onesec-v2-8-2", "tdp-v3-3-10"} {
		if highest[name] == "" {
			highest[name] = "1.0.0"
		}
	}
	for name, predecessors := range expectedPredecessors {
		for _, predecessor := range predecessors {
			t.Run(name+"/from/"+predecessor, func(t *testing.T) {
				verifyPredecessorUpgrade(t, name, predecessor, highest[predecessor])
			})
		}
	}
}

func verifyPredecessorUpgrade(t *testing.T, name, predecessor, version string) {
	t.Helper()
	require.NotEmpty(t, version, "every predecessor must use its highest historical release")
	f := testutil.Setup(t)
	reg := registry.New(f.DB, f.Auth, true)
	service := New(f.DB, reg)
	path := testutil.PackageCopy(t, func(files map[string][]byte) {
		files["package.yaml"] = bytes.Replace(files["package.yaml"], []byte("name: demo-firewall"), []byte("name: "+predecessor), 1)
		files["package.yaml"] = bytes.Replace(files["package.yaml"], []byte("version: "+testutil.PackageVersion(t)), []byte("version: "+version), 1)
	})
	previous, err := reg.Import(f.Context, path)
	require.NoError(t, err)
	var stored model.PackageRecord
	require.NoError(t, f.DB.First(&stored, previous.Package.ID).Error)
	before, err := service.Get(f.Context, name)
	require.NoError(t, err)
	require.True(t, before.CanUpgrade, "%s@%s must supersede %s@%s", name, before.Version, predecessor, version)
	require.Positive(t, semver.Compare("v"+before.Version, "v"+version))
	require.False(t, before.Installed)
	require.Equal(t, []InstalledVersion{{Name: predecessor, ID: previous.Package.ID, Version: version, Status: "active"}}, before.InstalledVersions)
	installed, err := service.Install(f.Context, name)
	require.NoError(t, err)
	require.Equal(t, name, installed.Package.Name)
	require.Equal(t, before.Version, installed.Package.Version)
	require.NotEqual(t, previous.Package.ID, installed.Package.ID)
	after, err := service.Get(f.Context, name)
	require.NoError(t, err)
	require.True(t, after.Installed)
	require.False(t, after.CanUpgrade)
	require.Len(t, after.InstalledVersions, 2)
	again, err := service.Install(f.Context, name)
	require.NoError(t, err)
	require.Equal(t, installed.Package.ID, again.Package.ID)
	var preserved model.PackageRecord
	require.NoError(t, f.DB.First(&preserved, previous.Package.ID).Error)
	require.Equal(t, stored, preserved, "explicit installation must not rewrite historical package bytes")
}
