package dataquery

import (
	"context"
	"slices"
	"sort"
	"strings"

	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
)

type SourceCatalogEntry struct {
	DeviceID            int64                    `json:"deviceId"`
	DeviceName          string                   `json:"deviceName"`
	PackageName         string                   `json:"packageName"`
	PackageVersion      string                   `json:"packageVersion"`
	Vendor              string                   `json:"vendor"`
	DeviceLabels        map[string]string        `json:"deviceLabels"`
	HealthStatus        string                   `json:"healthStatus"`
	DatasetID           string                   `json:"datasetId"`
	Kind                string                   `json:"kind"`
	DataTypes           []string                 `json:"dataTypes"`
	TimePushdown        bool                     `json:"timePushdown"`
	Pushdown            map[string][]string      `json:"pushdown"`
	RequiredFilters     *pkgspec.RequiredFilters `json:"requiredFilters,omitempty"`
	MaxRows             int                      `json:"maxRows"`
	MaxTimeSpan         string                   `json:"maxTimeSpan,omitempty"`
	RequireTimePushdown bool                     `json:"requireTimePushdown,omitempty"`
	FieldSource         string                   `json:"fieldSource,omitempty"`
}

type SourcesResult struct {
	Kind           string               `json:"kind,omitempty"`
	CommonPushdown map[string][]string  `json:"commonPushdown"`
	Sources        []SourceCatalogEntry `json:"sources"`
	Total          int                  `json:"total"`
}

// Sources lists enabled authorized device datasets and their pushdown capabilities
// so callers can build selective federated searches without probing each device.
func (s *Service) Sources(ctx context.Context, kind, dataType string) (SourcesResult, error) {
	rows, err := s.devices.Rows(ctx, rbac.DataSearch)
	if err != nil {
		return SourcesResult{}, err
	}
	wantKind := strings.TrimSpace(kind)
	wantType := strings.TrimSpace(dataType)
	sources := []SourceCatalogEntry{}
	for _, row := range rows {
		if !row.Enabled {
			continue
		}
		_, pkg, err := registry.Active(s.db.WithContext(ctx), row.PackageName, row.PackageVersion)
		if err != nil {
			continue
		}
		for _, ds := range pkg.DatasetSummaries() {
			if wantKind != "" && ds.Kind != wantKind {
				continue
			}
			if wantType != "" && !slices.Contains(ds.DataTypes, wantType) {
				continue
			}
			dataTypes := ds.DataTypes
			if dataTypes == nil {
				dataTypes = []string{}
			}
			pushdown := map[string][]string{}
			for field, ops := range ds.Pushdown {
				copied := append([]string{}, ops...)
				sort.Strings(copied)
				pushdown[field] = copied
			}
			sources = append(sources, SourceCatalogEntry{
				DeviceID:            row.ID,
				DeviceName:          row.Name,
				PackageName:         row.PackageName,
				PackageVersion:      row.PackageVersion,
				Vendor:              pkg.Metadata.Vendor,
				DeviceLabels:        device.RowLabels(row),
				HealthStatus:        row.HealthStatus,
				DatasetID:           ds.ID,
				Kind:                ds.Kind,
				DataTypes:           dataTypes,
				TimePushdown:        ds.TimePushdown,
				Pushdown:            pushdown,
				RequiredFilters:     ds.RequiredFilters,
				MaxRows:             ds.MaxRows,
				MaxTimeSpan:         ds.MaxTimeSpan,
				RequireTimePushdown: ds.RequireTimePushdown,
				FieldSource:         ds.FieldSource,
			})
		}
	}
	sort.Slice(sources, func(i, j int) bool {
		if sources[i].DeviceID != sources[j].DeviceID {
			return sources[i].DeviceID < sources[j].DeviceID
		}
		if sources[i].Kind != sources[j].Kind {
			return sources[i].Kind < sources[j].Kind
		}
		return sources[i].DatasetID < sources[j].DatasetID
	})
	common := map[string][]string{}
	if wantKind != "" && len(sources) > 0 {
		common = intersectPushdowns(sources)
	}
	return SourcesResult{
		Kind:           wantKind,
		CommonPushdown: common,
		Sources:        sources,
		Total:          len(sources),
	}, nil
}

func intersectPushdowns(sources []SourceCatalogEntry) map[string][]string {
	out := map[string][]string{}
	for field, ops := range sources[0].Pushdown {
		out[field] = append([]string{}, ops...)
	}
	for _, src := range sources[1:] {
		for field, current := range out {
			other, ok := src.Pushdown[field]
			if !ok {
				delete(out, field)
				continue
			}
			kept := []string{}
			for _, op := range current {
				if slices.Contains(other, op) {
					kept = append(kept, op)
				}
			}
			if len(kept) == 0 {
				delete(out, field)
			} else {
				out[field] = kept
			}
		}
	}
	return out
}
