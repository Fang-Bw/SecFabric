package dispatch

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func lookupCount(t *testing.T, f *engineFixture) int64 {
	t.Helper()
	var n int64
	require.NoError(t, f.DB.Model(&model.AuditLog{}).Where("action = ?", "query.capability").Count(&n).Error)
	return n
}
func duplicateCMDBRule(t *testing.T, f *engineFixture) {
	t.Helper()
	f.rule.ContinueMatching = true
	var err error
	f.rule, err = f.service.SaveRule(f.Context, f.rule.ID, f.rule)
	require.NoError(t, err)
	next := f.rule
	next.ID = 0
	next.Name = "Another route with the same CMDB"
	_, err = f.service.SaveRule(f.Context, 0, next)
	require.NoError(t, err)
}
func TestR28aAssetCacheSharesRulesReplayAndExpires(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	duplicateCMDBRule(t, f)
	for _, advance := range []time.Duration{0, 59 * time.Second, time.Second} {
		f.now = f.now.Add(advance)
		out, err := f.service.Execute(f.Context, event(1))
		require.NoError(t, err)
		require.Len(t, out.Matches, 2)
		require.Equal(t, "ip", out.Matches[0].EnrichmentMethod)
		expected := int64(1)
		if advance == time.Second {
			expected = 2
		}
		require.Equal(t, expected, lookupCount(t, f))
	}
}
func TestR28aAssetCacheNegativeAndHostnameInputs(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	req := event(1)
	req.Event["host_ip"] = "192.0.2.199"
	req.Event["host_name"] = "not-found.example"
	for i := 0; i < 2; i++ {
		out, err := f.service.Execute(f.Context, req)
		require.NoError(t, err)
		require.Equal(t, "SF_ASSET_LOOKUP_EMPTY", out.Matches[0].EnrichmentError)
		require.Equal(t, int64(2), lookupCount(t, f))
	}
	f.now = f.now.Add(time.Minute)
	_, err := f.service.Execute(f.Context, req)
	require.NoError(t, err)
	require.Equal(t, int64(4), lookupCount(t, f))
	req.Event["host_name"] = "another.example"
	_, err = f.service.Execute(f.Context, req)
	require.NoError(t, err)
	require.Equal(t, int64(5), lookupCount(t, f))
}
func TestR28aAssetCacheFailuresOnlyWithinRequest(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	duplicateCMDBRule(t, f)
	f.cmdbFailed.Store(true)
	for i := 1; i <= 2; i++ {
		out, err := f.service.Execute(f.Context, event(i))
		require.NoError(t, err)
		require.Equal(t, "SF_ASSET_LOOKUP_FAILED", out.Matches[0].EnrichmentError)
		require.Equal(t, int64(i), lookupCount(t, f))
	}
	f.cmdbFailed.Store(false)
	out, err := f.service.Execute(f.Context, event(3))
	require.NoError(t, err)
	require.Equal(t, "ip", out.Matches[0].EnrichmentMethod)
	require.Equal(t, int64(3), lookupCount(t, f))
}
func TestR28aAssetCachePreviewBypassesReadAndWrite(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	for i := 0; i < 2; i++ {
		_, err := f.service.Preview(f.Context, event(1))
		require.NoError(t, err)
	}
	require.Equal(t, int64(2), lookupCount(t, f))
	_, err := f.service.Execute(f.Context, event(1))
	require.NoError(t, err)
	require.Equal(t, int64(3), lookupCount(t, f))
	_, err = f.service.Preview(f.Context, event(1))
	require.NoError(t, err)
	require.Equal(t, int64(4), lookupCount(t, f))
	_, err = f.service.Execute(f.Context, event(1))
	require.NoError(t, err)
	require.Equal(t, int64(4), lookupCount(t, f))
}
func TestR28aAssetCacheRevisionAndLiveAuthorization(t *testing.T) {
	for _, mode := range []string{"revision", "disabled", "scope", "query permission", "package disabled"} {
		t.Run(mode, func(t *testing.T) {
			f := newEngineFixture(t, testutil.Setup(t))
			_, err := f.service.Execute(f.Context, event(1))
			require.NoError(t, err)
			p, _ := rbac.PrincipalFromContext(f.Context)
			switch mode {
			case "revision":
				require.NoError(t, f.DB.Model(&model.Device{}).Where("id = ?", f.rule.CMDB.DeviceIDs[0]).Update("updated_at", f.now.Add(time.Second)).Error)
			case "disabled":
				require.NoError(t, f.DB.Model(&model.Device{}).Where("id = ?", f.rule.CMDB.DeviceIDs[0]).Update("enabled", false).Error)
			case "scope":
				require.NoError(t, f.DB.Model(&model.RoleBinding{}).Where("user_id = ?", p.UserID).Update("scope", metastore.JSON(rbac.Selector{Labels: map[string][]string{"zone": {"response"}}})).Error)
			case "query permission":
				role := model.Role{Name: "dispatch without query", Permissions: metastore.JSON([]string{rbac.ChangeCreate, rbac.DispatchExecute})}
				require.NoError(t, f.DB.Create(&role).Error)
				require.NoError(t, f.DB.Model(&model.RoleBinding{}).Where("user_id = ?", p.UserID).Update("role_id", role.ID).Error)
			case "package disabled":
				require.NoError(t, f.DB.Model(&model.PackageRecord{}).Where("name = ?", "servicenow-cmdb").Update("status", "disabled").Error)
			}
			out, err := f.service.Execute(f.Context, event(2))
			require.NoError(t, err)
			require.Len(t, out.Matches, 1)
			if mode == "revision" {
				require.Equal(t, int64(2), lookupCount(t, f))
				return
			}
			require.NotEmpty(t, out.Matches[0].EnrichmentError)
			require.NotContains(t, out.Matches[0].Ticket["description"], "Synthetic Owner")
		})
	}
}
func TestR28aAssetCacheSeparatesTokensAndUsers(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	contexts := []context.Context{f.Context}
	for _, name := range []string{"first", "second"} {
		token, err := f.Auth.CreateToken(f.Context, auth.CreateTokenInput{Name: name, Scopes: []string{rbac.DispatchExecute, rbac.ChangeCreate, rbac.QueryExecute}})
		require.NoError(t, err)
		p, err := f.Auth.AuthenticateToken(context.Background(), token.Secret)
		require.NoError(t, err)
		contexts = append(contexts, rbac.WithPrincipal(context.Background(), p))
	}
	hash, err := auth.HashPassword("fake-other-user-password")
	require.NoError(t, err)
	user := model.User{Username: "another-dispatcher", PasswordHash: hash}
	require.NoError(t, f.DB.Create(&user).Error)
	var admin model.Role
	require.NoError(t, f.DB.Where("name = ?", "admin").First(&admin).Error)
	require.NoError(t, f.DB.Create(&model.RoleBinding{UserID: user.ID, RoleID: admin.ID}).Error)
	contexts = append(contexts, auth.WithWorkflowUser(context.Background(), user.ID))
	for i, ctx := range contexts {
		for j := 0; j < 2; j++ {
			_, err := f.service.Execute(ctx, event(i+1))
			require.NoError(t, err)
		}
		require.Equal(t, int64(i+1), lookupCount(t, f))
	}
	// Cached results must not survive token query-scope revocation.
	p, _ := rbac.PrincipalFromContext(contexts[1])
	raw, _ := json.Marshal([]string{rbac.DispatchExecute, rbac.ChangeCreate})
	require.NoError(t, f.DB.Model(&model.APIToken{}).Where("id = ?", p.TokenID).Update("scopes", string(raw)).Error)
	out, err := f.service.Execute(contexts[1], event(10))
	require.NoError(t, err)
	require.Equal(t, "SF_ASSET_LOOKUP_FAILED", out.Matches[0].EnrichmentError)
}

