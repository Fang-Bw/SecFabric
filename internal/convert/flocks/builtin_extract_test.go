package flocks

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuiltinInventoryIncludesSiblingToolsAndScopesRepeatedActions(t *testing.T) {
	tools, err := builtinTools(filepath.Join(referenceDir(t, true), "sangfor_edr_webcli"))
	require.NoError(t, err)
	names := []string{}
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	require.Contains(t, names, "sangfor_edr_asset_inventory")
	tools, err = builtinTools(filepath.Join(referenceDir(t, true), "sangfor_xdr_v2_2"))
	require.NoError(t, err)
	for _, item := range builtinInventory(tools) {
		if item.action == "list" {
			require.Equal(t, item.tool.Name+".list", item.key)
		}
	}
}
func TestBuiltinStaticPathsRejectComputedRoutes(t *testing.T) {
	for _, s := range []string{`"/prefix" + suffix()`, `f"/prefix/{unknown}"`, `lambda p: f"/prefix/{choose(p)}"`} {
		_, problem := builtinStaticPath(s, "")
		require.NotEmpty(t, problem, s)
	}
	for _, tt := range []struct{ source, path string }{
		{`lambda p: f"/external/api/items/{p['os_type']}"`, "/external/api/items/{os_type}"},
		{`lambda p: f"/external/api/items/{_quote_param(p, 'jobId')}"`, "/external/api/items/{jobId}"},
	} {
		path, problem := builtinStaticPath(tt.source, "")
		require.Empty(t, problem)
		require.Equal(t, tt.path, path)
	}
}
func TestBuiltinNGSOCAndStaticBodyContracts(t *testing.T) {
	dirs := map[string]string{"ngsoc_v4_15_1": "ngsoc.handler.py", "sangfor_xdr_v2_2": "sangfor_xdr.handler.py"}
	for plugin, file := range dirs {
		dir := filepath.Join(referenceDir(t, true), plugin)
		raw, err := os.ReadFile(filepath.Join(dir, file))
		require.NoError(t, err)
		source := string(raw)
		tools, err := builtinTools(dir)
		require.NoError(t, err)
		for _, item := range builtinInventory(tools) {
			e := builtinEndpoint(plugin, source, map[string]string{file: source}, item)
			if item.action == "alarm_ticket_state_update" {
				require.Equal(t, "/api/v1/alarms/ticket-state/{ticket-id}", e.Path)
				require.Equal(t, "PUT", e.Method)
			}
			if item.action == "isolate_list" {
				require.Equal(t, "object", e.BodyMode)
			}
		}
	}
}

func TestBuiltinMultiFileDelegationAndCollectionSections(t *testing.T) {
	for _, tt := range []struct{ plugin, tool, action, path string }{
		{"qingteng_v3_4_1_66", "qingteng_fastjob", "task_list", "/external/api/fastjob/task/list"},
		{"sangfor_edr_webcli", "sangfor_edr_dashboard", "agent_overview", "/launch.php"},
		{"sangfor_edr_webcli", "sangfor_edr_advanced_threat", "warning_logs", "/api/edrgoweb/v1/advthreats/querywarninglogs"},
	} {
		t.Run(tt.tool, func(t *testing.T) {
			dir := filepath.Join(referenceDir(t, true), tt.plugin)
			files, err := filepath.Glob(filepath.Join(dir, "*.py"))
			require.NoError(t, err)
			sources := map[string]string{}
			for _, file := range files {
				b, err := os.ReadFile(file)
				require.NoError(t, err)
				sources[filepath.Base(file)] = string(b)
			}
			tools, err := builtinTools(dir)
			require.NoError(t, err)
			found := false
			for _, item := range builtinInventory(tools) {
				if item.tool.Name != tt.tool || item.action != tt.action {
					continue
				}
				found = true
				e := builtinEndpoint(tt.plugin, sources[item.tool.Handler.File], sources, item)
				require.Empty(t, e.Problem)
				require.Equal(t, tt.path, e.Path)
			}
			require.True(t, found, "missing callable section/action")
		})
	}
}

func TestBuiltinBinaryGapAttribution(t *testing.T) {
	category, gap, _ := endpointGap(endpoint{Problem: "binary response projection requires base64 metadata conversion"}, "skyeye")
	require.Equal(t, "response", category)
	require.Equal(t, "converter-gap", gap)
	tools, err := builtinTools(filepath.Join(referenceDir(t, true), "onesandbox_v3"))
	require.NoError(t, err)
	raw, err := os.ReadFile(filepath.Join(referenceDir(t, true), "onesandbox_v3/onesandbox.handler.py"))
	require.NoError(t, err)
	for _, item := range builtinInventory(tools) {
		if item.action != "upload_file" && item.action != "download_file_report" {
			continue
		}
		e := builtinEndpoint("onesandbox_v3", string(raw), nil, item)
		_, gap, _ := endpointGap(e, "onesandbox-v3")
		require.Equal(t, "protocol-gap", gap, item.action)
	}
}
