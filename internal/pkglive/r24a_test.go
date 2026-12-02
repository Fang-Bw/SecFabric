package pkglive

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestLabSuitesCoverReadonlyTargets(t *testing.T) {
	for _, path := range []string{"cmdb/netbox-v4", "cmdb/itop-cmdb-v3", "cmdb/blueking-cmdb-v3", "itsm/glpi-v11", "itsm/itop-itsm-v3", "itsm/zentao-v1"} {
		t.Run(path, func(t *testing.T) {
			p, validation := pkgspec.Load(filepath.Join("../../packages", path))
			require.Empty(t, validation.Errors, validation.String())
			cases, err := Cases(p)
			require.NoError(t, err)
			seen := map[string]bool{}
			for _, c := range cases {
				seen["op:"+c.Operation] = true
				seen["dataset:"+c.Dataset] = true
				seen["cap:"+c.Capability] = true
			}
			require.True(t, seen["op:"+p.Probe.Operation], "probe")
			for _, d := range p.Datasets {
				require.True(t, seen["dataset:"+d.ID], d.ID)
			}
			for _, b := range p.Bindings {
				def, _ := p.Capability(b.Capability)
				if def.Kind == "readonly" {
					require.True(t, seen["cap:"+b.Capability], b.Capability)
				}
			}
			for _, op := range p.Operations {
				if op.Kind == "readonly" && !p.IsHidden(op.ID) {
					require.True(t, seen["op:"+op.ID], op.ID)
				}
			}
		})
	}
}

func TestLiveNumericEnvironmentUsesCredentialSchema(t *testing.T) {
	p := liveFixture()
	p.Connector.Credentials = map[string]any{"type": "object", "properties": map[string]any{
		"product_id":      map[string]any{"type": "integer", "minimum": 1},
		"ratio":           map[string]any{"type": "number"},
		"organization_id": map[string]any{"type": "string"},
		"token":           map[string]any{"type": "string", "x-sf-secret": true},
	}}
	d := executor.Device{Config: map[string]any{"product_id": "7", "ratio": "0.5", "organization_id": "007"}, Secret: map[string]any{"token": "00123"}}
	got, err := credentialDefaults(p, d)
	require.NoError(t, err)
	require.Equal(t, float64(7), got.Config["product_id"])
	require.Equal(t, 0.5, got.Config["ratio"])
	require.Equal(t, "007", got.Config["organization_id"])
	require.Equal(t, "00123", got.Secret["token"])
	for _, value := range []string{"1.5", "not-a-number", "0", "NaN", "Infinity"} {
		d.Config["product_id"] = value
		_, err = credentialDefaults(p, d)
		require.Error(t, err)
		require.NotContains(t, err.Error(), value)
	}
}

func TestLiveDependenciesUseNormalizedDatasetRows(t *testing.T) {
	p, validation := pkgspec.Load("../../packages/cmdb/netbox-v4")
	require.Empty(t, validation.Errors, validation.String())
	delete(p.Datasets[0].Map, "raw")
	p.Files["tests/live/dependency.yaml"] = []byte(`{"live":[{"dataset":"devices","expect":{"allowEmpty":false,"fields":{"ci_id":"string"}}},{"operation":"devices.list","inputFrom":{"name":{"case":0,"field":"ci_id"}},"expect":{"allowEmpty":false}},{"operation":"devices.list","inputFrom":{"name":{"case":0,"field":"name"}},"expect":{"allowEmpty":false}}]}`)
	for name := range p.Files {
		if len(name) > 11 && name[:11] == "tests/live/" && name != "tests/live/dependency.yaml" {
			delete(p.Files, name)
		}
	}
	calls := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 2 {
			require.Equal(t, "dcim.device:7", r.URL.Query().Get("name"))
		}
		if calls == 3 {
			require.Equal(t, "synthetic", r.URL.Query().Get("name"))
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"count": 1, "results": []any{map[string]any{"id": 7, "name": "synthetic", "primary_ip4": nil, "primary_ip6": nil, "tenant": nil, "site": nil, "platform": nil, "created": "2026-01-01T00:00:00Z", "last_updated": "2026-01-01T00:00:00Z"}}})
	}))
	defer s.Close()
	report, err := Run(context.Background(), p, executor.Device{Config: map[string]any{"base_url": s.URL}, Secret: map[string]any{"token": "fake-token"}}, "4.4.10")
	require.NoError(t, err)
	require.True(t, report.Success, "%+v", report.Cases)
	require.Equal(t, 3, calls)
}

func TestLiveScalarCapabilityChecksOutputFields(t *testing.T) {
	p := liveFixture()
	p.Operations[0].Pagination = nil
	p.Bindings = []pkgspec.Binding{{Capability: "device.health", Steps: []pkgspec.Step{{ID: "read", Operation: "rows.list"}}, Output: map[string]any{"status": "ok", "version": "1.2.3", "raw": map[string]any{}}}}
	p.Files["tests/live/read.yaml"] = []byte(`{"live":[{"capability":"device.health","expect":{"allowEmpty":false,"fields":{"status":"string"}}}]}`)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"rows":[],"total":0}`)) }))
	defer s.Close()
	report, err := Run(context.Background(), p, executor.Device{Config: map[string]any{"base_url": s.URL}}, "1.2.3")
	require.NoError(t, err)
	require.True(t, report.Success, "%+v", report.Cases)
	require.True(t, report.Cases[0].Fields["status"])
}

func TestLiveComposedDatasetNormalizesItemsInsteadOfEnvelope(t *testing.T) {
	p, v := pkgspec.Load("../../packages/itsm/zentao-v1")
	require.Empty(t, v.Errors, v.String())
	for name := range p.Files {
		if strings.HasPrefix(name, "tests/live/") {
			delete(p.Files, name)
		}
	}
	p.Files["tests/live/compose.yaml"] = []byte(`{"live":[{"dataset":"incident-tickets","expect":{"allowEmpty":false,"fields":{"ticket_id":"string"}}}]}`)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api.php/v1/tokens" {
			w.WriteHeader(201)
			_, _ = w.Write([]byte(`{"token":"fake-token"}`))
			return
		}
		_, _ = w.Write([]byte(`{"page":1,"limit":5,"total":1,"bugs":[{"id":7,"product":1,"title":"Synthetic ticket","steps":"Evidence","status":"active","pri":3,"openedDate":"2026-10-28 10:00:00"}]}`))
	}))
	defer s.Close()
	report, err := Run(context.Background(), p, executor.Device{Config: map[string]any{"base_url": s.URL, "account": "fake-user", "product_id": "1"}, Secret: map[string]any{"password": "fake-password"}}, "21.7.9")
	require.NoError(t, err)
	require.True(t, report.Success, "%+v", report.Cases)
	require.Zero(t, report.Cases[0].NormalizationErrors)
}
