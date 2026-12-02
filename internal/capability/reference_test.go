package capability

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDictionaryReference(t *testing.T) {
	data, err := os.ReadFile("../../docs/spec/capabilities-v1.md")
	require.NoError(t, err)
	require.Equal(t, string(data), Markdown(List()))
}
