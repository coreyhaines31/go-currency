package currency

import (
	"errors"
	"fmt"
	"math/big"
)

// Rounding is a rounding mode for reducing an amount's decimal places.
// The zero value is HalfAwayFromZero, the default.
type Rounding int

const (
	// HalfAwayFromZero rounds to nearest, ties away from zero (12.345 -> 12.35,
	// -12.345 -> -12.35). It is the default.
	HalfAwayFromZero Rounding = iota
	// HalfEven rounds to nearest, ties to the even digit (banker's rounding).
	HalfEven
	// HalfTowardZero rounds to nearest, ties toward zero.
	HalfTowardZero
	// AwayFromZero always rounds away from zero.
	AwayFromZero
	// TowardZero always truncates toward zero.
	TowardZero
	// Ceiling always rounds toward positive infinity.
	Ceiling
	// Floor always rounds toward negative infinity.
	Floor
)

var roundingNames = []string{"half-away-from-zero", "half-even", "half-toward-zero", "away-from-zero", "toward-zero", "ceiling", "floor"}

// String returns the canonical name of a rounding mode, such as "half-even".
func (r Rounding) String() string {
	if r >= 0 && int(r) < len(roundingNames) {
		return roundingNames[r]
	}
	return fmt.Sprintf("Rounding(%d)", int(r))
}

// DefaultRounding returns the mode used when a caller does not pick one:
// half away from zero, the usual rule for prices and invoices.
func DefaultRounding() Rounding { return HalfAwayFromZero }

// RoundingNames returns every name ParseRounding accepts, in canonical
// spelling.
func RoundingNames() []string { return append([]string(nil), roundingNames...) }

// UnknownRoundingError reports that no rounding mode has a name.
type UnknownRoundingError struct {
	Name string
}

func (e *UnknownRoundingError) Error() string { return "unknown rounding mode " + e.Name }

// ParseRounding returns a rounding mode by name, ignoring ASCII case. Besides
// the canonical names it accepts "half-up" (half away from zero), "half-down"
// (half toward zero), "bankers" (half even), "up" (away from zero), "down"
// and "truncate" (toward zero).
func ParseRounding(name string) (Rounding, error) {
	switch asciiLower(name) {
	case "half-away-from-zero", "half-up":
		return HalfAwayFromZero, nil
	case "half-even", "bankers":
		return HalfEven, nil
	case "half-toward-zero", "half-down":
		return HalfTowardZero, nil
	case "away-from-zero", "up":
		return AwayFromZero, nil
	case "toward-zero", "down", "truncate":
		return TowardZero, nil
	case "ceiling":
		return Ceiling, nil
	case "floor":
		return Floor, nil
	}
	return 0, &UnknownRoundingError{Name: name}
}

// InvalidAmountError reports text that is not a plain decimal amount.
type InvalidAmountError struct {
	Input  string
	Reason string
}

func (e *InvalidAmountError) Error() string {
	return fmt.Sprintf("invalid amount \"%s\": %s", e.Input, e.Reason)
}

// InexactAmountError reports an amount with more decimal places than the
// currency's minor units.
type InexactAmountError struct {
	Code       string
	MinorUnits int
}

func (e *InexactAmountError) Error() string {
	return fmt.Sprintf("%s has %d minor digits", e.Code, e.MinorUnits)
}

