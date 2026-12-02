package pkgspec

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestR20LoadBalancerCatalogCategory(t *testing.T) {
	files := validFiles()
	files["package.yaml"] += `catalog:
  category: loadbalancer
  vendor: {id: test, title: {zh: 测试, en: Test}}
  product: {id: device, title: {zh: 测试设备, en: Test device}}
  tier: optional
  sources: [vendor-docs]
  verification: vendor-docs
  tags: []
`
	p, report := Load(writeFiles(t, files))
	require.Empty(t, report.Errors)
	require.Equal(t, "loadbalancer", p.Catalog.Category)
}
