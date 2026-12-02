package query

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestSummaryPreservesStepTruncationWithoutItems(t *testing.T) {
	response := Response{Results: []Result{{Status: "ok", Truncated: true, Data: map[string]any{"status": "ok", "version": "v"}}}}
	summarize(&response, 100)
	require.True(t, response.Truncated)
	require.True(t, response.Partial)
}
