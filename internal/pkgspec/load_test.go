package pkgspec

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func validFiles() map[string]string {
	return map[string]string{
		"interfaces.yaml":      "interfaces: [{operation: system.info, class: raw, fieldSource: none, status: confirmed}]",
		"package.yaml":         "apiVersion: secfabric.io/v1\nkind: Package\nmetadata: {name: test-device, version: 1.0.0, vendor: test, product: device, license: Apache-2.0, source: {kind: native}}\nspec: {engine: '>=0.1.0'}\n",
		"connector.yaml":       "transport: http\nhttp: {baseURL: '${config.base_url}'}\ncredentials: {type: object, properties: {password: {type: string, x-sf-secret: true}}}\nauth: {type: none}\n",
		"operations/main.yaml": "operations:\n- id: system.info\n  kind: readonly\n  risk: L0\n  input: {type: object}\n  request: {method: GET, path: /info}\n  response: {data: resp.body}\n",
		"tests/probe.yaml":     "probe: {operation: system.info, input: {}, assert: 'has(result.data.version)', versionExpr: result.data.version}\n",
		"README.md":            "# Test device\n",
	}
}
func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, data := range files {
		p := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0700))
		require.NoError(t, os.WriteFile(p, []byte(data), 0600))
	}
	return dir
}
func TestPackageDirectoryArchiveDigestAndWarnings(t *testing.T) {
	files := validFiles()
	files["ignored.txt"] = "ignored"
	dir := writeFiles(t, files)
	p, report := Load(dir)
	require.Empty(t, report.Errors)
	require.Len(t, report.Warnings, 1)
	require.Equal(t, "L0", p.Operations[0].Risk)
	dest := filepath.Join(t.TempDir(), "a.sfpkg")
	require.NoError(t, Pack(dir, dest))
	packed, r := Load(dest)
	require.Empty(t, r.Errors)
	require.Equal(t, p.Digest, packed.Digest)
	files["README.md"] += "changed"
	other, r := Load(writeFiles(t, files))
	require.Empty(t, r.Errors)
	require.NotEqual(t, p.Digest, other.Digest)
}
func TestPackageSemanticValidationLocations(t *testing.T) {
	for _, tc := range []struct{ name, file, old, new, code string }{
		{"api", "package.yaml", "secfabric.io/v1", "secfabric.io/v2", "schema"},
		{"kind", "package.yaml", "kind: Package", "kind: Other", "schema"},
		{"name", "package.yaml", "test-device", "BAD", "schema"},
		{"version", "package.yaml", "1.0.0", "1.0", "schema"},
		{"operation-id", "operations/main.yaml", "system.info", "System-Info", "schema"},
		{"risk", "operations/main.yaml", "risk: L0", "risk: L1", "risk"},
		{"mutation-case", "operations/main.yaml", "kind: readonly\n  risk: L0", "kind: mutation", "coverage"},
		{"secret", "operations/main.yaml", "resp.body", "\"secret['password']\"", "expression"},
		{"syntax", "operations/main.yaml", "resp.body", "unregistered(resp.body)", "expression"},
		{"stage", "operations/main.yaml", "resp.body", "auth.token", "expression"},
		{"probe-ref", "tests/probe.yaml", "system.info", "missing.op", "reference"},
		{"probe-secret", "tests/probe.yaml", "versionExpr: result.data.version", "versionExpr: secret.password", "expression"},
		{"credential", "connector.yaml", "type: string, x-sf-secret", "type: number, x-sf-secret", "secret-type"},
		{"template-ref", "operations/main.yaml", "method: GET, path: /info", "template: missing", "reference"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := validFiles()
			files[tc.file] = strings.ReplaceAll(files[tc.file], tc.old, tc.new)
			_, r := Load(writeFiles(t, files))
			require.NotEmpty(t, r.Errors)
			checkIssues(t, r, tc.code)
		})
	}
}
func TestBindingsReferencesRisksAndExpressionTraversal(t *testing.T) {
	files := validFiles()
	files["capabilities.yaml"] = "bindings:\n- capability: network.block_ip\n  steps: [{id: check, operation: system.info, input: {}}]\n  output: {applied: true}\n"
	p, r := Load(writeFiles(t, files))
	require.Empty(t, r.Errors)
	require.Len(t, r.Warnings, 1)
	require.Equal(t, "L2", p.Bindings[0].Risk)
	for _, binding := range []string{
		"capability: absent.capability\n  steps: [{id: a, operation: system.info}]",
		"capability: x-test.foo\n  steps: [{id: a, operation: missing}]",
		"capability: device.health\n  steps: [{id: a, operation: system.info}]\n  output: {value: '${secret.password}'}",
		"capability: network.block_ip\n  steps: [{id: a, operation: system.info}]\n  verify: {operation: system.info, assert: secret.password == 'x'}",
		"capability: network.block_ip\n  steps: [{id: a, operation: system.info}]\n  rollback: [{id: undo, operation: missing}]",
	} {
		files["capabilities.yaml"] = "bindings:\n- " + binding + "\n"
		_, r := Load(writeFiles(t, files))
		require.NotEmpty(t, r.Errors, binding)
	}
	files = validFiles()
	files["operations/duplicate.yaml"] = files["operations/main.yaml"]
	_, r = Load(writeFiles(t, files))
	require.Contains(t, r.String(), "duplicate")
	files = validFiles()
	files["tests/cases/bad.yaml"] = "cases: [{name: bad, operation: absent, expect: {success: true}}]"
	_, r = Load(writeFiles(t, files))
	require.Contains(t, r.String(), "reference")
	files["tests/cases/bad.yaml"] = "cases: [{name: bad, capability: device.health, expect: {success: true}}]"
	_, r = Load(writeFiles(t, files))
	require.Contains(t, r.String(), "reference")
}
func archive(t *testing.T, headers []*tar.Header) string {
	t.Helper()
	var b bytes.Buffer
	gz := gzip.NewWriter(&b)
	tw := tar.NewWriter(gz)
	for _, h := range headers {
		require.NoError(t, tw.WriteHeader(h))
		if h.Size > 0 {
			_, err := tw.Write(bytes.Repeat([]byte{'x'}, int(h.Size)))
			require.NoError(t, err)
		}
	}
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())
	p := filepath.Join(t.TempDir(), "bad.sfpkg")
	require.NoError(t, os.WriteFile(p, b.Bytes(), 0600))
	return p
}
func TestArchiveAndDirectoryBoundaries(t *testing.T) {
	for _, h := range []*tar.Header{{Name: "../evil", Mode: 0600}, {Name: "/absolute", Mode: 0600}, {Name: "a/../package.yaml", Mode: 0600}, {Name: "link", Typeflag: tar.TypeSymlink, Linkname: "target"}, {Name: "hard", Typeflag: tar.TypeLink, Linkname: "target"}, {Name: "device", Typeflag: tar.TypeChar}, {Name: "README.md", Size: 2*1024*1024 + 1, Mode: 0600}} {
		_, r := Load(archive(t, []*tar.Header{h}))
		require.NotEmpty(t, r.Errors, h.Name)
	}
	headers := []*tar.Header{}
	for i := 0; i < 501; i++ {
		headers = append(headers, &tar.Header{Name: strings.Repeat("x", i+1), Mode: 0600})
	}
	_, r := Load(archive(t, headers))
	require.NotEmpty(t, r.Errors)
	headers = nil
	for i := 0; i < 11; i++ {
		headers = append(headers, &tar.Header{Name: strings.Repeat("x", i+1), Size: 2 * 1024 * 1024, Mode: 0600})
	}
	_, r = Load(archive(t, headers))
	require.NotEmpty(t, r.Errors)
	dir := writeFiles(t, validFiles())
	require.NoError(t, os.Symlink("package.yaml", filepath.Join(dir, "link")))
	_, r = Load(dir)
	require.NotEmpty(t, r.Errors)
	_, r = Load(archive(t, []*tar.Header{{Name: "README.md"}, {Name: "README.md"}}))
	require.NotEmpty(t, r.Errors)
}

func checkIssues(t *testing.T, r Report, code string) {
	t.Helper()
	found := false
	for _, issue := range r.Errors {
		require.NotEmpty(t, issue.File)
		require.NotEmpty(t, issue.Path)
		require.Contains(t, issue.String(), issue.File+":")
		found = found || issue.Code == code
	}
	require.True(t, found, "%+v", r)
}

func TestReloadStoredFilesPreservesDigestAndBoundaries(t *testing.T) {
	p, report := Load("../../packages/demo/demo-firewall")
	require.Empty(t, report.Errors)
	restored, report := FromFiles(p.Files)
	require.Empty(t, report.Errors)
	require.Equal(t, p.Digest, restored.Digest)
	require.Equal(t, p.Connector, restored.Connector)
	p.Files["../escape"] = []byte("unsafe")
	_, report = FromFiles(p.Files)
	require.NotEmpty(t, report.Errors)
}
