package demo_test

import (
	"context"
	"encoding/json"
	"net"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/demo"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestVendorDemoFleet(t *testing.T)         { exerciseVendorDemo(t, testutil.Setup(t)) }
func TestPostgresVendorDemoFleet(t *testing.T) { exerciseVendorDemo(t, testutil.Postgres(t)) }

func exerciseVendorDemo(t *testing.T, f testutil.Metadata) {
	reg, devices, exec, queries := batchServices(t, f)
	entries, err := catalog.Entries()
	require.NoError(t, err)
	definitions := map[string]*mock.DemoDeviceSpec{}
	for _, definition := range mock.List() {
		if definition.Demo != nil {
			definitions[definition.ID] = definition.Demo
		}
	}
	expected := map[string]catalog.Entry{}
	covered := map[string]bool{}
	for _, entry := range entries {
		if entry.Tier == "optional" && definitions[entry.Mock] != nil {
			expected[entry.Name] = entry
			covered[entry.Mock] = true
		}
	}
	for id := range definitions {
		require.True(t, covered[id], "every opted-in mock needs an optional catalog package: %s", id)
	}
	baseline := readVendorBaseline(t)
	for _, old := range baseline {
		require.Contains(t, expected, old.Package, "existing vendor demo must remain opted in")
	}
	identities := map[string]int64{}
	credentials := map[string]string{}
	secretSnapshots := map[string]string{}
	for attempt := 0; attempt < 2; attempt++ {
		sim, err := demo.StartWithOptions(f.Context, reg, devices, exec, demo.Options{Devices: 3, FaultDevice: 3, Vendors: true})
		require.NoError(t, err)
		t.Cleanup(sim.Close)
		fleet := allDemoDevices(t, f.Context, devices)
		require.Len(t, fleet, 3+len(expected))
		addresses := []string{}
		count := 0
		for _, d := range fleet {
			entry, ok := expected[d.PackageName]
			if !ok {
				continue
			}
			spec := definitions[entry.Mock]
			for key, value := range spec.Labels {
				require.Equal(t, value, d.Labels[key], d.PackageName)
			}
			assertBaselineVendor(t, baseline, d, spec)
			count++
			require.NotEmpty(t, d.Labels["vendor"])
			require.Equal(t, "true", d.Labels["secfabric.demo"])
			require.NotEmpty(t, d.Name)
			if attempt == 1 {
				require.Equal(t, identities[d.Name], d.ID)
			}
			identities[d.Name] = d.ID
			if spec.Probe {
				probe, err := devices.Probe(f.Context, device.ProbeInput{DeviceID: d.ID})
				require.NoError(t, err)
				require.True(t, probe.Success, "%s: %+v", d.Name, probe.Error)
			}
			if isBaselineVendor(baseline, d.PackageName) {
				addresses = append(addresses, baselineAddress(t, d))
			}
			assertVendorSummary(t, sim, d, entries)
			var stored model.Device
			require.NoError(t, f.DB.First(&stored, d.ID).Error)
			execution, err := devices.Execution(f.Context, stored)
			require.NoError(t, err)
			assertSecretRotation(t, d.Name, execution.Secret, secretSnapshots)
			credential := ""
			if isBaselineVendor(baseline, d.PackageName) {
				credential = vendorSecret(t, execution.Secret)
			}
			for _, previous := range credentials {
				require.True(t, credential == "" || credential != previous, "vendor secrets must be unique and rotate")
			}
			credentials[d.Name] = credential
			for _, value := range d.Secrets {
				require.Equal(t, "set", value)
			}
			if credential != "" {
				require.False(t, strings.Contains(sim.VendorInstructions(), credential), "summary must not expose secrets")
			}
		}
		require.Equal(t, len(expected), count)
		require.Contains(t, sim.VendorInstructions(), "site=vendor-demo")
		result, err := queries.Execute(f.Context, query.Request{Capability: "blocklist.read"})
		require.NoError(t, err)
		readable := 2 + countVendorReaders(expected) // one original firewall deliberately fails
		require.Equal(t, readable, result.Summary.OK)
		require.Equal(t, 1, result.Summary.Failed)
		for _, r := range result.Results {
			if r.Status != "ok" {
				continue
			}
			raw, err := json.Marshal(r.Data)
			require.NoError(t, err)
			require.Contains(t, string(raw), "items")
		}
		sim.Close()
		sim.Close()
		for _, address := range addresses {
			connection, err := net.DialTimeout("tcp", address, time.Second)
			if connection != nil {
				connection.Close()
			}
			require.Error(t, err, address)
		}
	}
}

func assertVendorSummary(t *testing.T, sim *demo.Simulation, d device.Device, entries []catalog.Entry) {
	t.Helper()
	for _, entry := range entries {
		if entry.Name != d.PackageName {
			continue
		}
		require.Equal(t, entry.Version, d.PackageVersion)
		require.Contains(t, sim.VendorInstructions(), d.Name)
		require.Contains(t, sim.VendorInstructions(), entry.Verification)
		for _, cap := range entry.Support.Capabilities {
			if cap.Kind == "mutation" {
				require.Contains(t, sim.VendorInstructions(), cap.ID)
			}
		}
		return
	}
	t.Fatal("vendor must come from the embedded catalog")
}

func vendorSecret(t *testing.T, secrets map[string]any) string {
	t.Helper()
	for _, field := range []string{"password", "token", "api_token", "app_secret", "api_secret", "secret_key", "sk"} {
		if value, ok := secrets[field].(string); ok {
			require.True(t, len(value) >= 32, "mock secrets must be randomly generated")
			return value
		}
	}
	t.Fatal("missing mock secret")
	return ""
}

type vendorBaseline struct {
	Package string `json:"package"`
	Name    string `json:"name"`
	Vendor  string `json:"vendor"`
}

func readVendorBaseline(t *testing.T) []vendorBaseline {
	t.Helper()
	raw, err := os.ReadFile("testdata/r13f-vendors.json")
	require.NoError(t, err)
	var baseline []vendorBaseline
	require.NoError(t, json.Unmarshal(raw, &baseline))
	require.NotEmpty(t, baseline)
	return baseline
}

func allDemoDevices(t *testing.T, ctx context.Context, devices *device.Service) []device.Device {
	t.Helper()
	items := []device.Device{}
	for number := 1; ; number++ {
		page, err := devices.List(ctx, device.Filter{Page: number, PageSize: 100})
		require.NoError(t, err)
		items = append(items, page.Items...)
		if len(items) == page.Total {
			return items
		}
		require.NotEmpty(t, page.Items, "pagination must advance")
		require.Less(t, len(items), page.Total)
	}
}

func isBaselineVendor(baseline []vendorBaseline, name string) bool {
	for _, old := range baseline {
		if old.Package == name {
			return true
		}
	}
	return false
}
func assertBaselineVendor(t *testing.T, baseline []vendorBaseline, d device.Device, spec *mock.DemoDeviceSpec) {
	t.Helper()
	for _, old := range baseline {
		if old.Package != d.PackageName {
			continue
		}
		// R16a normalizes display names; technical package identity and labels stay stable.
		require.NotEmpty(t, d.Name)
		require.Equal(t, old.Vendor, d.Labels["vendor"])
		require.Equal(t, "vendor-demo", d.Labels["site"])
		require.True(t, spec.Probe)
	}
}

func baselineAddress(t *testing.T, d device.Device) string {
	t.Helper()
	address, err := url.Parse(d.Config["base_url"].(string))
	require.NoError(t, err)
	require.Equal(t, "127.0.0.1", address.Hostname())
	require.NotContains(t, []string{"8080", "8081", "8082", "8083"}, address.Port())
	return address.Host
}
func countVendorReaders(entries map[string]catalog.Entry) int {
	count := 0
	for _, entry := range entries {
		for _, capability := range entry.Support.Capabilities {
			if capability.ID == "blocklist.read" {
				count++
			}
		}
	}
	return count
}

// Compare whole secret sets, not a fixed list of field names: future builders
// may use different credential keys. Auth-none specs may have no secrets.
func assertSecretRotation(t *testing.T, name string, secrets map[string]any, previous map[string]string) {
	t.Helper()
	if len(secrets) == 0 {
		return
	}
	raw, err := json.Marshal(secrets)
	require.NoError(t, err)
	for _, old := range previous {
		require.True(t, string(raw) != old, "each mock must have unique credentials and rotate them on restart")
	}
	previous[name] = string(raw)
}
