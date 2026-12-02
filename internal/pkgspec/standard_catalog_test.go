package pkgspec

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/JimWen/secfabric/internal/testutil/packagehistory"
	"github.com/stretchr/testify/require"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

type r15StandardRecord struct {
	Name, Version, ManifestSHA256         string
	Files, DevelopmentFiles               map[string]string
	Operations, Cases, Datasets, Bindings int
}

// r15Snapshot is the name used by the Qianxin S1 history checks.
type r15Snapshot = r15StandardRecord

// These hashes were captured from Load at 8465da8, before flattening. They retain
// no source text and protect every effective file other than the three explicit
// release edits (manifest version, license, notice) and removed process reports.
func TestR15StandardCatalogPreservesEffectiveBytes(t *testing.T) {
	data, err := os.ReadFile("testdata/r15-effective-before.json")
	require.NoError(t, err)
	var records map[string]r15StandardRecord
	require.NoError(t, json.Unmarshal(data, &records))
	require.Len(t, records, 21)
	threatBook := s1ThreatBookRewrites(t)
	qianxin := s1Rewrites(t)
	for dir, before := range records {
		t.Run(dir, func(t *testing.T) {
			if rewrite, ok := threatBook[dir]; ok {
				assertS1ThreatBookRewrite(t, before, rewrite)
				return
			}
			if rewrite, ok := qianxin[dir]; ok {
				assertS1HistoryAndRewrite(t, before, rewrite)
				return
			}
			if verifyS1StandardRewrite(t, dir, before.Name, before.Version, before.ManifestSHA256, before.Datasets, before.Bindings) {
				return
			}
			root := filepath.Join("../..", dir)
			require.NoDirExists(t, filepath.Join(root, "upstream"))
			current, v := Load(root)
			require.Empty(t, v.Errors)
			packagehistory.RequireCurrent(t, current.Metadata.Name, current.Metadata.Version, current.Digest, before.Version)
			p := historicalPackage(t, dir)
			for name, hash := range before.DevelopmentFiles {
				data := packagehistory.ReadFile(t, filepath.ToSlash(filepath.Join(dir, name)))
				require.Equal(t, hash, fmt.Sprintf("%x", sha256.Sum256(data)), name)
			}
			require.Equal(t, before.Name, p.Metadata.Name)
			parts := strings.Split(before.Version, ".")
			patch, err := strconv.Atoi(parts[2])
			require.NoError(t, err)
			require.Equal(t, strings.Join(parts[:2], ".")+"."+strconv.Itoa(patch+1), p.Metadata.Version)
			normalized := bytes.Replace(p.Files["package.yaml"], []byte(`"version": "`+p.Metadata.Version+`"`), []byte(`"version": "`+before.Version+`"`), 1)
			require.Equal(t, before.ManifestSHA256, fmt.Sprintf("%x", sha256.Sum256(normalized)))
			require.Len(t, p.Operations, before.Operations)
			require.Len(t, p.Cases, before.Cases)
			require.Len(t, p.Datasets, before.Datasets)
			require.Len(t, p.Bindings, before.Bindings)
			actual := map[string]string{}
			for name, data := range p.Files {
				require.NotContains(t, name, "CONVERSION_REPORT")
				require.NotContains(t, name, "conversion-report")
				require.NotContains(t, name, "manual-diff")
				if name == "package.yaml" || name == "LICENSE" || name == "NOTICE" {
					continue
				}
				actual[name] = fmt.Sprintf("%x", sha256.Sum256(data))
			}
			require.Equal(t, before.Files, actual, "every effective file, including readme and source coordinates, stays byte-identical")
			require.NotContains(t, string(p.Files["NOTICE"]), "flocks")
			license, err := os.ReadFile("../../LICENSE")
			require.NoError(t, err)
			require.Equal(t, license, p.Files["LICENSE"])
		})
	}
}
