package dataquery

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
	"gorm.io/gorm"
)

type Service struct {
	db       *gorm.DB
	auth     *auth.Service
	devices  *device.Service
	executor *executor.Executor
	options  Options
	cache    *cache
	slots    chan struct{}
}

func New(db *gorm.DB, a *auth.Service, d *device.Service, e *executor.Executor, o Options) *Service {
	o = o.defaults()
	return &Service{db: db, auth: a, devices: d, executor: e, options: o, cache: newCache(o), slots: make(chan struct{}, o.Concurrency)}
}
func (s *Service) Kinds(ctx context.Context) ([]datakind.Kind, error) {
	if _, err := metastore.Require(ctx, rbac.DataSearch); err != nil {
		return nil, err
	}
	kinds, err := datakind.Load()
	if err != nil {
		return nil, err
	}
	packages, err := query.Packages(s.db.WithContext(ctx))
	if err != nil {
		return nil, err
	}
	entries := map[string]datakind.Kind{}
	for _, k := range kinds {
		entries[k.Key] = k
	}
	for _, record := range packages {
		p, err := registry.Decode(record)
		if err != nil {
			return nil, err
		}
		for _, ext := range p.DataExtensions {
			mergeKind(entries, ext)
		}
	}
	out := []datakind.Kind{}
	for _, k := range entries {
		out = append(out, k)
	}
	slices.SortFunc(out, func(a, b datakind.Kind) int { return compareText(a.Key, b.Key) })
	return out, nil
}
func mergeKind(entries map[string]datakind.Kind, ext datakind.Kind) {
	k, exists := entries[ext.Key]
	if !exists {
		k = ext
		k.Fields = datakind.CommonFields()
	}
	fields := k.FieldMap()
	for _, f := range ext.Fields {
		if _, ok := fields[f.Key]; !ok {
			f.Operators = datakind.Operators(f.Type)
			k.Fields = append(k.Fields, f)
		}
	}
	entries[k.Key] = k
}
func (s *Service) prepare(ctx context.Context, r *Request) (datakind.Kind, filter.TimeRange, *filter.Matcher, error) {
	if r.Mode == "collected" {
		return datakind.Kind{}, filter.TimeRange{}, nil, metastore.Error(400, "SF_MODE_UNAVAILABLE", "Collected mode is not available")
	}
	if r.Mode != "" && r.Mode != "api" {
		return datakind.Kind{}, filter.TimeRange{}, nil, auth.Invalid("Unknown query mode")
	}
	r.Mode = "api"
	kinds, err := s.Kinds(ctx)
	if err != nil {
		return datakind.Kind{}, filter.TimeRange{}, nil, err
	}
	for _, k := range kinds {
		if k.Key == r.Kind && !k.Reserved {
			return s.validateRequest(r, k)
		}
	}
	return datakind.Kind{}, filter.TimeRange{}, nil, auth.Invalid("Unknown or reserved data kind")
}
func (s *Service) validateRequest(r *Request, k datakind.Kind) (datakind.Kind, filter.TimeRange, *filter.Matcher, error) {
	for _, sub := range r.DataTypes {
		if !k.HasSubtype(sub) {
			return k, filter.TimeRange{}, nil, auth.Invalid("Unknown data subtype")
		}
	}
	if r.Q != "" {
		if !r.Filter.Empty() {
			return k, filter.TimeRange{}, nil, auth.Invalid("Provide q or filter, not both")
		}
		n, err := filter.Parse(r.Q, k.FieldMap())
		if err != nil {
			return k, filter.TimeRange{}, nil, invalidFilter(err)
		}
		r.Filter = n
		r.Q = ""
	}
	matcher, err := filter.Compile(r.Filter, k.FieldMap())
	if err != nil {
		return k, filter.TimeRange{}, nil, invalidFilter(err)
	}
	if r.Limit == 0 {
		r.Limit = min(100, s.options.MaxRowsPerSearch)
	}
	if r.Limit < 1 || r.Limit > s.options.MaxRowsPerSearch {
		return k, filter.TimeRange{}, nil, auth.Invalid("Invalid result limit")
	}
	if err := sortRows(nil, r.Sort, k.FieldMap()); err != nil {
		return k, filter.TimeRange{}, nil, err
	}
	requestedTime := r.Time
	if k.TimeSemantics == "state" {
		requestedTime = filter.TimeSpec{Earliest: "-1h", Latest: "now"}
	}
	tr, err := filter.ResolveTime(requestedTime, s.options.Now(), s.options.MaxTimeSpan)
	if err != nil {
		return k, tr, nil, auth.Invalid(err.Error())
	}
	return k, tr, matcher, nil
}
func invalidFilter(err error) error { return metastore.Error(400, "SF_FILTER_INVALID", err.Error()) }
func (s *Service) Search(ctx context.Context, r Request) (Response, error) {
	started := time.Now()
	// Every inventory record in a search shares one collection snapshot time.
	ctx = expr.WithNow(ctx, s.options.Now())
	p, err := metastore.Require(ctx, rbac.DataSearch)
	if err != nil {
		return Response{}, err
	}
	kind, tr, matcher, err := s.prepare(ctx, &r)
	if err != nil {
		return Response{}, err
	}
	var selected []model.Device
	err = s.auth.WithActor(ctx, rbac.DataSearch, false, func(tx *gorm.DB, actor *rbac.Principal) error {
		var e error
		selected, e = query.Select(tx, actor.Scope, r.Selector)
		return e
	})
	if err != nil {
		return Response{}, err
	}
	fetchCtx, cancel := context.WithTimeout(ctx, s.options.Timeout)
	defer cancel()
	results := make([]deviceResult, len(selected))
	budget := &rowBudget{left: s.options.MaxRowsPerSearch}
	var wg sync.WaitGroup
	for i, row := range selected {
		wg.Add(1)
		go func(i int, row model.Device) {
			defer wg.Done()
			results[i] = s.fetchDevice(fetchCtx, row, r, tr, matcher, budget)
		}(i, row)
	}
	wg.Wait()
	out := Response{Status: "complete", Sources: []Source{}, Rows: []map[string]any{}, Time: tr}
	for _, result := range results {
		out.Rows = append(out.Rows, result.rows...)
		for _, source := range result.sources {
			out.Sources = append(out.Sources, source)
			out.Basis.Fetched += source.Fetched
			out.Basis.Truncated = out.Basis.Truncated || source.Truncated
			out.Partial = out.Partial || sourceFailed(source) || source.MappingErrors > 0
		}
	}
	out.Basis.Matched = len(out.Rows)
	out.Partial = out.Partial || out.Basis.Truncated
	if out.Partial {
		out.Status = "partial"
	}
	if err = sortRows(out.Rows, r.Sort, kind.FieldMap()); err != nil {
		return Response{}, err
	}
	out.LatencyMs = time.Since(started).Milliseconds()
	if err = s.recordSearch(ctx, r, out, sourceDeviceCount(out.Sources)); err != nil {
		return Response{}, err
	}
	cached := &session{Owner: p.UserID, Authority: authority(p), Kind: kind, Time: tr, Rows: out.Rows, Basis: out.Basis, Sources: out.Sources, Request: r}
	out.ID, err = s.cache.put(cached)
	if err != nil {
		return Response{}, err
	}
	out.Rows = out.Rows[:min(r.Limit, len(out.Rows))]
	return out, nil
}

