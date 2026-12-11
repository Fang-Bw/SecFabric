package dataquery

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
)

func compareText(a, b string) int { return strings.Compare(a, b) }
func defaultSortTimeField(fields map[string]datakind.Field) string {
	for _, candidate := range []string{"event_time", "last_time", "process_time", "update_time", "first_time"} {
		if f, ok := fields[candidate]; ok && f.Type == "TIME" {
			return candidate
		}
	}
	for k, f := range fields {
		if f.Type == "TIME" {
			return k
		}
	}
	return "event_time"
}

func rowTimestamp(row map[string]any) (time.Time, bool) {
	for _, candidate := range []string{"event_time", "last_time", "process_time", "update_time", "first_time"} {
		if t, ok := datakind.Time(row[candidate]); ok {
			return t, true
		}
	}
	return time.Time{}, false
}

func sortRows(rows []map[string]any, keys []Sort, fields map[string]datakind.Field) error {
	if len(keys) == 0 {
		keys = []Sort{{Field: defaultSortTimeField(fields), Desc: true}}
	}
	if len(keys) > 10 {
		return auth.Invalid("At most 10 sort fields are allowed")
	}
	for _, k := range keys {
		f, ok := fields[k.Field]
		if !ok || f.Type == "JSON" || f.Type == "ARRAY" {
			return auth.Invalid("Invalid sort field")
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		for _, k := range keys {
			a, b := rows[i][k.Field], rows[j][k.Field]
			if a == nil || b == nil {
				if a == nil && b == nil {
					continue
				}
				return a != nil
			}
			cmp := filter.Compare(fields[k.Field].Type, a, b)
			if cmp != 0 {
				return (cmp < 0) != k.Desc
			}
		}
		return false
	})
	return nil
}

type Events struct {
	Rows     []map[string]any `json:"rows"`
	Page     int              `json:"page"`
	PageSize int              `json:"pageSize"`
	Total    int              `json:"total"`
	Basis    Basis            `json:"basis"`
}

func (s *Service) Events(ctx context.Context, id string, page, size int, keys []Sort) (Events, error) {
	cached, err := s.get(ctx, id)
	if err != nil {
		return Events{}, err
	}
	if page == 0 {
		page = 1
	}
	if size == 0 {
		size = 100
	}
	if page < 1 || page > 1000000 || size < 1 || size > 1000 {
		return Events{}, auth.Invalid("Invalid pagination")
	}
	rows := append([]map[string]any{}, cached.Rows...)
	if len(keys) > 0 {
		if err = sortRows(rows, keys, cached.Kind.FieldMap()); err != nil {
			return Events{}, err
		}
	}
	start := min((page-1)*size, len(rows))
	return Events{rows[start:min(start+size, len(rows))], page, size, len(rows), cached.Basis}, nil
}

type Bucket struct {
	Time  string `json:"time"`
	Count int    `json:"count"`
}
type Timeline struct {
	Span    string   `json:"span"`
	Buckets []Bucket `json:"buckets"`
	Basis   Basis    `json:"basis"`
}

func (s *Service) Timeline(ctx context.Context, id, span string) (Timeline, error) {
	c, err := s.get(ctx, id)
	if err != nil {
		return Timeline{}, err
	}
	return timeline(c, span)
}
func timeline(s *session, span string) (Timeline, error) {
	duration, err := bucketSpan(span, s.Time.To.Sub(s.Time.From))
	if err != nil {
		return Timeline{}, err
	}
	first := s.Time.From.Truncate(duration)
	count := int((s.Time.To.Sub(first) + duration - 1) / duration)
	if count > 10000 {
		return Timeline{}, auth.Invalid("Too many timeline buckets")
	}
	out := Timeline{duration.String(), make([]Bucket, count), s.Basis}
	for i := range out.Buckets {
		out.Buckets[i].Time = first.Add(time.Duration(i) * duration).Format(time.RFC3339Nano)
	}
	for _, row := range s.Rows {
		at, ok := rowTimestamp(row)
		if !ok || at.Before(s.Time.From) || !at.Before(s.Time.To) {
			continue
		}
		i := int(at.Sub(first) / duration)
		out.Buckets[i].Count++
	}
	return out, nil
}
func bucketSpan(span string, total time.Duration) (time.Duration, error) {
	if span == "" || span == "auto" {
		for _, d := range []time.Duration{time.Second, 10 * time.Second, time.Minute, 5 * time.Minute, 15 * time.Minute, time.Hour, 6 * time.Hour, 24 * time.Hour, 7 * 24 * time.Hour} {
			if total/d <= 100 {
				return d, nil
			}
		}
		return 7 * 24 * time.Hour, nil
	}
	if span == "1d" {
		span = "24h"
	}
	d, err := time.ParseDuration(span)
	if err != nil || d < time.Second || d > 31*24*time.Hour {
		return 0, auth.Invalid("Invalid timeline span")
	}
	return d, nil
}

