package dispatch

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestApprovalReservedBeforeChangeRecoversCompleteTicket(t *testing.T) {
	for _, deleted := range []bool{false, true} {
		t.Run(map[bool]string{false: "current rule", true: "deleted rule"}[deleted], func(t *testing.T) {
			f := newLinkageFixture(t, testutil.Setup(t))
			f.c.SetLifecycleHook(nil)
			created, err := f.c.Create(f.Context, f.request())
			require.NoError(t, err)
			var source model.Change
			require.NoError(t, f.DB.First(&source, created.ID).Error)
			plan, err := f.s.authorizeApproval(f.Context, source)
			require.NoError(t, err)
			links, err := f.s.newApprovalLinks(f.Context, source, approvalEvent(source, plan))
			require.NoError(t, err)
			require.Len(t, links, 1)
			var timeline []change.Timeline
			require.NoError(t, json.Unmarshal([]byte(source.Timeline), &timeline))
			p, _ := rbac.PrincipalFromContext(approvalActor(context.Background(), source))
			link := links[0]
			key := requestHash(link.rule, link.match, p, approvalEventKey(source.ID, approvalStart(timeline), "pending_approval"))
			row := newRecord(f.s.now(), p, link.rule, link.match, key)
			row.SourceChangeID, row.EventStatus = source.ID, "pending_approval"
			require.NoError(t, f.DB.Create(&row).Error)
			if deleted {
				require.NoError(t, f.s.DeleteRule(f.Context, link.rule.ID))
			}
			require.NoError(t, f.s.ReplayChanges(context.Background()))
			rows := f.records(t, source.ID)
			require.Len(t, rows, 1)
			require.Equal(t, "created", rows[0].Result)
			require.NotEmpty(t, rows[0].TicketID)
			f.mu.Lock()
			require.Len(t, f.writes, 1)
			require.NotEmpty(t, f.writes[0]["short_description"])
			require.Contains(t, f.writes[0]["description"], "network.block_ip")
			f.mu.Unlock()
		})
	}
}

func TestApprovalReservesAllRulesBeforeExternalWriteAndRecoversRemainder(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	rules, err := f.s.ListRules(f.Context, 1, 100)
	require.NoError(t, err)
	first := rules.Items[0]
	first.ContinueMatching = true
	_, err = f.s.SaveRule(f.Context, first.ID, first)
	require.NoError(t, err)
	second := first
	second.ID, second.Name, second.Order = 0, "Second approval target", 2
	_, err = f.s.SaveRule(f.Context, 0, second)
	require.NoError(t, err)
	f.c.SetLifecycleHook(nil)
	created, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	seenReservations := 0
	wireReservations := make(chan int, 2)
	f.beforeTicketWrite = func() { wireReservations <- len(f.records(t, created.ID)) }
	f.c.SetLifecycleHook(func(ctx context.Context, id int64) error {
		var saved model.Change
		if err := f.DB.WithContext(ctx).First(&saved, id).Error; err != nil {
			return err
		}
		if saved.Capability != "ticket.create" || saved.Status != "succeeded" {
			return nil
		}
		seenReservations = len(f.records(t, created.ID))
		cancel()
		return nil
	})
	require.Error(t, f.s.OnChange(ctx, created.ID))
	require.Equal(t, 2, <-wireReservations, "all reservations must commit before the first external write")
	require.Equal(t, 2, seenReservations, "the complete fan-out must be durable before a first ticket can complete")
	rows := f.records(t, created.ID)
	require.Len(t, rows, 2)
	require.Equal(t, "created", rows[0].Result)
	require.Equal(t, "pending", rows[1].Result)
	f.c.SetLifecycleHook(nil)
	require.NoError(t, f.s.ReplayChanges(context.Background()))
	rows = f.records(t, created.ID)
	require.Len(t, rows, 2)
	require.Equal(t, "created", rows[1].Result)
	require.NotEqual(t, rows[0].TicketID, rows[1].TicketID)
	f.mu.Lock()
	require.Len(t, f.writes, 2)
	f.mu.Unlock()
}

