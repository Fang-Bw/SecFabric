package main

import (
	"context"
	"fmt"
	"net/http/httptest"
	"slices"
	"time"

	"github.com/JimWen/secfabric/internal/dataquery"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/mockaudit"
	"github.com/JimWen/secfabric/internal/query"
)

type acceptance struct {
	client     *apiClient
	outbound   *outbound
	mocks      []*httptest.Server
	exemptions []mockaudit.Exemption
}

func (a *acceptance) close() {
	for _, s := range a.mocks {
		s.Close()
	}
}
func (a *acceptance) setup(ctx context.Context, f *member) error {
	h, err := mock.New(f.Entry.Mock, mock.Options{Seed: 42, Credential: mockaudit.Credential()})
	if err != nil {
		return err
	}
	server, err := localServer(h)
	if err != nil {
		return err
	}
	a.mocks = append(a.mocks, server)
	a.outbound.allow(server.URL)
	var installed struct {
		Package struct{ Name, Version string }
	}
	if err = a.client.call(ctx, "POST", "/api/v1/catalog/"+f.Entry.ID+"/install", nil, &installed); err != nil {
		return err
	}
	if installed.Package.Name != f.Entry.Name || installed.Package.Version != f.Entry.Version {
		return fmt.Errorf("installed package identity mismatch")
	}
	config, secrets, err := mockaudit.ReadCredentials(f.Package, f.Definition, server.URL)
	if err != nil {
		return err
	}
	name := f.Entry.DisplayName["zh"] + " · " + f.Entry.ID
	var created struct{ ID int64 }
	input := map[string]any{"name": name, "packageName": f.Entry.Name, "packageVersion": f.Entry.Version, "config": config, "secrets": secrets, "labels": map[string]string{"site": "r17-acceptance", "group": f.Entry.Group.ID}}
	if err = a.client.call(ctx, "POST", "/api/v1/devices", input, &created); err != nil {
		return err
	}
	if created.ID <= 0 {
		return fmt.Errorf("device creation returned no ID")
	}
	f.DeviceID = created.ID
	return nil
}
func (a *acceptance) probe(ctx context.Context, f member) Check {
	c := Check{Kind: "probe", ID: f.Package.Probe.Operation, Status: "ok"}
	var result device.ProbeResult
	err := a.client.call(ctx, "POST", fmt.Sprintf("/api/v1/devices/%d/probe", f.DeviceID), nil, &result)
	if err != nil {
		c.Status, c.Reason = "gap", "probe_api_failed"
		return c
	}
	if result.Error != nil {
		c.ErrorCode = result.Error.Code
	}
	if !result.Success {
		c.Status, c.Reason = "gap", "probe_failed"
	}
	if c.ErrorCode == "SF_UPSTREAM_NOT_FOUND" {
		c.Reason = "not_found"
	}
	op, ok := f.Package.Operation(c.ID)
	if !result.Success && (!ok || op.Kind != "readonly" || f.Package.IsHidden(c.ID)) {
		c.Status, c.Reason = "blocked", "probe_unavailable"
	}
	return exempt(f.Entry.ID, c, a.exemptions)
}
func dataRequest(f member, r readCase) dataquery.Request {
	d, _ := f.Package.Dataset(r.ID)
	return dataquery.Request{Kind: d.Kind, DataTypes: d.DataTypes, Selector: query.Selector{DeviceIDs: []int64{f.DeviceID}}, Time: r.Recipe.Time, Filter: r.Recipe.Filter, Limit: 5000}
}
func (a *acceptance) read(ctx context.Context, f member, r readCase) Check {
	c := Check{Kind: r.Kind, ID: r.ID, Status: "ok", Sample: r.Recipe.Sample}
	if r.Kind == "dataset" {
		var result dataquery.Response
		err := a.client.call(ctx, "POST", "/api/v1/data/searches", dataRequest(f, r), &result)
		if err != nil {
			c.Status, c.Reason = "gap", "search_api_failed"
			return c
		}
		c = assessDatasetResponse(result, dataRequest(f, r), r.ID)
		c.Sample = r.Recipe.Sample
	} else {
		c = a.capability(ctx, f, r)
	}
	return exempt(f.Entry.ID, c, a.exemptions)
}
func (a *acceptance) capability(ctx context.Context, f member, r readCase) Check {
	c := Check{Kind: r.Kind, ID: r.ID, Status: "ok", Sample: r.Recipe.Sample}
	var result query.Response
	request := query.Request{Capability: r.ID, Selector: query.Selector{DeviceIDs: []int64{f.DeviceID}}, Input: r.Recipe.Input, Limit: 5000, Timeout: "30s", DeviceTimeout: "25s"}
	if err := a.client.call(ctx, "POST", "/api/v1/query/capability", request, &result); err != nil {
		c.Status, c.Reason = "gap", "capability_api_failed"
		return c
	}
	if len(result.Results) != 1 || result.Results[0].DeviceID != f.DeviceID {
		c.Status, c.Reason = "gap", "missing_source"
		return c
	}
	s := result.Results[0]
	c.SourceStatus, c.Truncated = s.Status, s.Truncated
	c.Rows = countRows(s.Data)
	c.Fetched = c.Rows
	if s.Error != nil {
		c.ErrorCode = s.Error.Code
	}
	if s.Status != "ok" {
		c.Status, c.Reason = "gap", "capability_failed"
	} else if c.Rows == 0 {
		c.Status, c.Reason = "gap", "empty_data"
	}
	if c.Status == "ok" && f.Entry.Category == "cmdb" && r.ID == "asset.lookup" {
		c.OwnershipVerified = cmdbOwnership(f.Entry.ID, s.Data)
		if !c.OwnershipVerified {
			c.Status, c.Reason = "gap", "ownership_mismatch"
		}
	}
	if c.ErrorCode == "SF_UPSTREAM_NOT_FOUND" {
		c.Reason = "not_found"
	}
	return c
}
func countRows(data any) int {
	switch v := data.(type) {
	case nil:
		return 0
	case []any:
		return len(v)
	case map[string]any:
		if items, ok := v["items"]; ok {
			return countRows(items)
		}
		if len(v) == 0 {
			return 0
		}
	}
	return 1
}

