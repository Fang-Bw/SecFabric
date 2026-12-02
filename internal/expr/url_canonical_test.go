package expr

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestURLCanonicalSigningComponents(t *testing.T) {
	cases := []struct{ expression, want string }{
		{`urlCanonicalPath('/v3/zones')`, "/v3/zones"},
		{`urlCanonicalPath('/v3/zones/')`, "/v3/zones/"},
		{`urlCanonicalPath('/v3//old/../%7ezone/./a%2fb:!')`, "/v3/~zone/a%2Fb%3A%21"},
		{`urlCanonicalPath('/%E4%BA%91/a+b%20c')`, "/%E4%BA%91/a%2Bb%20c"},
		{`urlCanonicalPath('')`, "/"},
		{`urlCanonicalPath('/a/%2e%2e/b')`, "/b"},
		{`urlCanonicalQuery('z=~&a=a+b%2Bc&empty&%E4%BA%91=%2f')`, "%E4%BA%91=%2F&a=a%20b%2Bc&empty=&z=~"},
		{`urlCanonicalQuery('a=second&a=first')`, "a=second&a=first"},
		{`urlCanonicalQuery('')`, ""},
	}
	for _, tc := range cases {
		t.Run(tc.expression, func(t *testing.T) {
			p, err := New(Options{}).Compile(Signature, tc.expression)
			require.NoError(t, err)
			got, err := p.Eval(context.Background(), nil)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestURLCanonicalInvalidEscapesAreRedacted(t *testing.T) {
	for _, fn := range []string{"urlCanonicalPath", "urlCanonicalQuery"} {
		p, err := New(Options{}).Compile(Signature, fn+"(request.path)")
		require.NoError(t, err)
		_, err = p.Eval(context.Background(), map[string]any{"request": map[string]any{"path": "/fake-secret%zz"}})
		require.ErrorContains(t, err, "invalid input")
		require.NotContains(t, err.Error(), "fake-secret")
	}
}

func TestURLCanonicalWorkIsBounded(t *testing.T) {
	for _, fn := range []string{"urlCanonicalPath", "urlCanonicalQuery"} {
		_, err := New(Options{CostLimit: 10}).Compile(Signature, fn+"(request.value)")
		require.ErrorContains(t, err, "SF_EXPR_LIMIT")
		p, err := New(Options{CostLimit: 15000}).Compile(Signature, "request.values.map(v, "+fn+"(v))")
		require.NoError(t, err)
		_, err = p.Eval(context.Background(), map[string]any{"request": map[string]any{"values": []string{"", "", ""}}})
		require.ErrorContains(t, err, "SF_EXPR_LIMIT")
		p, err = New(Options{}).Compile(Signature, fn+"(request.value)")
		require.NoError(t, err)
		_, err = p.Eval(context.Background(), map[string]any{"request": map[string]any{"value": strings.Repeat("a", 65537)}})
		require.ErrorContains(t, err, "invalid input")
	}
}