func TestApprovalRecoveryUsesCommittedChangeDespiteInvalidCurrentTemplate(t *testing.T) {
	for _, status := range []string{"succeeded", "applying"} {
		t.Run(status, func(t *testing.T) {
			f := newLinkageFixture(t, testutil.Setup(t))
			created, err := f.c.Create(f.Context, f.request())
			require.NoError(t, err)
			rows := f.records(t, created.ID)
			require.Len(t, rows, 1)
			require.NoError(t, f.DB.Model(&model.Change{}).Where("id = ?", rows[0].ChangeID).Update("status", status).Error)
			require.NoError(t, f.DB.Model(&model.DispatchRecord{}).Where("id = ?", rows[0].ID).Updates(map[string]any{"result": "pending", "change_id": 0, "ticket_id": ""}).Error)
			require.NoError(t, f.DB.Model(&model.Change{}).Where("id = ?", created.ID).Update("dispatch_pending", true).Error)
			rule, err := f.s.GetRule(f.Context, rows[0].RuleID)
			require.NoError(t, err)
			rule.Template.Title = "${asset.owner}"
			_, err = f.s.SaveRule(f.Context, rule.ID, rule)
			require.NoError(t, err)
			err = f.s.ReplayChanges(context.Background())
			if status == "succeeded" {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
			rows = f.records(t, created.ID)
			require.Len(t, rows, 1)
			f.mu.Lock()
			require.Len(t, f.writes, 1, "a committed mutation is never issued again")
			f.mu.Unlock()
		})
	}
}

func TestApprovalDescriptionLimitIncludesMandatorySummary(t *testing.T) {
	rule := Rule{TicketType: "change", Template: Template{Title: "Approval ${action}", Description: strings.Repeat("x", 2000), Priority: "p3"}, DedupKeyTemplate: "${object}"}
	event := map[string]any{"action": "network.block_ip", "object": "7", "detail": strings.Repeat("safe", 16000)}
	_, err := renderApprovalTicket(model.Change{ID: 7}, rule, event)
	require.Error(t, err, "description bounds must include mandatory metadata added after template rendering")
}

func TestApprovalFanoutRetainsBatchGovernanceOnInitialAndRecovery(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	var ticket model.Device
	require.NoError(t, f.DB.First(&ticket, f.ticket).Error)
	var config map[string]any
	require.NoError(t, json.Unmarshal([]byte(ticket.Config), &config))
	second, err := f.d.Create(f.Context, device.WriteInput{Name: "second approval ITSM", PackageName: ticket.PackageName, PackageVersion: ticket.PackageVersion, Config: config, Secrets: map[string]any{"password": "fake-ticket-password"}})
	require.NoError(t, err)
	rules, err := f.s.ListRules(f.Context, 1, 100)
	require.NoError(t, err)
	rule := rules.Items[0]
	rule.Target.DeviceIDs = append(rule.Target.DeviceIDs, second.ID)
	_, err = f.s.SaveRule(f.Context, rule.ID, rule)
	require.NoError(t, err)
	settings := change.DefaultSettings()
	settings.BatchThreshold = 1
	require.NoError(t, f.c.UpdateSettings(f.Context, settings))
	created, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	rows := f.records(t, created.ID)
	require.Len(t, rows, 2)
	for _, row := range rows {
		require.Equal(t, "pending", row.Result)
		var child model.Change
		require.NoError(t, f.DB.First(&child, row.ChangeID).Error)
		require.Equal(t, "pending_approval", child.Status)
		require.Equal(t, "L2", child.Risk)
	}
	require.Error(t, f.s.ReplayChanges(context.Background()))
	f.mu.Lock()
	require.Empty(t, f.writes, "fanout exceeding the threshold waits for approval")
	f.mu.Unlock()
}
