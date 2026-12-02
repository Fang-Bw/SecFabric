package registry

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

// decodeCacheLimit bounds memory; installed package versions are far fewer.
const decodeCacheLimit = 512

// Stored packages are immutable, and Decode sits on hot paths (device options,
// health checks, queries) that run once per device, often inside a metadata
// transaction. Verified packages are cached by the exact stored bytes, digest
// and storage format: any byte change misses the cache and is fully verified
// again. Callers must treat the returned package as read-only.
var decoded = struct {
	sync.Mutex
	packages map[string]*pkgspec.Package
}{packages: map[string]*pkgspec.Package{}}

// Decode validates stored bytes without requiring optional classification metadata.
func Decode(row model.PackageRecord) (*pkgspec.Package, error) {
	key := fmt.Sprintf("%s\x00%d\x00%x", row.Digest, row.StorageVersion, sha256.Sum256([]byte(row.Spec)))
	decoded.Lock()
	cached := decoded.packages[key]
	decoded.Unlock()
	if cached != nil {
		return cached, nil
	}
	var files map[string][]byte
	if err := json.Unmarshal([]byte(row.Spec), &files); err != nil {
		return nil, corruptPackage()
	}
	p, report := pkgspec.Restore(files, row.Digest, row.StorageVersion)
	if p == nil || p.Digest != row.Digest {
		return nil, corruptPackage()
	}
	if len(report.Errors) > 0 {
		return nil, corruptPackage()
	}
	decoded.Lock()
	if len(decoded.packages) >= decodeCacheLimit {
		clear(decoded.packages)
	}
	decoded.packages[key] = p
	decoded.Unlock()
	return p, nil
}
func corruptPackage() error {
	return metastore.Error(500, "SF_PACKAGE_CORRUPT", "Stored package failed integrity validation")
}
