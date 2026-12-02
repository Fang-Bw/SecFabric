// Package notification delivers signed webhook events from a durable outbox.
package notification

import (
	"encoding/json"
	"slices"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"gorm.io/gorm"
)

func Events() []string {
	return []string{"change.created", "change.pending_approval", "change.approved", "change.rejected", "change.succeeded", "change.partially_failed", "change.failed", "change.rolled_back", "change.rollback_failed"}
}
func Enqueue(tx *gorm.DB, event string, payload any, now time.Time) error {
	if !slices.Contains(Events(), event) {
		return nil
	}
	var hooks []model.Webhook
	if e := tx.Where("enabled = ?", true).Find(&hooks).Error; e != nil {
		return e
	}
	for _, h := range hooks {
		var events []string
		if e := json.Unmarshal([]byte(h.Events), &events); e != nil {
			return e
		}
		if !slices.Contains(events, event) {
			continue
		}
		row := model.WebhookDelivery{WebhookID: h.ID, Event: event, Payload: metastore.JSON(payload), Status: "pending", NextAttemptAt: now, CreatedAt: now, UpdatedAt: now}
		if e := tx.Create(&row).Error; e != nil {
			return e
		}
	}
	return nil
}