type Federation struct {
	Kind      string            `json:"kind"`
	Status    string            `json:"status"`
	Reason    string            `json:"reason,omitempty"`
	Request   dataquery.Request `json:"request"`
	Sources   []DeviceSources   `json:"sources"`
	Rows      int               `json:"rows"`
	Truncated bool              `json:"truncated"`
}

func (a *acceptance) federate(ctx context.Context, fleet []member) []Federation {
	kinds := []string{}
	for _, f := range fleet {
		for _, d := range f.Package.Datasets {
			if !slices.Contains(kinds, d.Kind) {
				kinds = append(kinds, d.Kind)
			}
		}
	}
	slices.Sort(kinds)
	out := []Federation{}
	for _, kind := range kinds {
		out = append(out, a.federation(ctx, fleet, kind))
	}
	return out
}
func (a *acceptance) federation(ctx context.Context, fleet []member, kind string) Federation {
	expected := map[int64][]string{}
	members := map[int64]member{}
	// Historical fixtures are checked individually; federation uses a bounded
	// recent window and permits sources with zero filtered matches.
	request := federationRequest(fleet, kind, time.Now())
	for _, f := range fleet {
		request.Selector.DeviceIDs = append(request.Selector.DeviceIDs, f.DeviceID)
		members[f.DeviceID] = f
		for _, d := range f.Package.Datasets {
			if d.Kind == kind {
				expected[f.DeviceID] = append(expected[f.DeviceID], d.ID)
			}
		}
	}
	result := Federation{Kind: kind, Status: "ok", Request: request}
	var response dataquery.Response
	if err := a.client.call(ctx, "POST", "/api/v1/data/searches", request, &response); err != nil {
		result.Status, result.Reason = "gap", "search_api_failed"
		return result
	}
	result.Rows, result.Truncated = response.Basis.Matched, response.Basis.Truncated
	if reason := validateResponse(response, request); reason != "" {
		result.Status, result.Reason = "gap", reason
		return result
	}
	sources, err := groupSources(response.Sources, expected)
	if err != nil {
		result.Status, result.Reason = "gap", err.Error()
		return result
	}
	for i := range sources {
		s := &sources[i]
		f := members[s.DeviceID]
		s.Package = f.Entry.ID
		for j, c := range s.Datasets {
			c = exempt(f.Entry.ID, c, a.exemptions)
			s.Datasets[j] = c
			if c.Status != "ok" && c.Status != "not_applicable" {
				result.Status, result.Reason = "gap", "source_failed"
			}
		}
	}
	result.Sources = sources
	return result
}

func federationRequest(fleet []member, kind string, now time.Time) dataquery.Request {
	request := dataquery.Request{Kind: kind, Limit: 50000, Time: filter.TimeSpec{Earliest: now.UTC().Add(-24 * time.Hour).Format(time.RFC3339), Latest: now.UTC().Add(time.Hour).Format(time.RFC3339)}}
	// These kinds include lookup-only APIs. Use a real authored shared target;
	// inventory sources still participate and may legitimately match zero rows.
	representative := map[string]string{"intel": "shodan-internetdb-v1", "vulnerability": "nist-nvd-v2"}[kind]
	for _, f := range fleet {
		if f.Entry.ID != representative {
			continue
		}
		for _, r := range f.Reads {
			if r.Kind == "dataset" {
				request.Filter = r.Recipe.Filter
				return request
			}
		}
	}
	return request
}
