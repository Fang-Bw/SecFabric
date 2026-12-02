package flocks

import (
	"context"
	conv "github.com/JimWen/secfabric/internal/convert"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"path/filepath"
	"testing"
)

func TestBuiltinGoldenArtifacts(t *testing.T) {
	providers, err := filepath.Glob(filepath.Join(referenceDir(t, true), "*/_provider.yaml"))
	require.NoError(t, err)
	require.Len(t, providers, 12)
	for _, file := range providers {
		t.Run(filepath.Base(filepath.Dir(file)), func(t *testing.T) {
			source := conv.Source{Path: filepath.Dir(file)}
			p, r, err := (Converter{}).Convert(context.Background(), source, conv.Options{})
			require.NoError(t, err)
			expected, err := conv.Finalize(context.Background(), p, r)
			require.NoError(t, err)
			out := filepath.Join(t.TempDir(), "package")
			require.NoError(t, conv.Write(context.Background(), p, r, out, false))
			loaded, v := pkgspec.Load(out)
			require.Empty(t, v.Errors)
			require.Equal(t, expected.Files, loaded.Files)
			compareReferenceHashes(t, r.Source, p.Files)
		})
	}
}
