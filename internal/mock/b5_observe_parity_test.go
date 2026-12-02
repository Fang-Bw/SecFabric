package mock_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// These cases used to fail before reaching the recorder. Full output equality
// is deliberately not required: native JSON and RPC projections may differ.
func TestB5ObserveR13hRecoveredReferenceCalls(t *testing.T) {
	paths := b5ObservePackages(t)
	for _, service := range []string{"ctyun__accessone", "wazuh__siem", "openinfra__openstack-yoga_2022-1", "api7__enterprise_v3-10-2"} {
		t.Run(service, func(t *testing.T) {
			b5ObserveCheckRecoveredCalls(t, paths[service], service)
		})
	}
}

func b5ObserveCheckRecoveredCalls(t *testing.T, directory, service string) {
	t.Helper()
	var report struct {
		ReferenceUnchanged bool `json:"referenceUnchanged"`
		Cases              []struct {
			Name      string `json:"name"`
			Status    string `json:"status"`
			Reference struct {
				Requests []json.RawMessage `json:"requests"`
			} `json:"reference"`
		} `json:"cases"`
	}
	b5ObserveReadJSON(t, filepath.Join(directory, "tests", "parity", "report.json"), &report)
	require.True(t, report.ReferenceUnchanged)
	require.NotEmpty(t, report.Cases)
	for _, c := range report.Cases {
		if b5ObserveAPI7Unavailable(service, c.Name) {
			continue
		}
		t.Run(c.Name, func(t *testing.T) {
			require.Contains(t, []string{"passed", "different"}, c.Status)
			require.NotEmpty(t, c.Reference.Requests, "the real reference must reach the recorder")
		})
	}
}

func b5ObserveAPI7Unavailable(service, name string) bool {
	if service != "api7__enterprise_v3-10-2" {
		return false
	}
	switch name {
	case "audit_logs.export", "ca_certificates.list", "certificate_key.validate", "certificates.list", "consumer_credentials.list", "secret_providers.list", "tokens.list":
		return true
	}
	return false
}

func TestB5ObserveR13hFixturesDeclareOfflinePreparation(t *testing.T) {
	for service, directory := range b5ObservePackages(t) {
		t.Run(service, func(t *testing.T) {
			files, err := filepath.Glob(filepath.Join(directory, "tests", "parity", "*.json"))
			require.NoError(t, err)
			b5ObserveCheckFixturePreparation(t, files)
		})
	}
}

func b5ObserveCheckFixturePreparation(t *testing.T, files []string) {
	t.Helper()
	for _, path := range files {
		if filepath.Base(path) == "report.json" {
			continue
		}
		t.Run(filepath.Base(path), func(t *testing.T) {
			b5ObserveCheckPreparedFixture(t, path)
		})
	}
}

func b5ObserveCheckPreparedFixture(t *testing.T, path string) {
	t.Helper()
	var fixture struct {
		ReferenceUnavailable string `json:"referenceUnavailable"`
		Reference            struct {
			EndpointBindings    map[string]string `json:"endpointBindings"`
			RuntimeDependencies map[string]string `json:"runtimeDependencies"`
		} `json:"reference"`
	}
	b5ObserveReadJSON(t, path, &fixture)
	if fixture.ReferenceUnavailable != "" {
		return
	}
	require.NotEmpty(t, fixture.Reference.EndpointBindings, "recording addresses must be declared explicitly")
	require.NotEmpty(t, fixture.Reference.RuntimeDependencies["@chaitin-ai/octobus-sdk"])
	for dependency, version := range fixture.Reference.RuntimeDependencies {
		require.Regexp(t, `^\d+\.\d+\.\d+$`, version, dependency)
	}
}

func b5ObserveReadJSON(t *testing.T, path string, value any) {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, value))
}

func TestB5ObserveTC3ParitySignaturesAreVerified(t *testing.T) {
	var report struct {
		Cases []struct {
			Name   string `json:"name"`
			Proofs []struct {
				Algorithm      string `json:"algorithm"`
				ReferenceValid bool   `json:"referenceValid"`
				SFPValid       bool   `json:"sfpValid"`
			} `json:"signatureProofs"`
		} `json:"cases"`
	}
	path := filepath.Join(b5ObservePackages(t)["tencent__ssl"], "tests", "parity", "report.json")
	b5ObserveReadJSON(t, path, &report)
	require.NotEmpty(t, report.Cases)
	for _, c := range report.Cases {
		t.Run(c.Name, func(t *testing.T) {
			require.Len(t, c.Proofs, 1, "both captured signatures must be independently verified")
			require.Equal(t, "tencent-tc3-hmac-sha256", c.Proofs[0].Algorithm)
			require.True(t, c.Proofs[0].ReferenceValid)
			require.True(t, c.Proofs[0].SFPValid)
		})
	}
}
