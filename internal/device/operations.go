package device

import (
	"context"
	"slices"
	"sort"
	"strings"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
)

type OperationsFilter struct {
	Class         string
	Tag           string
	Keyword       string
	Op            string
	IncludeSchema *bool
}

type ReadonlyOperation struct {
	ID          string            `json:"id"`
	Title       pkgspec.Localized `json:"title"`
	Tags        []string          `json:"tags"`
	Class       string            `json:"class"`
	Target      string            `json:"target,omitempty"`
	Idempotent  bool              `json:"idempotent"`
	Paginated   bool              `json:"paginated"`
	FieldSource string            `json:"fieldSource,omitempty"`
	Note        string            `json:"note,omitempty"`
	Input       pkgspec.Schema    `json:"input,omitempty"`
	Output      pkgspec.Schema    `json:"output,omitempty"`
}

type OperationsResult struct {
	DeviceID       int64               `json:"deviceId"`
	PackageName    string              `json:"packageName"`
	PackageVersion string              `json:"packageVersion"`
	Items          []ReadonlyOperation `json:"items"`
	Total          int                 `json:"total"`
}

// ReadonlyOperations returns non-hidden readonly operation contracts for one
// authorized device without exposing transport requests, templates, or secrets.
func (s *Service) ReadonlyOperations(ctx context.Context, id int64, filter OperationsFilter) (OperationsResult, error) {
	row, err := s.Row(ctx, id, rbac.QueryExecute)
	if err != nil {
		return OperationsResult{}, err
	}
	var record model.PackageRecord
	if err = s.db.WithContext(ctx).Where("name = ? AND version = ?", row.PackageName, row.PackageVersion).First(&record).Error; err != nil {
		return OperationsResult{}, metastore.Lookup(err)
	}
	pkg, err := registry.Decode(record)
	if err != nil {
		return OperationsResult{}, err
	}
	classes := map[string]pkgspec.InterfaceClassification{}
	for _, entry := range pkg.Interfaces {
		classes[entry.Operation] = entry
	}
	includeSchema := filter.IncludeSchema == nil || *filter.IncludeSchema
	keyword := strings.ToLower(strings.TrimSpace(filter.Keyword))
	wantClass := strings.ToLower(strings.TrimSpace(filter.Class))
	wantTag := strings.TrimSpace(filter.Tag)
	wantOp := strings.TrimSpace(filter.Op)

	items := []ReadonlyOperation{}
	for _, op := range pkg.VisibleOperations() {
		// Mirror Invoke's boundary: mutations are never exposed for direct invocation.
		if op.Kind != "readonly" {
			continue
		}
		if wantOp != "" && op.ID != wantOp {
			continue
		}
		info, classified := classes[op.ID]
		opClass := "raw"
		if classified && info.Class != "" {
			opClass = info.Class
		}
		if wantClass != "" && strings.ToLower(opClass) != wantClass {
			continue
		}
		if wantTag != "" && !slices.Contains(op.Tags, wantTag) {
			continue
		}
		if keyword != "" && !matchesOperationKeyword(op, keyword) {
			continue
		}
		tags := op.Tags
		if tags == nil {
			tags = []string{}
		}
		entry := ReadonlyOperation{
			ID:          op.ID,
			Title:       op.Title,
			Tags:        tags,
			Class:       opClass,
			Target:      info.Target,
			Idempotent:  op.Idempotent,
			Paginated:   op.Pagination != nil,
			FieldSource: info.FieldSource,
			Note:        info.Note,
		}
		if includeSchema {
			entry.Input = op.Input
			entry.Output = op.Output
		}
		items = append(items, entry)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	return OperationsResult{
		DeviceID:       row.ID,
		PackageName:    row.PackageName,
		PackageVersion: row.PackageVersion,
		Items:          items,
		Total:          len(items),
	}, nil
}

func matchesOperationKeyword(op pkgspec.Operation, keyword string) bool {
	if strings.Contains(strings.ToLower(op.ID), keyword) {
		return true
	}
	for _, title := range op.Title {
		if strings.Contains(strings.ToLower(title), keyword) {
			return true
		}
	}
	return false
}
