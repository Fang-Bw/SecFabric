package mock_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestB5ObserveCollectorsTraverseDistinctPages(t *testing.T) {
	tests := []struct {
		name, path, operation, envelope string
		pageSize, total, limit          int
	}{
		{"wazuh-alerts", "siem/wazuh-siem", "alerts.list", "wazuh", 10, 11, 0},
		{"wazuh-vulnerabilities", "siem/wazuh-siem", "vulnerabilities.list", "wazuh", 10, 11, 0},
		{"openobserve-logs", "siem/openobserve-openobserve-v0-15-1", "data.search", "logs", 100, 101, 0},
		{"openobserve-limit", "siem/openobserve-openobserve-v0-15-1", "data.search", "logs", 100, 101, 100},
		{"api7-data-count", "gateway/api7-enterprise-v3-10-2", "routes.list", "data", 100, 101, 0},
		{"api7-pagination-total", "gateway/api7-enterprise-v3-10-2", "routes.list", "pagination", 100, 101, 0},
		{"api7-no-counter", "gateway/api7-enterprise-v3-10-2", "routes.list", "uncounted", 100, 101, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, validation := pkgspec.Load("../../packages/" + tc.path)
			require.Empty(t, validation.Errors)
			offsets := []int{}
			var mu sync.Mutex
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				offset, size := 0, tc.pageSize
				if r.Method == http.MethodPost {
					var body map[string]any
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						http.Error(w, "invalid body", 400)
						return
					}
					offset = int(body["from"].(float64))
					size = int(body["size"].(float64))
				} else {
					page, _ := strconv.Atoi(r.URL.Query().Get("page"))
					size, _ = strconv.Atoi(r.URL.Query().Get("page_size"))
					offset = (page - 1) * size
				}
				mu.Lock()
				offsets = append(offsets, offset)
				mu.Unlock()
				rows := []any{}
				for i := offset; i < offset+size && i < tc.total; i++ {
					row := map[string]any{"sequence": i}
					if tc.envelope == "wazuh" {
						row = map[string]any{"_id": strconv.Itoa(i), "_source": row}
					}
					rows = append(rows, row)
				}
				var body any
				switch tc.envelope {
				case "wazuh":
					body = map[string]any{"hits": map[string]any{"hits": rows, "total": map[string]any{"value": tc.total}}}
				case "logs":
					body = map[string]any{"hits": rows, "total": tc.total}
				case "data":
					body = map[string]any{"data": map[string]any{"items": rows, "count": tc.total}}
				case "pagination":
					body = map[string]any{"items": rows, "pagination": map[string]any{"total": tc.total}}
				default:
					body = map[string]any{"items": rows}
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(body)
			}))
			defer s.Close()
			e := executor.New(executor.Options{})
			defer e.Close()
			d := executor.Device{ID: tc.name, PackageRef: p, Config: map[string]any{"base_url": s.URL, "tls_verify": true, "username": "demo", "agent_id": "052", "org_id": "org-71", "stream": "logs", "gateway_group_id": "group-41", "service_id": "service-41", "region": "ap-guangzhou"}, Secret: map[string]any{"password": "fake-b5-password", "api_key": "fake-b5-key", "ak": "fake-access-key", "sk": "fake-b5-key", "secret_id": "fake-access-key", "secret_key": "fake-b5-key"}}
			result, err := e.Invoke(context.Background(), d, tc.operation, nil, executor.WithLimit(tc.limit))
			require.NoError(t, err)
			mu.Lock()
			observedOffsets := append([]int(nil), offsets...)
			mu.Unlock()
			want := tc.total
			if tc.limit > 0 {
				want = tc.limit
			}
			require.Len(t, result.Items, want)
			for i, row := range result.Items {
				require.EqualValues(t, i, row.(map[string]any)["sequence"])
			}
			if tc.limit > 0 {
				require.True(t, result.Truncated)
				require.Equal(t, []int{0}, observedOffsets)
				return
			}
			require.False(t, result.Truncated)
			require.Equal(t, []int{0, tc.pageSize}, observedOffsets)
		})
	}
}

func TestB5ObserveCollectorsRejectUnsupportedManualPagination(t *testing.T) {
	tests := []struct {
		path, operation, key string
		value                int
	}{
		{"siem/wazuh-siem", "alerts.list", "offset", 1},
		{"siem/openobserve-openobserve-v0-15-1", "data.search", "from", 1},
		{"siem/elastic-kibana-v7-10-0", "objects.find", "page", 2},
		{"siem/elastic-kibana-v7-17-26", "objects.find", "page", 2},
		{"siem/ailpha-platform", "alarms.list", "page", 2},
		{"gateway/api7-enterprise-v3-10-2", "routes.list", "page", 2},
		{"gateway/apache-apisix-v3-17", "route.list", "page", 2},
		{"cloud/tencent-ssl-v2019-12-05", "certificate.list", "limit", 1},
		{"cloud/huawei-dns-v2", "zone.list", "limit", 1},
		{"cloud/huawei-ccm-v3", "certificate.list", "limit", 1},
		{"cloud/ctyun-accessone-v2", "domain.list", "page", 2},
	}
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			p, v := pkgspec.Load("../../packages/" + tc.path)
			require.Empty(t, v.Errors)
			var calls atomic.Int64
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{}`))
			}))
			defer s.Close()
			e := executor.New(executor.Options{})
			defer e.Close()
			d := executor.Device{ID: tc.path, PackageRef: p, Config: map[string]any{"base_url": s.URL, "tls_verify": true, "username": "demo", "org_id": "org-71", "stream": "logs", "gateway_group_id": "group-41", "service_id": "service-41", "region": "ap-guangzhou"}, Secret: map[string]any{"password": "fake-b5-password", "api_key": "fake-b5-key", "ak": "fake-access-key", "sk": "fake-b5-key", "secret_id": "fake-access-key", "secret_key": "fake-b5-key"}}
			_, err := e.Invoke(context.Background(), d, tc.operation, map[string]any{tc.key: tc.value})
			require.ErrorContains(t, err, "SF_INPUT_INVALID")
			require.Zero(t, calls.Load(), "unsupported manual cursors must fail before HTTP")
		})
	}
}