func sourceDeviceCount(sources []Source) int {
	ids := map[int64]struct{}{}
	for _, source := range sources {
		ids[source.DeviceID] = struct{}{}
	}
	return len(ids)
}

type deviceResult struct {
	rows    []map[string]any
	sources []Source
}
type rowBudget struct {
	sync.Mutex
	left, active int
	changed      chan struct{}
}

func (b *rowBudget) take(ctx context.Context, n int) int {
	if n <= 0 {
		return 0
	}
	for {
		b.Lock()
		if b.changed == nil {
			b.changed = make(chan struct{})
		}
		if b.left > 0 {
			n = min(n, b.left)
			b.left -= n
			b.active++
			b.Unlock()
			return n
		}
		if b.active == 0 {
			b.Unlock()
			return 0
		}
		changed := b.changed
		b.Unlock()
		select {
		case <-changed:
		case <-ctx.Done():
			return 0
		}
	}
}
func (b *rowBudget) release(n int) {
	b.Lock()
	defer b.Unlock()
	b.left += n
	b.active--
	if b.changed != nil {
		close(b.changed)
	}
	b.changed = make(chan struct{})
}
func (s *Service) fetchDevice(ctx context.Context, row model.Device, r Request, tr filter.TimeRange, matcher *filter.Matcher, budget *rowBudget) deviceResult {
	out := deviceResult{}
	_, p, err := registry.Active(s.db.WithContext(ctx), row.PackageName, row.PackageVersion)
	if err != nil {
		out.sources = append(out.sources, sourceError(row, "", err))
		return out
	}
	datasets := []pkgspec.Dataset{}
	for _, d := range p.Datasets {
		if d.Kind == r.Kind && intersects(d.DataTypes, r.DataTypes) {
			datasets = append(datasets, d)
		}
	}
	if len(datasets) == 0 {
		return out
	}
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	case <-ctx.Done():
		out.sources = append(out.sources, sourceError(row, "", ctx.Err()))
		return out
	}
	device, err := s.devices.Execution(ctx, row)
	if err != nil {
		out.sources = append(out.sources, sourceError(row, "", err))
		return out
	}
	remaining := s.options.MaxRowsPerDevice
	for _, d := range datasets {
		cap := remaining
		if d.Limits.MaxRows > 0 {
			cap = min(cap, d.Limits.MaxRows)
		}
		limit := budget.take(ctx, cap)
		source, rows := s.fetchDataset(ctx, row, device, d, r, tr, matcher, limit)
		if limit > 0 {
			budget.release(limit - source.Fetched)
		}
		remaining -= source.Fetched
		out.sources = append(out.sources, source)
		out.rows = append(out.rows, rows...)
	}
	return out
}
func intersects(have, want []string) bool {
	if len(want) == 0 {
		return true
	}
	for _, s := range want {
		if slices.Contains(have, s) {
			return true
		}
	}
	return false
}
func sourceError(row model.Device, dataset string, err error) Source {
	e := device.Error(err)
	status := "error"
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || e.Code == "SF_UPSTREAM_TIMEOUT" {
		status = "timeout"
		e.Code = "SF_UPSTREAM_TIMEOUT"
	}
	if e.Code == "SF_UPSTREAM_NOT_FOUND" {
		status = "unsupported"
	}
	return Source{DeviceID: row.ID, DeviceName: row.Name, Dataset: dataset, Status: status, ErrorCode: e.Code, Pushed: []filter.Node{}, Errors: []string{}}
}

