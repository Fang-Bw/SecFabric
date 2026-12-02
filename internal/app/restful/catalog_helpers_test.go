package restful

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

// Read every page, including catalog/fleet expansions beyond a single API page.
func (f *fixture) allItems(path string) []map[string]any {
	f.t.Helper()
	items := []map[string]any{}
	for page := 1; ; page++ {
		result, _ := f.request("GET", fmt.Sprintf("%s&page=%d&pageSize=17", path, page), "", 200)
		batch := result["items"].([]any)
		for _, item := range batch {
			items = append(items, item.(map[string]any))
		}
		if len(items) >= int(result["total"].(float64)) {
			require.Len(f.t, items, int(result["total"].(float64)))
			return items
		}
		require.NotEmpty(f.t, batch, "pagination ended before total")
	}
}

// Existing governance stories deliberately exercise the original named fleet.
// New opt-in mocks receive the generic demo tests without inheriting this story.
func vendorStoryDevices(t *testing.T, devices []map[string]any) []map[string]any {
	t.Helper()
	data, err := os.ReadFile("../../demo/testdata/r13f-vendors.json")
	require.NoError(t, err)
	var baseline []struct {
		Package string `json:"package"`
	}
	require.NoError(t, json.Unmarshal(data, &baseline))
	want := []string{}
	for _, row := range baseline {
		want = append(want, row.Package)
	}
	got := []string{}
	story := []map[string]any{}
	for _, device := range devices {
		name := device["packageName"].(string)
		if slices.Contains(want, name) {
			story = append(story, device)
			got = append(got, name)
		}
	}
	require.NotEmpty(t, want)
	require.ElementsMatch(t, want, got, "every original story package has exactly one device")
	return story
}
