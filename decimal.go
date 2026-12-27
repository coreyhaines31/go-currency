package currency

import (
	"errors"
	"math/big"
	"strings"
)

// MaxScale is the largest number of decimal places a Decimal holds.
const MaxScale = 28

// maxMantissa is 2^96 - 1, the largest mantissa a Decimal holds.
var maxMantissa = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 96), big.NewInt(1))

// ErrOverflow reports a result outside the range of a Decimal (a 96-bit
// mantissa) or of an int64 count of minor units.
var ErrOverflow = errors.New("amount is out of range")

// errInexact is an internal signal that digits would be lost.
var errInexact = errors.New("inexact")

// Decimal is an exact base-10 number: a mantissa below 2^96 with a scale of 0
// to 28 decimal places. It keeps its scale, so 1.50 and 1.5 print
// differently, and zero is never negative. The zero value is 0.
//
// Decimal values are immutable and safe to copy and share.
type Decimal struct {
	mant  *big.Int // magnitude; nil means zero
	neg   bool
	scale int
}

// makeDecimal builds a Decimal, making zero non-negative.
func makeDecimal(mant *big.Int, neg bool, scale int) Decimal {
	if mant.Sign() == 0 {
		return Decimal{scale: scale}
	}
	return Decimal{mant: mant, neg: neg, scale: scale}
}

func (d Decimal) mantissa() *big.Int {
	if d.mant == nil {
		return new(big.Int)
	}
	return d.mant
}

// Scale returns the number of decimal places.
func (d Decimal) Scale() int { return d.scale }

// IsZero reports whether d is zero at any scale.
func (d Decimal) IsZero() bool { return d.mant == nil || d.mant.Sign() == 0 }

// IsNegative reports whether d is below zero.
func (d Decimal) IsNegative() bool { return d.neg }

// Abs returns d without its sign, keeping the scale.
func (d Decimal) Abs() Decimal { return Decimal{mant: d.mant, scale: d.scale} }

// String returns the plain decimal text, such as "-12.30" or "0.05".
func (d Decimal) String() string {
	digits := d.mantissa().String()
	if d.scale > 0 {
		if len(digits) <= d.scale {
			digits = strings.Repeat("0", d.scale-len(digits)+1) + digits
		}
		digits = digits[:len(digits)-d.scale] + "." + digits[len(digits)-d.scale:]
	}
	if d.neg {
		return "-" + digits
	}
	return digits
}

// parseDecimalExact reads unsigned plain digits with at most one '.', already
// checked by the caller. Like a 96-bit decimal, it keeps the longest prefix of
// significant digits that fits in 96 bits and drops the rest, which must be
// zeros; digits past scale 28 must be zeros too. It returns ErrOverflow when
// integer digits would be dropped and errInexact when a non-zero digit would.
func parseDecimalExact(body string) (Decimal, error) {
	frac := 0
	if dot := strings.IndexByte(body, '.'); dot >= 0 {
		frac = len(body) - dot - 1
		body = body[:dot] + body[dot+1:]
	}
	sig := strings.TrimLeft(body, "0")
	if sig == "" {
		return Decimal{scale: min(frac, MaxScale)}, nil
	}
	kept := min(len(sig), 29)
	mant, _ := new(big.Int).SetString(sig[:kept], 10)
	if mant.Cmp(maxMantissa) > 0 {
		kept--
		mant.SetString(sig[:kept], 10)
	}
	dropped := sig[kept:]
	if len(dropped) > frac {
		return Decimal{}, ErrOverflow
	}
	if strings.Trim(dropped, "0") != "" {
		return Decimal{}, errInexact
	}
	scale := frac - len(dropped)
	if extra := scale - MaxScale; extra > 0 {
		keptDigits := sig[:kept]
		if extra >= len(keptDigits) || strings.Trim(keptDigits[len(keptDigits)-extra:], "0") != "" {
			return Decimal{}, errInexact
		}
		mant.SetString(keptDigits[:len(keptDigits)-extra], 10)
		scale = MaxScale
	}
	return makeDecimal(mant, false, scale), nil
}

// rescale returns d with exactly scale decimal places, padding with zeros or
// rounding with mode. With exact set, it fails with errInexact instead of
// dropping a non-zero digit.
func (d Decimal) rescale(scale int, mode Rounding, exact bool) (Decimal, error) {
	if d.scale == scale {
		return d, nil
	}
	if d.IsZero() {
		return Decimal{scale: scale}, nil
	}
	if d.scale < scale {
		p := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale-d.scale)), nil)
		m := p.Mul(p, d.mant)
		if m.Cmp(maxMantissa) > 0 {
			return Decimal{}, ErrOverflow
		}
		return makeDecimal(m, d.neg, scale), nil
	}
	div := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(d.scale-scale)), nil)
	q, r := new(big.Int).QuoRem(d.mant, div, new(big.Int))
	if r.Sign() != 0 {
		if exact {
			return Decimal{}, errInexact
		}
		half := r.Mul(r, big.NewInt(2)).Cmp(div) // 2r compared with the divisor
		if roundsUp(mode, d.neg, q.Bit(0) == 1, half) {
			q.Add(q, big.NewInt(1))
		}
	}
	return makeDecimal(q, d.neg, scale), nil
}

// roundsUp reports whether to add one to a truncated magnitude with a non-zero
// remainder; half is -1, 0 or 1 as the remainder is below, at or above half.
func roundsUp(mode Rounding, neg, odd bool, half int) bool {
	switch mode {
	case HalfEven:
		return half > 0 || (half == 0 && odd)
	case HalfAwayFromZero:
		return half >= 0
	case HalfTowardZero:
		return half > 0
	case TowardZero:
		return false
	case AwayFromZero:
		return true
	case Ceiling:
		return !neg
	case Floor:
		return neg
	}
	return false
}
