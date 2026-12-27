package currency

import (
	"errors"
	"testing"
)

const (
	sp  = "\u00a0" // no-break space
	nsp = "\u202f" // narrow no-break space
)

func fmtAmount(t *testing.T, s, code, tag string, display Display) string {
	t.Helper()
	l, err := ParseLocale(tag)
	if err != nil {
		return "error"
	}
	out, err := FormatWith(amount(t, s), cur(t, code), FormatOptions{Locale: l, Display: display})
	if err != nil {
		return "error"
	}
	return out
}

type fmtCase struct{ in, code, tag, want string }

func checkFormats(t *testing.T, display Display, cases []fmtCase) {
	t.Helper()
	for _, c := range cases {
		if got := fmtAmount(t, c.in, c.code, c.tag, display); got != c.want {
			t.Errorf("format %s %s %s = %q, want %q", c.in, c.code, c.tag, got, c.want)
		}
	}
}

func TestEnUSPlacesTheSymbolFirstWithCommaGroups(t *testing.T) {
	checkFormats(t, DisplaySymbol, []fmtCase{
		{"1234.5", "USD", "en-US", "$1,234.50"},
		{"-1234.5", "USD", "en-US", "-$1,234.50"},
		{"0", "USD", "en-US", "$0.00"},
		{"-0.001", "USD", "en-US", "$0.00"},
		{"999.995", "USD", "en-US", "$1,000.00"},
		{"1234567.891", "EUR", "en-US", "€1,234,567.89"},
		{"1234.5", "JPY", "en-US", "¥1,235"},
		{"1234.5", "CHF", "en-US", "CHF" + sp + "1,234.50"},
		{"1234.5", "CAD", "en-US", "CA$1,234.50"},
		{"1.2345", "BHD", "en-US", "BHD" + sp + "1.235"},
		{"5", "XCG", "en-US", "Cg." + sp + "5.00"},
	})
}

func TestDeDEPutsTheSymbolAfterWithDotGroups(t *testing.T) {
	checkFormats(t, DisplaySymbol, []fmtCase{
		{"1234.5", "EUR", "de-DE", "1.234,50" + sp + "€"},
		{"-1234567.89", "EUR", "de-DE", "-1.234.567,89" + sp + "€"},
		{"12", "USD", "de-DE", "12,00" + sp + "$"},
		{"1500", "JPY", "de-DE", "1.500" + sp + "¥"},
	})
}

func TestFrFRUsesNarrowNoBreakSpaceGroups(t *testing.T) {
	checkFormats(t, DisplaySymbol, []fmtCase{
		{"1234.5", "EUR", "fr-FR", "1" + nsp + "234,50" + sp + "€"},
		{"1234567.89", "USD", "fr-FR", "1" + nsp + "234" + nsp + "567,89" + sp + "$US"},
		{"999", "EUR", "fr-FR", "999,00" + sp + "€"},
	})
}

func TestJaJPFormatsYenWithNoDecimals(t *testing.T) {
	checkFormats(t, DisplaySymbol, []fmtCase{
		{"1234.5", "JPY", "ja-JP", "￥1,235"},
		{"-1234567", "JPY", "ja-JP", "-￥1,234,567"},
		{"1234.5", "USD", "ja-JP", "$1,234.50"},
		{"5", "CNY", "ja-JP", "元5.00"},
		{"5", "XCG", "ja-JP", "Cg" + sp + "5.00"},
	})
}

func TestEnINUsesIndianGrouping(t *testing.T) {
	checkFormats(t, DisplaySymbol, []fmtCase{
		{"1234567.89", "INR", "en-IN", "₹12,34,567.89"},
		{"123456789", "INR", "en-IN", "₹12,34,56,789.00"},
		{"1234", "INR", "en-IN", "₹1,234.00"},
		{"123", "INR", "en-IN", "₹123.00"},
		{"12345", "INR", "en-IN", "₹12,345.00"},
		{"-100000", "INR", "en-IN", "-₹1,00,000.00"},
		{"1234.5", "JPY", "en-IN", "JP¥1,235"},
	})
}

