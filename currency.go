// Package currency looks up ISO 4217 currencies, rounds amounts to a currency's
// minor units, converts between amounts and integer minor units, and formats
// amounts for a few locales.
//
// Amounts are exact base-10 [Decimal] values; nothing uses binary floating
// point. The currency data is embedded in the package, so it needs no files and
// makes no network calls at run time.
package currency

import "fmt"

// Kind says what kind of code an entry is.
type Kind int

const (
	// Circulating is a currency in circulation, such as USD or EUR.
	Circulating Kind = iota
	// Fund is a fund or unit of account, such as CLF or USN.
	Fund
	// Metal is a precious metal: XAU, XAG, XPD, XPT.
	Metal
	// Special is another ISO code: bond-market units, SDR, XSU, XUA, XTS
	// (testing) and XXX (no currency).
	Special
)

// String returns the lower-case name of a kind: "circulating", "fund",
// "metal" or "special".
func (k Kind) String() string {
	switch k {
	case Circulating:
		return "circulating"
	case Fund:
		return "fund"
	case Metal:
		return "metal"
	case Special:
		return "special"
	}
	return fmt.Sprintf("Kind(%d)", int(k))
}

// Currency is one bundled currency.
type Currency struct {
	// Code is the upper-case alphabetic code, such as "USD".
	Code string
	// Numeric is the three-digit numeric code with leading zeros, such as
	// "840" or "008".
	Numeric string
	// Name is the English name, such as "US Dollar".
	Name string
	// MinorUnits is the number of decimal digits of the minor unit (2 for
	// USD, 0 for JPY). It is meaningful only when HasMinorUnits is true.
	MinorUnits int
	// HasMinorUnits is false for codes without a minor unit (gold, silver,
	// SDR, XXX and the other codes ISO lists as "N.A.").
	HasMinorUnits bool
	Kind          Kind
}

// UnknownCurrencyError reports that no bundled currency has a code.
type UnknownCurrencyError struct {
	Code string
}

func (e *UnknownCurrencyError) Error() string {
	return "unknown currency code " + e.Code
}

// NoMinorUnitsError reports that a currency has no minor unit, so it cannot be
// rounded to or counted in one.
type NoMinorUnitsError struct {
	Code string
}

func (e *NoMinorUnitsError) Error() string {
	return e.Code + " has no minor units"
}

// Find returns the currency with an alphabetic code, ignoring ASCII case.
func Find(code string) (Currency, bool) {
	if len(code) != 3 {
		return Currency{}, false
	}
	i, ok := tables().byCode[asciiUpper(code)]
	if !ok {
		return Currency{}, false
	}
	return tables().currencies[i], true
}

// Lookup returns the currency with an alphabetic code, ignoring ASCII case, or
// an *UnknownCurrencyError.
func Lookup(code string) (Currency, error) {
	c, ok := Find(code)
	if !ok {
		return Currency{}, &UnknownCurrencyError{Code: code}
	}
	return c, nil
}

// FindNumeric returns the currency with a three-digit numeric code, such as
// "840". Shorter codes are padded with leading zeros, so "8" matches "008".
func FindNumeric(numeric string) (Currency, bool) {
	if numeric == "" || len(numeric) > 3 {
		return Currency{}, false
	}
	padded := "000"[len(numeric):] + numeric
	for _, c := range tables().currencies {
		if c.Numeric == padded {
			return c, true
		}
	}
	return Currency{}, false
}

// All returns every bundled currency, sorted by code. The caller owns the
// returned slice.
func All() []Currency {
	return append([]Currency(nil), tables().currencies...)
}

// MinorUnits returns the minor-unit digits for a code, such as 2 for "usd".
// It fails with an *UnknownCurrencyError or a *NoMinorUnitsError.
func MinorUnits(code string) (int, error) {
	c, err := Lookup(code)
	if err != nil {
		return 0, err
	}
	if !c.HasMinorUnits {
		return 0, &NoMinorUnitsError{Code: c.Code}
	}
	return c.MinorUnits, nil
}

func asciiUpper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'a' <= c && c <= 'z' {
			b[i] = c - 'a' + 'A'
		}
	}
	return string(b)
}

func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c - 'A' + 'a'
		}
	}
	return string(b)
}
