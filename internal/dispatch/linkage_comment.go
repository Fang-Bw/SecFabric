package dispatch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/dal/model"
	"gorm.io/gorm"
)

func (s *Service) approvalComment(ctx context.Context, source model.Change, event change.Timeline) (string, error) {
	actor, comment, err := s.approvalOperator(ctx, source, event)
	if err != nil {
		return "", err
	}
	status := map[string]string{"approved": "已批准", "rejected": "已拒绝", "canceled": "已取消", "succeeded": "执行成功", "partially_failed": "部分失败", "failed": "执行失败", "rolled_back": "已回滚", "rollback_failed": "回滚失败"}[event.Status]
	var out strings.Builder
	fmt.Fprintf(&out, "secfabric 变更 #%d：%s\n操作人：%s\n时间：%s\nISO：%s", source.ID, status, summaryText(actor, 200), event.At.In(time.Local).Format("2006-01-02 15:04:05 MST"), event.At.Format(time.RFC3339Nano))
	if comment != "" {
		if len([]rune(comment)) > 500 {
			comment = string([]rune(comment)[:499]) + "…"
		}
		label := "审批意见"
		if event.Status == "canceled" {
			label = "撤回备注"
		}
		fmt.Fprintf(&out, "\n%s：%s", label, summaryText(comment, 500))
	}
	return out.String(), nil
}

func (s *Service) approvalOperator(ctx context.Context, source model.Change, event change.Timeline) (string, string, error) {
	if event.Status == "canceled" {
		return s.cancelOperator(ctx, source.ID)
	}
	if event.Status == "rolled_back" || event.Status == "rollback_failed" {
		return s.rollbackOperator(ctx, source.ID, event.At)
	}
	if event.Status == "approved" || event.Status == "rejected" {
		decision := "approve"
		if event.Status == "rejected" {
			decision = "reject"
		}
		var vote model.Approval
		err := s.db.WithContext(ctx).Where("change_id = ? AND decision = ? AND created_at <= ?", source.ID, decision, event.At).Order("created_at DESC, id DESC").First(&vote).Error
		if err == nil {
			name, err := s.linkageUserName(ctx, vote.ApproverID, "", "已删除用户")
			return name, vote.Comment, err
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return "", "", err
		}
	}
	var audit model.AuditLog
	err := s.db.WithContext(ctx).Where("resource_kind = ? AND resource_id = ? AND action = ? AND ts <= ?", "change", fmt.Sprint(source.ID), "change."+event.Status, event.At).Order("ts DESC, id DESC").First(&audit).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "系统", "", nil
	}
	if err != nil {
		return "", "", err
	}
	name, err := s.linkageUserName(ctx, 0, audit.ActorName, "系统")
	return name, "", err
}

func (s *Service) rollbackOperator(ctx context.Context, id int64, at time.Time) (string, string, error) {
	var audits []model.AuditLog
	err := s.db.WithContext(ctx).Where("resource_kind = ? AND resource_id = ? AND action IN ? AND ts <= ?", "change", fmt.Sprint(id), []string{"change.rolling_back", "change.rollback_requested"}, at).Order("id DESC").Limit(2).Find(&audits).Error
	if err != nil {
		return "", "", err
	}
	// A manual request immediately precedes its rolling_back transition. Do not
	// attribute a later automatic recovery to a historical manual operator.
	if len(audits) == 2 && audits[0].Action == "change.rolling_back" && audits[1].Action == "change.rollback_requested" {
		name, err := s.linkageUserName(ctx, audits[1].ActorID, audits[1].ActorName, "已删除用户")
		return name, "", err
	}
	return "系统", "", nil
}

func (s *Service) linkageUserName(ctx context.Context, id int64, username, fallback string) (string, error) {
	if id == 0 && username == "" {
		return fallback, nil
	}
	var user model.User
	q := s.db.WithContext(ctx).Select("id", "username", "display_name")
	if id > 0 {
		q = q.Where("id = ?", id)
	} else {
		q = q.Where("username = ?", username)
	}
	err := q.First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if username != "" {
			return username, nil
		}
		return fallback, nil
	}
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(user.DisplayName) != "" {
		return user.DisplayName, nil
	}
	return user.Username, nil
}

// Cancellation is a single terminal transition. Its audit and state are committed
// together; do not compare wall-clock audit time with an injected change clock.
func (s *Service) cancelOperator(ctx context.Context, id int64) (string, string, error) {
	var audit model.AuditLog
	err := s.db.WithContext(ctx).Where("resource_kind = ? AND resource_id = ? AND action = ?", "change", fmt.Sprint(id), "change.cancel_requested").Order("id DESC").First(&audit).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "系统", "", nil
	}
	if err != nil {
		return "", "", err
	}
	var detail struct {
		Comment string `json:"comment"`
	}
	if err = json.Unmarshal([]byte(audit.Detail), &detail); err != nil {
		return "", "", err
	}
	name, err := s.linkageUserName(ctx, 0, audit.ActorName, "已删除用户")
	return name, detail.Comment, err
}
