package filter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTextRoundTripAmbiguousBareWords(t *testing.T) {
	for _, text := range []string{`"OR"`, `"a|b"`, `pname="ngin*"`, `pname="x=y"`, `pname="a\"b"`, `pid IN (1, 2)`} {
		n, err := Parse(text, fields())
		require.NoError(t, err)
		out, ok := Text(n, fields())
		require.True(t, ok)
		parsed, err := Parse(out, fields())
		require.NoError(t, err)
		require.Equal(t, n, parsed)
	}
}
func TestIPAddressRangeRejectsMixedFamilies(t *testing.T) {
	require.Error(t, Validate(Node{Field: "host_ip", Op: "ip_range", Value: []any{"10.0.0.1", "2001:db8::1"}}, fields()))
}

func TestSearchRejectsAdjacentTermsAndUnsupportedOperators(t *testing.T) {
	for _, tc := range []struct {
		text     string
		position int
		message  string
	}{
		{`cmdline=~"("`, 7, "unsupported operator; use filter regexp for regular expressions"},
		{`cmdline!~"x"`, 7, "unsupported operator; use filter regexp for regular expressions"},
		{`cmdline=~x`, 7, "unsupported operator; use filter regexp for regular expressions"},
		{`pname=foo"bar"`, 9, "expected whitespace between search terms"},
		{`pname="foo"bar`, 11, "expected whitespace between search terms"},
		{`pname="foo"pid=2`, 11, "expected whitespace between search terms"},
		{`"foo""bar"`, 5, "expected whitespace between search terms"},
		{`euser IN (root)pid=2`, 15, "expected whitespace between search terms"},
		{`pname="中文"pid=2`, 14, "expected whitespace between search terms"},
	} {
		t.Run(tc.text, func(t *testing.T) {
			_, err := Parse(tc.text, fields())
			var diagnostic *Diagnostic
			require.ErrorAs(t, err, &diagnostic)
			require.Equal(t, tc.position, diagnostic.Position)
			require.Equal(t, tc.message, diagnostic.Message)
		})
	}
	for _, text := range []string{`pname=foo "bar"`, `pname="foo" pid=2`, `euser IN (root,"test") pid=2`, `"foo" "bar"`, `cmdline="~("`} {
		_, err := Parse(text, fields())
		require.NoError(t, err, text)
	}
}
