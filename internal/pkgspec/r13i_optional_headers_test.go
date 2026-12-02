package pkgspec

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestR13iOptionalHeadersSchemaMergeRestore(t *testing.T) {
	for _, override := range []string{"", ", optionalHeaders: []", ", optionalHeaders: [X-Other]"} {
		files := validFiles()
		files["connector.yaml"] += "templates:\n  optional:\n    method: GET\n    path: /info\n    headers: {X-Key: ''}\n    optionalHeaders: [X-Key]\n"
		files["operations/main.yaml"] = strings.Replace(files["operations/main.yaml"], "method: GET, path: /info", "template: optional"+override, 1)
		p, r := Load(writeFiles(t, files))
		require.Empty(t, r.Errors, r.String())
		restored, r := Restore(p.Files, p.Digest, StorageVersion)
		require.Empty(t, r.Errors, r.String())
		merged := Merge(restored.Connector, restored.Operations[0])
		var request map[string]any
		raw, err := json.Marshal(merged.Request)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(raw, &request))
		expected := []any{"X-Key"}
		if override == ", optionalHeaders: []" {
			expected = []any{}
		}
		if strings.Contains(override, "X-Other") {
			expected = []any{"X-Other"}
		}
		require.Equal(t, expected, request["optionalHeaders"])
	}
}

func TestR13iOptionalHeadersRejectMalformedDeclaration(t *testing.T) {
	for _, declaration := range []string{"null", "X-Key", "[1]", "['']", "['Bad Name']", "[X-Key, X-Key]"} {
		files := validFiles()
		files["operations/main.yaml"] = strings.Replace(files["operations/main.yaml"], "path: /info", "path: /info, optionalHeaders: "+declaration, 1)
		_, r := Load(writeFiles(t, files))
		require.NotEmpty(t, r.Errors, declaration)
	}
}
