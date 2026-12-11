// Package dataquery performs governed, bounded federated data searches.
package dataquery

import (
	"context"
	"time"

	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/query"
)

type Options struct {
	Concurrency, MaxRowsPerDevice, MaxRowsPerSearch, MaxSessionsPerUser, MaxSessionRows, MaxSessionBytes, MaxExportRows int
	SessionTTL, Timeout, DeviceTimeout, MaxTimeSpan                                                                     time.Duration
	Now                                                                                                                 func() time.Time
	KindsProvider                                                                                                       func(context.Context) ([]datakind.Kind, error)
	DisablePushdown                                                                                                     bool
}

func (o Options) defaults() Options {
	if o.Concurrency <= 0 {
		o.Concurrency = 16
	}
	if o.MaxRowsPerDevice <= 0 {
		o.MaxRowsPerDevice = 5000
	}
	if o.MaxRowsPerSearch <= 0 {
		o.MaxRowsPerSearch = 50000
	}
	if o.MaxSessionsPerUser <= 0 {
		o.MaxSessionsPerUser = 10
	}
	if o.MaxSessionRows <= 0 {
		o.MaxSessionRows = 250000
	}
	if o.MaxSessionBytes <= 0 {
		o.MaxSessionBytes = 256 << 20
	}
	if o.MaxExportRows <= 0 {
		o.MaxExportRows = 50000
	}
	if o.SessionTTL <= 0 {
		o.SessionTTL = 10 * time.Minute
	}
	if o.Timeout <= 0 {
		o.Timeout = 30 * time.Second
	}
	if o.DeviceTimeout <= 0 {
		o.DeviceTimeout = 10 * time.Second
	}
	if o.MaxTimeSpan <= 0 {
		o.MaxTimeSpan = 30 * 24 * time.Hour
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	return o
}

type QueryFieldFilter struct {
	FieldKey  string   `json:"field_key"`
	OptionKey string   `json:"option_key"`
	Content   []string `json:"content,omitempty"`
}
type QueryBuildParam struct {
	BuildType string             `json:"build_type,omitempty"`
	Filters   []QueryFieldFilter `json:"filters"`
}
type Request struct {
	Mode              string            `json:"mode"`
	Kind              string            `json:"kind"`
	Categories        []string          `json:"categories,omitempty"`
	DataTypes         []string          `json:"dataTypes"`
	DataTypesAlias    []string          `json:"data_types,omitempty"`
	Selector          query.Selector    `json:"selector"`
	Time              filter.TimeSpec   `json:"time"`
	Filter            filter.Node       `json:"filter"`
	QueryBuildParams  []QueryBuildParam `json:"query_build_params,omitempty"`
	Q                 string            `json:"q,omitempty"`
	Sort              []Sort            `json:"sort"`
	Limit             int               `json:"limit"`
	ResultFields      []string          `json:"result_fields,omitempty"`
	IncludeRaw        *bool             `json:"include_raw,omitempty"`
	noMatchedSubtypes bool
}
type Sort struct {
	Field string `json:"field"`
	Desc  bool   `json:"desc"`
}
type Basis struct {
	Fetched   int  `json:"fetched"`
	Matched   int  `json:"matched"`
	Truncated bool `json:"truncated"`
}
type Source struct {
	DeviceID        int64                    `json:"deviceId"`
	DeviceName      string                   `json:"deviceName"`
	Dataset         string                   `json:"dataset"`
	Status          string                   `json:"status"`
	Pushed          []filter.Node            `json:"pushed"`
	Local           filter.Node              `json:"local"`
	TimePushed      bool                     `json:"timePushed"`
	Fetched         int                      `json:"fetched"`
	Matched         int                      `json:"matched"`
	Truncated       bool                     `json:"truncated"`
	LatencyMs       int64                    `json:"latencyMs"`
	ErrorCode       string                   `json:"errorCode,omitempty"`
	RequiredConfig  []string                 `json:"requiredConfig,omitempty"`
	RequiredFilters *pkgspec.RequiredFilters `json:"requiredFilters,omitempty"`
	MappingErrors   int                      `json:"mappingErrors"`
	Errors          []string                 `json:"errors"`
}
type Response struct {
	ID             string           `json:"id"`
	Status         string           `json:"status"`
	Partial        bool             `json:"partial"`
	MatchedDevices int              `json:"matchedDevices"`
	Sources        []Source         `json:"sources"`
	Rows           []map[string]any `json:"rows"`
	Basis          Basis            `json:"basis"`
	LatencyMs      int64            `json:"latencyMs"`
	Time           filter.TimeRange `json:"time"`
}
type session struct {
	Owner     int64
	Authority string
	Kind      datakind.Kind
	Time      filter.TimeRange
	Rows      []map[string]any
	Basis     Basis
	Sources   []Source
	Request   Request
	Created   time.Time
	used      uint64
	bytes     int
}
