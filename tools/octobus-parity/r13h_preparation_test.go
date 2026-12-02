package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func writePreparationFile(t *testing.T, root, path, data string) string {
	t.Helper()
	path = filepath.Join(root, filepath.FromSlash(path))
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0700))
	require.NoError(t, os.WriteFile(path, []byte(data), 0600))
	return path
}

func TestR13hWorkspaceRuntimeBuildStaysOfflineAndInsideSandbox(t *testing.T) {
	if runtime.GOOS != "darwin" {
		return
	}
	work := t.TempDir()
	path := writePreparationFile(t, work, "reference/sdk/package.json", `{"name":"independent-workspace-helper","version":"1.0.0","main":"dist/index.js","scripts":{"build":"node build.cjs"}}`)
	writePreparationFile(t, work, "reference/sdk/build.cjs", `const fs=require('fs'); const net=require('net'); if(process.env.npm_config_offline!=='true' || process.env.npm_config_legacy_peer_deps!=='true') process.exit(2); const socket=net.connect({host:'192.0.2.1',port:9}); socket.on('connect',()=>process.exit(3)); socket.on('error',e=>{if(e.code!=='EPERM' && e.code!=='EACCES')process.exit(4);fs.mkdirSync('dist',{recursive:true});fs.writeFileSync('dist/index.js','module.exports = 42;');});`)
	t.Setenv("npm_config_cache", filepath.Join(work, "npm-cache"))
	prepared := map[string]map[string]string{"fixture": {"workspace:independent-workspace-helper": "sdk"}}
	err := buildReferenceWorkspaces(context.Background(), work, prepared)
	require.NoError(t, err)
	require.FileExists(t, filepath.Join(filepath.Dir(path), "dist/index.js"))
	service := filepath.Join(work, "service")
	writePreparationFile(t, service, "package.json", `{"private":true,"dependencies":{"independent-workspace-helper":"file:`+filepath.Dir(path)+`"}}`)
	require.NoError(t, runOfflineWorkspaceNPM(context.Background(), service, "install", "--ignore-scripts", "--package-lock=false", "--no-audit", "--no-fund"))
	info, err := os.Lstat(filepath.Join(service, "node_modules", "independent-workspace-helper"))
	require.NoError(t, err)
	require.True(t, info.IsDir(), "reference runtime import drops symlinks; workspace dependencies must be installed as directories")
}

func TestR13hPreparationPinsDeclaredRangesAndResolvesWorkspaceLocally(t *testing.T) {
	work := t.TempDir()
	path := writePreparationFile(t, work, "reference/services/fixture/package.json", `{"name":"fixture","dependencies":{"local-helper":"workspace:^","registry-helper":"^1.0.0"}}`)
	workspace := writePreparationFile(t, work, "reference/sdk/package.json", `{"name":"local-helper","version":"1.2.3","dependencies":{"registry-helper":"^1.0.0"},"devDependencies":{"registry-helper":"~1.0.0"}}`)
	cases := []Case{{Reference: Call{Service: "fixture", RuntimeDependencies: map[string]string{"registry-helper": "1.3.0"}}}}
	prepared, err := prepareReferenceDependencies(work, cases)
	require.NoError(t, err)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	var manifest map[string]any
	require.NoError(t, json.Unmarshal(data, &manifest))
	deps := manifest["dependencies"].(map[string]any)
	require.Equal(t, "1.3.0", deps["registry-helper"])
	require.Equal(t, "file:"+filepath.Join(work, "reference", "sdk"), deps["local-helper"])
	require.Equal(t, "sdk", prepared["fixture"]["workspace:local-helper"])
	local, err := readManifest(workspace)
	require.NoError(t, err)
	require.Equal(t, "1.3.0", local["dependencies"].(map[string]any)["registry-helper"])
	require.Equal(t, "1.3.0", local["devDependencies"].(map[string]any)["registry-helper"])
}

func TestR13hPreparationCarriesExternalRelativeFilesWithoutChangingSource(t *testing.T) {
	work := t.TempDir()
	writePreparationFile(t, work, "reference/services/fixture/package.json", `{"name":"fixture","version":"1.0.0","type":"module","bin":{"fixture":"bin/run.js"}}`)
	writePreparationFile(t, work, "reference/services/fixture/service.json", `{"name":"fixture"}`)
	main := "import { read } from '../../scripts/helper.js';\nread();\n"
	writePreparationFile(t, work, "reference/services/fixture/bin/run.js", main)
	helper := "export function read() { return 'independent test data'; }\n"
	writePreparationFile(t, work, "reference/services/scripts/helper.js", helper)
	prepared, err := prepareReferenceDependencies(work, []Case{{Reference: Call{Service: "fixture"}}})
	require.NoError(t, err)
	require.Equal(t, "bundles/fixture//services/fixture", prepared["fixture"]["import-root"])
	for path, want := range map[string]string{"services/scripts/helper.js": helper, "services/fixture/bin/run.js": main} {
		data, err := os.ReadFile(filepath.Join(work, "bundles", "fixture", path))
		require.NoError(t, err)
		require.Equal(t, want, string(data))
		original, err := os.ReadFile(filepath.Join(work, "reference", path))
		require.NoError(t, err)
		require.Equal(t, want, string(original))
	}
}

func TestR13hPreparationRejectsMissingWorkspaceAndEscapingImports(t *testing.T) {
	for _, tc := range []struct{ dependency, source string }{
		{`{"missing-helper":"workspace:^"}`, ""},
		{`{}`, "import '../../../outside.js';"},
	} {
		work := t.TempDir()
		writePreparationFile(t, work, "reference/services/fixture/package.json", `{"name":"fixture","dependencies":`+tc.dependency+`}`)
		writePreparationFile(t, work, "reference/services/fixture/source.js", tc.source)
		_, err := prepareReferenceDependencies(work, []Case{{Reference: Call{Service: "fixture"}}})
		require.Error(t, err)
	}
}