func TestCodeDisplay(t *testing.T) {
	checkFormats(t, DisplayCode, []fmtCase{
		{"1234.5", "USD", "en-US", "USD" + sp + "1,234.50"},
		{"-1234.5", "USD", "en-US", "-USD" + sp + "1,234.50"},
		{"1234.5", "EUR", "de-DE", "1.234,50" + sp + "EUR"},
		{"1234567.89", "INR", "en-IN", "INR" + sp + "12,34,567.89"},
	})
}

func TestCodesWithoutMinorUnitsKeepTheirScale(t *testing.T) {
	checkFormats(t, DisplaySymbol, []fmtCase{
		{"1234.5", "XAU", "en-US", "XAU" + sp + "1,234.5"},
		{"2", "XAU", "de-DE", "2" + sp + "XAU"},
		{"-0.5", "XAU", "fr-FR", "-0,5" + sp + "XAU"},
		{"-0.00", "XAU", "en-US", "XAU" + sp + "0.00"},
	})
}

func TestFormatOptions(t *testing.T) {
	inr, opts := cur(t, "INR"), FormatOptions{Locale: EnIN, Display: DisplayCode, Rounding: HalfEven}
	if got, _ := FormatWith(amount(t, "1234567.885"), inr, opts); got != "INR"+sp+"12,34,567.88" {
		t.Errorf("FormatWith half-even = %q", got)
	}
	if got, _ := Format(amount(t, "1234.5"), cur(t, "EUR"), DeDE); got != "1.234,50"+sp+"€" {
		t.Errorf("Format = %q", got)
	}
	if got, _ := FormatWith(amount(t, "12.345"), cur(t, "USD"), FormatOptions{}); got != "$12.35" {
		t.Errorf("zero FormatOptions = %q", got)
	}
	if _, err := Format(amount(t, "79228162514264337593543950335"), cur(t, "USD"), EnUS); !errors.Is(err, ErrOverflow) {
		t.Errorf("Format overflow error = %v", err)
	}
	if got := FormatNumber(amount(t, "-1234.5"), FrFR); got != "1"+nsp+"234,5" {
		t.Errorf("FormatNumber = %q", got)
	}
}

func TestLocaleTagsParse(t *testing.T) {
	cases := map[string]Locale{"EN_us": EnUS, "de": DeDE, "fr": FrFR, "ja": JaJP, "en_IN": EnIN, "JA-jp": JaJP}
	for tag, want := range cases {
		if got, err := ParseLocale(tag); err != nil || got != want {
			t.Errorf("ParseLocale(%q) = %v, %v; want %v", tag, got, err, want)
		}
	}
	for _, tag := range LocaleTags() {
		if l, err := ParseLocale(tag); err != nil || l.Tag() != tag {
			t.Errorf("round trip %q = %v, %v", tag, l, err)
		}
	}
	for _, tag := range []string{"pt-BR", "xx", "in", ""} {
		_, err := ParseLocale(tag)
		var unknown *UnknownLocaleError
		if !errors.As(err, &unknown) || unknown.Tag != tag {
			t.Errorf("ParseLocale(%q) error = %v", tag, err)
		}
	}
}

func TestSymbolsFallBackToTheCode(t *testing.T) {
	cases := []struct {
		code string
		l    Locale
		want string
	}{
		{"USD", EnUS, "$"},
		{"KWD", EnUS, "KWD"},
		{"JPY", JaJP, "￥"},
		{"THB", DeDE, "฿"},
		{"THB", EnUS, "THB"},
		{"XPF", FrFR, "FCFP"},
	}
	for _, c := range cases {
		if got := Symbol(cur(t, c.code), c.l); got != c.want {
			t.Errorf("Symbol(%s, %s) = %q, want %q", c.code, c.l, got, c.want)
		}
	}
}
