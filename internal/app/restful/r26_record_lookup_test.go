package restful

import (
	"fmt"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/stretchr/testify/require"
)

func TestR26DispatchRecordIDQueryFindsRecordBeyondFirstPage(t *testing.T) {
	f := newFixture(t)
	f.loginAndChange()
	var wanted int64
	for i := 0; i < 25; i++ {
		row := model.DispatchRecord{RuleID: 1, DeviceID: 1, RequestKey: fmt.Sprintf("fake-http-lookup-%d", i), DedupKey: "fake-http-lookup", Result: "created", WindowStartedAt: time.Now(), CreatedAt: time.Now(), UpdatedAt: time.Now()}
		require.NoError(t, f.app.Services.DB.Create(&row).Error)
		if i == 0 {
			wanted = row.ID
		}
	}
	records, _ := f.request("GET", fmt.Sprintf("/api/v1/dispatch-records?recordId=%d", wanted), "", 200)
	require.EqualValues(t, 1, records["total"])
	items := records["items"].([]any)
	require.Len(t, items, 1)
	require.EqualValues(t, wanted, items[0].(map[string]any)["id"])
	for _, id := range []string{"0", "-1", "invalid"} {
		f.request("GET", "/api/v1/dispatch-records?recordId="+id, "", 400)
	}
}
