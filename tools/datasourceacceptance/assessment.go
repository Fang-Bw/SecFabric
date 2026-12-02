package main

import (
	"fmt"
	"slices"

	"github.com/JimWen/secfabric/internal/dataquery"
	"github.com/JimWen/secfabric/internal/mockaudit"
)

type Check struct {
	OwnershipVerified bool                 `json:"ownershipVerified,omitempty"`
	Kind              string               `json:"kind"`
	ID                string               `json:"id"`
	Status            string               `json:"status"`
	Reason            string               `json:"reason,omitempty"`
	SourceStatus      string               `json:"sourceStatus,omitempty"`
	ErrorCode         string               `json:"errorCode,omitempty"`
	Rows              int                  `json:"rows"`
	Fetched           int                  `json:"fetched"`
	MappingErrors     int                  `json:"mappingErrors"`
	Truncated         bool                 `json:"truncated"`
	Sample            string               `json:"sample,omitempty"`
	Exemption         *mockaudit.Exemption `json:"exemption,omitempty"`
}

func assessDatasetResponse(response dataquery.Response, request dataquery.Request, id string) Check {
	c := assessDataset(response.Sources, request.Selector.DeviceIDs[0], id)
	if reason := validateResponse(response, request); reason != "" {
		c.Status, c.Reason = "gap", reason
	}
	return c
}

// Match aggregate counts to the serialized rows, respecting the REST page limit.
// Per-source failures are assessed separately so exact exemptions still apply.
func validateResponse(response dataquery.Response, request dataquery.Request) string {
	fetched, matched := 0, 0
	for _, source := range response.Sources {
		if !slices.Contains(request.Selector.DeviceIDs, source.DeviceID) {
			return "unexpected_device"
		}
		fetched += source.Fetched
		matched += source.Matched
	}
	if response.Basis.Fetched != fetched || response.Basis.Matched != matched {
		return "inconsistent_basis"
	}
	if len(response.Rows) != min(request.Limit, matched) {
		return "inconsistent_rows"
	}
	devices := map[string]bool{}
	for _, id := range request.Selector.DeviceIDs {
		devices[fmt.Sprint(id)] = true
	}
	for _, row := range response.Rows {
		if !devices[fmt.Sprint(row["source_device_id"])] {
			return "unexpected_row_device"
		}
		if row["kind"] != request.Kind {
			return "unexpected_row_kind"
		}
		if len(request.DataTypes) > 0 && !slices.Contains(request.DataTypes, fmt.Sprint(row["data_type"])) {
			return "unexpected_row_subtype"
		}
	}
	return ""
}

func assessDataset(sources []dataquery.Source, deviceID int64, id string) Check {
	c := Check{Kind: "dataset", ID: id, Status: "gap", Reason: "missing_source"}
	found := false
	for _, s := range sources {
		if s.DeviceID != deviceID || s.Dataset != id {
			continue
		}
		if found {
			c.Status, c.Reason = "gap", "duplicate_source"
			return c
		}
		found = true
		c.SourceStatus, c.ErrorCode = s.Status, s.ErrorCode
		c.Rows, c.Fetched, c.MappingErrors, c.Truncated = s.Matched, s.Fetched, s.MappingErrors, s.Truncated
		c.Status, c.Reason = "ok", ""
		switch {
		case s.ErrorCode == "SF_UPSTREAM_NOT_FOUND":
			c.Status, c.Reason = "gap", "not_found"
		case s.Status != "ok":
			c.Status, c.Reason = "gap", "query_failed"
		case s.MappingErrors > 0:
			c.Status, c.Reason = "gap", "mapping_error"
		case s.Matched == 0:
			c.Status, c.Reason = "gap", "empty_data"
		}
	}
	return c
}
func exempt(pkg string, c Check, entries []mockaudit.Exemption) Check {
	for _, e := range entries {
		if e.Package == pkg && e.Kind == c.Kind && e.ID == c.ID && e.Status == c.Status && e.Reason == c.Reason {
			c.Status, c.Exemption = "not_applicable", &e
		}
	}
	return c
}

func validateExemptions(report Report, entries []mockaudit.Exemption) error {
	packages := map[string]PackageResult{}
	for _, p := range report.Packages {
		packages[p.ID] = p
	}
	for _, e := range entries {
		p, inScope := packages[e.Package]
		if !inScope || e.Kind == "mutation" {
			continue
		}
		matched := slices.ContainsFunc(p.Checks, func(c Check) bool {
			return c.Kind == e.Kind && c.ID == e.ID && c.Status == "not_applicable" && c.Exemption != nil && c.Exemption.Status == e.Status && c.Reason == e.Reason
		})
		if !matched {
			return fmt.Errorf("stale read exemption: %s/%s/%s", e.Package, e.Kind, e.ID)
		}
	}
	return nil
}

type DeviceSources struct {
	DeviceID int64   `json:"deviceId"`
	Package  string  `json:"package"`
	Datasets []Check `json:"datasets"`
}

// API sources are per dataset by contract; the report, like the UI, groups them
// by device without losing dataset observations. Missing/unexpected pairs fail.
func groupSources(sources []dataquery.Source, expected map[int64][]string) ([]DeviceSources, error) {
	byDevice := map[int64][]Check{}
	seen := map[string]bool{}
	for _, s := range sources {
		key := fmt.Sprintf("%d/%s", s.DeviceID, s.Dataset)
		if seen[key] {
			return nil, fmt.Errorf("duplicate source %s", key)
		}
		if !slices.Contains(expected[s.DeviceID], s.Dataset) {
			return nil, fmt.Errorf("unexpected source %s", key)
		}
		seen[key] = true
		c := assessDataset([]dataquery.Source{s}, s.DeviceID, s.Dataset)
		// Federation may filter out this device's rows; a successful empty response
		// is legitimate here. Per-dataset checks separately enforce nonempty data.
		if c.Reason == "empty_data" {
			c.Status, c.Reason = "ok", ""
		}
		byDevice[s.DeviceID] = append(byDevice[s.DeviceID], c)
	}
	ids := []int64{}
	for id, datasets := range expected {
		ids = append(ids, id)
		for _, dataset := range datasets {
			if !seen[fmt.Sprintf("%d/%s", id, dataset)] {
				return nil, fmt.Errorf("missing source %d/%s", id, dataset)
			}
		}
	}
	slices.Sort(ids)
	out := []DeviceSources{}
	for _, id := range ids {
		out = append(out, DeviceSources{DeviceID: id, Datasets: byDevice[id]})
	}
	return out, nil
}
