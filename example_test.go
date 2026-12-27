package currency_test

import (
	"fmt"

	"github.com/coreyhaines31/go-currency"
)

func Example() {
	usd, _ := currency.Lookup("usd")
	price, _ := currency.ParseAmount("12.345")
	rounded, _ := currency.Round(price, usd)   // 12.35 (half away from zero)
	cents, _ := currency.ToMinor(rounded, usd) // 1235
	back, _ := currency.FromMinor(cents, usd)  // 12.35
	text, _ := currency.Format(rounded, usd, currency.EnUS)
	fmt.Println(usd.Code, usd.Numeric, usd.MinorUnits, rounded, cents, back, text)

	locale, _ := currency.ParseLocale("en-IN")
	inr, _ := currency.Lookup("INR")
	amount, _ := currency.ParseAmount("1234567.885")
	opts := currency.FormatOptions{Locale: locale, Display: currency.DisplayCode, Rounding: currency.HalfEven}
	formatted, _ := currency.FormatWith(amount, inr, opts)
	fmt.Printf("%q\n", formatted)
	// Output:
	// USD 840 2 12.35 1235 12.35 $12.35
	// "INR\u00a012,34,567.88"
}
