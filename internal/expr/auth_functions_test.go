package expr

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

// These literal vectors cover raw-digest encoding and key/message order; the
// conversion tests separately compare signatures with vendored flocks vectors.
func TestAuthenticationDigestFunctions(t *testing.T) {
	for source, want := range map[string]string{
		`hmacSHA1Hex('key', 'The quick brown fox jumps over the lazy dog')`:    "de7c9b85b8b78aa6bc8a7a36f70a90701c9db4d9",
		`hmacSHA1Base64('key', 'The quick brown fox jumps over the lazy dog')`: "3nybhbi3iqa8ino29wqQcBydtNk=",
		`md5Base64('abc')`:    "kAFQmDzST7DWlj99KOF/cg==",
		`sha256Base64('abc')`: "ungWv48Bz+pBQUDeXa4iI7ADYaOWF3qctBD/YfIAFa0=",
		`md5Base64('')`:       "1B2M2Y8AsgTpgAmY7PhCfg==",
		`sha256Base64('')`:    "47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU=",
	} {
		t.Run(source, func(t *testing.T) {
			program, err := fixedEngine().Compile(Authentication, source)
			require.NoError(t, err)
			got, err := program.Eval(context.Background(), nil)
			require.NoError(t, err)
			require.Equal(t, want, got)
		})
	}
}

func TestAuthenticationStagesReadEarlierSessionValues(t *testing.T) {
	for _, stage := range []Stage{Authentication, LoginResponse} {
		t.Run(string(stage), func(t *testing.T) {
			program, err := fixedEngine().Compile(stage, `auth.pubkey + config.suffix`)
			require.NoError(t, err)
			got, err := program.Eval(context.Background(), map[string]any{
				"auth": map[string]any{"pubkey": "FAKE-PUBLIC-KEY"}, "config": map[string]any{"suffix": "-test"},
			})
			require.NoError(t, err)
			require.Equal(t, "FAKE-PUBLIC-KEY-test", got)
		})
	}
	_, err := fixedEngine().Compile(LoginResponse, `secret.password`)
	require.Error(t, err)
}

func TestUTCFormatUsesNeutralTokensAndPreservesLiterals(t *testing.T) {
	for source, want := range map[string]string{
		`utcFormat(now, '%Y%m%dT%H%M%SZ')`:                                              "20231114T221320Z",
		`utcFormat(timestamp('2024-03-01T00:00:05+08:00'), '%Y-%m-%dT%H:%M:%SZ 2006年')`: "2024-02-29T16:00:05Z 2006年",
		`utcFormat(now, '')`:                       "",
		`utcFormat(now, 'Jan Mon MST 2006 01 02')`: "Jan Mon MST 2006 01 02",
	} {
		t.Run(source, func(t *testing.T) {
			program, err := fixedEngine().Compile(Signature, source)
			require.NoError(t, err)
			got, err := program.Eval(context.Background(), nil)
			require.NoError(t, err)
			require.Equal(t, want, got)
		})
	}
}

func TestUTCFormatRejectsUnknownOrDynamicPatternsAtCompileTime(t *testing.T) {
	for _, source := range []string{
		`utcFormat(now, '%x')`,
		`true ? 'unused' : utcFormat(now, '%z')`,
		`[now].map(ts, utcFormat(ts, '%f'))`,
		`utcFormat(now, '%')`,
		`utcFormat(now, '%%')`,
	} {
		_, err := fixedEngine().Compile(Authentication, source)
		require.ErrorContains(t, err, "utcFormat: unsupported pattern", source)
	}
	for _, source := range []string{`utcFormat(now, config.pattern)`, `utcFormat(now, '%Y' + '%m')`} {
		_, err := fixedEngine().Compile(Authentication, source)
		require.ErrorContains(t, err, "utcFormat: pattern must be a string literal", source)
	}
}
