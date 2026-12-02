package audit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCanonicalNumbersLosslessAndRecursive(t *testing.T) {
	tests := []struct{ name, input, want string }{
		{"exponent", `{"n":1e-7}`, `{"n":1e-7}`},
		{"decimal", `{"n":0.0000001}`, `{"n":1e-7}`},
		{"trailingZeros", `{"n":123.45000}`, `{"n":12345e-2}`},
		{"positiveExponent", `{"n":1.2345E+7}`, `{"n":12345e3}`},
		{"integerZeros", `{"n":12345000}`, `{"n":12345e3}`},
		{"negativeZero", `{"n":-0.000e+999}`, `{"n":0}`},
		{"zero", `{"n":0}`, `{"n":0}`},
		{"largeIntegerA", `{"n":9007199254740992}`, `{"n":9007199254740992}`},
		{"largeIntegerB", `{"n":9007199254740993}`, `{"n":9007199254740993}`},
		{"largeNegative", `{"n":-9007199254740993.000}`, `{"n":-9007199254740993}`},
		{"largeExponent", `{"n":10e999999999999999999999}`, `{"n":1e1000000000000000000000}`},
		{"recursive", `{"a":[0.0000001,{"n":-0.0,"text":"1e-7"}]}`, `{"a":[1e-7,{"n":0,"text":"1e-7"}]}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := canonicalDetail([]byte(test.input))
			require.NoError(t, err)
			require.Equal(t, test.want, string(got))
		})
	}
}
