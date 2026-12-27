package currency

import (
	"fmt"
	"strings"
)

// Locale is a supported formatting locale. Patterns, separators and symbols
// come from CLDR 49.1. The zero value is EnUS.
type Locale int

const (
	// EnUS uses ¤#,##0.00: $1,234.50.
	EnUS Locale = iota
	// DeDE uses #,##0.00 ¤ with '.' groups and ',' decimals: 1.234,50 €.
	DeDE
	// FrFR uses #,##0.00 ¤ with narrow no-break space groups and ','
	// decimals: 1 234,50 €.
	FrFR
	// JaJP uses ¤#,##0.00: ￥1,235.
	JaJP
	// EnIN uses ¤#,##,##0.00 with Indian grouping: ₹12,34,567.89.
	EnIN
)

var localeTags = []string{"en-US", "de-DE", "fr-FR", "ja-JP", "en-IN"}

// Tag returns the canonical BCP 47 tag of a locale, such as "de-DE".
func (l Locale) Tag() string {
	if l >= 0 && int(l) < len(localeTags) {
		return localeTags[l]
	}
	return fmt.Sprintf("Locale(%d)", int(l))
}

// String returns the locale's tag.
func (l Locale) String() string { return l.Tag() }

// LocaleTags returns every supported locale tag in canonical spelling.
func LocaleTags() []string { return append([]string(nil), localeTags...) }

// UnknownLocaleError reports that no supported locale has a tag.
type UnknownLocaleError struct {
	Tag string
}

func (e *UnknownLocaleError) Error() string { return "unsupported locale " + e.Tag }

// ParseLocale returns a locale by tag, ignoring ASCII case and accepting '_'
// for '-': "en-US", "de_de". The bare languages "en", "de", "fr" and "ja"
// mean en-US, de-DE, fr-FR and ja-JP.
func ParseLocale(tag string) (Locale, error) {
	switch asciiLower(strings.ReplaceAll(tag, "_", "-")) {
	case "en-us", "en":
		return EnUS, nil
	case "de-de", "de":
		return DeDE, nil
	case "fr-fr", "fr":
		return FrFR, nil
	case "ja-jp", "ja":
		return JaJP, nil
	case "en-in":
		return EnIN, nil
	}
	return 0, &UnknownLocaleError{Tag: tag}
}

// Display chooses between the currency's symbol ($, €) and its code (USD,
// EUR). The zero value is DisplaySymbol.
type Display int

const (
	// DisplaySymbol shows the locale's symbol, such as $ or €.
	DisplaySymbol Display = iota
	// DisplayCode shows the alphabetic code, such as USD.
	DisplayCode
)

// FormatOptions say how FormatWith lays out an amount. The zero value formats
// for en-US with the symbol, rounding half away from zero.
type FormatOptions struct {
	Locale   Locale
	Display  Display
	Rounding Rounding
}

const (
	nbsp  = "\u00a0" // NO-BREAK SPACE, between the number and a symbol or code
	nnbsp = "\u202f" // NARROW NO-BREAK SPACE, the fr-FR group separator
)

// Symbol returns the locale's symbol for a currency (CLDR), or the code
// when CLDR has none.
func Symbol(c Currency, l Locale) string {
	if s, ok := tables().symbols[l.Tag()][c.Code]; ok {
		return s
	}
	return c.Code
}

// Format formats an amount for a locale with the currency symbol, rounding
// half away from zero to the currency's minor units: 1234.5 EUR in DeDE is
// "1.234,50 €". It fails with ErrOverflow when rounding overflows.
func Format(amount Decimal, c Currency, l Locale) (string, error) {
	return FormatWith(amount, c, FormatOptions{Locale: l})
}

// FormatWith formats an amount with explicit options. The amount is rounded
// to the currency's minor units with opts.Rounding; a code without minor
// units (XAU, XXX) keeps the amount's own decimal places. A minus sign goes in
// front of everything.
func FormatWith(amount Decimal, c Currency, opts FormatOptions) (string, error) {
	value := amount
	if c.HasMinorUnits {
		r, err := RoundWith(amount, c, opts.Rounding)
		if err != nil {
			return "", err
		}
		value = r
	}
	mark := c.Code
	if opts.Display == DisplaySymbol {
		mark = Symbol(c, opts.Locale)
	}
	var b strings.Builder
	if value.IsNegative() {
		b.WriteString("-")
	}
	number := FormatNumber(value, opts.Locale)
	switch opts.Locale {
	case DeDE, FrFR:
		b.WriteString(number)
		b.WriteString(nbsp)
		b.WriteString(mark)
	default:
		b.WriteString(mark)
		if needsSpace(mark) {
			b.WriteString(nbsp)
		}
		b.WriteString(number)
	}
	return b.String(), nil
}

// FormatNumber returns the unsigned number with the locale's group and
// decimal separators only, such as "1.234,50" for DeDE.
func FormatNumber(value Decimal, l Locale) string {
	text := value.Abs().String()
	intPart, frac, hasFrac := strings.Cut(text, ".")
	group, point := ",", "."
	switch l {
	case DeDE:
		group, point = ".", ","
	case FrFR:
		group, point = nnbsp, ","
	}
	var b strings.Builder
	for i := range len(intPart) {
		if i > 0 && isGroupBreak(len(intPart)-i, l == EnIN) {
			b.WriteString(group)
		}
		b.WriteByte(intPart[i])
	}
	if hasFrac {
		b.WriteString(point)
		b.WriteString(frac)
	}
	return b.String()
}

// isGroupBreak reports whether a group separator goes before the digit with
// left digits still to write. Western grouping puts one every 3 digits;
// Indian grouping puts one before the last 3 digits and then every 2.
func isGroupBreak(left int, indian bool) bool {
	switch {
	case left < 3:
		return false
	case left == 3:
		return true
	case indian:
		return (left-3)%2 == 0
	}
	return left%3 == 0
}

// needsSpace reports whether a prefix mark needs a no-break space before the
// digits (CLDR currencySpacing): a mark ending in an ASCII letter or
// punctuation does ("CHF 12.00", "Cg. 12.00"); one ending in '$' or a
// non-ASCII currency sign does not ("$12.00", "CA$12.00", "₹12.00").
func needsSpace(mark string) bool {
	if mark == "" {
		return false
	}
	last := mark[len(mark)-1]
	return last < 0x80 && last != '$'
}
