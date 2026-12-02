package dispatch

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestApprovalUserDeliverySurvivesExpiredOrDeletedSession(t *testing.T) {
	for _, mode := range []string{"expired", "idle", "deleted"} {
		t.Run(mode, func(t *testing.T) {
			f := newLinkageFixture(t, testutil.Setup(t))
			c, err := f.c.Create(f.Context, f.request())
			require.NoError(t, err)
			reviewer := f.reviewer(t)
			p, _ := rbac.PrincipalFromContext(f.Context)
			switch mode {
			case "expired":
				require.NoError(t, f.DB.Model(&model.Session{}).Where("id = ?", p.SessionID).Update("expires_at", f.s.now().Add(-time.Hour)).Error)
			case "idle":
				require.NoError(t, f.DB.Model(&model.Session{}).Where("id = ?", p.SessionID).Update("last_seen_at", f.s.now().Add(-24*time.Hour)).Error)
			case "deleted":
				require.NoError(t, f.DB.Delete(&model.Session{}, p.SessionID).Error)
			}
			_, err = f.c.Decide(reviewer, c.ID, "approve", "review after session expiry")
			require.NoError(t, err)
			_, err = f.c.Rollback(reviewer, c.ID, "restore after session expiry", false)
			require.NoError(t, err)
			rows := f.records(t, c.ID)
			require.Len(t, rows, 4)
			for i, status := range []string{"pending_approval", "approved", "succeeded", "rolled_back"} {
				require.Equal(t, status, rows[i].EventStatus)
				require.Equal(t, "user", rows[i].ActorKind)
				require.Equal(t, p.UserID, rows[i].ActorID)
			}
		})
	}
}

func TestApprovalUserDenialIsPersistedWithoutBorrowingReviewer(t *testing.T) {
	for _, mode := range []string{"disabled", "deleted", "dispatch permission", "change permission", "source scope", "ticket scope"} {
		t.Run(mode, func(t *testing.T) {
			f := newLinkageFixture(t, testutil.Setup(t))
			c, err := f.c.Create(f.Context, f.request())
			require.NoError(t, err)
			reviewer := f.reviewer(t)
			p, _ := rbac.PrincipalFromContext(f.Context)
			switch mode {
			case "disabled":
				require.NoError(t, f.DB.Model(&model.User{}).Where("id = ?", p.UserID).Update("status", "disabled").Error)
			case "deleted":
				require.NoError(t, f.DB.Where("user_id = ?", p.UserID).Delete(&model.RoleBinding{}).Error)
				require.NoError(t, f.DB.Where("user_id = ?", p.UserID).Delete(&model.Session{}).Error)
				require.NoError(t, f.DB.Delete(&model.User{}, p.UserID).Error)
			case "source scope", "ticket scope":
				allowed := "ticket"
				if mode == "ticket scope" {
					allowed = "source"
				}
				scope := metastore.JSON(rbac.Selector{Labels: map[string][]string{"zone": {allowed}}})
				require.NoError(t, f.DB.Model(&model.RoleBinding{}).Where("user_id = ?", p.UserID).Update("scope", scope).Error)
			default:
				permission := rbac.DispatchExecute
				if mode == "dispatch permission" {
					permission = rbac.ChangeCreate
				}
				role := model.Role{Name: "reduced initiator", Permissions: metastore.JSON([]string{permission})}
				require.NoError(t, f.DB.Create(&role).Error)
				require.NoError(t, f.DB.Model(&model.RoleBinding{}).Where("user_id = ?", p.UserID).Update("role_id", role.ID).Error)
			}
			_, err = f.c.Decide(reviewer, c.ID, "approve", "review after initiator access changed")
			require.NoError(t, err)
			require.Error(t, f.s.OnChange(context.Background(), c.ID))
			rows := f.records(t, c.ID)
			require.Len(t, rows, 2)
			require.Equal(t, "blocked", rows[1].Result)
			require.Equal(t, "approved", rows[1].EventStatus)
			require.Equal(t, p.UserID, rows[1].ActorUserID)
			var saved map[string]any
			require.NoError(t, f.DB.Table("sf_dispatch_record").Where("id = ?", rows[1].ID).Take(&saved).Error)
			require.NotEmpty(t, saved["failure_code"])
			f.mu.Lock()
			writes := len(f.writes)
			f.mu.Unlock()
			require.Equal(t, 1, writes)
		})
	}
}

