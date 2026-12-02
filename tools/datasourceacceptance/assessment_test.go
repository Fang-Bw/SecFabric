package main

import (
	"context"
	"encoding/json"
	"github.com/JimWen/secfabric/internal/dataquery"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/mockaudit"
	"github.com/JimWen/secfabric/internal/schema"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestDatasetAssessmentRejectsMissingDuplicateAndMappingErrors(t *testing.T) {
	good := dataquery.Source{DeviceID: 17, Dataset: "hosts", Status: "ok", Fetched: 2, Matched: 2}
	require.Equal(t, "ok", assessDataset([]dataquery.Source{good}, 17, "hosts").Status)
	require.Equal(t, "missing_source", assessDataset(nil, 17, "hosts").Reason)
	require.Equal(t, "duplicate_source", assessDataset([]dataquery.Source{good, good}, 17, "hosts").Reason)
	good.MappingErrors = 1
	require.Equal(t, "mapping_error", assessDataset([]dataquery.Source{good}, 17, "hosts").Reason)
	good.MappingErrors = 0
	good.Matched = 0
	require.Equal(t, "empty_data", assessDataset([]dataquery.Source{good}, 17, "hosts").Reason)
	good.Status = "timeout"
	good.ErrorCode = "SF_UPSTREAM_TIMEOUT"
	require.Equal(t, "query_failed", assessDataset([]dataquery.Source{good}, 17, "hosts").Reason)
}
func TestExemptionMatchesExactObservationOnly(t *testing.T) {
	e := mockaudit.Exemption{Package: "p", Kind: "dataset", ID: "hosts", Status: "gap", Reason: "empty_data", Rationale: "预期空初态"}
	c := Check{Kind: "dataset", ID: "hosts", Status: "gap", Reason: "empty_data"}
	require.Equal(t, "not_applicable", exempt("p", c, []mockaudit.Exemption{e}).Status)
	require.Equal(t, "gap", exempt("other", c, []mockaudit.Exemption{e}).Status)
	c.Reason = "mapping_error"
	require.Equal(t, "gap", exempt("p", c, []mockaudit.Exemption{e}).Status)
	c.Status = "ok"
	require.Equal(t, "ok", exempt("p", c, []mockaudit.Exemption{e}).Status)
}
func TestFederationKeepsDatasetsUnderOneDeviceAndRejectsDuplicates(t *testing.T) {
	sources := []dataquery.Source{{DeviceID: 17, Dataset: "a", Status: "ok"}, {DeviceID: 17, Dataset: "b", Status: "ok"}, {DeviceID: 18, Dataset: "c", Status: "ok"}}
	expected := map[int64][]string{17: {"a", "b"}, 18: {"c"}}
	devices, err := groupSources(sources, expected)
	require.NoError(t, err)
	require.Len(t, devices, 2)
	require.Len(t, devices[0].Datasets, 2)
	_, err = groupSources(append(sources, sources[0]), expected)
	require.Error(t, err)
	_, err = groupSources(sources[:2], expected)
	require.Error(t, err)
	_, err = groupSources(sources, map[int64][]string{17: {"a"}})
	require.Error(t, err)
}
func TestReportsNeverSerializeRawResponseOrErrorText(t *testing.T) {
	source := dataquery.Source{DeviceID: 17, Dataset: "a", Status: "error", ErrorCode: "SF_UPSTREAM_AUTH", Errors: []string{"fake-secret-must-not-appear"}}
	c := assessDataset([]dataquery.Source{source}, 17, "a")
	b, err := json.Marshal(c)
	require.NoError(t, err)
	require.NotContains(t, string(b), "fake-secret-must-not-appear")
	require.Contains(t, string(b), "SF_UPSTREAM_AUTH")
}

func TestDatasetNotFoundRetainsExactRegisteredReason(t *testing.T) {
	source := dataquery.Source{DeviceID: 1, Dataset: "group", Status: "unsupported", ErrorCode: "SF_UPSTREAM_NOT_FOUND"}
	c := assessDataset([]dataquery.Source{source}, 1, "group")
	require.Equal(t, "not_found", c.Reason)
	require.Equal(t, "unsupported", c.SourceStatus)
}

func TestFederationProvidesRequiredLookupTargets(t *testing.T) {
	now := time.Now()
	fleet, err := inventory(now)
	require.NoError(t, err)
	for _, kind := range []string{"intel", "vulnerability"} {
		request := federationRequest(fleet, kind, now)
		require.NotEmpty(t, request.Filter)
		window, err := filter.ResolveTime(request.Time, now, 0)
		require.NoError(t, err)
		for _, f := range fleet {
			for _, d := range f.Package.Datasets {
				if d.Kind != kind {
					continue
				}
				plan, err := d.Plan(context.Background(), request.Filter, window, false)
				require.NoError(t, err)
				operation, _ := f.Package.Operation(d.Operation)
				input, err := schema.Defaults(operation.Input, plan.Input)
				require.NoError(t, err)
				compiled, err := schema.Compile(operation.Input)
				require.NoError(t, err)
				require.True(t, compiled.Validate(input) == nil, "%s/%s required lookup input missing", f.Entry.ID, d.ID)
			}
		}
	}
}

func TestDatasetResponseRejectsLostRowsAndSelectorDrift(t *testing.T) {
	request := dataquery.Request{Kind: "asset", Limit: 5000}
	request.Selector.DeviceIDs = []int64{17}
	request.DataTypes = []string{"host"}
	good := func() dataquery.Response {
		return dataquery.Response{Sources: []dataquery.Source{{DeviceID: 17, Dataset: "hosts", Status: "ok", Fetched: 1, Matched: 1}}, Basis: dataquery.Basis{Fetched: 1, Matched: 1}, Rows: []map[string]any{{"source_device_id": float64(17), "kind": "asset", "data_type": "host"}}}
	}
	require.Equal(t, "ok", assessDatasetResponse(good(), request, "hosts").Status)
	for name, damage := range map[string]func(*dataquery.Response){
		"lost rows": func(r *dataquery.Response) { r.Rows = nil },
		"extra source": func(r *dataquery.Response) {
			r.Sources = append(r.Sources, dataquery.Source{DeviceID: 18, Dataset: "hosts", Status: "ok"})
		},
		"wrong device":  func(r *dataquery.Response) { r.Rows[0]["source_device_id"] = float64(18) },
		"wrong kind":    func(r *dataquery.Response) { r.Rows[0]["kind"] = "alert" },
		"wrong subtype": func(r *dataquery.Response) { r.Rows[0]["data_type"] = "other" },
		"wrong basis":   func(r *dataquery.Response) { r.Basis.Matched = 2 },
	} {
		t.Run(name, func(t *testing.T) {
			response := good()
			damage(&response)
			require.Equal(t, "gap", assessDatasetResponse(response, request, "hosts").Status)
		})
	}
	limited := good()
	limited.Sources[0].Matched, limited.Sources[0].Fetched = 2, 2
	limited.Basis.Matched, limited.Basis.Fetched = 2, 2
	request.Limit = 1
	require.Equal(t, "ok", assessDatasetResponse(limited, request, "hosts").Status)
}

func TestFederationWindowStaysBoundedInFuture(t *testing.T) {
	now := time.Date(2035, 1, 2, 0, 0, 0, 0, time.UTC)
	r := federationRequest(nil, "event", now)
	window, err := filter.ResolveTime(r.Time, now, 30*24*time.Hour)
	require.NoError(t, err)
	require.LessOrEqual(t, window.To.Sub(window.From), 48*time.Hour)
	require.True(t, window.From.Before(now) && window.To.After(now))
}

func TestExemptionsRejectStaleObservationsWithinReadScope(t *testing.T) {
	e := mockaudit.Exemption{Package: "p", Kind: "dataset", ID: "hosts", Status: "gap", Reason: "empty_data"}
	c := exempt("p", Check{Kind: "dataset", ID: "hosts", Status: "gap", Reason: "empty_data"}, []mockaudit.Exemption{e})
	r := Report{Packages: []PackageResult{{ID: "p", Checks: []Check{c}}}}
	require.NoError(t, validateExemptions(r, []mockaudit.Exemption{e}))
	for _, checks := range [][]Check{nil, {{Kind: "dataset", ID: "hosts", Status: "ok"}}, {{Kind: "dataset", ID: "hosts", Status: "gap", Reason: "mapping_error"}}} {
		r.Packages[0].Checks = checks
		require.ErrorContains(t, validateExemptions(r, []mockaudit.Exemption{e}), "stale")
	}
	e.Kind = "mutation"
	require.NoError(t, validateExemptions(r, []mockaudit.Exemption{e}))
	e.Kind, e.Package = "dataset", "not-in-read-scope"
	require.NoError(t, validateExemptions(r, []mockaudit.Exemption{e}))
}