// ParseAmount parses a plain decimal amount: an optional '+' or '-', one or
// more ASCII digits, and an optional '.' followed by one or more digits, such
// as "12", "-0.5" or "1234.50". It rejects empty text, spaces, grouping
// separators, exponents, "1." and ".5", and amounts with more than 28 decimal
// places or beyond the 96-bit range, with an *InvalidAmountError. The result
// keeps the written scale: "1.50" has two decimal places.
func ParseAmount(s string) (Decimal, error) {
	if s == "" {
		return Decimal{}, &InvalidAmountError{Input: "", Reason: "empty amount"}
	}
	start := 0
	if s[0] == '-' || s[0] == '+' {
		start = 1
	}
	intDigits, fracDigits, seenDot := 0, 0, false
	for i := start; i < len(s); i++ {
		switch b := s[i]; {
		case '0' <= b && b <= '9':
			if seenDot {
				fracDigits++
			} else {
				intDigits++
			}
		case b == '.' && !seenDot:
			seenDot = true
		default:
			return Decimal{}, &InvalidAmountError{Input: s, Reason: fmt.Sprintf("unexpected character at position %d", i+1)}
		}
	}
	if intDigits == 0 {
		return Decimal{}, &InvalidAmountError{Input: s, Reason: "expected a digit before the decimal point"}
	}
	if seenDot && fracDigits == 0 {
		return Decimal{}, &InvalidAmountError{Input: s, Reason: "expected a digit after the decimal point"}
	}
	d, err := parseDecimalExact(s[start:])
	switch {
	case errors.Is(err, ErrOverflow):
		return Decimal{}, &InvalidAmountError{Input: s, Reason: "amount is too large"}
	case err != nil:
		return Decimal{}, &InvalidAmountError{Input: s, Reason: "more than 28 decimal places"}
	}
	if s[0] == '-' {
		d = makeDecimal(d.mantissa(), true, d.scale)
	}
	return d, nil
}

func digitsOf(c Currency) (int, error) {
	if !c.HasMinorUnits {
		return 0, &NoMinorUnitsError{Code: c.Code}
	}
	return c.MinorUnits, nil
}

// Round rounds amount to the minor units of c with DefaultRounding. The
// result always has exactly that many decimal places ("12.3" USD -> "12.30").
// It fails with a *NoMinorUnitsError or ErrOverflow.
func Round(amount Decimal, c Currency) (Decimal, error) {
	return RoundWith(amount, c, DefaultRounding())
}

// RoundWith rounds amount to the minor units of c with mode.
func RoundWith(amount Decimal, c Currency, mode Rounding) (Decimal, error) {
	d, err := digitsOf(c)
	if err != nil {
		return Decimal{}, err
	}
	return amount.rescale(d, mode, false)
}

// ToMinor returns the amount as an integer count of minor units: "12.34" USD
// -> 1234, "1500" JPY -> 1500. It fails with an *InexactAmountError when the
// amount has more decimal places than the currency allows (use
// ToMinorRounded to round first), a *NoMinorUnitsError, or ErrOverflow
// outside the int64 range.
func ToMinor(amount Decimal, c Currency) (int64, error) {
	d, err := digitsOf(c)
	if err != nil {
		return 0, err
	}
	exact, err := amount.rescale(d, 0, true)
	if errors.Is(err, errInexact) {
		return 0, &InexactAmountError{Code: c.Code, MinorUnits: d}
	}
	if err != nil {
		return 0, err
	}
	return mantissaInt64(exact)
}

// ToMinorRounded rounds the amount with mode, then counts minor units:
// "12.345" USD half-even -> 1234.
func ToMinorRounded(amount Decimal, c Currency, mode Rounding) (int64, error) {
	r, err := RoundWith(amount, c, mode)
	if err != nil {
		return 0, err
	}
	return mantissaInt64(r)
}

// FromMinor returns the amount for a count of minor units: 1234 USD -> 12.34,
// 1500 JPY -> 1500. It fails with a *NoMinorUnitsError.
func FromMinor(minor int64, c Currency) (Decimal, error) {
	d, err := digitsOf(c)
	if err != nil {
		return Decimal{}, err
	}
	m := new(big.Int).SetInt64(minor)
	return makeDecimal(m.Abs(m), minor < 0, d), nil
}

// mantissaInt64 returns the signed mantissa of x; the scale is the caller's.
func mantissaInt64(x Decimal) (int64, error) {
	m := x.mantissa()
	if x.neg {
		m = new(big.Int).Neg(m)
	}
	if !m.IsInt64() {
		return 0, ErrOverflow
	}
	return m.Int64(), nil
}