type CountValue struct {
	Value   any     `json:"value"`
	Count   int     `json:"count"`
	Percent float64 `json:"percent"`
}
type Distribution struct {
	Items []CountValue `json:"items"`
	Basis Basis        `json:"basis"`
}

func (s *Service) Top(ctx context.Context, id, field string, limit int) (Distribution, error) {
	c, err := s.get(ctx, id)
	if err != nil {
		return Distribution{}, err
	}
	return topValues(c, field, limit)
}
func topValues(s *session, field string, limit int) (Distribution, error) {
	f, ok := s.Kind.FieldMap()[field]
	if !ok || f.Type == "JSON" {
		return Distribution{}, auth.Invalid("Invalid distribution field")
	}
	counts := map[string]*CountValue{}
	for _, row := range s.Rows {
		value := row[field]
		if value == nil {
			continue
		}
		values := []any{value}
		if f.Type == "ARRAY" {
			values, _ = value.([]any)
		}
		seen := map[string]bool{}
		for _, v := range values {
			key := jsonKey(v)
			if !seen[key] {
				addCount(counts, key, v)
				seen[key] = true
			}
		}
	}
	return distribution(counts, s.Basis, limit)
}
func (s *Service) Groups(ctx context.Context, id string, by []string, limit int) (Distribution, error) {
	c, err := s.get(ctx, id)
	if err != nil {
		return Distribution{}, err
	}
	return groupValues(c, by, limit)
}
func groupValues(s *session, by []string, limit int) (Distribution, error) {
	if len(by) == 0 || len(by) > 3 {
		return Distribution{}, auth.Invalid("Group by one to three fields")
	}
	fields := s.Kind.FieldMap()
	seen := map[string]bool{}
	for _, key := range by {
		f, ok := fields[key]
		if !ok || f.Type == "JSON" || seen[key] {
			return Distribution{}, auth.Invalid("Invalid group field")
		}
		seen[key] = true
	}
	counts := map[string]*CountValue{}
	for _, row := range s.Rows {
		v := map[string]any{}
		for _, key := range by {
			v[key] = row[key]
		}
		addCount(counts, jsonKey(v), v)
	}
	return distribution(counts, s.Basis, limit)
}
func jsonKey(v any) string { b, _ := json.Marshal(v); return string(b) }
func addCount(counts map[string]*CountValue, key string, v any) {
	if counts[key] == nil {
		counts[key] = &CountValue{Value: v}
	}
	counts[key].Count++
}
func distribution(counts map[string]*CountValue, basis Basis, limit int) (Distribution, error) {
	if limit == 0 {
		limit = 10
	}
	if limit < 1 || limit > 1000 {
		return Distribution{}, auth.Invalid("Distribution limit must be 1–1000")
	}
	items := []CountValue{}
	for _, v := range counts {
		if basis.Matched > 0 {
			v.Percent = 100 * float64(v.Count) / float64(basis.Matched)
		}
		items = append(items, *v)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Count != items[j].Count {
			return items[i].Count > items[j].Count
		}
		return jsonKey(items[i].Value) < jsonKey(items[j].Value)
	})
	return Distribution{items[:min(limit, len(items))], basis}, nil
}
