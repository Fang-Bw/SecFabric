package change_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func customTarget(t *testing.T, schema string) *fixture {
	t.Helper()
	f := setup(t, testutil.Setup(t))
	path := testutil.PackageCopy(t, func(files map[string][]byte) {
		files["package.yaml"] = bytes.Replace(files["package.yaml"], []byte("version: "+testutil.PackageVersion(t)), []byte("version: 2.0.0"), 1)
		files["capabilities.yaml"] = append(files["capabilities.yaml"], []byte(fmt.Sprintf(`
  - capability: x-secfabric.response
    steps: [{id: inspect, operation: system.info}]
    verify: {operation: system.info, assert: 'true'}
    rollback: [{id: undo, operation: system.info}]
    output: {applied: true}
definitions:
  - id: x-secfabric.response
    kind: mutation
    risk: L1
    title: {en: Custom response, zh: 自定义响应}
    input: %s
    output: {type: object}
`, schema))...)
	})
	_, err := registry.New(f.DB, f.Auth, true).Import(f.Context, path)
	require.NoError(t, err)
	_, err = f.devices.Switch(f.Context, f.id, device.SwitchInput{PackageName: "demo-firewall", PackageVersion: "2.0.0"})
	require.NoError(t, err)
	return f
}

func TestAnnotatedTargetsCannotBypassProtection(t *testing.T) {
	for _, tc := range []struct{ name, schema, input, code string }{
		{"address", `{type: object, properties: {address: {type: string, x-sf-target: ip-or-cidr}}}`, `{"address":"192.0.2.8"}`, "SF_GUARD_PROTECTED"},
		{"array last element", `{type: object, properties: {targets: {type: array, items: {type: string}, x-sf-target: ip-or-cidr}}}`, `{"targets":["203.0.113.1","192.0.2.8"]}`, "SF_GUARD_PROTECTED"},
		{"nested domain", `{type: object, properties: {destination: {type: object, properties: {names: {type: array, items: {type: string}, x-sf-target: domain}}}}}`, `{"destination":{"names":["safe.invalid","Sub.Example.COM."]}}`, "SF_GUARD_PROTECTED"},
		{"nested object array", `{type: object, properties: {targets: {type: array, items: {type: object, properties: {address: {type: string, x-sf-target: ip}}}}}}`, `{"targets":[{"address":"192.0.2.8"}]}`, "SF_GUARD_PROTECTED"},
		{"invalid second element", `{type: object, properties: {targets: {type: array, items: {type: string}, x-sf-target: ip}}}`, `{"targets":["203.0.113.1","127.0.0.1"]}`, "SF_GUARD_TARGET"},
		{"default", `{type: object, properties: {address: {type: string, default: '192.0.2.8', x-sf-target: ip}}}`, `{}`, "SF_GUARD_PROTECTED"},
		{"host rejects CIDR", `{type: object, properties: {address: {type: string, x-sf-target: host}}}`, `{"address":"203.0.113.0/24"}`, "SF_GUARD_TARGET"},
		{"domain rejects IP literal", `{type: object, properties: {address: {type: string, x-sf-target: domain}}}`, `{"address":"192.0.2.8"}`, "SF_GUARD_TARGET"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := customTarget(t, tc.schema)
			for _, entry := range []change.ProtectedInput{{Kind: "ip", Value: "192.0.2.8", Reason: "protected resolver"}, {Kind: "domain", Value: "example.com", Reason: "protected domain"}} {
				_, err := f.s.SaveProtected(f.Context, 0, entry)
				require.NoError(t, err)
			}
			r := f.request("")
			r.Capability, r.DryRun = "x-secfabric.response", true
			r.Input = nil
			require.NoError(t, json.Unmarshal([]byte(tc.input), &r.Input))
			_, err := f.s.Create(f.Context, r)
			var safe *auth.Error
			require.ErrorAs(t, err, &safe)
			require.Equal(t, tc.code, safe.Code)
		})
	}
}

func TestOpaqueTargetRequiresApprovalDespiteRecoveryBinding(t *testing.T) {
	f := customTarget(t, `{type: object, properties: {agent: {type: string, x-sf-target: opaque}}, required: [agent]}`)
	r := f.request("")
	r.Capability, r.Input = "x-secfabric.response", map[string]any{"agent": "fake-agent-42"}
	c, err := f.s.Create(f.Context, r)
	require.NoError(t, err)
	require.Equal(t, "L2", c.Risk)
	require.Equal(t, "pending_approval", c.Status)
	raw, err := json.Marshal(c.Plan)
	require.NoError(t, err)
	require.Contains(t, string(raw), "opaque_target")
}