func TestApprovalDeliveryDoesNotDelayApprovedDeviceAction(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	c, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	reviewer := f.reviewer(t)
	deviceReached := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	var released sync.Once
	unblock := func() { released.Do(func() { close(release) }) }
	defer unblock()
	f.beforeDeviceWrite = func() { once.Do(func() { close(deviceReached) }) }
	f.beforeTicketWrite = func() { <-release }
	done := make(chan error, 1)
	go func() {
		_, err := f.c.Decide(reviewer, c.ID, "approve", "device action precedes slow ticket delivery")
		done <- err
	}()
	arrived := false
	select {
	case <-deviceReached:
		arrived = true
	case <-time.After(2 * time.Second):
	}
	unblock()
	require.NoError(t, <-done)
	require.True(t, arrived, "slow ITSM must not delay the approved security request")
	rows := f.records(t, c.ID)
	require.Len(t, rows, 3)
	require.Equal(t, "approved", rows[1].EventStatus)
	require.Equal(t, "succeeded", rows[2].EventStatus)
}

func TestApprovalRecoveryDoesNotVisitCompletedHistory(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	c, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	_, err = f.c.Decide(f.reviewer(t), c.ID, "approve", "complete historical deliveries")
	require.NoError(t, err)
	var source model.Change
	require.NoError(t, f.DB.First(&source, c.ID).Error)
	original := f.records(t, c.ID)
	copies := make([]model.Change, 500)
	for i := range copies {
		copies[i] = source
		copies[i].ID = 0
		copies[i].IdempotencyKey = fmt.Sprintf("fake-history-%d", i)
		copies[i].CreatedAt = source.CreatedAt.Add(-24 * time.Hour)
	}
	require.NoError(t, f.DB.CreateInBatches(copies, 100).Error)
	records := []model.DispatchRecord{}
	for _, copy := range copies {
		p, _ := rbac.PrincipalFromContext(approvalActor(context.Background(), copy))
		for _, record := range original {
			record.ID = 0
			record.SourceChangeID = copy.ID
			var timeline []change.Timeline
			require.NoError(t, json.Unmarshal([]byte(copy.Timeline), &timeline))
			index := -1
			for i, event := range timeline {
				if event.Status == record.EventStatus {
					index = i
					break
				}
			}
			require.NotEqual(t, -1, index)
			record.RequestKey = requestHash(Rule{ID: record.RuleID}, Match{DeviceID: record.DeviceID, DedupKey: record.DedupKey}, p, approvalEventKey(copy.ID, index, record.EventStatus))
			records = append(records, record)
		}
	}
	require.NoError(t, f.DB.CreateInBatches(records, 100).Error)
	f.c.SetLifecycleHook(nil)
	request := f.request()
	request.IdempotencyKey = "fake-incomplete-history"
	pending, err := f.c.Create(f.Context, request)
	require.NoError(t, err)
	var queries atomic.Int64
	require.NoError(t, f.DB.Callback().Query().Before("gorm:query").Register("r23_recovery_count", func(tx *gorm.DB) {
		if tx.Statement.Table == "sf_dispatch_record" || tx.Statement.Table == "sf_lease" {
			queries.Add(1)
		}
	}))
	t.Cleanup(func() { _ = f.DB.Callback().Query().Remove("r23_recovery_count") })
	require.NoError(t, f.s.ReplayChanges(context.Background()))
	t.Logf("completed sources=500; dispatch/lease queries=%d", queries.Load())
	require.Less(t, queries.Load(), int64(40), "completed history must not be individually leased or loaded")
	require.Len(t, f.records(t, pending.ID), 1)
}