func TestR28aAssetCacheAppliesToL2Linkage(t *testing.T) {
	metadata := testutil.Setup(t)
	asset := newEngineFixture(t, metadata)
	f := newLinkageFixture(t, metadata)
	f.s.query = asset.service.query
	require.NoError(t, f.DB.Model(&model.Device{}).Where("id = ?", f.source).Update("name", "synthetic-server").Error)

	rules, err := f.s.ListRules(f.Context, 1, 100)
	require.NoError(t, err)
	for _, rule := range rules.Items {
		if rule.Type != "change_approval" {
			continue
		}
		rule.CMDB = asset.rule.CMDB
		rule.ContinueMatching = true
		_, err = f.s.SaveRule(f.Context, rule.ID, rule)
		require.NoError(t, err)
		rule.ID = 0
		rule.Name = "Second L2 route"
		_, err = f.s.SaveRule(f.Context, 0, rule)
		require.NoError(t, err)
	}
	for _, key := range []string{"first-l2", "second-l2"} {
		request := f.request()
		request.IdempotencyKey = key
		source, err := f.c.Create(f.Context, request)
		require.NoError(t, err)
		require.Len(t, f.records(t, source.ID), 2)
		require.Equal(t, int64(1), lookupCount(t, asset))
	}
}

func TestR28aAssetCacheDeviceSetsAndPartialFailures(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	var original model.Device
	require.NoError(t, f.DB.First(&original, f.rule.CMDB.DeviceIDs[0]).Error)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "fake CMDB failure", 400) }))
	t.Cleanup(server.Close)
	failed, err := f.devices.Create(f.Context, device.WriteInput{Name: "Unavailable CMDB", PackageName: original.PackageName, PackageVersion: original.PackageVersion, Config: map[string]any{"base_url": server.URL, "username": "demo", "auth_mode": "basic"}, Secrets: map[string]any{"password": "fake-dispatch-password"}})
	require.NoError(t, err)
	f.rule.CMDB.DeviceIDs = append(f.rule.CMDB.DeviceIDs, failed.ID)
	f.rule, err = f.service.SaveRule(f.Context, f.rule.ID, f.rule)
	require.NoError(t, err)
	duplicateCMDBRule(t, f)
	for i := 1; i <= 2; i++ {
		out, err := f.service.Execute(f.Context, event(i))
		require.NoError(t, err)
		require.Equal(t, "ip", out.Matches[0].EnrichmentMethod)
		require.Contains(t, out.Matches[0].Ticket["description"], "Synthetic Owner")
		require.Equal(t, int64(i), lookupCount(t, f), "a partially failed result is only memoized within one request")
	}
	require.NoError(t, f.DB.Model(&model.Device{}).Where("id = ?", failed.ID).Update("enabled", false).Error)
	for i := 3; i <= 4; i++ {
		_, err := f.service.Execute(f.Context, event(i))
		require.NoError(t, err)
		require.Equal(t, int64(3), lookupCount(t, f), "the remaining healthy device set is cacheable")
	}
	require.NoError(t, f.DB.Model(&model.Device{}).Where("id = ?", failed.ID).Update("enabled", true).Error)
	_, err = f.service.Execute(f.Context, event(5))
	require.NoError(t, err)
	require.Equal(t, int64(4), lookupCount(t, f), "adding a device changes the cache key")
}
