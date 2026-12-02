package flocks

import (
	"github.com/stretchr/testify/require"
	"os"
	"path/filepath"
	"testing"
)

func TestStaticExtractionConstantsCallsAndDictionaries(t *testing.T) {
	source := `NAMESPACE = "public"
API = f"/api/v1/namespaces/{NAMESPACE}"
async def get(params):
 return await _call("GET", f"{API}/groups/{params.get('uuid', '')}", params=query, action="get_group")
async def add(params):
 return await _call("POST", f"{API}/groups", json={"obj": body}, action="create_group")
ACTION_SPECS = {
 "list_sites": ("GET", "/sites", None),
 "delete_site": ActionSpec("DELETE", "/sites/{id}", required=["id"]),
}
async def unknown(params):
 return await _call("GET", f"{API}/{dynamic()}", action="dynamic")
`
	found := extract(source)
	require.Equal(t, "/api/v1/namespaces/public/groups/{uuid}", found["get_group"].Path)
	require.Equal(t, "obj", found["create_group"].BodyMode)
	require.Equal(t, "GET", found["list_sites"].Method)
	require.Equal(t, "/sites/{id}", found["delete_site"].Path)
	require.NotEmpty(t, found["dynamic"].Problem)
}
func TestAFStaticActionsHaveIndependentInventoryCoverage(t *testing.T) {
	for _, version := range []string{"48", "85"} {
		t.Run(version, func(t *testing.T) {
			dir := filepath.Join(referenceDir(t, false), "sangfor_af_v8_0_"+version)
			files, err := filepath.Glob(filepath.Join(dir, "*.py"))
			require.NoError(t, err)
			require.Len(t, files, 1)
			b, err := os.ReadFile(files[0])
			require.NoError(t, err)
			found := extract(string(b))
			actions, err := readActions(dir)
			require.NoError(t, err)
			total, covered := len(actions), 0
			for action := range actions {
				if e, ok := found[action]; ok && e.Problem == "" {
					covered++
				}
			}
			require.GreaterOrEqual(t, float64(covered)/float64(total), .80, "%d/%d", covered, total)
			require.Equal(t, "/api/v1/namespaces/public/systemversion", found["get_system_version"].Path)
			require.Equal(t, "/api/v1/namespaces/public/ipgroups/{uuid}", found["update_ipgroup"].Path)
			t.Logf("source actions=%d extracted=%d", total, covered)
		})
	}
}

func TestStaticExtractorDoesNotInventUnresolvedFStringParameters(t *testing.T) {
	source := `API = "/v1"
async def dynamic(params):
 return await _call("DELETE", f"{API}/entries/{url_param}", action="delete_dynamic")
`
	require.NotEmpty(t, extract(source)["delete_dynamic"].Problem)
}

func TestStaticExtractorResolvesLocalParameterAliases(t *testing.T) {
	source := `API = "/v1"
async def remove(params):
 uuid = params.get("uuid", "")
 return await _call("DELETE", f"{API}/groups/{uuid}", action="delete_group")
async def batch(params):
 items = params.get("items", [])
 return await _call("POST", f"{API}/groups", json=items, action="batch_create")
`
	found := extract(source)
	require.Empty(t, found["delete_group"].Problem)
	require.Equal(t, "/v1/groups/{uuid}", found["delete_group"].Path)
	require.Equal(t, "items", found["batch_create"].BodyMode)
}

func TestStaticExtractorIgnoresCommentsDocstringsAndConcatenatedPaths(t *testing.T) {
	source := `# _call("GET", "/comment", action="comment")
"""_call("GET", "/docstring", action="docstring")"""
async def run(params):
 return await _call("GET", "/prefix" + params.get("suffix"), action="dynamic_concat")
`
	found := extract(source)
	require.NotContains(t, found, "comment")
	require.NotContains(t, found, "docstring")
	require.NotEmpty(t, found["dynamic_concat"].Problem)
}

func TestStaticExtractorRejectsReassignedAliasesAndMultiRequestActions(t *testing.T) {
	source := `API = "/v1"
async def changed(params):
 uuid = params.get("uuid", "")
 uuid = transform(uuid)
 return await _call("GET", f"{API}/groups/{uuid}", action="changed")
async def conditional(params):
 if params.get("write"):
  return await _call("POST", "/same", json=body, action="same")
 return await _call("GET", "/same", action="same")
`
	found := extract(source)
	require.NotEmpty(t, found["changed"].Problem)
	require.NotEmpty(t, found["same"].Problem)
}
