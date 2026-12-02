package datakind

import (
	"encoding/json"
	"math"
	"math/big"
	"strings"
)

const maxSafeInteger = 1<<53 - 1

func validInteger(value any) bool {
	number, ok := Number(value)
	if !ok || math.Trunc(number) != number || math.Abs(number) > maxSafeInteger {
		return false
	}
	literal, encoded := value.(json.Number)
	if !encoded {
		return true
	}
	if !json.Valid([]byte(literal)) {
		return false
	}
	if number == 0 {
		// Reject nonzero underflow before exact parsing, and avoid constructing
		// enormous powers of ten for zero with an unbounded exponent.
		mantissa, _, _ := strings.Cut(string(literal), "e")
		mantissa, _, _ = strings.Cut(mantissa, "E")
		return !strings.ContainsAny(mantissa, "123456789")
	}
	// float64 alone can round a fractional JSON number to an integer. The
	// finite, nonzero range check above also bounds the useful exponent.
	exact, ok := new(big.Rat).SetString(string(literal))
	return ok && exact.IsInt()
}
