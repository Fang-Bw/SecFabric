package testutil

import (
	"bytes"
	"fmt"
	"testing"
)

// CustomPackage adds a vendor-scoped readonly definition to the real demo SFP.
func CustomPackage(t *testing.T, version, inputType string) string {
	t.Helper()
	return PackageCopy(t, func(files map[string][]byte) {
		files["package.yaml"] = bytes.Replace(files["package.yaml"], []byte("version: "+PackageVersion(t)), []byte("version: "+version), 1)
		files["capabilities.yaml"] = append(files["capabilities.yaml"], []byte(fmt.Sprintf(`
  - capability: x-secfabric.logs.read
    steps: [{id: list, operation: blocklist.list}]
    output: {items: '${steps.list.data.items}'}
definitions:
  - id: x-secfabric.logs.read
    kind: readonly
    risk: L0
    title: {zh: 日志查询, en: Read logs}
    input: {type: object, properties: {filter: {type: %s}}}
    output: {type: object, required: [items], properties: {items: {type: array}}}
`, inputType))...)
	})
}
