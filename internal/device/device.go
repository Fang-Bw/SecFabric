// Package device manages scoped device metadata and write-only credentials.
package device

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/secret"
	"gorm.io/gorm"
)

type Service struct {
	db        *gorm.DB
	auth      *auth.Service
	registry  *registry.Service
	keys      *secret.Keyring
	executor  *executor.Executor
	envPolicy secret.EnvPolicy
}

func New(db *gorm.DB, a *auth.Service, reg *registry.Service, keys *secret.Keyring, exec *executor.Executor, policies ...secret.EnvPolicy) *Service {
	var policy secret.EnvPolicy
	if len(policies) > 0 {
		policy = policies[0]
	}
	return &Service{db: db, auth: a, registry: reg, keys: keys, executor: exec, envPolicy: policy}
}

type Device struct {
	Support        *pkgspec.Support  `json:"support,omitempty"`
	ID             int64             `json:"id"`
	Name           string            `json:"name"`
	PackageName    string            `json:"packageName"`
	PackageVersion string            `json:"packageVersion"`
	Labels         map[string]string `json:"labels"`
	Config         map[string]any    `json:"config"`
	Secrets        map[string]any    `json:"secrets"`
	Enabled        bool              `json:"enabled"`
	HealthStatus   string            `json:"healthStatus"`
	HealthMessage  string            `json:"healthMessage"`
	ProductVersion string            `json:"productVersion"`
	LastCheckedAt  *time.Time        `json:"lastCheckedAt"`
	CreatedAt      time.Time         `json:"createdAt"`
	UpdatedAt      time.Time         `json:"updatedAt"`
}
type WriteInput struct {
	Name           string            `json:"name"`
	PackageName    string            `json:"packageName"`
	PackageVersion string            `json:"packageVersion"`
	Labels         map[string]string `json:"labels"`
	Config         map[string]any    `json:"config"`
	Secrets        map[string]any    `json:"secrets"`
	Enabled        *bool             `json:"enabled"`
}
type Filter struct {
	Page, PageSize                     int
	Keyword, PackageName, HealthStatus string
	Labels                             map[string]string
}

func labels(row model.Device) map[string]string {
	out := map[string]string{}
	_ = json.Unmarshal([]byte(row.Labels), &out)
	return out
}
func (s *Service) public(row model.Device) (Device, error) {
	config := map[string]any{}
	if err := json.Unmarshal([]byte(row.Config), &config); err != nil {
		return Device{}, auth.SafeError(err)
	}
	values, err := s.open(row)
	if err != nil {
		return Device{}, err
	}
	return Device{ID: row.ID, Name: row.Name, PackageName: row.PackageName, PackageVersion: row.PackageVersion, Labels: labels(row), Config: config, Secrets: states(values), Enabled: row.Enabled, HealthStatus: row.HealthStatus, HealthMessage: row.HealthMessage, ProductVersion: row.ProductVersion, LastCheckedAt: row.LastCheckedAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}, nil
}
func states(values map[string]any) map[string]any {
	out := map[string]any{}
	for key, value := range values {
		if nested, ok := value.(map[string]any); ok {
			out[key] = states(nested)
		} else {
			out[key] = "set"
		}
	}
	return out
}
func (s *Service) open(row model.Device) (map[string]any, error) {
	plain, err := s.keys.Open(row.SecretCipher, "device:"+strconv.FormatInt(row.ID, 10))
	if err != nil {
		return nil, metastore.Error(500, "SF_SECRET_INVALID", "Device credential cannot be decrypted")
	}
	out := map[string]any{}
	if err = json.Unmarshal(plain, &out); err != nil {
		return nil, auth.SafeError(err)
	}
	return out, nil
}
func (s *Service) scoped(tx *gorm.DB, p *rbac.Principal, id int64) (model.Device, error) {
	var row model.Device
	if id <= 0 {
		return row, auth.NotFound()
	}
	if err := tx.First(&row, id).Error; err != nil {
		return row, metastore.Lookup(err)
	}
	if !p.Scope.Matches(labels(row)) {
		return model.Device{}, auth.NotFound()
	}
	return row, nil
}

