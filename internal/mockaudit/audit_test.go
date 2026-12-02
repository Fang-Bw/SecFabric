package mockaudit

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func demoPackage(t *testing.T) *pkgspec.Package {
	t.Helper()
	p, validation := pkgspec.Load("../../packages/demo/demo-firewall")
	require.Empty(t, validation.Errors)
	return p
}

func auditDemo(t *testing.T, p *pkgspec.Package) PackageResult {
	t.Helper()
	return AuditPackage(context.Background(), catalog.Entry{ID: p.Metadata.Name, Version: p.Metadata.Version}, p)
}

func item(t *testing.T, result PackageResult, kind, id string) Check {
	t.Helper()
	for _, c := range result.Checks {
		if c.Kind == kind && c.ID == id {
			return c
		}
	}
	t.Fatalf("missing %s %s", kind, id)
	return Check{}
}

func TestMissingMockStillEnumeratesEveryDatasetAndCapability(t *testing.T) {
	p := demoPackage(t)
	p.Catalog.Mock = "fixture/not-registered"
	r := auditDemo(t, p)
	require.False(t, r.Registered)
	require.Len(t, r.Checks, 2+len(p.Datasets)+len(p.Bindings))
	for _, check := range r.Checks {
		require.Equal(t, "no_mock", check.Reason)
		require.NotEqual(t, "ok", check.Status)
	}
}

func TestRealRegisteredMockQueriesAndMutationLifecycle(t *testing.T) {
	r := auditDemo(t, demoPackage(t))
	require.True(t, r.Registered)
	require.Equal(t, "ok", item(t, r, "mock", "start").Status)
	require.Equal(t, "ok", item(t, r, "probe", "system.info").Status)
	dataset := item(t, r, "dataset", "config-route")
	require.Equal(t, "ok", dataset.Status)
	require.Positive(t, dataset.Rows)
	require.Zero(t, dataset.MappingErrors)
	require.Positive(t, dataset.Requests)
	require.Equal(t, "ok", item(t, r, "readonly", "device.health").Status)
	require.Equal(t, "empty_data", item(t, r, "readonly", "blocklist.read").Reason)
	write := item(t, r, "mutation", "network.block_ip")
	require.Equal(t, "ok", write.Status)
	require.Equal(t, []Phase{{"plan", "ok"}, {"execute", "ok"}, {"verify", "ok"}, {"rollback", "ok"}}, write.Phases)
	encoded, err := json.Marshal(r)
	require.NoError(t, err)
	require.NotContains(t, string(encoded), "fake-mock-audit-credential")
	require.NotContains(t, string(encoded), "127.0.0.1")
}

func TestMissingRouteIsNotMisreportedAsMappingFailure(t *testing.T) {
	p := demoPackage(t)
	for i := range p.Operations {
		if p.Operations[i].ID == "config.route.list" {
			p.Operations[i].Request.Path = "/missing-audit-route"
		}
	}
	r := item(t, auditDemo(t, p), "dataset", "config-route")
	require.Equal(t, "not_found", r.Reason)
	require.Contains(t, r.HTTPStatuses, 404)
	require.Zero(t, r.MappingErrors)
}

func TestEveryMappingFailureIsCounted(t *testing.T) {
	p := demoPackage(t)
	p.Files["datasets.yaml"] = bytes.ReplaceAll(p.Files["datasets.yaml"], []byte(`"r.config_type"`), []byte(`"r.missing_audit_field"`))
	p, validation := pkgspec.FromFiles(p.Files)
	require.Empty(t, validation.Errors)
	r := item(t, auditDemo(t, p), "dataset", "config-route")
	require.Equal(t, "mapping_error", r.Reason)
	require.Positive(t, r.RawRows)
	require.Equal(t, r.RawRows, r.MappingErrors)
	require.Zero(t, r.Rows)
}

func TestPinnedTransportIgnoresPackageOriginAndRedirects(t *testing.T) {
	p := demoPackage(t)
	p.Connector.HTTP.BaseURL = "https://must-never-resolve.invalid:8082"
	r := auditDemo(t, p)
	require.Equal(t, "ok", item(t, r, "probe", "system.info").Status)
	for i := range p.Operations {
		if p.Operations[i].ID == "system.info" {
			p.Operations[i].Request.Path = "https://must-never-resolve.invalid:8081/escape"
		}
	}
	blocked := item(t, auditDemo(t, p), "probe", "system.info")
	require.NotEqual(t, "ok", blocked.Status)
	require.Equal(t, "SF_EGRESS_DENIED", blocked.ErrorCode)
}

