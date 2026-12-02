package catalog

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
	"golang.org/x/mod/semver"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Filter struct {
	Page, PageSize                                       int
	Group, Category, Vendor, Tier, Verification, Keyword string
	HasDatasets, ProductVersion                          string
}
type Service struct {
	db       *gorm.DB
	registry *registry.Service
}

func New(db *gorm.DB, registry *registry.Service) *Service { return &Service{db, registry} }

func (s *Service) List(ctx context.Context, f Filter) (metastore.Page[Entry], error) {
	if _, err := metastore.Require(ctx, rbac.PackageRead); err != nil {
		return metastore.Page[Entry]{}, err
	}
	if f.HasDatasets != "" && f.HasDatasets != "true" && f.HasDatasets != "false" {
		return metastore.Page[Entry]{}, auth.Invalid("hasDatasets must be true or false")
	}
	entries, err := s.entries(ctx)
	if err != nil {
		return metastore.Page[Entry]{}, err
	}
	items := []Entry{}
	for _, e := range entries {
		if matches(e, f) {
			e.Readme = ""
			items = append(items, e)
		}
	}
	return metastore.Paginate(items, f.Page, f.PageSize)
}
func matches(e Entry, f Filter) bool {
	if f.Group != "" && e.Group.ID != f.Group {
		return false
	}
	if f.ProductVersion != "" && !strings.EqualFold(strings.TrimPrefix(e.ProductVersions, "="), strings.TrimPrefix(f.ProductVersion, "=")) {
		return false
	}
	if f.Category != "" && e.Category != f.Category || f.Vendor != "" && e.Vendor.ID != f.Vendor || f.Tier != "" && e.Tier != f.Tier || f.Verification != "" && e.Verification != f.Verification {
		return false
	}
	if f.HasDatasets != "" && (f.HasDatasets == "true") != (e.DatasetCount > 0) {
		return false
	}
	haystack := e.ProductVersions + " " + e.Name + " " + metastore.JSON(e.DisplayName) + " " + metastore.JSON(e.Vendor) + " " + metastore.JSON(e.Product) + " " + strings.Join(e.Tags, " ") + " " + metastore.JSON(e.TagTitles)
	return f.Keyword == "" || strings.Contains(strings.ToLower(haystack), strings.ToLower(f.Keyword))
}
func (s *Service) entries(ctx context.Context) ([]Entry, error) {
	entries, err := Entries()
	if err != nil {
		return nil, auth.SafeError(err)
	}
	var installed []model.PackageRecord
	if err = s.db.WithContext(ctx).Select("id, name, version, status").Order("name, version").Find(&installed).Error; err != nil {
		return nil, auth.SafeError(err)
	}
	for i := range entries {
		decorate(&entries[i], installed)
	}
	return entries, nil
}
func decorate(e *Entry, installed []model.PackageRecord) {
	e.InstalledVersions = []InstalledVersion{}
	if !e.Installable {
		return
	}
	newest := ""
	for _, p := range installed {
		if p.Name != e.Name && !slices.Contains(e.aliases, p.Name) {
			continue
		}
		e.InstalledVersions = append(e.InstalledVersions, InstalledVersion{Name: p.Name, ID: p.ID, Version: p.Version, Status: p.Status})
		e.Installed = e.Installed || (p.Name == e.Name && p.Version == e.Version)
		if newest == "" || semver.Compare("v"+p.Version, "v"+newest) > 0 {
			newest = p.Version
		}
	}
	e.CanUpgrade = newest != "" && semver.Compare("v"+e.Version, "v"+newest) > 0
}
func (s *Service) Get(ctx context.Context, id string) (Entry, error) {
	if _, err := metastore.Require(ctx, rbac.PackageRead); err != nil {
		return Entry{}, err
	}
	rows, err := s.entries(ctx)
	if err != nil {
		return Entry{}, err
	}
	for _, e := range rows {
		if e.ID == id {
			return e, nil
		}
	}
	return Entry{}, metastore.Error(404, "SF_NOT_FOUND", "Catalog package not found")
}
func (s *Service) Install(ctx context.Context, id string) (registry.ImportResult, error) {
	if _, err := metastore.Require(ctx, rbac.PackageImport); err != nil {
		return registry.ImportResult{}, err
	}
	rows, err := embedded()
	if err != nil {
		return registry.ImportResult{}, auth.SafeError(err)
	}
	for _, r := range rows {
		if r.entry.ID == id {
			if !r.entry.Installable || r.spec == nil {
				return registry.ImportResult{}, metastore.Error(409, "SF_CATALOG_DEFERRED", "Registered service has no installable package")
			}
			return s.registry.ImportFiles(ctx, r.spec.Files)
		}
	}
	return registry.ImportResult{}, metastore.Error(404, "SF_NOT_FOUND", "Catalog package not found")
}

// Bootstrap installs builtin packages on the first enabled startup.
func (s *Service) Bootstrap(ctx context.Context, enabled bool) error {
	if !enabled {
		return nil
	}
	const markerKey = "catalog.builtinInitialized"
	var marker model.Setting
	err := s.db.WithContext(ctx).Where("key = ?", markerKey).First(&marker).Error
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	rows, err := embedded()
	if err != nil {
		return err
	}
	for _, row := range rows {
		if !row.entry.Installable || row.entry.Tier != "builtin" {
			continue
		}
		if _, err = s.registry.ImportSystemFiles(ctx, row.spec.Files); err != nil {
			return err
		}
	}
	// Import's immutable transaction makes a retry after partial initialization safe.
	return s.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&model.Setting{Key: markerKey, Value: "true", UpdatedAt: time.Now().UTC()}).Error
}