func TestQueuedApprovalDeliveryNeverBlocksCreateDecideOrRollback(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	reviewer := f.reviewer(t)
	f.c.SetLifecycleHook(f.s.QueueChange)
	f.c.SetLifecycleRecoveryHook(f.s.QueueRecovery)
	release := make(chan struct{})
	entered := make(chan struct{})
	var once, unblockOnce sync.Once
	unblock := func() { unblockOnce.Do(func() { close(release) }) }
	f.beforeTicketWrite = func() { once.Do(func() { close(entered) }); <-release }
	deviceWrites := make(chan struct{}, 4)
	f.beforeDeviceWrite = func() { deviceWrites <- struct{}{} }
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); f.s.Run(ctx) }()
	t.Cleanup(func() {
		unblock()
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("dispatch worker did not stop")
		}
	})
	type outcome struct {
		id  int64
		err error
	}
	created := make(chan outcome, 1)
	go func() { c, err := f.c.Create(f.Context, f.request()); created <- outcome{c.ID, err} }()
	var id int64
	select {
	case result := <-created:
		require.NoError(t, result.err)
		id = result.id
	case <-time.After(2 * time.Second):
		t.Fatal("creation waited for ITSM")
	}
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("background delivery did not start")
	}
	approved := make(chan error, 1)
	go func() { _, err := f.c.Decide(reviewer, id, "approve", "approve while ITSM is hung"); approved <- err }()
	select {
	case err := <-approved:
		require.NoError(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("approval waited for ITSM")
	}
	select {
	case <-deviceWrites:
	case <-time.After(time.Second):
		t.Fatal("approved device request did not arrive")
	}
	rolled := make(chan error, 1)
	go func() { _, err := f.c.Rollback(reviewer, id, "rollback while ITSM is hung", false); rolled <- err }()
	select {
	case err := <-rolled:
		require.NoError(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("rollback waited for ITSM")
	}
	select {
	case <-deviceWrites:
	case <-time.After(time.Second):
		t.Fatal("rollback device request did not arrive")
	}
	unblock()
	require.Eventually(t, func() bool {
		var count int64
		_ = f.DB.Model(&model.DispatchRecord{}).Where("source_change_id = ? AND result IN ?", id, []string{"created", "commented"}).Count(&count).Error
		return count == 4
	}, 5*time.Second, 20*time.Millisecond)
	rows := f.records(t, id)
	for i, status := range []string{"pending_approval", "approved", "succeeded", "rolled_back"} {
		require.Equal(t, status, rows[i].EventStatus)
	}
	require.Eventually(t, func() bool {
		var source model.Change
		return f.DB.First(&source, id).Error == nil && !source.DispatchPending
	}, time.Second, 10*time.Millisecond, "concurrent timeline updates must be delivered before clearing the marker")
}

func TestApprovalRestoredUserAccessResumesBlockedComment(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	c, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	reviewer := f.reviewer(t)
	p, _ := rbac.PrincipalFromContext(f.Context)
	require.NoError(t, f.DB.Model(&model.User{}).Where("id = ?", p.UserID).Update("status", "disabled").Error)
	_, err = f.c.Decide(reviewer, c.ID, "approve", "approve before access restoration")
	require.NoError(t, err)
	rows := f.records(t, c.ID)
	require.Len(t, rows, 2)
	require.Equal(t, "blocked", rows[1].Result)
	blockedID := rows[1].ID
	require.NoError(t, f.DB.Model(&model.User{}).Where("id = ?", p.UserID).Update("status", "active").Error)
	require.NoError(t, f.s.ReplayChanges(context.Background()))
	rows = f.records(t, c.ID)
	require.Len(t, rows, 3)
	require.Equal(t, blockedID, rows[1].ID)
	require.Equal(t, "commented", rows[1].Result)
	require.Empty(t, rows[1].FailureCode)
}

func TestApprovalTokenExpirationAndScopeNarrowingStopDelivery(t *testing.T) {
	for _, mode := range []string{"expired", "permissions", "source scope", "ticket scope"} {
		t.Run(mode, func(t *testing.T) {
			f := newLinkageFixture(t, testutil.Setup(t))
			token, err := f.Auth.CreateToken(f.Context, auth.CreateTokenInput{Name: "fake workflow token", Scopes: []string{rbac.ChangeCreate, rbac.DispatchExecute}})
			require.NoError(t, err)
			principal, err := f.Auth.AuthenticateToken(context.Background(), token.Secret)
			require.NoError(t, err)
			c, err := f.c.Create(rbac.WithPrincipal(context.Background(), principal), f.request())
			require.NoError(t, err)
			require.Len(t, f.records(t, c.ID), 1)
			updates := map[string]any{}
			switch mode {
			case "expired":
				updates["expires_at"] = f.s.now().Add(-time.Hour)
			case "permissions":
				updates["scopes"] = `["change:create"]`
			default:
				allowed := "source"
				if mode == "source scope" {
					allowed = "ticket"
				}
				updates["selector"] = metastore.JSON(rbac.Selector{Labels: map[string][]string{"zone": {allowed}}})
			}
			require.NoError(t, f.DB.Model(&model.APIToken{}).Where("id = ?", token.Token.ID).Updates(updates).Error)
			_, err = f.c.Decide(f.reviewer(t), c.ID, "approve", "review narrowed automation identity")
			require.NoError(t, err)
			rows := f.records(t, c.ID)
			require.Len(t, rows, 2)
			require.Equal(t, "blocked", rows[1].Result)
			require.Equal(t, rbac.KindToken, rows[1].ActorKind)
			require.Equal(t, token.Token.ID, rows[1].ActorID)
			require.NotEmpty(t, rows[1].FailureCode)
		})
	}
}

func TestApprovalRecoveryUsesUserWhenHistoricalSessionNoLongerExists(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	f.c.SetLifecycleHook(nil)
	c, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	p, _ := rbac.PrincipalFromContext(f.Context)
	require.NoError(t, f.DB.Where("user_id = ?", p.UserID).Delete(&model.Session{}).Error)
	require.NoError(t, f.s.ReplayChanges(context.Background()))
	rows := f.records(t, c.ID)
	require.Len(t, rows, 1)
	require.Equal(t, "created", rows[0].Result)
	require.Equal(t, rbac.KindUser, rows[0].ActorKind)
	require.Equal(t, p.UserID, rows[0].ActorID)
}

func TestApprovalRecoveryBatchBoundAndCursorProgress(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	f.c.SetLifecycleHook(nil)
	c, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	var source model.Change
	require.NoError(t, f.DB.First(&source, c.ID).Error)
	copies := make([]model.Change, recoveryBatchSize+5)
	for i := range copies {
		copies[i] = source
		copies[i].ID = 0
		copies[i].IdempotencyKey = fmt.Sprintf("fake-batch-%d", i)
		copies[i].CreatedAt = source.CreatedAt.Add(-24 * time.Hour) // no rule existed then
	}
	require.NoError(t, f.DB.CreateInBatches(copies, 100).Error)
	p, _ := rbac.PrincipalFromContext(f.Context)
	require.NoError(t, f.DB.Model(&model.User{}).Where("id = ?", p.UserID).Update("status", "disabled").Error)
	require.Error(t, f.s.ReplayChanges(context.Background()), "the earliest source remains blocked")
	var remaining int64
	require.NoError(t, f.DB.Model(&model.Change{}).Where("dispatch_pending = ?", true).Count(&remaining).Error)
	require.Equal(t, int64(7), remaining, "at most 100 sources, including one blocked, may be processed")
	require.NoError(t, f.s.ReplayChanges(context.Background()))
	require.NoError(t, f.DB.Model(&model.Change{}).Where("dispatch_pending = ?", true).Count(&remaining).Error)
	require.Equal(t, int64(1), remaining, "blocked early source must not starve higher IDs")
}

func TestApprovalRecoveryTicketCannotDelaySecurityTTL(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	source, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	child := f.records(t, source.ID)[0].ChangeID
	require.NoError(t, f.DB.Model(&model.Change{}).Where("id = ?", child).Update("status", "approved").Error)
	f.c.SetLifecycleHook(f.s.QueueChange)
	f.c.SetLifecycleRecoveryHook(f.s.QueueRecovery)
	request := f.request()
	request.Input["ip"] = "192.0.2.99"
	request.IdempotencyKey = "fake-expiring-security-action"
	security, err := f.c.Create(f.Context, request)
	require.NoError(t, err)
	require.Equal(t, "succeeded", security.Status)
	require.NoError(t, f.DB.Model(&model.Change{}).Where("id = ?", security.ID).Update("expire_at", f.s.now().Add(-time.Minute)).Error)
	release := make(chan struct{})
	reached := make(chan struct{}, 1)
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer unblock()
	f.beforeTicketWrite = func() { <-release }
	f.beforeDeviceWrite = func() { reached <- struct{}{} }
	done := make(chan error, 1)
	go func() { done <- f.c.RunOnce(context.Background()) }()
	timely := false
	select {
	case <-reached:
		timely = true
	case <-time.After(2 * time.Second):
	}
	unblock()
	require.NoError(t, <-done)
	require.True(t, timely, "approved collaboration recovery must not delay TTL rollback")
	require.NoError(t, f.c.RunCollaborationOnce(context.Background()))
	var recovered model.Change
	require.NoError(t, f.DB.First(&recovered, child).Error)
	require.Equal(t, "succeeded", recovered.Status, "the separate collaboration scan still recovers approved work")
}

func TestApprovalRechecksSourceScopeBetweenStatusWrites(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	f.c.SetLifecycleHook(nil)
	source, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	_, err = f.c.Decide(f.reviewer(t), source.ID, "approve", "approve during offline delivery")
	require.NoError(t, err)
	p, _ := rbac.PrincipalFromContext(f.Context)
	f.beforeTicketWrite = func() {
		scope := metastore.JSON(rbac.Selector{Labels: map[string][]string{"zone": {"ticket"}}})
		require.NoError(t, f.DB.Model(&model.RoleBinding{}).Where("user_id = ?", p.UserID).Update("scope", scope).Error)
	}
	require.Error(t, f.s.OnChange(context.Background(), source.ID))
	rows := f.records(t, source.ID)
	require.Len(t, rows, 2)
	require.Equal(t, "created", rows[0].Result)
	require.Equal(t, "blocked", rows[1].Result)
	require.Equal(t, "SF_SCOPE_DENIED", rows[1].FailureCode)
	f.mu.Lock()
	require.Len(t, f.writes, 1, "later comments must not use stale source scope")
	f.mu.Unlock()
	f.beforeTicketWrite = nil
	require.NoError(t, f.DB.Model(&model.RoleBinding{}).Where("user_id = ?", p.UserID).Update("scope", `{}`).Error)
	require.NoError(t, f.s.ReplayChanges(context.Background()))
	rows = f.records(t, source.ID)
	require.Len(t, rows, 3)
	for _, row := range rows {
		require.Equal(t, rows[0].TicketID, row.TicketID)
	}
	require.Equal(t, "commented", rows[1].Result)
	require.Equal(t, "commented", rows[2].Result)
}

func TestApprovalMixedTargetFailuresRetainIndividualDenial(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	f.c.SetLifecycleHook(nil)
	var ticket model.Device
	require.NoError(t, f.DB.First(&ticket, f.ticket).Error)
	var config map[string]any
	require.NoError(t, json.Unmarshal([]byte(ticket.Config), &config))
	second, err := f.d.Create(f.Context, device.WriteInput{Name: "other approval target", PackageName: ticket.PackageName, PackageVersion: ticket.PackageVersion, Labels: map[string]string{"zone": "other"}, Config: config, Secrets: map[string]any{"password": "fake-ticket-password"}})
	require.NoError(t, err)
	rules, err := f.s.ListRules(f.Context, 1, 100)
	require.NoError(t, err)
	first := rules.Items[0]
	first.ContinueMatching = true
	_, err = f.s.SaveRule(f.Context, first.ID, first)
	require.NoError(t, err)
	other := first
	other.ID, other.Name, other.Order = 0, "Other approval rule", 2
	other.Target.DeviceIDs = []int64{second.ID}
	_, err = f.s.SaveRule(f.Context, 0, other)
	require.NoError(t, err)
	created, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	var source model.Change
	require.NoError(t, f.DB.First(&source, created.ID).Error)
	ctx := approvalActor(context.Background(), source)
	plan, err := f.s.authorizeApproval(ctx, source)
	require.NoError(t, err)
	links, err := f.s.newApprovalLinks(ctx, source, approvalEvent(source, plan))
	require.NoError(t, err)
	require.NoError(t, f.s.reserveApprovalLinks(ctx, source, links))
	require.NoError(t, f.DB.Model(&model.DispatchRecord{}).Where("source_change_id = ? AND device_id = ?", source.ID, f.ticket).Update("result", "failed").Error)
	p, _ := rbac.PrincipalFromContext(f.Context)
	scope := metastore.JSON(rbac.Selector{Labels: map[string][]string{"zone": {"source", "ticket"}}})
	require.NoError(t, f.DB.Model(&model.RoleBinding{}).Where("user_id = ?", p.UserID).Update("scope", scope).Error)
	require.Error(t, f.s.OnChange(context.Background(), source.ID))
	rows := f.records(t, source.ID)
	require.Len(t, rows, 2)
	require.Equal(t, "failed", rows[0].Result, "one target's denial must not overwrite another target's failure")
	require.Equal(t, "blocked", rows[1].Result)
	require.Equal(t, "SF_SCOPE_DENIED", rows[1].FailureCode)
}

func TestApprovalRepeatedDenialDoesNotDuplicateAudit(t *testing.T) {
	f := newLinkageFixture(t, testutil.Setup(t))
	c, err := f.c.Create(f.Context, f.request())
	require.NoError(t, err)
	p, _ := rbac.PrincipalFromContext(f.Context)
	require.NoError(t, f.DB.Model(&model.User{}).Where("id = ?", p.UserID).Update("status", "disabled").Error)
	_, err = f.c.Decide(f.reviewer(t), c.ID, "approve", "approve disabled requester action")
	require.NoError(t, err)
	var before, after int64
	require.NoError(t, f.DB.Model(&model.AuditLog{}).Where("action = ?", "dispatch.blocked").Count(&before).Error)
	require.Equal(t, int64(1), before)
	require.Error(t, f.s.OnChange(context.Background(), c.ID))
	require.NoError(t, f.DB.Model(&model.AuditLog{}).Where("action = ?", "dispatch.blocked").Count(&after).Error)
	require.Equal(t, before, after, "unchanged denied retries must not append duplicate audit events")
}

func TestApprovalChildRechecksInitiatorBeforeIndependentApproval(t *testing.T) {
	for _, mode := range []string{"disabled user", "revoked token"} {
		t.Run(mode, func(t *testing.T) {
			f := newLinkageFixture(t, testutil.Setup(t))
			var ticket model.Device
			require.NoError(t, f.DB.First(&ticket, f.ticket).Error)
			var config map[string]any
			require.NoError(t, json.Unmarshal([]byte(ticket.Config), &config))
			second, err := f.d.Create(f.Context, device.WriteInput{Name: "second approval target", PackageName: ticket.PackageName, PackageVersion: ticket.PackageVersion, Config: config, Secrets: map[string]any{"password": "fake-ticket-password"}})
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
			ctx := f.Context
			p, _ := rbac.PrincipalFromContext(ctx)
			var tokenID int64
			if mode == "revoked token" {
				token, err := f.Auth.CreateToken(f.Context, auth.CreateTokenInput{Name: "fake child identity", Scopes: []string{rbac.ChangeCreate, rbac.DispatchExecute}})
				require.NoError(t, err)
				principal, err := f.Auth.AuthenticateToken(context.Background(), token.Secret)
				require.NoError(t, err)
				ctx = rbac.WithPrincipal(context.Background(), principal)
				tokenID = token.Token.ID
			}
			source, err := f.c.Create(ctx, f.request())
			require.NoError(t, err)
			rows := f.records(t, source.ID)
			require.Len(t, rows, 2)
			require.NotZero(t, rows[0].ChangeID)
			if tokenID > 0 {
				require.NoError(t, f.Auth.RevokeToken(f.Context, tokenID, false))
			} else {
				require.NoError(t, f.DB.Model(&model.User{}).Where("id = ?", p.UserID).Update("status", "disabled").Error)
			}
			_, err = f.c.Decide(f.reviewer(t), rows[0].ChangeID, "approve", "approve linked ticket after initiator lost access")
			require.Error(t, err)
			rows = f.records(t, source.ID)
			require.Equal(t, "blocked", rows[0].Result)
			require.NotEmpty(t, rows[0].FailureCode)
			require.Error(t, f.c.RunCollaborationOnce(context.Background()), "restart recovery must also retain the original identity boundary")
			f.mu.Lock()
			require.Empty(t, f.writes)
			f.mu.Unlock()
		})
	}
}
