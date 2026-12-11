// Package registry owns immutable, versioned SFP metadata and import gates.
package registry

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

type Service struct {
	db       *gorm.DB
	auth     *auth.Service
	runTests bool
}

func New(db *gorm.DB, a *auth.Service, runTests bool) *Service { return &Service{db, a, runTests} }

type Summary struct {
	ID              int64             `json:"id"`
	Name            string            `json:"name"`
	Version         string            `json:"version"`
	DisplayName     map[string]string `json:"displayName"`
	Vendor          string            `json:"vendor"`
	Product         string            `json:"product"`
	DeviceTypes     []string          `json:"deviceTypes"`
	License         string            `json:"license"`
	Redistributable bool              `json:"redistributable"`
	Source          pkgspec.Source    `json:"source"`
	Digest          string            `json:"digest"`
	Status          string            `json:"status"`
	ImportedAt      time.Time         `json:"importedAt"`
}
type Detail struct {
	Support           pkgspec.Support          `json:"support"`
	UnclassifiedCount int                      `json:"unclassifiedCount"`
	Datasets          []pkgspec.DatasetSummary `json:"datasets"`
	Summary
	Manifest         *pkgspec.Package    `json:"manifest"`
	Operations       []pkgspec.Operation `json:"operations"`
	Bindings         []pkgspec.Binding   `json:"bindings"`
	Credentials      pkgspec.Schema      `json:"credentials"`
	AuthType         string              `json:"authType"`
	Tests            pkgtest.Report      `json:"tests"`
	Readme           string              `json:"readme"`
	ConversionReport string              `json:"conversionReport"`
}
type ImportResult struct {
	UnclassifiedCount int            `json:"unclassifiedCount"`
	Package           Summary        `json:"package"`
	Existing          bool           `json:"existing"`
	Validation        pkgspec.Report `json:"validation"`
	Tests             pkgtest.Report `json:"tests"`
	TestsRun          bool           `json:"testsRun"`
}
type Filter struct {
	Page, PageSize                      int
	Keyword, Vendor, DeviceType, Status string
}

func (s *Service) Import(ctx context.Context, path string) (ImportResult, error) {
	if _, err := metastore.Require(ctx, rbac.PackageImport); err != nil {
		return ImportResult{}, err
	}
	return s.importPath(ctx, path, false)
}

// ImportFiles applies the regular authenticated import gate to embedded files.
func (s *Service) ImportFiles(ctx context.Context, files map[string][]byte) (ImportResult, error) {
	if _, err := metastore.Require(ctx, rbac.PackageImport); err != nil {
		return ImportResult{}, err
	}
	p, validation := pkgspec.FromFiles(files)
	return s.importPackage(ctx, p, validation, false)
}

// ImportSystem is reserved for the local CLI and demo initialization.
func (s *Service) ImportSystem(ctx context.Context, path string) (ImportResult, error) {
	return s.importPath(ctx, path, true)
}
func (s *Service) importPath(ctx context.Context, path string, system bool) (ImportResult, error) {
	p, validation := pkgspec.Load(path)
	return s.importPackage(ctx, p, validation, system)
}

