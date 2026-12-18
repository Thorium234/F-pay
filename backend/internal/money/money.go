// Package money provides exact decimal arithmetic for F-Pay.
// Quantities arrive as decimal strings and monetary values are integer minor units.
// No binary floating-point arithmetic is used for financial values.
package money

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strings"
)

var quantityPattern = regexp.MustCompile(`^(\d{1,11})(?:\.(\d{1,3}))?$`)

// ParseQuantity parses a non-negative NUMERIC(14,3) decimal string.
func ParseQuantity(s string) (*big.Rat, error) {
	s = strings.TrimSpace(s)
	m := quantityPattern.FindStringSubmatch(s)
	if m == nil {
		return nil, fmt.Errorf("invalid quantity %q: expected up to 11 integer digits and at most 3 decimal places", s)
	}
	numStr := m[1]
	scale := len(m[2])
	if scale > 0 {
		numStr += m[2]
	}
	num, ok := new(big.Int).SetString(numStr, 10)
	if !ok {
		return nil, fmt.Errorf("invalid quantity %q", s)
	}
	den := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
	return new(big.Rat).SetFrac(num, den), nil
}

// FormatQuantity formats a quantity with exactly three decimal places.
func FormatQuantity(q *big.Rat) string {
	if q == nil {
		return "0.000"
	}
	minorScaled := roundToScale(q, 3)
	neg := minorScaled.Sign() < 0
	abs := new(big.Int).Abs(minorScaled)
	intPart := new(big.Int)
	fracPart := new(big.Int)
	intPart.QuoRem(abs, big.NewInt(1000), fracPart)
	return fmt.Sprintf("%s%s.%03d", signPrefix(neg), intPart.String(), fracPart.Int64())
}

// RateToMinor multiplies a quantity by a rate expressed in minor units per unit
// and rounds the result half-away-from-zero to whole minor units.
func RateToMinor(quantity *big.Rat, rateMinor int64) (int64, error) {
	if quantity == nil {
		return 0, fmt.Errorf("nil quantity")
	}
	if rateMinor < 0 {
		return 0, fmt.Errorf("rate must not be negative")
	}
	product := new(big.Rat).Mul(quantity, new(big.Rat).SetInt64(rateMinor))
	return RatToMinor(product)
}

// RatToMinor rounds a rational value half-away-from-zero to integer minor units.
func RatToMinor(r *big.Rat) (int64, error) {
	if r == nil {
		return 0, fmt.Errorf("nil amount")
	}
	q, rem := new(big.Int).QuoRem(r.Num(), r.Denom(), new(big.Int))
	twiceRem := new(big.Int).Mul(new(big.Int).Abs(rem), big.NewInt(2))
	if twiceRem.Cmp(r.Denom()) >= 0 {
		if r.Sign() >= 0 {
			q.Add(q, big.NewInt(1))
		} else {
			q.Sub(q, big.NewInt(1))
		}
	}
	if !q.IsInt64() {
		return 0, fmt.Errorf("amount overflows int64 minor units")
	}
	return q.Int64(), nil
}

func roundToScale(r *big.Rat, scale int) *big.Int {
	factor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
	scaled := new(big.Rat).Mul(r, new(big.Rat).SetInt(factor))
	out, err := RatToMinor(scaled)
	if err != nil {
		return big.NewInt(0)
	}
	return big.NewInt(out)
}

func signPrefix(neg bool) string {
	if neg {
		return "-"
	}
	return ""
}

// AddMinor adds two int64 minor-unit amounts without overflow.
func AddMinor(a, b int64) (int64, error) {
	if b > 0 && a > math.MaxInt64-b {
		return 0, fmt.Errorf("amount overflow")
	}
	if b < 0 && a < math.MinInt64-b {
		return 0, fmt.Errorf("amount underflow")
	}
	return a + b, nil
}
