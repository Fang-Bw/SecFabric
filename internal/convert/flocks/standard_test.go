package flocks

import (
	"context"
	"encoding/json"
	"fmt"
	conv "github.com/JimWen/secfabric/internal/convert"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const syntheticHub = "testdata/hub/chaitin_safeline_waf_v1_0_0"

func TestStandardOutputDoesNotCopySourceText(t *testing.T) {
	p, r, err := (Converter{}).Convert(context.Background(), conv.Source{Path: syntheticHub}, conv.Options{})
	require.NoError(t, err)
	for name, data := range p.Files {
		require.NotContains(t, strings.ToLower(string(data)), "source_text_sentinel", name)
		require.NotContains(t, name, "CONVERSION_REPORT")
		require.NotContains(t, name, "conversion-report")
		require.False(t, strings.HasPrefix(name, "tests/live/"), name)
	}
	require.Equal(t, "flocks@"+Commit+":.flocks/flockshub/plugins/tools/device/chaitin_safeline_waf_v1_0_0", p.Metadata.Source.Ref)
	require.Equal(t, "GET /v1/widgets", p.Operations[0].Title["en"])
	require.Equal(t, p.Metadata.Source.Ref+"#fixture_api_catalog.GET /v1/widgets", p.Operations[0].SourceRef)
	out := filepath.Join(t.TempDir(), "package")
	require.NoError(t, conv.Write(context.Background(), p, r, out, false))
	require.FileExists(t, filepath.Join(out, "package.yaml"))
	require.NoDirExists(t, filepath.Join(out, "upstream"))
	_, v := pkgspec.Load(out)
	require.Empty(t, v.Errors)
	require.NoError(t, os.WriteFile(filepath.Join(out, "sentinel"), []byte("old"), 0600))
	require.Error(t, conv.Write(context.Background(), p, r, out, false))
	require.FileExists(t, filepath.Join(out, "sentinel"))
	require.NoError(t, conv.Write(context.Background(), p, r, out, true))
	require.NoFileExists(t, filepath.Join(out, "sentinel"))
}

func TestSyntheticMultiHandlerTablesAndGapAttribution(t *testing.T) {
	p, r, err := (Converter{}).Convert(context.Background(), conv.Source{Path: "testdata/builtin/device/ngsoc_v4_15_1"}, conv.Options{})
	require.NoError(t, err)
	require.Len(t, p.Operations, 2)
	require.Equal(t, 4, r.Summary.SourceEntries)
	require.Equal(t, 2, r.Summary.Converted)
	require.Equal(t, 1, r.Summary.Gaps[conv.ProtocolGap])
	require.Equal(t, 2, r.Summary.Gaps[conv.ConverterGap]) // route plus documented prefix limitation
	for id, path := range map[string]string{"alpha.list": "/api/v1/widgets", "beta.list": "/api/v1/reports"} {
		op, ok := p.Operation(id)
		require.True(t, ok)
		require.Equal(t, path, op.Request.Path)
	}
}

func TestSyntheticAuthenticationModesRunOffline(t *testing.T) {
	data, err := os.ReadFile("testdata/auth-modes.json")
	require.NoError(t, err)
	var modes []struct {
		Plugin, Auth string
		Builtin      bool
	}
	require.NoError(t, json.Unmarshal(data, &modes))
	for _, mode := range modes {
		t.Run(mode.Plugin+fmt.Sprint(mode.Builtin), func(t *testing.T) {
			ref := "flocks@" + Commit + ":.flocks/flockshub/plugins/tools/device/fixture"
			if mode.Builtin {
				ref = "flocks@" + Commit + ":.flocks/plugins/tools/device/fixture"
			}
			p := conv.NewPackage("synthetic-auth", "fixture", "fixture", "flocks", ref)
			info := provider{}
			keys := []string{"username", "password", "api_token", "token", "secret_id", "secret_key", "ak", "sk", "app_id", "app_secret", "api_key", "secret", "apikey", "query_apikey", "access_token"}
			for _, key := range keys {
				storage := "secret"
				if key == "username" && (strings.HasPrefix(mode.Plugin, "onesig") || mode.Plugin == "qingteng-v3-4-1-66" || mode.Plugin == "sangfor-sip-v92") {
					storage = "config"
				}
				info.Credentials = append(info.Credentials, credentialField{Key: key, Storage: storage, Required: key != "ak" && key != "sk"})
			}
			info.Credentials = append(info.Credentials, credentialField{Key: "org_id", Default: "fixture"}, credentialField{Key: "platform_name", Default: "fixture"})
			p.Connector.Credentials = credentials(info)
			r := &conv.Report{Converter: "flocks", Source: ref}
			if !mode.Builtin || !builtinAuth(p, r, mode.Plugin) {
				auth(p, r, mode.Plugin)
			}
			require.Equal(t, mode.Auth, p.Connector.Auth.Type)
			entry := endpoint{Action: "fixture.list", Method: "GET", Path: "/fixture/items", Kind: "readonly", Query: true}
			if mode.Plugin == "chaitin-muyun" {
				entry.Method = "POST"
				entry.Path = "/rpc"
				entry.BodyMode = "muyun"
			}
			if mode.Plugin == "secgate3600" {
				entry.Method = "POST"
				entry.Path = "/v1.0/rest/"
				entry.BodyMode = "secgate"
			}
			appendOperation(p, r, entry, mode.Plugin, map[string]int{}, map[string]string{})
			p.Probe = pkgspec.Probe{Operation: p.Operations[0].ID, Input: generatedProbeInput(p, p.Operations[0].ID), Assert: "result.status == 200"}
			_, err = conv.Finalize(context.Background(), p, r)
			require.NoError(t, err)
		})
	}
}
