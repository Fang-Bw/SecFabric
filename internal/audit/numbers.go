package audit

import (
	"encoding/json"
	"errors"
	"math/big"
	"strings"
)

// normalizeNumbers preserves exact numeric values while removing representation
// differences introduced by JSONB (decimal notation, scale and negative zero).
func normalizeNumbers(value any) (any, error) {
	switch typed := value.(type) {
	case json.Number:
		return canonicalNumber(typed)
	case map[string]any:
		for key, child := range typed {
			normalized, err := normalizeNumbers(child)
			if err != nil {
				return nil, err
			}
			typed[key] = normalized
		}
	case []any:
		for index, child := range typed {
			normalized, err := normalizeNumbers(child)
			if err != nil {
				return nil, err
			}
			typed[index] = normalized
		}
	}
	return value, nil
}

// canonicalNumber represents a nonzero value as signed integer coefficient
// without leading/trailing zeros, followed by e<exponent> unless exponent is 0.
// Exponents use arbitrary precision too: normalization never expands 10^n or
// rounds through float64. The input has already passed JSON number validation.
func canonicalNumber(number json.Number) (json.Number, error) {
	digits := number.String()
	sign := ""
	if strings.HasPrefix(digits, "-") {
		sign, digits = "-", digits[1:]
	}
	exponent := new(big.Int)
	if index := strings.IndexAny(digits, "eE"); index >= 0 {
		if _, ok := exponent.SetString(digits[index+1:], 10); !ok {
			return "", errors.New("invalid audit numeric exponent")
		}
		digits = digits[:index]
	}
	if point := strings.IndexByte(digits, '.'); point >= 0 {
		exponent.Sub(exponent, big.NewInt(int64(len(digits)-point-1)))
		digits = digits[:point] + digits[point+1:]
	}
	digits = strings.TrimLeft(digits, "0")
	if digits == "" {
		return json.Number("0"), nil
	}
	coefficient := strings.TrimRight(digits, "0")
	exponent.Add(exponent, big.NewInt(int64(len(digits)-len(coefficient))))
	if exponent.Sign() == 0 {
		return json.Number(sign + coefficient), nil
	}
	return json.Number(sign + coefficient + "e" + exponent.String()), nil
}