func contextExpired(ctx context.Context) bool {
	if ctx.Err() != nil {
		return true
	}
	// Under scheduler pressure the deadline can pass before the timer signals
	// cancellation. Preserve the caller's deadline in that window too.
	deadline, ok := ctx.Deadline()
	return ok && !time.Now().Before(deadline)
}

func (s *Service) fetchDataset(ctx context.Context, row model.Device, device executor.Device, d pkgspec.Dataset, r Request, tr filter.TimeRange, matcher *filter.Matcher, limit int) (source Source, rows []map[string]any) {
	timeout := s.options.defaults().DeviceTimeout
	if d.Limits.Timeout != "" {
		timeout, _ = time.ParseDuration(d.Limits.Timeout)
	}
	ctx, cancel := context.WithTimeout(ctx, min(timeout, s.options.defaults().Timeout))
	defer cancel()
	started := time.Now()
	source = Source{DeviceID: row.ID, DeviceName: row.Name, Dataset: d.ID, Status: "ok", Pushed: []filter.Node{}, Local: r.Filter, Errors: []string{}}
	defer func() {
		source.LatencyMs = time.Since(started).Milliseconds()
		source.Matched = len(rows)
		if contextExpired(ctx) {
			source.Status, source.ErrorCode = "timeout", "SF_UPSTREAM_TIMEOUT"
		}
	}()
	rows = []map[string]any{}
	if contextExpired(ctx) {
		return
	}
	if missing := d.MissingConfig(device.Config); len(missing) > 0 {
		source.Status, source.ErrorCode, source.RequiredConfig = "unconfigured", "SF_DATA_UNCONFIGURED", missing
		return
	}
	if limit == 0 {
		source.Truncated = true
		return
	}
	plan, err := d.Plan(ctx, r.Filter, tr, s.options.DisablePushdown)
	if err != nil {
		source.Status = "error"
		source.ErrorCode = "SF_DATA_PUSHDOWN"
		return
	}
	source.Pushed, source.TimePushed = plan.Pushed, plan.TimePushed
	result, err := s.executor.Invoke(ctx, device, d.Operation, plan.Input, executor.WithLimit(limit))
	if err != nil {
		failure := sourceError(row, d.ID, err)
		source.Status, source.ErrorCode = failure.Status, failure.ErrorCode
		return
	}
	source.Fetched = len(result.Items)
	source.Truncated = result.Truncated
	kind, _ := device.PackageRef.DataKind(d.Kind)
	for _, raw := range result.Items {
		normalized, err := d.Normalize(ctx, raw)
		if contextExpired(ctx) {
			return
		}
		if err != nil {
			source.MappingErrors++
			if len(source.Errors) < 3 {
				source.Errors = append(source.Errors, err.Error())
			}
			continue
		}
		at, ok := datakind.Time(normalized[d.Time.Field])
		if kind.TimeSemantics != "state" && (!ok || at.Before(tr.From) || !at.Before(tr.To)) {
			continue
		}
		if len(r.DataTypes) > 0 && !slices.Contains(r.DataTypes, fmt.Sprint(normalized["data_type"])) {
			continue
		}
		normalized["kind"], normalized["source_device_id"], normalized["source_device"] = d.Kind, row.ID, row.Name
		normalized["source_vendor"], normalized["source_product"] = device.PackageRef.Metadata.Vendor, device.PackageRef.Metadata.Product
		normalized["raw"] = raw
		if matcher.Match(normalized) {
			rows = append(rows, normalized)
		}
	}
	source.Matched = len(rows)
	return
}

func sourceFailed(source Source) bool {
	return source.Status != "ok" && source.Status != "unconfigured" && source.Status != "unsupported"
}
func authority(p *rbac.Principal) string { b, _ := json.Marshal(p.Scope); return string(b) }
func (s *Service) get(ctx context.Context, id string) (*session, error) {
	p, err := metastore.Require(ctx, rbac.DataSearch)
	if err != nil {
		return nil, err
	}
	cached, err := s.cache.get(p.UserID, id)
	if err != nil {
		return nil, err
	}
	if cached.Authority != authority(p) {
		return nil, auth.NotFound()
	}
	return cached, nil
}
