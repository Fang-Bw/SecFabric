package pkgspec

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/JimWen/secfabric/internal/testutil/packagehistory"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// S1 deliberately rewrites these seven R15 packages. The historical digests
// below were read from dbdaf49:packages/versions.lock, not recomputed from S1.
// All other R15 entries retain the original byte-equality test.
func verifyS1StandardRewrite(t *testing.T, dir, oldName, beforeVersion, manifestHash string, datasets, bindings int) bool {
	t.Helper()
	rewrites := map[string]struct {
		path, name, version, oldVersion, oldDigest string
		operations, cases                          int
	}{
		"packages/edr/sangfor-edr-webcli":       {"packages/edr/sangfor-edr", "sangfor-edr", "1.0.4", "1.0.2", "61d4fde78d39d288c22509619db4006546a6b96631c9e84f4cadda7e571a282b", 14, 19},
		"packages/firewall/sangfor-af-v8-0-106": {"packages/firewall/sangfor-af-v8-0-106", "sangfor-af-v8-0-106", "1.0.5", "1.0.3", "49d32ca6bcfc194adab6ad3c3597257836a1759165d0d6953d28bcc22f7d2c81", 60, 63},
		"packages/firewall/sangfor-af-v8-0-48":  {"packages/firewall/sangfor-af-v8-0-48", "sangfor-af-v8-0-48", "1.0.9", "1.0.7", "43735fbda7f7620e5cf79a1bbb5e335d6be95ed88e6316fa86c317fe02c0eb26", 40, 53},
		"packages/firewall/sangfor-af-v8-0-85":  {"packages/firewall/sangfor-af-v8-0-85", "sangfor-af-v8-0-85", "1.0.9", "1.0.7", "fd9b0ecf1ccf0f7cf1a986aa110efdf52eda8c6b87d98b04c0163a3e9799579d", 55, 68},
		"packages/identity/sangfor-atrust-v3":   {"packages/identity/sangfor-atrust-v3", "sangfor-atrust-v3", "1.0.8", "1.0.6", "d5c8d57af6105692b07be0a3ef6d5455c53fd667f16d8e10e173b8a8d955a1e0", 96, 110},
		"packages/ndr/sangfor-sip":              {"packages/ndr/sangfor-sip", "sangfor-sip", "1.0.2", "0.1.5", "bd13de6f41589283f2932a116f76229bcf48659d044edc440520677743c99180", 9, 18},
		"packages/ndr/sangfor-xdr-v2-2":         {"packages/ndr/sangfor-xdr-v2-2", "sangfor-xdr-v2-2", "1.0.5", "1.0.3", "abff63b93fe07bb9308b1cf7905a1381a83faaffd264f8b55de524e115042eaf", 26, 28},
	}
	rewrite, ok := rewrites[dir]
	if !ok {
		return false
	}
	parts := strings.Split(beforeVersion, ".")
	patch, err := strconv.Atoi(parts[2])
	require.NoError(t, err)
	require.Equal(t, rewrite.oldVersion, strings.Join(parts[:2], ".")+"."+strconv.Itoa(patch+1), "R15 raised only the patch version")
	locked := s1LockedVersions(t)
	require.Equal(t, rewrite.oldDigest, locked[oldName+"@"+rewrite.oldVersion], "the immutable R15 version remains readable")
	root := filepath.Join("../..", rewrite.path)
	require.NoDirExists(t, filepath.Join(root, "upstream"))
	p, report := Load(root)
	require.Empty(t, report.Errors)
	require.Equal(t, rewrite.name, p.Metadata.Name)
	packagehistory.RequireCurrent(t, p.Metadata.Name, p.Metadata.Version, p.Digest, rewrite.version)
	historical := historicalPackage(t, rewrite.path)
	require.Equal(t, rewrite.version, historical.Metadata.Version)
	require.Equal(t, locked[rewrite.name+"@"+rewrite.version], historical.Digest)
	require.NotEqual(t, rewrite.oldDigest, p.Digest, "S1 is an intentional new package revision")
	normalized := bytes.Replace(historical.Files["package.yaml"], []byte(`"version": "`+historical.Metadata.Version+`"`), []byte(`"version": "`+beforeVersion+`"`), 1)
	require.NotEqual(t, manifestHash, fmt.Sprintf("%x", sha256.Sum256(normalized)), "S1 changes the manifest beyond its release version")
	require.GreaterOrEqual(t, len(p.Operations), rewrite.operations)
	require.GreaterOrEqual(t, len(p.Cases), rewrite.cases)
	require.GreaterOrEqual(t, len(p.Datasets), datasets)
	require.GreaterOrEqual(t, len(p.Bindings), bindings)
	for name := range p.Files {
		require.NotContains(t, name, "CONVERSION_REPORT")
		require.NotContains(t, name, "conversion-report")
		require.NotContains(t, name, "manual-diff")
	}
	require.NotContains(t, string(p.Files["NOTICE"]), "flocks")
	license, err := os.ReadFile("../../LICENSE")
	require.NoError(t, err)
	require.Equal(t, license, p.Files["LICENSE"])
	return true
}

func s1LockedVersions(t *testing.T) map[string]string {
	t.Helper()
	raw, err := os.ReadFile("../../packages/versions.lock")
	require.NoError(t, err)
	var records []struct{ Name, Version, Digest string }
	require.NoError(t, json.Unmarshal(raw, &records))
	locked := map[string]string{}
	for _, record := range records {
		key := record.Name + "@" + record.Version
		require.NotContains(t, locked, key, "historical identity must be unique")
		locked[key] = record.Digest
	}
	return locked
}

// Historical inventory sizes are floors; TestR16c0CatalogHistory also protects
// every original member, so additions cannot hide lost coverage.
func TestS1R15EvidenceIsFrozen(t *testing.T) {
	raw, err := os.ReadFile("testdata/r15-effective-before.json")
	require.NoError(t, err)
	require.Equal(t, "8e7b348e1e7febdb0b2c9914557dacae8c0c0ef9530acfde0357aa22454fe46d", fmt.Sprintf("%x", sha256.Sum256(raw)))
}
