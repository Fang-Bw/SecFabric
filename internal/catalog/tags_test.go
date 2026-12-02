package catalog_test

import (
	"os"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/testutil"
	packagedata "github.com/JimWen/secfabric/packages"
	"github.com/stretchr/testify/require"
)

func TestR16aControlledTagsHaveDocumentedLocalizedTitles(t *testing.T) {
	registry, err := catalog.ParseTagRegistry(packagedata.TagSource())
	require.NoError(t, err)
	titles, err := registry.Resolve([]string{"cloud-assets", "observability", "public-intelligence", "demo"})
	require.NoError(t, err)
	require.Equal(t, map[string]pkgspec.Localized{
		"cloud-assets":        {"zh": "云资产", "en": "Cloud assets"},
		"observability":       {"zh": "可观测性", "en": "Observability"},
		"public-intelligence": {"zh": "公共威胁情报", "en": "Public threat intelligence"},
		"demo":                {"zh": "演示数据", "en": "Demo data"},
	}, titles)
	guide, err := os.ReadFile("../../docs/guides/package-authoring.md")
	require.NoError(t, err)
	for id, title := range titles {
		require.Contains(t, string(guide), "| `"+id+"` | "+title["zh"]+" | "+title["en"]+" |")
	}
	for _, tags := range [][]string{{"B2-netsec"}, {"需求清单"}, {"native"}, {"unknown"}, {"demo", "demo"}} {
		_, err := registry.Resolve(tags)
		require.Error(t, err, tags)
	}
	titles, err = registry.Resolve(nil)
	require.NoError(t, err)
	require.Empty(t, titles)
}

func TestR16aTagRegistryRejectsInvalidDefinitions(t *testing.T) {
	for _, input := range []string{
		"tags: []", "tags: [{id: demo, title: {zh: 演示数据}}]",
		"tags: [{id: demo, title: {zh: ' ', en: Demo}}]",
		"tags: [{id: BAD, title: {zh: 演示, en: Demo}}]",
		"tags: [{id: demo, title: {zh: 演示, en: Demo}, extra: true}]",
		"tags: [{id: demo, title: {zh: 演示, en: Demo}}, {id: demo, title: {zh: 演示, en: Demo}}]",
	} {
		_, err := catalog.ParseTagRegistry([]byte(input))
		require.Error(t, err, input)
	}
}

func TestR16aEveryPublishedTagIsRegistered(t *testing.T) {
	registry, err := catalog.ParseTagRegistry(packagedata.TagSource())
	require.NoError(t, err)
	entries, err := catalog.Entries()
	require.NoError(t, err)
	for _, entry := range entries {
		titles, err := registry.Resolve(entry.Tags)
		require.NoError(t, err, entry.Name)
		require.Equal(t, titles, entry.TagTitles, entry.Name)
	}
}

func TestR16aCatalogSearchesLocalizedTags(t *testing.T) {
	f := testutil.Setup(t)
	s := catalog.New(f.DB, registry.New(f.DB, f.Auth, true))
	for _, item := range []struct {
		id, zh, en string
		count      int
	}{
		{"cloud-assets", "云资产", "Cloud assets", 1},
		{"observability", "可观测性", "Observability", 3},
		{"public-intelligence", "公共威胁情报", "Public threat intelligence", 5},
		{"demo", "演示数据", "Demo data", 6},
	} {
		for _, keyword := range []string{item.id, item.zh, strings.ToUpper(item.en)} {
			t.Run(keyword, func(t *testing.T) {
				page, err := s.List(f.Context, catalog.Filter{Keyword: keyword, PageSize: 200})
				require.NoError(t, err)
				require.Len(t, page.Items, item.count)
				for _, entry := range page.Items {
					require.Contains(t, entry.Tags, item.id)
				}
			})
		}
	}
}
