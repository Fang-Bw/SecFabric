package octobus

import (
	"github.com/stretchr/testify/require"
	"os"
	"testing"
)

// P3-1 is a confirmation: this declaration already existed before external review.
func TestFixtureProvenanceDeclaration(t *testing.T) {
	b, err := os.ReadFile("testdata/README.md")
	require.NoError(t, err)
	for _, notice := range []string{"Self-authored", "fictional services", "No OctoBus source", "was read or copied"} {
		require.Contains(t, string(b), notice)
	}
}
