package mock_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/testutil/packagehistory"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"
)

type s1Residual struct {
	File, Field, SHA256, Resolution, Reason  string
	CurrentFile, CurrentField, CurrentSHA256 string
}

func TestS1SangforResidualReview(t *testing.T) {
	var before struct {
		Files map[string][]struct{ Field, SHA256 string }
	}
	data, err := os.ReadFile("../../docs/conversion/r15-residual-fields.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &before))
	data, err = os.ReadFile("../../docs/conversion/s1-sangfor-residual-review.json")
	require.NoError(t, err)
	var reviewed []s1Residual
	require.NoError(t, json.Unmarshal(data, &reviewed))
	expected := map[string]string{}
	for file, fields := range before.Files {
		if !strings.Contains(file, "/sangfor-") {
			continue
		}
		for _, field := range fields {
			expected[file+"#"+field.Field] = field.SHA256
		}
	}
	require.Len(t, expected, 1232)
	for _, row := range reviewed {
		key := row.File + "#" + row.Field
		require.Equal(t, expected[key], row.SHA256, key)
		require.NotEmpty(t, row.Reason, key)
		delete(expected, key)
		if row.Resolution == "merged" || row.Resolution == "source-moved" {
			continue
		}
		require.Contains(t, []string{"rewritten", "protocol-fact", "source-coordinate"}, row.Resolution)
		value := s1Pointer(t, row.CurrentFile, row.CurrentField)
		require.Equal(t, row.CurrentSHA256, fmt.Sprintf("%x", sha256.Sum256([]byte(value))), key)
		if row.Resolution == "rewritten" {
			require.NotEqual(t, row.SHA256, row.CurrentSHA256, key)
		}
	}
	require.Empty(t, expected, "every S1 residual candidate must have a reviewed disposition")
}

func s1Pointer(t *testing.T, file, pointer string) string {
	t.Helper()
	// Review hashes describe the released S1 bytes, not future package edits.
	data := packagehistory.ReadFile(t, file)
	var value any
	require.NoError(t, yaml.Unmarshal(data, &value))
	for _, part := range strings.Split(strings.TrimPrefix(pointer, "/"), "/") {
		part = strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
		switch current := value.(type) {
		case map[string]any:
			value = current[part]
		case []any:
			index, err := strconv.Atoi(part)
			require.NoError(t, err)
			require.Less(t, index, len(current))
			value = current[index]
		default:
			t.Fatalf("missing pointer %s in %s", pointer, file)
		}
	}
	result, ok := value.(string)
	require.True(t, ok, "%s in %s is not a string", pointer, file)
	return result
}
