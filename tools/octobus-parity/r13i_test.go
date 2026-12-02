package main

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestR13iFormRecorderKeepsJSONLookingBytes(t *testing.T) {
	for _, body := range []string{"null", "42", `"quoted"`, ""} {
		r := httptest.NewRequest("POST", "/form", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		recorded, err := recordRequest(r)
		require.NoError(t, err)
		require.Equal(t, body, recorded.Body)
		require.Equal(t, body, recorded.RawBody)
	}
}

func TestR13iEndpointKeepPath(t *testing.T) {
	for _, suffix := range []string{"", "/feed/a%2Fb?x=1&x=2&empty=", "/feed?"} {
		call := Call{Config: map[string]any{"feed": "https://vendor.invalid" + suffix}, EndpointBindings: map[string]string{"feed": "url-keep-path"}}
		got, err := referenceConfig(call, "http://127.0.0.1:49152")
		require.NoError(t, err)
		require.Equal(t, "http://127.0.0.1:49152"+suffix, got["feed"])
		require.Equal(t, "https://vendor.invalid"+suffix, call.Config["feed"])
	}
	for _, original := range []any{nil, 1, "", "/relative", "file:///etc/passwd", "https://fake-user:fake-secret@vendor.invalid/path", "https://vendor.invalid/path#fragment", "https://vendor.invalid/%ZZ"} {
		_, err := referenceConfig(Call{Config: map[string]any{"feed": original}, EndpointBindings: map[string]string{"feed": "url-keep-path"}}, "http://127.0.0.1:49152")
		require.Error(t, err)
		require.NotContains(t, err.Error(), "fake-secret")
	}
	// Pure URL validation: these addresses are never dialed or probed.
	for _, upstream := range []string{"http://127.0.0.1:8080", "http://127.0.0.1:8081", "http://127.0.0.1:8082", "http://127.0.0.1:8083", "https://vendor.invalid:49152", "http://127.0.0.1:49152/path", "http://127.0.0.1:49152?"} {
		_, err := referenceConfig(Call{Config: map[string]any{"feed": "https://vendor.invalid/feed"}, EndpointBindings: map[string]string{"feed": "url-keep-path"}}, upstream)
		require.Error(t, err, upstream)
	}
}

func TestR13iFormSemantics(t *testing.T) {
	for _, tc := range []struct {
		name, mime, left, right string
		equal                   bool
	}{
		{"order", "application/x-www-form-urlencoded", "b=2&a=1", "a=1&b=2", true},
		{"escapes", "application/x-www-form-urlencoded; charset=UTF-8", "x=a+b&x=%2f&empty=", "empty=&x=a%20b&x=%2F", true},
		{"repeat-order", "application/x-www-form-urlencoded", "x=1&x=2", "x=2&x=1", false},
		{"missing", "application/x-www-form-urlencoded", "x=&y=1", "y=1", false},
		{"invalid-escape", "application/x-www-form-urlencoded", "x=%zz&y=1", "y=1", false},
		{"invalid-separator", "application/x-www-form-urlencoded", "x=1;ignored=2&y=1", "y=1", false},
		{"text", "text/plain", "b=2&a=1", "a=1&b=2", false},
		{"json", "application/json", "b=2&a=1", "a=1&b=2", false},
		{"missing-type", "", "b=2&a=1", "a=1&b=2", false},
		{"invalid-type", "application/x-www-form-urlencoded; broken", "b=2&a=1", "a=1&b=2", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			observation := func(body string) Observation {
				return Observation{Requests: []RecordedRequest{{Headers: map[string][]string{"content-type": {tc.mime}}, Body: body}}}
			}
			left, right := observation(tc.left), observation(tc.right)
			got, err := compareSemantic(left, right, nil, nil)
			require.NoError(t, err)
			require.False(t, got.ByteEqual)
			require.Equal(t, tc.equal, got.SemanticEqual, got.Differences)
			require.Equal(t, tc.left, left.Requests[0].Body)
		})
	}
}
