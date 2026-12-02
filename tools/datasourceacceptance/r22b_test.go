package main

import (
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestR22bIncidentDatasetsParticipateInAcceptance(t *testing.T) {
	fleet, err := inventory(time.Now())
	require.NoError(t, err)
	want := map[string]bool{"zentao-v1": false, "glpi-v11": false, "blueking-itsm": false, "itop-itsm-v3": false}
	for _, member := range fleet {
		if _, ok := want[member.Entry.ID]; !ok {
			continue
		}
		for _, read := range member.Reads {
			if read.Kind != "dataset" {
				continue
			}
			dataset, ok := member.Package.Dataset(read.ID)
			require.True(t, ok)
			require.Equal(t, "incident", dataset.Kind)
			require.Equal(t, "now", dataset.Map[dataset.Time.Field])
			want[member.Entry.ID] = true
		}
	}
	for name, found := range want {
		require.True(t, found, name)
	}
}