func TestSignedMockAuthenticationUsesCurrentClock(t *testing.T) {
	for _, path := range []string{"edr/huorong-edr-v1-0", "cloud/tencent-csip", "waf/huaweicloud-waf"} {
		t.Run(path, func(t *testing.T) {
			p, validation := pkgspec.Load("../../packages/" + path)
			require.Empty(t, validation.Errors)
			got := item(t, auditDemo(t, p), "probe", p.Probe.Operation)
			require.Equal(t, "ok", got.Status, "%+v", got)
		})
	}
}

func TestCapabilityInputSamplesReachMockInsteadOfFailingSchema(t *testing.T) {
	for _, path := range []string{"intel/threatbook-cloudapi-v3", "firewall/qianxin-secgate3600-v3-6-6-0", "edr/huorong-edr-v1-0", "hids/qingteng-hids-v3-4", "demo/demo-firewall"} {
		t.Run(path, func(t *testing.T) {
			p, validation := pkgspec.Load("../../packages/" + path)
			require.Empty(t, validation.Errors)
			for _, c := range auditDemo(t, p).Checks {
				require.NotEqual(t, "input_missing", c.Reason, "%s", c.ID)
			}
		})
	}
}

func TestDatasetAuditDoesNotUseGoldenCaseFiltersAsCoverage(t *testing.T) {
	p, validation := pkgspec.Load("../../packages/ndr/qianxin-skyeye-v4-0-14-0-sp2")
	require.Empty(t, validation.Errors)
	c := item(t, auditDemo(t, p), "dataset", "alert-detections")
	require.Equal(t, "ok", c.Status)
	require.Positive(t, c.Rows)
}

func TestDatasetInventoryIgnoresOptionalGoldenInputFilters(t *testing.T) {
	p, validation := pkgspec.Load("../../packages/intel/cisa-kev-v1")
	require.Empty(t, validation.Errors)
	c := item(t, auditDemo(t, p), "dataset", "vulnerability-kev")
	require.Equal(t, "ok", c.Status)
	require.Equal(t, 3, c.RawRows)
	require.Equal(t, 3, c.Rows)
	require.Zero(t, c.MappingErrors)
}

func TestSkippedRollbackIsNotReportedAsExercised(t *testing.T) {
	p, validation := pkgspec.Load("../../packages/firewall/dptech-fw-v4-6-10")
	require.Empty(t, validation.Errors)
	c := item(t, auditDemo(t, p), "mutation", "network.unblock_ip")
	require.Equal(t, "write_not_exercised", c.Reason)
	require.NotEqual(t, "ok", c.Status)
}

func TestVerificationFailureKeepsSuccessfulExecutionPhase(t *testing.T) {
	p := demoPackage(t)
	for i := range p.Bindings {
		if p.Bindings[i].Capability == "network.block_ip" {
			p.Bindings[i].Verify.Assert = "false"
		}
	}
	c := item(t, auditDemo(t, p), "mutation", "network.block_ip")
	require.Equal(t, "ok", c.Phases[1].Status)
	require.Equal(t, "failed", c.Phases[2].Status)
	require.Equal(t, "SF_VERIFY_FAILED", c.ErrorCode)
}

func TestSkippedRollbackCannotClaimCompleteWriteChain(t *testing.T) {
	p := demoPackage(t)
	c := item(t, auditDemo(t, p), "mutation", "network.unblock_ip")
	require.Equal(t, "rollback_not_exercised", c.Reason)
	require.Equal(t, "not_exercised", c.Phases[3].Status)
}

func TestAuditUsesSuccessfulCasePreconditionsOnlyOnPrivateMock(t *testing.T) {
	for _, path := range []string{"waf/cloudflare-waf", "waf/fortinet-waf", "cloud/ctyun-accessone-v2"} {
		t.Run(path, func(t *testing.T) {
			p, validation := pkgspec.Load("../../packages/" + path)
			require.Empty(t, validation.Errors)
			for _, c := range auditDemo(t, p).Checks {
				require.NotEqual(t, "SF_PRECHECK_FAILED", c.ErrorCode, "%+v", c)
			}
		})
	}
}