// ImportSystemFiles imports the embedded demo through the same validation gate.
func (s *Service) ImportSystemFiles(ctx context.Context, files map[string][]byte) (ImportResult, error) {
	p, validation := pkgspec.FromFiles(files)
	return s.importPackage(ctx, p, validation, true)
}
func (s *Service) importPackage(ctx context.Context, p *pkgspec.Package, validation pkgspec.Report, system bool) (result ImportResult, failure error) {
	defer func() { failure = s.importFailure(ctx, p, system, failure) }()
	result = ImportResult{Validation: validation, Tests: pkgtest.Report{Cases: []pkgtest.CaseResult{}}}
	if len(validation.Errors) > 0 {
		for _, issue := range validation.Errors {
			if issue.Code == "SF_CAPABILITY_TARGET_REQUIRED" {
				return result, &auth.Error{Status: 400, Code: issue.Code, Message: "Mutation capability requires an annotated target", Details: map[string]any{"file": issue.File, "path": issue.Path}}
			}
		}
		return result, metastore.Error(400, "SF_PACKAGE_INVALID", "Package validation failed")
	}
	result.UnclassifiedCount = len(pkgspec.Classify(p).Unclassified)
	enabled, err := s.testsEnabled(ctx)
	if err != nil {
		return result, auth.SafeError(err)
	}
	result.TestsRun = enabled
	if enabled {
		result.Tests = pkgtest.Run(ctx, p, "")
		if !result.Tests.Success {
			return result, metastore.Error(400, "SF_PACKAGE_TEST_FAILED", "Package offline tests failed")
		}
	}
	err = s.mutate(ctx, rbac.PackageImport, system, func(tx *gorm.DB, actor *rbac.Principal) error {
		row, existing, err := store(tx, p, result.Tests, actor)
		if err != nil {
			return err
		}
		result.Package = summary(row)
		result.Existing = existing
		return metastore.Audit(ctx, tx, actor, "package.import", "package", row.ID, "success", map[string]any{"name": row.Name, "version": row.Version, "digest": row.Digest, "existing": existing})
	})
	return result, err
}
func (s *Service) importFailure(ctx context.Context, p *pkgspec.Package, system bool, failure error) error {
	if failure == nil {
		return nil
	}
	if err := s.auditRejectedImport(ctx, p, system, failure); err != nil {
		return err
	}
	return failure
}
func (s *Service) auditRejectedImport(ctx context.Context, p *pkgspec.Package, system bool, failure error) error {
	detail := map[string]any{"code": "SF_INTERNAL"}
	var safe *auth.Error
	if errors.As(failure, &safe) {
		detail["code"] = safe.Code
	}
	if p != nil {
		detail["name"] = p.Metadata.Name
		detail["version"] = p.Metadata.Version
		detail["digest"] = p.Digest
	}
	return s.mutate(ctx, rbac.PackageImport, system, func(tx *gorm.DB, actor *rbac.Principal) error {
		return metastore.Audit(ctx, tx, actor, "package.import", "package", 0, "failure", detail)
	})
}
func (s *Service) testsEnabled(ctx context.Context) (bool, error) {
	var row model.Setting
	err := s.db.WithContext(ctx).Where("key = ?", "packages.runTestsOnImport").First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return s.runTests, nil
	}
	if err != nil {
		return false, err
	}
	var enabled bool
	err = json.Unmarshal([]byte(row.Value), &enabled)
	return enabled, err
}
func (s *Service) mutate(ctx context.Context, permission string, system bool, fn func(*gorm.DB, *rbac.Principal) error) error {
	if system {
		return s.auth.Transaction(ctx, func(tx *gorm.DB) error { return fn(tx, nil) })
	}
	return s.auth.WithActor(ctx, permission, false, fn)
}
func (s *Service) List(ctx context.Context, f Filter) (metastore.Page[Summary], error) {
	if _, err := metastore.Require(ctx, rbac.PackageRead); err != nil {
		return metastore.Page[Summary]{}, err
	}
	var rows []model.PackageRecord
	if err := s.db.WithContext(ctx).Order("name ASC, version DESC").Find(&rows).Error; err != nil {
		return metastore.Page[Summary]{}, auth.SafeError(err)
	}
	items := []Summary{}
	for _, row := range rows {
		item := summary(row)
		if matches(item, f) {
			items = append(items, item)
		}
	}
	return metastore.Paginate(items, f.Page, f.PageSize)
}
func matches(s Summary, f Filter) bool {
	if f.Status != "" && s.Status != f.Status || f.Vendor != "" && s.Vendor != f.Vendor {
		return false
	}
	if f.Keyword != "" && !strings.Contains(strings.ToLower(s.Name+" "+metastore.JSON(s.DisplayName)), strings.ToLower(f.Keyword)) {
		return false
	}
	if f.DeviceType != "" {
		return slices.Contains(s.DeviceTypes, f.DeviceType)
	}
	return true
}
func summary(row model.PackageRecord) Summary {
	result := Summary{ID: row.ID, Name: row.Name, Version: row.Version, Vendor: row.Vendor, Product: row.Product, License: row.License, Redistributable: row.Redistributable, Digest: row.Digest, Status: row.Status, ImportedAt: row.ImportedAt}
	_ = json.Unmarshal([]byte(row.DisplayName), &result.DisplayName)
	_ = json.Unmarshal([]byte(row.DeviceTypes), &result.DeviceTypes)
	_ = json.Unmarshal([]byte(row.Source), &result.Source)
	return result
}
func (s *Service) Get(ctx context.Context, id int64) (Detail, error) {
	if _, err := metastore.Require(ctx, rbac.PackageRead); err != nil {
		return Detail{}, err
	}
	var row model.PackageRecord
	if err := s.db.WithContext(ctx).First(&row, id).Error; err != nil {
		return Detail{}, metastore.Lookup(err)
	}
	p, err := Decode(row)
	if err != nil {
		return Detail{}, err
	}
	detail := Detail{Support: p.SupportSummary(), UnclassifiedCount: len(pkgspec.Classify(p).Unclassified), Datasets: p.DatasetSummaries(), Summary: summary(row), Manifest: p, Operations: p.VisibleOperations(), Bindings: p.Bindings, Credentials: p.Connector.Credentials, AuthType: p.Connector.AuthLabel(), Readme: string(p.Files["README.md"]), ConversionReport: string(p.Files["CONVERSION_REPORT.md"])}
	_ = json.Unmarshal([]byte(row.TestReport), &detail.Tests)
	detail.Tests.CountProvenance()
	return detail, nil
}
func (s *Service) Active(ctx context.Context, name, version string) (model.PackageRecord, *pkgspec.Package, error) {
	return Active(s.db.WithContext(ctx), name, version)
}
func Active(db *gorm.DB, name, version string) (model.PackageRecord, *pkgspec.Package, error) {
	var row model.PackageRecord
	if err := db.Where("name = ? AND version = ?", name, version).First(&row).Error; err != nil {
		return row, nil, metastore.Lookup(err)
	}
	if row.Status != "active" {
		return row, nil, metastore.Error(409, "SF_PACKAGE_DISABLED", "Device package is disabled")
	}
	p, err := Decode(row)
	return row, p, err
}
