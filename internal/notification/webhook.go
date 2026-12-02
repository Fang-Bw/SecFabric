package notification

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/egress"
	"github.com/JimWen/secfabric/internal/lease"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/secret"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type Service struct {
	db     *gorm.DB
	auth   *auth.Service
	keys   *secret.Keyring
	now    func() time.Time
	client *http.Client
	egress *egress.Policy
}
type Input struct {
	Name    string   `json:"name"`
	URL     string   `json:"url"`
	Events  []string `json:"events"`
	Secret  string   `json:"secret"`
	Enabled bool     `json:"enabled"`
}
type Webhook struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	Events    []string  `json:"events"`
	SecretSet bool      `json:"secretSet"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"createdAt"`
}
type Delivery struct {
	ID            int64     `json:"id"`
	Event         string    `json:"event"`
	Status        string    `json:"status"`
	StatusCode    int64     `json:"statusCode"`
	Attempts      int64     `json:"attempts"`
	LastError     string    `json:"lastError"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
	NextAttemptAt time.Time `json:"nextAttemptAt"`
}

func New(db *gorm.DB, a *auth.Service, k *secret.Keyring, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	var policy *egress.Policy
	return &Service{
		db:     db,
		auth:   a,
		keys:   k,
		now:    now,
		client: &http.Client{Timeout: 10 * time.Second, Transport: policy.Transport(true), CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		egress: policy,
	}
}

// SetEgress enforces the deployment outbound allowlist and proxy policy for
// webhook registrations and deliveries, never inheriting ambient proxy env vars.
func (s *Service) SetEgress(policy *egress.Policy) {
	s.egress = policy
	s.client.Transport = policy.Transport(true)
}
func public(row model.Webhook) Webhook {
	events := []string{}
	_ = json.Unmarshal([]byte(row.Events), &events)
	return Webhook{row.ID, row.Name, row.URL, events, len(row.SecretCipher) > 0, row.Enabled, row.CreatedAt}
}
func (s *Service) List(ctx context.Context) ([]Webhook, error) {
	out := []Webhook{}
	e := s.auth.WithActor(ctx, rbac.SettingsManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		var rows []model.Webhook
		if e := tx.Order("id").Find(&rows).Error; e != nil {
			return e
		}
		for _, r := range rows {
			out = append(out, public(r))
		}
		return nil
	})
	return out, e
}
func (s *Service) Save(ctx context.Context, id int64, in Input) (Webhook, error) {
	u, e := url.Parse(in.URL)
	if e != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.Fragment != "" {
		return Webhook{}, auth.Invalid("Webhook URL must be HTTP or HTTPS without credentials or fragment")
	}
	if err := s.egress.Check(u); err != nil {
		return Webhook{}, metastore.Error(400, "SF_EGRESS_DENIED", "Webhook URL is outside the global egress allowlist")
	}
	if strings.TrimSpace(in.Name) == "" || len(in.Name) > 128 || len(in.Secret) > 4096 || (id == 0 && in.Secret == "") {
		return Webhook{}, auth.Invalid("Webhook name and signing secret are required")
	}
	for _, event := range in.Events {
		if !slices.Contains(Events(), event) {
			return Webhook{}, auth.Invalid("Unknown webhook event")
		}
	}
	var row model.Webhook
	e = s.auth.WithActor(ctx, rbac.SettingsManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		var err error
		row, err = s.webhookRow(tx, id)
		if err != nil {
			return err
		}
		row.Name = in.Name
		row.URL = in.URL
		row.Events = metastore.JSON(in.Events)
		row.Enabled = in.Enabled
		if err := s.sealWebhook(&row, in.Secret); err != nil {
			return err
		}
		if e := tx.Save(&row).Error; e != nil {
			return e
		}
		if !row.Enabled {
			if e := tx.Model(&model.WebhookDelivery{}).
				Where("webhook_id = ? AND status = ?", row.ID, "pending").
				Updates(map[string]any{"status": "canceled", "last_error": "SF_WEBHOOK_DISABLED", "updated_at": s.now().UTC()}).Error; e != nil {
				return e
			}
		}
		return metastore.Audit(ctx, tx, p, "webhook.saved", "webhook", row.ID, "success", nil)
	})
	return public(row), e
}
func (s *Service) Delete(ctx context.Context, id int64) error {
	return s.auth.WithActor(ctx, rbac.SettingsManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		q := tx.Delete(&model.Webhook{}, id)
		if q.Error != nil {
			return q.Error
		}
		if q.RowsAffected == 0 {
			return auth.NotFound()
		}
		return metastore.Audit(ctx, tx, p, "webhook.deleted", "webhook", id, "success", nil)
	})
}
func (s *Service) Test(ctx context.Context, id int64) error {
	return s.auth.WithActor(ctx, rbac.SettingsManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		var row model.Webhook
		if e := tx.First(&row, id).Error; e != nil {
			return metastore.Lookup(e)
		}
		if !row.Enabled {
			return auth.Conflict("Enable the webhook before sending a test")
		}
		now := s.now().UTC()
		delivery := model.WebhookDelivery{WebhookID: id, Event: "test", Payload: `{"test":true}`, Status: "pending", NextAttemptAt: now, CreatedAt: now, UpdatedAt: now}
		if e := tx.Create(&delivery).Error; e != nil {
			return e
		}
		return metastore.Audit(ctx, tx, p, "webhook.test", "webhook", id, "success", nil)
	})
}
func (s *Service) Deliveries(ctx context.Context, id int64) ([]Delivery, error) {
	out := []Delivery{}
	e := s.auth.WithActor(ctx, rbac.SettingsManage, false, func(tx *gorm.DB, p *rbac.Principal) error {
		var hook model.Webhook
		if e := tx.First(&hook, id).Error; e != nil {
			return metastore.Lookup(e)
		}
		var rows []model.WebhookDelivery
		if e := tx.Where("webhook_id = ?", id).Order("id DESC").Limit(200).Find(&rows).Error; e != nil {
			return e
		}
		for _, r := range rows {
			out = append(out, Delivery{r.ID, r.Event, r.Status, r.StatusCode, r.Attempts, r.LastError, r.CreatedAt, r.UpdatedAt, r.NextAttemptAt})
		}
		return nil
	})
	return out, e
}
func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if err := s.RunOnce(ctx); err != nil && ctx.Err() == nil {
			logx.Error("Webhook delivery scan failed (SF_WEBHOOK_SCHEDULER); retrying next interval")
		}
		select {
		case <-ctx.Done():
			s.client.CloseIdleConnections()
			return
		case <-ticker.C:
		}
	}
}
func (s *Service) RunOnce(ctx context.Context) error {
	return lease.With(ctx, s.db, "scheduler:webhook", 30*time.Second, func(ctx context.Context) error {
		if err := s.db.WithContext(ctx).Model(&model.WebhookDelivery{}).
			Where("status = ? AND attempts >= 5 AND next_attempt_at <= ?", "delivering", s.now().UTC()).
			Updates(map[string]any{"status": "failed", "last_error": "SF_WEBHOOK_INTERRUPTED", "updated_at": s.now().UTC()}).Error; err != nil {
			return err
		}
		return s.deliverDue(ctx)
	})
}
func (s *Service) deliver(ctx context.Context, row model.WebhookDelivery) error {
	var hook model.Webhook
	if e := s.db.WithContext(ctx).First(&hook, row.WebhookID).Error; e != nil {
		return e
	}
	if !hook.Enabled {
		return nil
	}
	row.Attempts++
	row.Status = "delivering"
	row.UpdatedAt = s.now().UTC()
	row.NextAttemptAt = row.UpdatedAt.Add(10 * time.Second)
	res := s.db.WithContext(ctx).Model(&model.WebhookDelivery{}).Where("id = ?", row.ID).Updates(map[string]any{
		"attempts":        row.Attempts,
		"status":          row.Status,
		"updated_at":      row.UpdatedAt,
		"next_attempt_at": row.NextAttemptAt,
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return nil
	}
	code, errCode := s.send(ctx, hook, row)
	row.StatusCode = int64(code)
	row.LastError = errCode
	row.UpdatedAt = s.now().UTC()
	row.Status = "delivered"
	if errCode != "" {
		row.Status = "pending"
		row.NextAttemptAt = s.now().UTC().Add(time.Second * time.Duration(1<<uint(row.Attempts-1)))
		if row.Attempts >= 5 {
			row.Status = "failed"
		}
	}
	return s.db.WithContext(context.WithoutCancel(ctx)).Model(&model.WebhookDelivery{}).Where("id = ?", row.ID).Updates(map[string]any{
		"status_code":     row.StatusCode,
		"last_error":      row.LastError,
		"updated_at":      row.UpdatedAt,
		"status":          row.Status,
		"next_attempt_at": row.NextAttemptAt,
	}).Error
}
func (s *Service) send(ctx context.Context, hook model.Webhook, row model.WebhookDelivery) (int, string) {
	u, e := url.Parse(hook.URL)
	if e != nil || s.egress.Check(u) != nil {
		return 0, "SF_EGRESS_DENIED"
	}
	key, e := s.keys.Open(hook.SecretCipher, "webhook:"+strconv.FormatInt(hook.ID, 10))
	if e != nil {
		return 0, "SF_WEBHOOK_SECRET"
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, hook.URL, strings.NewReader(row.Payload))
	if e != nil {
		return 0, "SF_WEBHOOK_REQUEST"
	}
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(row.Payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-SF-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	req.Header.Set("X-SF-Event", row.Event)
	req.Header.Set("X-SF-Delivery", strconv.FormatInt(row.ID, 10))
	response, e := s.client.Do(req)
	if e != nil {
		return 0, "SF_WEBHOOK_TRANSPORT"
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return response.StatusCode, "SF_WEBHOOK_STATUS"
	}
	return response.StatusCode, ""
}

func (s *Service) webhookRow(tx *gorm.DB, id int64) (model.Webhook, error) {
	var row model.Webhook
	if id > 0 {
		err := tx.First(&row, id).Error
		return row, metastore.Lookup(err)
	}
	row.CreatedAt = s.now().UTC()
	row.SecretCipher = []byte{}
	row.SecretKeyID = s.keys.ID()
	err := tx.Create(&row).Error
	return row, err
}
func (s *Service) sealWebhook(row *model.Webhook, value string) error {
	if value == "" {
		return nil
	}
	cipher, err := s.keys.Seal([]byte(value), "webhook:"+strconv.FormatInt(row.ID, 10))
	if err != nil {
		return err
	}
	row.SecretCipher, row.SecretKeyID = cipher, s.keys.ID()
	return nil
}

func (s *Service) deliverDue(ctx context.Context) error {
	var rows []model.WebhookDelivery
	if e := s.db.WithContext(ctx).
		Table("sf_webhook_delivery").
		Select("sf_webhook_delivery.*").
		Joins("JOIN sf_webhook ON sf_webhook.id = sf_webhook_delivery.webhook_id").
		Where("sf_webhook.enabled = ? AND sf_webhook_delivery.status IN ? AND sf_webhook_delivery.attempts < 5 AND sf_webhook_delivery.next_attempt_at <= ?", true, []string{"pending", "delivering"}, s.now().UTC()).
		Order("sf_webhook_delivery.id").
		Limit(100).
		Find(&rows).Error; e != nil {
		return e
	}
	for _, row := range rows {
		if e := s.deliver(ctx, row); e != nil {
			if errors.Is(e, gorm.ErrRecordNotFound) {
				continue
			}
			return e
		}
	}
	return nil
}