func TestMocksWithoutDemoSpecStillReceiveSyntheticCredentials(t *testing.T) {
	for _, path := range []string{"firewall/fortinet-fw", "waf/venus-maf", "waf/topsec-waf-v3-262406-30229"} {
		t.Run(path, func(t *testing.T) {
			p, validation := pkgspec.Load("../../packages/" + path)
			require.Empty(t, validation.Errors)
			c := item(t, auditDemo(t, p), "probe", p.Probe.Operation)
			require.Positive(t, c.Requests, "%+v", c)
			require.NotEqual(t, "SF_UPSTREAM_FORBIDDEN", c.ErrorCode)
			require.NotEqual(t, "SF_UPSTREAM_AUTH", c.ErrorCode)
		})
	}
}

func TestAuditPreservesSourcePackage(t *testing.T) {
	p := demoPackage(t)
	before, err := json.Marshal(p)
	require.NoError(t, err)
	files, err := json.Marshal(p.Files)
	require.NoError(t, err)
	auditDemo(t, p)
	after, err := json.Marshal(p)
	require.NoError(t, err)
	require.Equal(t, string(before), string(after))
	afterFiles, err := json.Marshal(p.Files)
	require.NoError(t, err)
	require.Equal(t, string(files), string(afterFiles))
}

func TestIrreversibleGapIncludesDeclaredReason(t *testing.T) {
	p, validation := pkgspec.Load("../../packages/identity/sangfor-atrust-v3")
	require.Empty(t, validation.Errors)
	c := item(t, auditDemo(t, p), "mutation", "identity.session.kickout")
	require.Equal(t, "rollback_unavailable", c.Reason)
	require.NotEmpty(t, c.Note)
}

func TestHiddenProbeIsUnavailableWithoutExecutingIt(t *testing.T) {
	p, validation := pkgspec.Load("../../packages/gateway/das-gateway-v3")
	require.Empty(t, validation.Errors)
	c := item(t, auditDemo(t, p), "probe", p.Probe.Operation)
	require.Equal(t, "probe_unavailable", c.Reason)
	require.Zero(t, c.Requests)
}

func TestDemoEventAuditIsStableAcrossDensityWindows(t *testing.T) {
	p, validation := pkgspec.Load("../../packages/demo/demo-edr")
	require.Empty(t, validation.Errors)
	var definition mock.Definition
	for _, d := range mock.List() {
		if d.ID == p.Catalog.Mock {
			definition = d
		}
	}
	for _, hour := range []int{2, 8, 14, 20} {
		c := Check{Kind: "dataset", ID: "event-network_connection", Status: "ok"}
		sample := sample(p, c)
		s, err := start(p, definition, sample, true)
		require.NoError(t, err)
		err = s.datasetAt(context.Background(), &c, sample, time.Date(2030, 1, 2, hour, 15, 0, 0, time.UTC))
		s.close()
		require.NoError(t, err)
		require.Equal(t, 480, c.Rows, "observation UTC hour %d", hour)
	}
}

func TestFixedVendorFixtureUsesItsDocumentedTimeWindow(t *testing.T) {
	p, validation := pkgspec.Load("../../packages/ndr/qianxin-skyeye-v3-0-14-0")
	require.Empty(t, validation.Errors)
	c := item(t, auditDemo(t, p), "dataset", "alert-detections")
	require.Positive(t, c.Rows, "%+v", c)
}

func TestMissingObject404DoesNotClaimUnimplementedInterface(t *testing.T) {
	p, validation := pkgspec.Load("../../packages/firewall/fortinet-fw")
	require.Empty(t, validation.Errors)
	c := item(t, auditDemo(t, p), "dataset", "config-address-group")
	require.Equal(t, "not_found", c.Reason)
}

func TestWallClockVendorQueriesIgnoreStaleOfflineWindows(t *testing.T) {
	for _, path := range []string{"ndr/qianxin-skyeye-v4-0-14-0-sp2", "ndr/sangfor-xdr-v2-2"} {
		t.Run(path, func(t *testing.T) {
			p, validation := pkgspec.Load("../../packages/" + path)
			require.Empty(t, validation.Errors)
			for i := range p.Cases {
				if p.Cases[i].Dataset != "" {
					p.Cases[i].Time.Earliest = "2000-01-01T00:00:00Z"
					p.Cases[i].Time.Latest = "2000-01-02T00:00:00Z"
				}
			}
			for _, c := range auditDemo(t, p).Checks {
				if c.Kind == "dataset" {
					require.Equal(t, 21, c.Rows, "%+v", c)
				}
			}
		})
	}
}
