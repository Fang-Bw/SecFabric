package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"
)

func TestCatalogBundleRejectsMissingOrPartialClassification(t *testing.T) {
	p, report := pkgspec.Load("../../packages/demo/demo-firewall")
	require.Empty(t, report.Errors, report.String())
	for _, partial := range []bool{false, true} {
		t.Run(map[bool]string{false: "missing", true: "partial"}[partial], func(t *testing.T) {
			root := t.TempDir()
			for name, data := range p.Files {
				if name == "interfaces.yaml" {
					continue
				}
				path := filepath.Join(root, "packages/demo/legacy", name)
				require.NoError(t, os.MkdirAll(filepath.Dir(path), 0755))
				require.NoError(t, os.WriteFile(path, data, 0600))
			}
			if partial {
				require.NoError(t, os.WriteFile(filepath.Join(root, "packages/demo/legacy/interfaces.yaml"), []byte("interfaces: [{operation: system.info, class: raw, fieldSource: none, status: confirmed}]"), 0600))
			}
			t.Chdir(root)
			err := run(false)
			require.ErrorContains(t, err, "unclassified readonly operations")
			require.NoFileExists(t, filepath.Join(root, "packages/catalog.zip"))
		})
	}
}

func TestCatalogBundleRejectsUnregisteredTagsBeforeWriting(t *testing.T) {
	p, report := pkgspec.Load("../../packages/demo/demo-firewall")
	require.Empty(t, report.Errors, report.String())
	for _, tag := range []string{"B2-netsec", "需求清单", "native", "unregistered-tag"} {
		t.Run(tag, func(t *testing.T) {
			root := t.TempDir()
			for name, data := range p.Files {
				if name == "package.yaml" {
					var manifest map[string]any
					require.NoError(t, yaml.Unmarshal(data, &manifest))
					manifest["catalog"].(map[string]any)["tags"] = []string{tag}
					var err error
					data, err = yaml.Marshal(manifest)
					require.NoError(t, err)
				}
				path := filepath.Join(root, "packages/demo/fixture", name)
				require.NoError(t, os.MkdirAll(filepath.Dir(path), 0755))
				require.NoError(t, os.WriteFile(path, data, 0600))
			}
			t.Chdir(root)
			archive := []byte("previous catalog archive")
			lock := []byte("[]\n")
			require.NoError(t, os.WriteFile("packages/catalog.zip", archive, 0600))
			require.NoError(t, os.WriteFile("packages/versions.lock", lock, 0600))
			for _, check := range []bool{true, false} {
				require.ErrorContains(t, run(check), "unregistered catalog tag")
				actual, err := os.ReadFile("packages/catalog.zip")
				require.NoError(t, err)
				require.Equal(t, archive, actual)
				actual, err = os.ReadFile("packages/versions.lock")
				require.NoError(t, err)
				require.Equal(t, lock, actual)
			}
		})
	}
}
