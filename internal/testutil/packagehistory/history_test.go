package packagehistory

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReleaseHistoryAllowsOnlyLockedForwardReleases(t *testing.T) {
	old := Record{Name: "fixture-device", Version: "1.0.9", Digest: strings.Repeat("a", 64)}
	next := Record{Name: old.Name, Version: "1.0.10", Digest: strings.Repeat("b", 64)}
	baseline := []Record{old}
	require.NoError(t, CheckRelease(baseline, []Record{next, old}, next, old.Version))
	require.NoError(t, CheckRelease(baseline, baseline, old, old.Version))
	for _, tc := range []struct {
		name    string
		history []Record
		current Record
	}{
		{"historical digest", []Record{{old.Name, old.Version, next.Digest}, next}, next},
		{"deleted history", []Record{next}, next},
		{"duplicate", []Record{old, old, next}, next},
		{"unlocked", baseline, next},
		{"rollback to locked release", []Record{old, next}, old},
		{"insert earlier release", []Record{{old.Name, "1.0.8", old.Digest}, old, next}, next},
		{"changed current content", []Record{old, next}, Record{next.Name, next.Version, old.Digest}},
		{"invalid semver", []Record{old, {old.Name, "1.0.bad", next.Digest}}, next},
	} {
		t.Run(tc.name, func(t *testing.T) { require.Error(t, CheckRelease(baseline, tc.history, tc.current, old.Version)) })
	}
}
