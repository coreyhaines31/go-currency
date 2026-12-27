package currency

import (
	"errors"
	"math"
	"testing"
)

func cur(t *testing.T, code string) Currency {
	t.Helper()
	c, err := Lookup(code)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func amount(t *testing.T, s string) Decimal {
	t.Helper()
	d, err := ParseAmount(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func rounded(t *testing.T, s, code string, mode Rounding) string {
	t.Helper()
	r, err := RoundWith(amount(t, s), cur(t, code), mode)
	if err != nil {
		return "error"
	}
	return r.String()
}

func TestParseKeepsPlainDecimals(t *testing.T) {
	cases := map[string]string{
		"12": "12", "1.50": "1.50", "-0.5": "-0.5", "+7.25": "7.25", "0012.3": "12.3",
		"-0": "0", "-0.00": "0.00",
		// Trailing zeros past 28 places or past 96 bits are dropped, not rejected.
		"1.00000000000000000000000000000":   "1.0000000000000000000000000000",
		"0.000000000000000000000000000000":  "0.0000000000000000000000000000",
		"79228162514264337593543950335":     "79228162514264337593543950335",
		"79228162514264337593543950335.000": "79228162514264337593543950335",
		"0.0000000000000000000000000001":    "0.0000000000000000000000000001",
	}
	for in, want := range cases {
		if got := amount(t, in).String(); got != want {
			t.Errorf("ParseAmount(%q) = %s, want %s", in, got, want)
		}
	}
	if d := amount(t, "-0.00"); d.IsNegative() || !d.IsZero() || d.Scale() != 2 {
		t.Errorf("ParseAmount(-0.00) = %+v, want non-negative zero with scale 2", d)
	}
}

func TestParseRejectsMalformedAmounts(t *testing.T) {
	cases := map[string]string{
		"":                                 "empty amount",
		"-":                                "expected a digit before the decimal point",
		"abc":                              "unexpected character at position 1",
		"1.":                               "expected a digit after the decimal point",
		".5":                               "expected a digit before the decimal point",
		"1.2.3":                            "unexpected character at position 4",
		"1,000":                            "unexpected character at position 2",
		" 1":                               "unexpected character at position 1",
		"1e5":                              "unexpected character at position 2",
		"--1":                              "unexpected character at position 2",
		"1-":                               "unexpected character at position 2",
		"NaN":                              "unexpected character at position 1",
		"0.12345678901234567890123456789":  "more than 28 decimal places",
		"99999999999999999999999999999999": "amount is too large",
		"79228162514264337593543950336":    "amount is too large",
		"7922816251426433759354395033.51":  "more than 28 decimal places",
	}
	for in, reason := range cases {
		_, err := ParseAmount(in)
		var bad *InvalidAmountError
		if !errors.As(err, &bad) || bad.Input != in || bad.Reason != reason {
			t.Errorf("ParseAmount(%q) error = %v, want reason %q", in, err, reason)
		}
	}
	_, err := ParseAmount("1,000")
	if err == nil || err.Error() != `invalid amount "1,000": unexpected character at position 2` {
		t.Errorf("error text = %v", err)
	}
}

func TestDefaultRoundingIsHalfAwayFromZero(t *testing.T) {
	mode := DefaultRounding()
	cases := []struct{ in, code, want string }{
		{"12.345", "USD", "12.35"},
		{"-12.345", "USD", "-12.35"},
		{"12.344", "USD", "12.34"},
		{"12.3", "USD", "12.30"},
		{"0.5", "JPY", "1"},
		{"-0.5", "JPY", "-1"},
		{"1.2345", "BHD", "1.235"},
		{"1.00005", "CLF", "1.0001"},
		{"-0.001", "USD", "0.00"},
		{"0.0000000000000000000000000001", "USD", "0.00"},
		{"7922816251426433759354395033.5", "JPY", "7922816251426433759354395034"},
	}
	for _, c := range cases {
		if got := rounded(t, c.in, c.code, mode); got != c.want {
			t.Errorf("round %s %s = %s, want %s", c.in, c.code, got, c.want)
		}
	}
	r, err := Round(amount(t, "2.675"), cur(t, "USD"))
	if err != nil || r.String() != "2.68" {
		t.Errorf("Round(2.675) = %v, %v", r, err)
	}
	if r, _ := Round(amount(t, "-0.001"), cur(t, "USD")); r.IsNegative() {
		t.Error("rounding to zero left a negative sign")
	}
}

func TestHalfEvenRoundsTiesToTheEvenDigit(t *testing.T) {
	cases := []struct{ in, code, want string }{
		{"12.345", "USD", "12.34"},
		{"12.355", "USD", "12.36"},
		{"-12.345", "USD", "-12.34"},
		{"2.5", "JPY", "2"},
		{"3.5", "JPY", "4"},
		{"12.3451", "USD", "12.35"},
	}
	for _, c := range cases {
		if got := rounded(t, c.in, c.code, HalfEven); got != c.want {
			t.Errorf("half-even %s %s = %s, want %s", c.in, c.code, got, c.want)
		}
	}
}

func TestOtherRoundingModes(t *testing.T) {
	cases := []struct {
		in   string
		mode Rounding
		want string
	}{
		{"12.345", HalfTowardZero, "12.34"},
		{"-12.345", HalfTowardZero, "-12.34"},
		{"12.3451", HalfTowardZero, "12.35"},
		{"12.341", Ceiling, "12.35"},
		{"-12.349", Ceiling, "-12.34"},
		{"12.349", Floor, "12.34"},
		{"-12.341", Floor, "-12.35"},
		{"-0.004", Floor, "-0.01"},
		{"12.349", TowardZero, "12.34"},
		{"-12.349", TowardZero, "-12.34"},
		{"12.341", AwayFromZero, "12.35"},
		{"-12.341", AwayFromZero, "-12.35"},
		{"12.340", AwayFromZero, "12.34"},
	}
	for _, c := range cases {
		if got := rounded(t, c.in, "USD", c.mode); got != c.want {
			t.Errorf("%v %s = %s, want %s", c.mode, c.in, got, c.want)
		}
	}
}

func TestRoundingErrors(t *testing.T) {
	var none *NoMinorUnitsError
	if _, err := Round(amount(t, "1.5"), cur(t, "XAU")); !errors.As(err, &none) {
		t.Errorf("Round(XAU) error = %v, want NoMinorUnitsError", err)
	}
	if _, err := Round(amount(t, "79228162514264337593543950335"), cur(t, "USD")); !errors.Is(err, ErrOverflow) {
		t.Errorf("Round(max USD) error = %v, want ErrOverflow", err)
	}
	if got := rounded(t, "79228162514264337593543950335", "JPY", HalfEven); got != "79228162514264337593543950335" {
		t.Errorf("round max JPY = %s", got)
	}
}

func TestRoundingNamesParse(t *testing.T) {
	cases := map[string]Rounding{
		"half-even": HalfEven, "BANKERS": HalfEven, "half-up": HalfAwayFromZero,
		"floor": Floor, "Half-Down": HalfTowardZero, "up": AwayFromZero,
		"down": TowardZero, "truncate": TowardZero,
	}
	for name, want := range cases {
		if got, err := ParseRounding(name); err != nil || got != want {
			t.Errorf("ParseRounding(%q) = %v, %v; want %v", name, got, err, want)
		}
	}
	for _, name := range RoundingNames() {
		r, err := ParseRounding(name)
		if err != nil || r.String() != name {
			t.Errorf("round trip %q = %v, %v", name, r, err)
		}
	}
	_, err := ParseRounding("sideways")
	var unknown *UnknownRoundingError
	if !errors.As(err, &unknown) || unknown.Name != "sideways" {
		t.Errorf("ParseRounding(sideways) error = %v", err)
	}
	var zero Rounding
	if zero != DefaultRounding() {
		t.Error("the zero Rounding is not the default")
	}
}

func TestMinorUnitConversion(t *testing.T) {
	toMinor := []struct {
		in, code string
		want     int64
	}{
		{"12.34", "USD", 1234},
		{"12.3", "USD", 1230},
		{"-0.07", "USD", -7},
		{"1500", "JPY", 1500},
		{"1.234", "BHD", 1234},
		{"1", "CLF", 10000},
		{"-0", "USD", 0},
	}
	for _, c := range toMinor {
		if got, err := ToMinor(amount(t, c.in), cur(t, c.code)); err != nil || got != c.want {
			t.Errorf("ToMinor(%s %s) = %d, %v; want %d", c.in, c.code, got, err, c.want)
		}
	}
	fromMinor := []struct {
		n    int64
		code string
		want string
	}{
		{1234, "USD", "12.34"},
		{-5, "USD", "-0.05"},
		{1500, "JPY", "1500"},
		{1234, "BHD", "1.234"},
		{0, "USD", "0.00"},
		{5, "CLF", "0.0005"},
		{math.MinInt64, "USD", "-92233720368547758.08"},
	}
	for _, c := range fromMinor {
		if got, err := FromMinor(c.n, cur(t, c.code)); err != nil || got.String() != c.want {
			t.Errorf("FromMinor(%d %s) = %v, %v; want %s", c.n, c.code, got, err, c.want)
		}
	}
	var none *NoMinorUnitsError
	if _, err := FromMinor(1, cur(t, "XAU")); !errors.As(err, &none) {
		t.Errorf("FromMinor(XAU) error = %v", err)
	}
	if _, err := ToMinor(amount(t, "1"), cur(t, "XAU")); !errors.As(err, &none) {
		t.Errorf("ToMinor(XAU) error = %v", err)
	}
}

func TestMinorUnitConversionRoundTrips(t *testing.T) {
	xs := []int64{0, 1, -1, 99, -100, 1234, 1000000, math.MaxInt64, math.MinInt64}
	for _, code := range []string{"USD", "JPY", "BHD", "CLF"} {
		c := cur(t, code)
		for _, n := range xs {
			d, err := FromMinor(n, c)
			if err != nil {
				t.Fatal(err)
			}
			if back, err := ToMinor(d, c); err != nil || back != n {
				t.Errorf("%s round trip %d = %d, %v", code, n, back, err)
			}
		}
	}
	usd := cur(t, "USD")
	for _, s := range []string{"12.34", "-12.34", "0.00", "1500.00"} {
		n, err := ToMinor(amount(t, s), usd)
		if err != nil {
			t.Fatal(err)
		}
		if d, _ := FromMinor(n, usd); d.String() != s {
			t.Errorf("round trip %s = %s", s, d)
		}
	}
}

func TestInexactMinorConversionFailsUnlessRounded(t *testing.T) {
	usd := cur(t, "USD")
	_, err := ToMinor(amount(t, "12.345"), usd)
	var inexact *InexactAmountError
	if !errors.As(err, &inexact) || inexact.Code != "USD" || inexact.MinorUnits != 2 {
		t.Errorf("ToMinor(12.345) error = %v, want InexactAmountError{USD 2}", err)
	}
	if n, _ := ToMinorRounded(amount(t, "12.345"), usd, HalfEven); n != 1234 {
		t.Errorf("half-even = %d", n)
	}
	if n, _ := ToMinorRounded(amount(t, "12.345"), usd, DefaultRounding()); n != 1235 {
		t.Errorf("default = %d", n)
	}
	if n, _ := ToMinor(amount(t, "12.340"), usd); n != 1234 {
		t.Errorf("12.340 = %d", n)
	}
	if n, _ := ToMinorRounded(amount(t, "1.5"), cur(t, "JPY"), HalfEven); n != 2 {
		t.Errorf("1.5 JPY half-even = %d", n)
	}
}

func TestMinorConversionOverflowFails(t *testing.T) {
	usd := cur(t, "USD")
	if _, err := ToMinor(amount(t, "92233720368547758.08"), usd); !errors.Is(err, ErrOverflow) {
		t.Errorf("ToMinor(max+1) error = %v, want ErrOverflow", err)
	}
	if n, err := ToMinor(amount(t, "-92233720368547758.08"), usd); err != nil || n != math.MinInt64 {
		t.Errorf("ToMinor(min) = %d, %v", n, err)
	}
	if _, err := ToMinor(amount(t, "7922816251426433759354395033"), cur(t, "CLF")); !errors.Is(err, ErrOverflow) {
		t.Errorf("ToMinor(huge CLF) error = %v, want ErrOverflow", err)
	}
}