// Rows returns only authorized metadata, for query selection within this process.
func (s *Service) Rows(ctx context.Context, permission string) ([]model.Device, error) {
	out := []model.Device{}
	err := s.auth.WithActor(ctx, permission, false, func(tx *gorm.DB, p *rbac.Principal) error {
		var rows []model.Device
		if err := tx.Order("id ASC").Find(&rows).Error; err != nil {
			return err
		}
		out = scopeRows(rows, p.Scope)
		return nil
	})
	return out, err
}
func (s *Service) Row(ctx context.Context, id int64, permission string) (model.Device, error) {
	var row model.Device
	err := s.auth.WithActor(ctx, permission, false, func(tx *gorm.DB, p *rbac.Principal) error { var err error; row, err = s.scoped(tx, p, id); return err })
	return row, err
}
func (s *Service) Get(ctx context.Context, id int64) (Device, error) {
	row, err := s.Row(ctx, id, rbac.DeviceRead)
	if err != nil {
		return Device{}, err
	}
	result, err := s.public(row)
	if err != nil {
		return result, err
	}
	var record model.PackageRecord
	if err = s.db.WithContext(ctx).Where("name = ? AND version = ?", row.PackageName, row.PackageVersion).First(&record).Error; err != nil {
		return result, metastore.Lookup(err)
	}
	pkg, err := registry.Decode(record)
	if err != nil {
		return result, err
	}
	support := pkg.SupportSummary()
	result.Support = &support
	return result, nil
}
func (s *Service) List(ctx context.Context, f Filter) (metastore.Page[Device], error) {
	rows, err := s.Rows(ctx, rbac.DeviceRead)
	if err != nil {
		return metastore.Page[Device]{}, err
	}
	matched := make([]model.Device, 0, len(rows))
	for _, row := range rows {
		if matches(row, f) {
			matched = append(matched, row)
		}
	}
	paged, err := metastore.Paginate(matched, f.Page, f.PageSize)
	if err != nil {
		return metastore.Page[Device]{}, err
	}
	items := make([]Device, 0, len(paged.Items))
	for _, row := range paged.Items {
		value, err := s.public(row)
		if err != nil {
			return metastore.Page[Device]{}, err
		}
		items = append(items, value)
	}
	return metastore.Page[Device]{Items: items, Total: paged.Total, Page: paged.Page, PageSize: paged.PageSize}, nil
}
func matches(row model.Device, f Filter) bool {
	return (f.Keyword == "" || strings.Contains(strings.ToLower(row.Name), strings.ToLower(f.Keyword))) && (f.PackageName == "" || row.PackageName == f.PackageName) && (f.HealthStatus == "" || row.HealthStatus == f.HealthStatus) && MatchesLabels(labels(row), f.Labels)
}

// RowLabels 解析设备行中 JSON 序列化存储的标签键值对。
func RowLabels(row model.Device) map[string]string {
	return labels(row)
}

func MatchesLabels(actual, wanted map[string]string) bool {
	for key, value := range wanted {
		if got, ok := actual[key]; !ok || got != value {
			return false
		}
	}
	return true
}

// MatchesExcludeLabels 判断设备标签是否命中任意排除标签（例如 sf.role=xdr-internal）。
func MatchesExcludeLabels(actual, excluded map[string]string) bool {
	for key, value := range excluded {
		if got, ok := actual[key]; ok && got == value {
			return true
		}
	}
	return false
}

// Execution resolves a previously authorized row; it never returns credentials
// through a REST DTO and checks package state again immediately before I/O.
func (s *Service) Execution(ctx context.Context, row model.Device) (executor.Device, error) {
	if !row.Enabled {
		return executor.Device{}, metastore.Error(409, "SF_DEVICE_DISABLED", "Device is disabled")
	}
	_, p, err := s.registry.Active(ctx, row.PackageName, row.PackageVersion)
	if err != nil {
		return executor.Device{}, err
	}
	values, err := s.open(row)
	if err != nil {
		return executor.Device{}, err
	}
	resolved, err := s.envPolicy.Resolve(values)
	if err != nil {
		return executor.Device{}, referenceError(err)
	}
	config := map[string]any{}
	if err = json.Unmarshal([]byte(row.Config), &config); err != nil {
		return executor.Device{}, auth.SafeError(err)
	}
	if err = s.validateEgress(ctx, p, config, resolved); err != nil {
		return executor.Device{}, err
	}
	return executor.Device{ID: strconv.FormatInt(row.ID, 10), PackageRef: p, Config: config, Secret: resolved}, nil
}

func scopeRows(rows []model.Device, scope rbac.Scope) []model.Device {
	out := []model.Device{}
	for _, row := range rows {
		if scope.Matches(labels(row)) {
			out = append(out, row)
		}
	}
	return out
}
