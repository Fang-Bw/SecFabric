package mock_test

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func m3Device(t *testing.T, path string) (*executor.Executor, executor.Device) {
	t.Helper()
	return m3DeviceWithMock(t, path, "")
}

func m3DeviceWithMock(t *testing.T, path, mockID string) (*executor.Executor, executor.Device) {
	t.Helper()
	p, validation := pkgspec.Load("../../packages/" + path)
	require.Empty(t, validation.Errors, validation.String())
	if mockID == "" {
		mockID = p.Catalog.Mock
	}
	h, err := mock.New(mockID, mock.Options{Seed: 42, Credential: "fake-m3-inventory-key"})
	require.NoError(t, err)
	server := httptest.NewServer(h)
	t.Cleanup(server.Close)
	config, secret := map[string]any{}, map[string]any{}
	for _, definition := range mock.List() {
		if definition.ID == p.Catalog.Mock && definition.Demo != nil {
			config, secret = definition.Demo.Credentials(p, server.URL, "fake-m3-inventory-key")
		}
	}
	if path == "demo/demo-firewall" {
		config = map[string]any{"base_url": server.URL, "username": "demo"}
		secret = map[string]any{"password": "fake-m3-inventory-key"}
	}
	e := executor.New(executor.Options{})
	t.Cleanup(e.Close)
	return e, executor.Device{ID: "m3-inventory", PackageRef: p, Config: config, Secret: secret}
}

func m3Invoke(t *testing.T, e *executor.Executor, d executor.Device, operation string, input map[string]any) executor.Result {
	t.Helper()
	result, err := e.Invoke(context.Background(), d, operation, input)
	require.NoError(t, err)
	return result
}

func TestM3InventoryPagination(t *testing.T) {
	cases := []struct {
		path, operation, id   string
		first, second, absent map[string]any
	}{
		{"waf/baiduwaf-waf-web-template", "template.list", "templateKey", map[string]any{"pageNo": 1, "pageSize": 1}, map[string]any{"pageNo": 2, "pageSize": 1}, map[string]any{"pageNo": 3, "pageSize": 1}},
		{"waf/baiduwaf-waf-web-template", "white.list", "ruleID", map[string]any{"pageNo": 1, "pageSize": 1}, map[string]any{"pageNo": 2, "pageSize": 1}, map[string]any{"pageNo": 3, "pageSize": 1}},
		{"waf/baiduwaf-waf-web-template", "region.list", "ruleID", map[string]any{"pageNo": 1, "pageSize": 1}, map[string]any{"pageNo": 2, "pageSize": 1}, map[string]any{"pageNo": 3, "pageSize": 1}},
		{"intel/misp-misp", "attributes.search", "id", map[string]any{"filters": map[string]any{"page": "1", "limit": "1"}}, map[string]any{"filters": map[string]any{"page": "2", "limit": "1"}}, map[string]any{"filters": map[string]any{"page": "3", "limit": "1"}}},
		{"intel/filigran-opencti", "observables.search", "id", map[string]any{"first": 1}, map[string]any{"first": 1, "cursor": "1"}, map[string]any{"first": 1, "cursor": "2"}},
		{"intel/thehive-cortex", "jobs.list", "id", map[string]any{"range": "0-0"}, map[string]any{"range": "1-1"}, map[string]any{"range": "2-2"}},
	}
	for _, tc := range cases {
		t.Run(tc.path+"/"+tc.operation, func(t *testing.T) {
			e, d := m3Device(t, tc.path)
			first := m3Invoke(t, e, d, tc.operation, tc.first)
			second := m3Invoke(t, e, d, tc.operation, tc.second)
			require.Len(t, first.Items, 1)
			require.Len(t, second.Items, 1)
			require.NotEqual(t, first.Items[0].(map[string]any)[tc.id], second.Items[0].(map[string]any)[tc.id])
			require.Empty(t, m3Invoke(t, e, d, tc.operation, tc.absent).Items)
			require.Equal(t, first.Items, m3Invoke(t, e, d, tc.operation, tc.first).Items, "stable page order")
		})
	}
}

func TestM3BaiduInventoryFiltersBeforePagination(t *testing.T) {
	e, d := m3Device(t, "waf/baiduwaf-waf-web-template")
	for _, tc := range []struct{ operation, field string }{
		{"template.list", "templateName"}, {"white.list", "ruleName"}, {"region.list", "ruleName"},
	} {
		require.Empty(t, m3Invoke(t, e, d, tc.operation, map[string]any{tc.field: "missing-inventory"}).Items, tc.operation)
		require.Empty(t, m3Invoke(t, e, d, tc.operation, map[string]any{"switch": 0}).Items, tc.operation)
	}
	m3Invoke(t, e, d, "template.switch", map[string]any{"templateKey": "inventory-webTemplate-2", "switch": 0})
	disabled := m3Invoke(t, e, d, "template.list", map[string]any{"switch": 0, "pageSize": 1})
	require.Len(t, disabled.Items, 1)
	require.Equal(t, "inventory-webTemplate-2", disabled.Items[0].(map[string]any)["templateKey"])
	active := m3Invoke(t, e, d, "template.list", map[string]any{"switch": 1, "pageSize": 1})
	require.Len(t, active.Items, 1)
	require.Equal(t, "inventory-webTemplate-1", active.Items[0].(map[string]any)["templateKey"])
}

func TestM3BaiduSameNameTemplatesHaveStablePages(t *testing.T) {
	e, d := m3Device(t, "waf/baiduwaf-waf-web-template")
	for _, key := range []string{"m3-duplicate-b", "m3-duplicate-a"} {
		m3Invoke(t, e, d, "template.save", map[string]any{"templateKey": key, "name": "m3-duplicate", "switch": 1, "templateType": "custom", "action": "block", "rulesGroupID": "fake-group", "bindInfo": []any{}})
	}
	for attempt := 0; attempt < 16; attempt++ {
		first := m3Invoke(t, e, d, "template.list", map[string]any{"templateName": "m3-duplicate", "pageNo": 1, "pageSize": 1})
		second := m3Invoke(t, e, d, "template.list", map[string]any{"templateName": "m3-duplicate", "pageNo": 2, "pageSize": 1})
		require.Len(t, first.Items, 1)
		require.Len(t, second.Items, 1)
		require.Equal(t, "m3-duplicate-a", first.Items[0].(map[string]any)["templateKey"])
		require.Equal(t, "m3-duplicate-b", second.Items[0].(map[string]any)["templateKey"])
	}
}
