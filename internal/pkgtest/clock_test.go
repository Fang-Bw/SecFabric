package pkgtest

import (
	"context"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestCaseClockPinsCollectionTimestamp(t *testing.T) {
	p, report := pkgspec.Load("../../packages/demo/demo-firewall")
	require.Empty(t, report.Errors)
	// A collection snapshot has no vendor event timestamp; the mapping uses now.
	p.Files["datasets.yaml"] = []byte(`datasets:
- id: collected
  kind: config
  data_types: [object]
  operation: blocklist.list
  time: {field: event_time}
  map: {event_time: now, data_type: "'object'", config_type: "'object'", object_name: r.target}
`)
	delete(p.Files, "interfaces.yaml")
	delete(p.Files, "tests/cases/datasets.yaml")
	p.Files["tests/cases/clock.yaml"] = []byte(`cases:
- name: collection snapshot
  now: '2026-10-07T00:00:00Z'
  dataset: collected
  config: {username: demo}
  secret: {password: fake-clock-secret}
  mock:
  - match: {method: POST, path: /api/v1/login}
    respond: {status: 200, body: {code: 0, data: {token: fake-clock-token}}}
  - match: {method: GET, path: /api/v1/blacklist}
    respond: {status: 200, body: {code: 0, data: {items: [{target: '203.0.113.66'}], total: 1}}}
  expect:
    success: true
    rows: [{event_time: '2026-10-07T00:00:00Z', data_type: object, config_type: object, object_name: '203.0.113.66'}]
`)
	p, report = pkgspec.FromFiles(p.Files)
	require.Empty(t, report.Errors)
	result := Run(context.Background(), p, "collection snapshot")
	require.True(t, result.Success, "%+v", result.Cases)
}
