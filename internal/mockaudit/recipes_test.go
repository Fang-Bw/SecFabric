package mockaudit

import (
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestReadRecipeContainsInputsOnly(t *testing.T) {
	p, validation := pkgspec.Load("../../packages/intel/shodan-internetdb-v1")
	require.Empty(t, validation.Errors)
	recipe, err := ReadRecipe(p, "dataset", "intel-ip", time.Now())
	require.NoError(t, err)
	require.NotEmpty(t, recipe.Filter)
	require.NotEmpty(t, recipe.Time.Earliest)
	require.NotEmpty(t, recipe.Sample)
}
func TestReadCredentialsUseOwnedAddressAndDemoSpec(t *testing.T) {
	p := demoPackage(t)
	config, secrets, err := ReadCredentials(p, mock.Definition{}, "http://127.0.0.1:49152")
	require.NoError(t, err)
	require.Equal(t, "http://127.0.0.1:49152", config["base_url"])
	require.Equal(t, "demo", config["username"])
	require.Equal(t, Credential(), secrets["password"])
}

func TestReadRecipeCoversLiveEventClocks(t *testing.T) {
	now := time.Date(2030, 2, 4, 12, 30, 0, 0, time.UTC)
	for _, tc := range []struct{ path, id string }{
		{"edr/sangfor-edr", "advanced-incidents"},
		{"firewall/sangfor-af-v8-0-48", "event-network-session"},
		{"hids/qingteng-hids-v5", "event-agent-status"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			p, validation := pkgspec.Load("../../packages/" + tc.path)
			require.Empty(t, validation.Errors)
			// Qingteng has several current-clock event datasets; select the first event.
			id := tc.id
			if tc.path == "hids/qingteng-hids-v5" {
				for _, d := range p.Datasets {
					if d.Kind == "event" {
						id = d.ID
						break
					}
				}
			}
			recipe, err := ReadRecipe(p, "dataset", id, now)
			require.NoError(t, err)
			from, err := time.Parse(time.RFC3339, recipe.Time.Earliest)
			require.NoError(t, err)
			to, err := time.Parse(time.RFC3339, recipe.Time.Latest)
			require.NoError(t, err)
			require.True(t, from.Before(now.Add(-time.Minute)) && to.After(now), "window must include the mock's live event timestamps")
		})
	}
}

func TestReadRecipeUsesFixtureDateWhenEventWindowIsAbsent(t *testing.T) {
	p, v := pkgspec.Load("../../packages/edr/qihoo-epp-v10-0-0-08331")
	require.Empty(t, v.Errors)
	recipe, err := ReadRecipe(p, "dataset", "alert-endpoint", time.Now())
	require.NoError(t, err)
	from, err := time.Parse(time.RFC3339, recipe.Time.Earliest)
	require.NoError(t, err)
	to, err := time.Parse(time.RFC3339, recipe.Time.Latest)
	require.NoError(t, err)
	stamp := time.Date(2026, 10, 7, 2, 0, 0, 0, time.UTC)
	require.True(t, from.Before(stamp) && to.After(stamp))
}
