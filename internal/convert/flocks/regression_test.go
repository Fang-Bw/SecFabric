package flocks

import (
	"context"
	"path/filepath"
	"testing"

	conv "github.com/JimWen/secfabric/internal/convert"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/executor/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/schema"
	"github.com/stretchr/testify/require"
)

func TestStaticExtractorRejectsPartialLiteralsAndRepeatedCalls(t *testing.T) {
	for _, source := range []string{
		`API = "/v1" + environment()
async def run(params):
 return await _call("GET", f"{API}/items", action="edge")`,
		`async def run(params):
 return await _call("GET", "/prefix" + suffix(), action="edge")`,
		`async def run(params):
 await _call("POST", "/same", json=first, action="edge")
 return await _call("POST", "/same", json=second, action="edge")`,
		`def run(params):
 ident = params["id"] + suffix()
 return _call("GET", f"/items/{ident}", action="edge")`,
		`async def run(params):
 ident = params.get("id", "")
 ident += "/changed"
 return await _call("GET", f"/items/{ident}", action="edge")`,
	} {
		found := extract(source)
		require.NotEmpty(t, found["edge"].Problem, source)
	}
}

func TestStaticExtractorRejectsAugmentedAliasesAndDynamicActionNames(t *testing.T) {
	for _, source := range []string{
		`API = "/v1"
API += suffix()
async def run(params):
 return await _call("GET", f"{API}/items", action="edge")`,
		`async def run(params):
 ident = params["id"]
 ident += params["suffix"]
 return await _call("GET", f"/items/{ident}", action="edge")`,
	} {
		t.Run("alias", func(t *testing.T) { require.NotEmpty(t, extract(source)["edge"].Problem, source) })
	}
	for _, source := range []string{
		`async def run(params):
 return await _call("GET", "/items", action="edge" + suffix())`,
		`async def run(params):
 return await _call("GET", '/items?action="ghost"', action=dynamic())`,
	} {
		t.Run("action", func(t *testing.T) { require.Empty(t, extract(source), source) })
	}
}

func TestEveryStaticEntryPointIgnoresSourceDocumentation(t *testing.T) {
	source := `note = '_call("GET", "/not-code", action="not_code")'
"""
ACTION_SPECS = {
 "ghost": ("GET", "/ghost", None),
 "other": "/ghost",
 "rpc_alias": "Service.Ghost",
}

DOCUMENTED_API_METHODS: dict = {
 "/ghost": ["GET"],
}
"""
# _call("GET", "/ghost", action="comment")
async def real(params):
 return await _call("GET", "/real", action="real") # trailing comment
`
	found := extract(source)
	require.Len(t, found, 1)
	require.Equal(t, "/real", found["real"].Path)
	readStringDictionary(source, found)
	readDocumentedMethods(source, found)
	require.Len(t, found, 1)
	aliases := map[string]string{}
	readRPCAliases(source, aliases)
	require.Empty(t, aliases)
}

func TestDictionaryReadersRequireCompleteStringValues(t *testing.T) {
	source := `GET_ACTIONS = {
 "partial_path": "/prefix" + suffix(),
 "plain_path": "/safe", # documented endpoint
}
RPC_ACTIONS = {
 "partial_rpc": "Service.Prefix" + suffix(),
 "plain_rpc": "Service.Safe",
}`
	found := map[string]endpoint{}
	readStringDictionary(source, found)
	require.NotContains(t, found, "partial_path")
	require.Equal(t, "/safe", found["plain_path"].Path)
	aliases := map[string]string{}
	readRPCAliases(source, aliases)
	require.NotContains(t, aliases, "partial_rpc")
	require.Equal(t, "Service.Safe", aliases["plain_rpc"])
}

func TestPinnedHuorongRetainsBodyAndReadonlyConnectivity(t *testing.T) {
	p, r, err := (Converter{}).Convert(context.Background(), conv.Source{Path: filepath.Join(referenceDir(t, false), "huorong_edr_v1_0")}, conv.Options{})
	require.NoError(t, err)
	require.Equal(t, "sign", p.Connector.Auth.Type)
	require.Equal(t, 12, r.Summary.Converted)
	op, ok := p.Operation("group.create")
	require.True(t, ok)
	require.Equal(t, "mutation", op.Kind)
	require.NotNil(t, op.Request.Body)
	probe, ok := p.Operation(p.Probe.Operation)
	require.True(t, ok)
	require.Equal(t, "group.list", probe.ID)
	require.Equal(t, "readonly", probe.Kind)
	require.Equal(t, "L0", probe.Risk)
	server := mock.New([]pkgspec.MockRule{{Match: pkgspec.MockMatch{Method: "POST", Path: "/api/group/_create", BodyJSON: map[string]any{"group_name": "fixture-group", "parent_group": 7}}, Respond: pkgspec.MockResponse{Status: 200, Body: map[string]any{}}}})
	defer server.Close()
	engine := executor.New(executor.Options{})
	defer engine.Close()
	_, err = engine.Invoke(context.Background(), executor.Device{ID: "huorong-transport-fixture", PackageRef: p, Config: map[string]any{"base_url": server.URL, "tls_verify": true}, Secret: map[string]any{"secret_id": "fake-access", "secret_key": "fake-secret"}}, op.ID, map[string]any{"body": map[string]any{"group_name": "fixture-group", "parent_group": 7}})
	require.NoError(t, err)
	require.NoError(t, server.Verify())
}

func TestPinnedConnectivityUsesSyntheticInput(t *testing.T) {
	p, _, err := (Converter{}).Convert(context.Background(), conv.Source{Path: filepath.Join(referenceDir(t, false), "chaitin_dongjian_v2_8")}, conv.Options{})
	require.NoError(t, err)
	require.Equal(t, map[string]any{"query": map[string]any{}, "body": map[string]any{}}, p.Probe.Input)
}

func TestSyntheticConnectivityInputsSatisfyExtractedSchema(t *testing.T) {
	p, _, err := (Converter{}).Convert(context.Background(), conv.Source{Path: filepath.Join(referenceDir(t, false), "huaweicloud_waf_v39")}, conv.Options{})
	require.NoError(t, err)
	op, found := p.Operation(p.Probe.Operation)
	require.True(t, found)
	input, err := schema.Defaults(op.Input, p.Probe.Input)
	require.NoError(t, err)
	compiled, err := schema.Compile(op.Input)
	require.NoError(t, err)
	require.NoError(t, compiled.Validate(input), "published probe input must satisfy the extracted schema")
	require.Equal(t, map[string]any{}, p.Probe.Input["query"])
}

func TestT1AliasesAreVisibleWithoutDuplicatingCatalogOperations(t *testing.T) {
	p, r, err := (Converter{}).Convert(context.Background(), conv.Source{Path: filepath.Join(referenceDir(t, false), "chaitin_safeline_waf_v1_0_0")}, conv.Options{})
	require.NoError(t, err)
	require.Len(t, p.Operations, 82)
	require.Equal(t, 82, r.Summary.SourceEntries)
	id := authOperation(t, p, "GET", "/api/ACLRuleAPI")
	op, ok := p.Operation(id)
	require.True(t, ok)
	require.Contains(t, op.Tags, "source-action:acl_rules")
	require.Equal(t, "GET /api/ACLRuleAPI", op.Title["en"])
}
