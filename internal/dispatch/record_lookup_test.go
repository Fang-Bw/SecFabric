package dispatch

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestR26RecordLookupFindsOldRecordAndPreservesScope(t *testing.T) {
	f := newEngineFixture(t, testutil.Setup(t))
	var wanted, denied int64
	for i := 0; i < 25; i++ {
		deviceID := f.rule.Target.DeviceIDs[0]
		if i == 1 {
			deviceID = f.rule.CMDB.DeviceIDs[0]
		}
		row := model.DispatchRecord{RuleID: f.rule.ID, DeviceID: deviceID, RequestKey: fmt.Sprintf("fake-lookup-%d", i), DedupKey: "fake-lookup", SourceChangeID: 40, Result: "created", WindowStartedAt: f.now, CreatedAt: f.now, UpdatedAt: f.now}
		require.NoError(t, f.DB.Create(&row).Error)
		if i == 0 {
			wanted = row.ID
		}
		if i == 1 {
			denied = row.ID
		}
	}
	token, err := f.Auth.CreateToken(f.Context, auth.CreateTokenInput{Name: "fake-lookup-reader", Scopes: []string{rbac.DispatchRead}, Selector: `{"labels":{"zone":["response"]}}`})
	require.NoError(t, err)
	principal, err := f.Auth.AuthenticateToken(context.Background(), token.Secret)
	require.NoError(t, err)
	ctx := rbac.WithPrincipal(context.Background(), principal)
	lookup := func(id int64) RecordFilter {
		var filter RecordFilter
		require.NoError(t, json.Unmarshal([]byte(fmt.Sprintf(`{"recordId":%d}`, id)), &filter))
		return filter
	}
	records, err := f.service.ListRecords(ctx, 1, 20, lookup(wanted))
	require.NoError(t, err)
	require.Equal(t, 1, records.Total)
	require.Len(t, records.Items, 1)
	require.Equal(t, wanted, records.Items[0].ID)
	records, err = f.service.ListRecords(ctx, 1, 20, lookup(denied))
	require.NoError(t, err)
	require.Empty(t, records.Items)
	for _, id := range []int64{0, -1} {
		_, err = f.service.ListRecords(ctx, 1, 20, lookup(id))
		require.Error(t, err)
	}
}
