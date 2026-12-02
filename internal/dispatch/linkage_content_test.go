package dispatch

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestApprovalSummaryIncludesOnlyAnnotatedTargetsAndChineseTitles(t *testing.T) {
	source := model.Change{ID: 9, Capability: "network.block_ip", RequesterName: "analyst", Reason: "授权处置测试", Input: `{"ip":"198.51.100.0/23","reason":"fake-other-parameter","password":"fake-secret"}`}
	event := approvalEvent(source, []change.PlanTarget{{DeviceID: 3, DeviceName: "边界防火墙", Risk: "L2"}})
	body := event["detail"].(string)
	require.Contains(t, body, "能力：封禁 IP（network.block_ip）")
	require.Contains(t, body, "目标：198.51.100.0/23")
	require.Contains(t, body, "计划摘要")
	require.NotContains(t, body, "fake-other-parameter")
	require.NotContains(t, body, "fake-secret")
}

func TestApprovalCommentsUseReviewerDisplayNameOpinionAndRuleName(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	reviewer := f.reviewer(t)
	require.NoError(t, f.DB.Model(&model.User{}).Where("username = ?", "linkage-reviewer").Update("display_name", "审批负责人").Error)
	c, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	opinion := strings.Repeat("同", 501) + "不应出现在评论中"
	c, err = f.c.Decide(reviewer, c.ID, "approve", opinion)
	require.NoError(t, err)
	rows := f.records(t, c.ID)
	require.Len(t, rows, 3)
	var child model.Change
	require.NoError(t, f.DB.First(&child, rows[1].ChangeID).Error)
	require.Equal(t, "Dispatch rule: Approval changes", child.Reason)
	f.mu.Lock()
	comment := f.writes[1]["work_notes"]
	f.mu.Unlock()
	require.Contains(t, comment, "已批准")
	require.Contains(t, comment, "审批负责人")
	require.Contains(t, comment, strings.Repeat("同", 499)+"…")
	require.NotContains(t, comment, strings.Repeat("同", 500))
	require.NotContains(t, comment, "不应出现在评论中")
	var timeline []change.Timeline
	require.NoError(t, json.Unmarshal([]byte(metastore.JSON(c.Timeline)), &timeline))
	for _, event := range timeline {
		if event.Status == "approved" {
			require.Contains(t, comment, event.At.In(time.Local).Format("2006-01-02 15:04:05 MST"))
			require.Contains(t, comment, event.At.Format(time.RFC3339Nano))
		}
	}
	approval := map[string]any{}
	require.NoError(t, json.Unmarshal([]byte(metastore.JSON(c.Approvals[0])), &approval))
	require.Equal(t, "审批负责人", approval["approverName"])
	require.NoError(t, f.DB.Model(&model.User{}).Where("username = ?", "admin").Update("display_name", "回滚操作员").Error)
	_, err = f.c.Rollback(f.Context, c.ID, "恢复测试设备状态", false)
	require.NoError(t, err)
	f.mu.Lock()
	rollback := f.writes[3]["work_notes"]
	f.mu.Unlock()
	require.Contains(t, rollback, "已回滚")
	require.Contains(t, rollback, "回滚操作员")
}
