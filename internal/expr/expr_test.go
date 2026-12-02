package expr

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func fixedEngine() *Engine {
	return New(Options{Now: func() time.Time { return time.Unix(1700000000, 0).UTC() }, UUID: func() string { return "00000000-0000-4000-8000-000000000001" }})
}

func TestFunctionsAndStages(t *testing.T) {
	e := fixedEngine()
	cases := map[string]any{
		"uuid()":           "00000000-0000-4000-8000-000000000001",
		"unixSeconds(now)": int64(1700000000), "unixMillis(now)": int64(1700000000000),
		"rfc3339(now)":     "2023-11-14T22:13:20Z",
		"sha256Hex('abc')": "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
		"md5Hex('abc')":    "900150983cd24fb0d6963f7d28e17f72",
		"hmacSHA256Hex('key', 'The quick brown fox jumps over the lazy dog')":    "f7bc83f430538424b13298e6aa6fb143ef4d59a14946175997479dbc2d1a3cd8",
		"hmacSHA256Base64('key', 'The quick brown fox jumps over the lazy dog')": "97yD9DBThCSxMpjmqm+xQ+9NWaFJRhdZl0edvC0aPNg=",
		"base64Encode('你好')": "5L2g5aW9", "base64Decode('5L2g5aW9')": "你好",
		"urlQueryEscape('a b&c')": "a+b%26c", "jsonCompact({'z': '<>&', 'a': 1})": `{"a":1,"z":"<>&"}`,
		"default(config.absent, true)": true, "default(null, 'x')": "x", "default(false, true)": false,
		"['a', 'b'].join('-')": "a-b", "'ABC'.lowerAscii()": "abc", "[3,1,2].sort()": []any{int64(1), int64(2), int64(3)},
		"base64.encode(b'abc')": "YWJj", "has(config.present)": true,
	}
	for source, want := range cases {
		t.Run(source, func(t *testing.T) {
			p, err := e.Compile(Request, source)
			require.NoError(t, err)
			got, err := p.Eval(context.Background(), map[string]any{"config": map[string]any{"present": 1}})
			require.NoError(t, err)
			require.Equal(t, want, got)
		})
	}
	for _, s := range []string{"secret.password", "unknown()", "auth.token", "request.path", "vars.x"} {
		_, err := e.Compile(Response, s)
		require.Error(t, err, s)
	}
	_, err := e.Compile(Request, "resp.status")
	require.Error(t, err)
	_, err = e.Compile(Binding, "input.foo")
	require.Error(t, err)
	_, err = e.Compile(Assertion, "secret.password")
	require.Error(t, err)
	p, err := e.Compile(Response, `'secret.password'`)
	require.NoError(t, err)
	require.False(t, p.Uses("secret"))
	p, err = e.Compile(Request, `secret['password']`)
	require.NoError(t, err)
	require.True(t, p.Uses("secret"))
	same, err := e.Compile(Request, `secret['password']`)
	require.NoError(t, err)
	require.Same(t, p, same)
}

func TestInterpolationFormsEscapingAndNestedCEL(t *testing.T) {
	e := fixedEngine()
	vars := map[string]any{"input": map[string]any{"id": "a/b ?#", "n": int64(7)}}
	for _, tc := range []struct {
		value any
		path  bool
		want  any
	}{
		{map[string]any(nil), false, nil},
		{[]any(nil), false, nil},
		{"/x/${input.id}", true, "/x/a%2Fb%20%3F%23"},
		{"$${input.id}", false, "${input.id}"},
		{"v=${input.n}", false, "v=7"},
		{"${input.n}", false, int64(7)},
		{"${{'a': {'b': 2}}.a.b}", false, int64(2)},
		{"${'}' + '{'}", false, "}{"},
		{map[string]any{"$expr": "[input.n, 2]"}, false, []any{int64(7), int64(2)}},
		{map[string]any{"x": []any{"${input.n}"}}, false, map[string]any{"x": []any{int64(7)}}},
	} {
		v, err := e.Value(Request, tc.value, tc.path)
		require.NoError(t, err)
		got, err := v.Eval(context.Background(), vars)
		require.NoError(t, err)
		require.Equal(t, tc.want, got)
	}
	for _, bad := range []any{"${input.x", "${undefined.x}", map[string]any{"$expr": "1", "ignored": 2}} {
		_, err := e.Value(Request, bad, false)
		require.Error(t, err)
	}
}

func TestExpressionLimits(t *testing.T) {
	e := New(Options{CostLimit: 10})
	p, err := e.Compile(Request, "input.x.map(x, x * x)")
	require.NoError(t, err)
	_, err = p.Eval(context.Background(), map[string]any{"input": map[string]any{"x": []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}}})
	require.ErrorContains(t, err, "SF_EXPR_LIMIT")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	p, err = e.Compile(Request, "1 + 2")
	require.NoError(t, err)
	_, err = p.Eval(ctx, nil)
	require.ErrorIs(t, err, context.Canceled)
}

func TestInterpolationCELQuotedLiteralsAndComments(t *testing.T) {
	e := fixedEngine()
	for source, want := range map[string]string{
		"${r'ends\\'}":                      "ends\\",
		"${'''one ' } two'''}":              "one ' } two",
		"${1 // } ignored delimiter\n + 2}": "3",
	} {
		v, err := e.Value(Request, "value="+source, false)
		require.NoError(t, err)
		got, err := v.Eval(context.Background(), nil)
		require.NoError(t, err)
		require.Equal(t, "value="+want, got)
	}
}

func TestConcurrentCompileSharesProgramAndEnv(t *testing.T) {
	e := fixedEngine()
	const workers = 12
	programs := make([]*Program, workers)
	var wg sync.WaitGroup
	for i := range workers {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			p, err := e.Compile(Request, "input.a + input.b")
			require.NoError(t, err)
			programs[i] = p
			got, err := p.Eval(context.Background(), map[string]any{"input": map[string]any{"a": int64(2), "b": int64(3)}})
			require.NoError(t, err)
			require.Equal(t, int64(5), got)
		}(i)
	}
	wg.Wait()
	for i := 1; i < workers; i++ {
		require.Same(t, programs[0], programs[i])
	}
}
