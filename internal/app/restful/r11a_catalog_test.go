package restful

import (
	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestR11aCatalogFiltersDetailInstallAndAudit(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	entries, err := catalog.Entries()
	require.NoError(t, err)
	wantBuiltin := []string{}
	for _, entry := range entries {
		if entry.Tier == "builtin" {
			wantBuiltin = append(wantBuiltin, entry.ID)
		}
	}
	builtin := []string{}
	for _, entry := range f.allItems("/api/v1/catalog?tier=builtin") {
		builtin = append(builtin, entry["id"].(string))
	}
	require.NotEmpty(t, wantBuiltin)
	require.ElementsMatch(t, wantBuiltin, builtin)
	data, _ := f.request("GET", "/api/v1/catalog?hasDatasets=true&category=demo&vendor=secfabric&verification=first-party&keyword=hids", "", 200)
	require.EqualValues(t, 1, data["total"])
	legacySource, _ := f.request("GET", "/api/v1/catalog?category=demo&verification=none", "", 200)
	require.EqualValues(t, 0, legacySource["total"])
	empty, _ := f.request("GET", "/api/v1/catalog?category=waf&tier=builtin", "", 200)
	require.EqualValues(t, 0, empty["total"])
	detail, _ := f.request("GET", "/api/v1/catalog/qihoo360-waf-v5-5", "", 200)
	require.EqualValues(t, 75, detail["operationCount"])
	require.Equal(t, "flocks", detail["verification"])
	require.NotEmpty(t, detail["readme"])
	require.Equal(t, false, detail["installed"])
	installed, _ := f.request("POST", "/api/v1/catalog/qihoo360-waf-v5-5/install", "{}", 200)
	require.Equal(t, false, installed["existing"])
	require.Equal(t, true, installed["testsRun"])
	again, _ := f.request("POST", "/api/v1/catalog/qihoo360-waf-v5-5/install", "{}", 200)
	require.Equal(t, true, again["existing"])
	require.Equal(t, installed["package"].(map[string]any)["id"], again["package"].(map[string]any)["id"])
	detail, _ = f.request("GET", "/api/v1/catalog/qihoo360-waf-v5-5", "", 200)
	require.Equal(t, true, detail["installed"])
	require.Equal(t, false, detail["canUpgrade"])
	var events []model.AuditLog
	require.NoError(t, f.app.Services.DB.Where("action = ?", "package.import").Find(&events).Error)
	require.Len(t, events, 2)
	f.request("GET", "/api/v1/catalog/not-present", "", 404)
	f.request("GET", "/api/v1/catalog?hasDatasets=invalid", "", 400)
}

func TestR11aCatalogTokenReadOnlyAndPermissionBoundary(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	token, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"catalog-reader","scopes":["package:read"]}`, 200)
	headers := []string{"Authorization", "Bearer " + token["secret"].(string)}
	f.request("GET", "/oapi/v1/catalog?category=waf", "", 200, headers...)
	f.request("GET", "/oapi/v1/catalog/qihoo360-waf-v5-5", "", 200, headers...)
	f.request("POST", "/api/v1/catalog/qihoo360-waf-v5-5/install", "{}", 403, headers...)
	f.request("POST", "/oapi/v1/catalog/qihoo360-waf-v5-5/install", "{}", 404, headers...)
	denied, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"no-catalog","scopes":["device:read"]}`, 200)
	f.request("GET", "/oapi/v1/catalog", "", 403, "Authorization", "Bearer "+denied["secret"].(string))
}

func TestR11bCatalogProductVersionFilterAndCategoryOrder(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	page, _ := f.request("GET", "/api/v1/catalog?vendor=sangfor&productVersion=8.0.48", "", 200)
	require.EqualValues(t, 1, page["total"], "firmware selection must disambiguate equal package versions")
	items := page["items"].([]any)
	require.Equal(t, "8.0.48", items[0].(map[string]any)["productVersions"])
	entries, err := catalog.Entries()
	require.NoError(t, err)
	want, got := []string{}, []string{}
	for _, entry := range entries {
		want = append(want, entry.ID)
	}
	previous := ""
	previousVendor := ""
	for _, row := range f.allItems("/api/v1/catalog?") {
		got = append(got, row["id"].(string))
		if row["installable"] == true {
			require.NotEmpty(t, row["productVersions"], row["id"])
		}
		category := row["category"].(string)
		if previousVendor == row["vendor"].(map[string]any)["id"].(string) {
			require.GreaterOrEqual(t, category, previous)
		}
		previousVendor = row["vendor"].(map[string]any)["id"].(string)
		previous = category
	}
	require.Equal(t, want, got, "pagination preserves group, vendor and category order across the entire catalog")
}

func TestR12aCatalogClassificationEvidence(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	entry, _ := f.request("GET", "/api/v1/catalog/threatbook-onesig-v2-5-3-20250710", "", 200)
	require.Contains(t, entry, "classification")
	coverage := entry["classification"].(map[string]any)
	require.EqualValues(t, 100, coverage["coverage"])
	require.Zero(t, coverage["suggested"].(float64))
	require.EqualValues(t, 83, coverage["confirmed"]) // duplicate product-news read merged by S1
	require.Equal(t, "octobus-parity", entry["verification"])
	require.EqualValues(t, 5, coverage["classes"].(map[string]any)["hidden"])
	require.NotContains(t, coverage, "hidden", "public catalog must not publish hidden operation identifiers")
}

func TestR11bCatalogProductVersionDoesNotMatchUnrelatedVersions(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	ids := []string{}
	for _, row := range f.allItems("/api/v1/catalog?productVersion=3") {
		ids = append(ids, row["id"].(string))
	}
	require.Contains(t, ids, "sangfor-atrust-v3")
	for _, unrelated := range []string{"huaweicloud-waf", "chaitin-muyun-v3", "threatbook-onesig-v2-5-3-20250710", "threatbook-onesig-v2-5-3-20260321"} {
		require.NotContains(t, ids, unrelated, "selecting v3 must not match v39, API 3.0 or 2.5.3")
	}
}
