package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestR13hPrepareDependenciesFillsDedicatedOfflineCacheWithoutScripts(t *testing.T) {
	work := t.TempDir()
	manifest := `{"name":"independent-parity-helper","version":"1.2.3","scripts":{"install":"node -e \"require('fs').writeFileSync(process.env.PARITY_SCRIPT_MARKER, 'bad')\""}}`
	var archive bytes.Buffer
	gzipWriter := gzip.NewWriter(&archive)
	tarWriter := tar.NewWriter(gzipWriter)
	require.NoError(t, tarWriter.WriteHeader(&tar.Header{Name: "package/package.json", Mode: 0600, Size: int64(len(manifest))}))
	_, err := tarWriter.Write([]byte(manifest))
	require.NoError(t, err)
	require.NoError(t, tarWriter.Close())
	require.NoError(t, gzipWriter.Close())
	var hits atomic.Int32
	server := httptest.NewUnstartedServer(nil)
	server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path == "/helper.tgz" {
			_, _ = w.Write(archive.Bytes())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"name": "independent-parity-helper", "dist-tags": map[string]string{"latest": "1.2.3"}, "versions": map[string]any{"1.2.3": map[string]any{"name": "independent-parity-helper", "version": "1.2.3", "dist": map[string]string{"tarball": server.URL + "/helper.tgz"}}}})
	})
	server.Start()
	defer server.Close()
	pkg := filepath.Join(work, "fixture")
	writePreparationFile(t, pkg, "tests/parity/read.json", `{"name":"read","sourceRef":"octobus@1234567:services/fixture#Read","reference":{"service":"fixture","method":"fixture.Service/Read","runtimeDependencies":{"independent-parity-helper":"1.2.3"}},"sfp":{"operation":"read"},"upstream":[{"method":"GET","path":"/","body":{}}]}`)
	cache := filepath.Join(work, "npm-cache")
	marker := filepath.Join(work, "script-ran")
	env := append(os.Environ(), "npm_config_registry="+server.URL, "PARITY_SCRIPT_MARKER="+marker, "GOTOOLCHAIN=local", "GOFLAGS=-p=2")
	command := exec.Command("go", "run", ".", "-prepare-deps", "-npm-cache", cache, pkg)
	command.Env = env
	output, err := command.CombinedOutput()
	require.NoError(t, err, "%s", output)
	require.Positive(t, hits.Load())
	require.DirExists(t, filepath.Join(cache, "_cacache"))
	require.NoFileExists(t, marker)
	server.Close()
	install := filepath.Join(work, "offline-install")
	writePreparationFile(t, install, "package.json", `{"private":true,"dependencies":{"independent-parity-helper":"1.2.3"}}`)
	command = exec.Command("npm", "install", "--offline", "--ignore-scripts", "--no-audit", "--no-fund", "--cache", cache)
	command.Dir, command.Env = install, env
	output, err = command.CombinedOutput()
	require.NoError(t, err, "%s", output)
	require.FileExists(t, filepath.Join(install, "node_modules", "independent-parity-helper", "package.json"))
	require.NoFileExists(t, marker)
	if runtime.GOOS != "darwin" {
		return
	}
	// Reference lockfiles can point at a different registry from the dedicated
	// prepared cache. Install the declared manifest without those stale URLs.
	workspace := filepath.Join(work, "reference", "sdk")
	writePreparationFile(t, workspace, "package.json", `{"private":true,"dependencies":{"independent-parity-helper":"1.2.3"}}`)
	lock, err := os.ReadFile(filepath.Join(install, "package-lock.json"))
	require.NoError(t, err)
	writePreparationFile(t, workspace, "package-lock.json", strings.ReplaceAll(string(lock), "/helper.tgz", "/uncached.tgz"))
	t.Setenv("npm_config_cache", cache)
	t.Setenv("npm_config_registry", server.URL)
	err = buildReferenceWorkspaces(context.Background(), work, map[string]map[string]string{"fixture": {"workspace:helper": "sdk"}})
	require.NoError(t, err)
}
