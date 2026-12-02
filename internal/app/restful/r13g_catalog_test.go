package restful

import (
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestR13gDeferredCatalogAPIRejectsInstall(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	page, _ := f.request("GET", "/api/v1/catalog?keyword=geyecloud__atd_v2-3-6", "", 200)
	require.EqualValues(t, 0, page["total"])
	f.request("GET", "/api/v1/catalog/geyecloud__atd_v2-3-6", "", 404)
	var before, after int64
	require.NoError(t, f.app.Services.DB.Model(&model.PackageRecord{}).Count(&before).Error)
	failure, _ := f.request("POST", "/api/v1/catalog/geyecloud__atd_v2-3-6/install", "{}", 404)
	require.Equal(t, "SF_NOT_FOUND", failure["code"])
	require.NoError(t, f.app.Services.DB.Model(&model.PackageRecord{}).Count(&after).Error)
	require.Equal(t, before, after)
	token, _ := f.request("POST", "/api/v1/auth/tokens", `{"name":"deferred-reader","scopes":["package:read"]}`, 200)
	headers := []string{"Authorization", "Bearer " + token["secret"].(string)}
	oapi, _ := f.request("GET", "/oapi/v1/catalog/geyecloud__atd_v2-3-6", "", 404, headers...)
	require.Equal(t, "SF_NOT_FOUND", oapi["code"])
	f.request("POST", "/api/v1/catalog/geyecloud__atd_v2-3-6/install", "{}", 403, headers...)
}
