# go-currency

Go library and CLI for ISO 4217 currency lookup, minor units, rounding, and locale-aware amount formatting.

This is the Go version of [blood-currency](https://github.com/coreyhaines31/blood-currency). There is also a Rust version, [rust-currency](https://github.com/coreyhaines31/rust-currency).

It knows which currencies exist, how many minor units (decimal digits) each one has, how to round an amount to those units, how to convert between `12.34` and `1234` cents, and how to format an amount for a locale such as de-DE (`1.234,50 €`) or en-IN (`₹12,34,567.89`). It is an embeddable library plus a small `currency` command. It makes no network calls and collects nothing.

## Exact arithmetic

Money never touches binary floating point here. Amounts are `currency.Decimal` values: exact base-10 numbers with a 96-bit mantissa and up to 28 decimal places, the same range as the Blood version. Parsing, rounding and minor-unit conversion all go through it. Minor-unit amounts are `int64` integers.

## Build

You need Go 1.24 or newer. There are no dependencies outside the Go standard library.

```sh
go vet ./...
go test -race ./...
go build -o ./currency ./cmd/currency
sh tools/smoke.sh ./currency
```

Or install the command with `go install github.com/coreyhaines31/go-currency/cmd/currency@latest`.

The module has two packages: `github.com/coreyhaines31/go-currency` (the library, package `currency`) and `cmd/currency` (the `currency` command).

## CLI

```console
$ currency info JPY
code: JPY
numeric: 392
name: Japanese Yen
minor units: 0
kind: circulating

$ currency round 12.345 USD
12.35

$ currency round 12.345 USD --mode half-even
12.34

$ currency format 1234.5 EUR --locale de-DE
1.234,50 €

$ currency format 1234567.89 INR --locale en-IN
₹12,34,567.89

$ currency format -1234.5 USD --code
-USD 1,234.50

$ currency to-minor 12.34 USD
1234

$ currency from-minor 1500 JPY
1500

$ currency list
AED	784	2	United Arab Emirates Dirham
AFN	971	2	Afghan Afghani
...

$ currency info jpy --json
{"code":"JPY","numeric":"392","name":"Japanese Yen","minor_units":0,"kind":"circulating"}
```

Commands: `info CODE`, `list [--kind circulating|fund|metal|special]`, `round AMOUNT CODE`, `to-minor AMOUNT CODE`, `from-minor INTEGER CODE`, `format AMOUNT CODE`, `locales`, `help`. Options: `--json`, `--locale TAG`, `--code`, `--mode MODE`, `-h`/`--help`. Codes are case-insensitive.

`to-minor` refuses an amount with more decimal places than the currency has (`12.345 USD`) unless you pass `--mode` to round it.

Exit status: `0` on success, `1` on bad input (unknown code, malformed amount, a code without minor units), and `2` on bad usage (unknown command, option, locale or rounding mode, or wrong number of arguments). Errors go to stderr as text, also with `--json`.

## Library

```sh
go get github.com/coreyhaines31/go-currency
```

```go
import "github.com/coreyhaines31/go-currency"

usd, err := currency.Lookup("usd")               // Currency{Code: "USD", Numeric: "840", MinorUnits: 2, ...}
price, err := currency.ParseAmount("12.345")     // Decimal 12.345
rounded, err := currency.Round(price, usd)       // 12.35 (half away from zero)
cents, err := currency.ToMinor(rounded, usd)     // 1235
back, err := currency.FromMinor(cents, usd)      // 12.35
text, err := currency.Format(rounded, usd, currency.EnUS) // "$12.35"

locale, err := currency.ParseLocale("en-IN")
inr, err := currency.Lookup("INR")
opts := currency.FormatOptions{Locale: locale, Display: currency.DisplayCode, Rounding: currency.HalfEven}
amount, err := currency.ParseAmount("1234567.885")
s, err := currency.FormatWith(amount, inr, opts) // "INR 12,34,567.88"
```

| Function | What it does |
|---|---|
| `Find(code) (Currency, bool)`, `Lookup(code) (Currency, error)` | Look up by alphabetic code, ignoring case; `Lookup` fails with `*UnknownCurrencyError` |
| `FindNumeric(numeric) (Currency, bool)` | Look up by numeric code ("840"; "8" matches "008") |
| `All() []Currency` | Every bundled currency, sorted by code |
| `MinorUnits(code) (int, error)` | Minor-unit digits; fails with `*NoMinorUnitsError` for XAU, XDR, XXX and similar |
| `ParseAmount(s) (Decimal, error)` | Parse a plain decimal; fails with `*InvalidAmountError{Input, Reason}` |
| `Round(amount, c)`, `RoundWith(amount, c, mode)` | Round to the currency's minor units; the result always has exactly that many decimal places |
| `ToMinor(amount, c) (int64, error)`, `ToMinorRounded(amount, c, mode)`, `FromMinor(int64, c)` | Convert to and from integer minor units; `ToMinor` fails with `*InexactAmountError` on extra decimal places |
| `Format(amount, c, locale)`, `FormatWith(amount, c, FormatOptions)` | Format for a locale with the symbol or the code |
| `FormatNumber(amount, locale)` | The unsigned number with the locale's separators only |
| `Symbol(c, locale)` | The locale's symbol, or the code when CLDR has none |
| `ParseLocale(tag)`, `LocaleTags()`, `ParseRounding(name)`, `RoundingNames()`, `DefaultRounding()` | Names and defaults |

A `Currency` has `Code`, `Numeric` (three digits with leading zeros), `Name` (English), `MinorUnits` with `HasMinorUnits` (false for codes without a minor unit), and `Kind` (`Circulating`, `Fund`, `Metal`, `Special`). Results outside the 96-bit range, or outside `int64` for minor units, fail with `ErrOverflow`. A `Decimal` prints with `String()` and keeps its scale (`1.50` stays `1.50`); zero is never negative.

### Rounding

The default is **half away from zero**: `12.345 → 12.35`, `-12.345 → -12.35`, `0.5 JPY → 1`. Other modes are `half-even` (banker's: `12.345 → 12.34`, `12.355 → 12.36`), `half-toward-zero`, `away-from-zero`, `toward-zero`, `ceiling`, and `floor`. The CLI also accepts `half-up`, `half-down`, `bankers`, `up`, `down` and `truncate` as aliases.

### Amounts

`ParseAmount` accepts an optional `+` or `-`, one or more ASCII digits, and optionally a `.` followed by one or more digits: `12`, `-0.5`, `1234.50`. It rejects empty text, spaces, grouping separators (`1,000`), exponents (`1e5`), `1.`, `.5`, more than 28 decimal places, and values beyond the 96-bit range.

### Locales

Patterns, separators and symbols come from CLDR 49.1. The number is always rounded to the currency's minor units first. A minus sign goes in front of everything (`-$1,234.50`, `-1.234,50 €`).

| Locale | Pattern | Group | Decimal | Example (EUR 1234.5 / INR 1234567.89) |
|---|---|---|---|---|
| `en-US` | `¤#,##0.00` | `,` | `.` | `€1,234.50` |
| `de-DE` | `#,##0.00 ¤` | `.` | `,` | `1.234,50 €` |
| `fr-FR` | `#,##0.00 ¤` | U+202F narrow no-break space | `,` | `1 234,50 €` |
| `ja-JP` | `¤#,##0.00` | `,` | `.` | `€1,234.50`, `￥1,235` for JPY |
| `en-IN` | `¤#,##,##0.00` | `,` (last 3 digits, then every 2) | `.` | `₹12,34,567.89` |

The space between the number and a suffix symbol (de-DE, fr-FR) is U+00A0 NO-BREAK SPACE. For prefix locales, a U+00A0 also separates a symbol or code that ends in an ASCII letter or `.` from the digits (`CHF 12.00`, `USD 12.00`), but not `$` or a currency sign (`$12.00`, `CA$12.00`, `₹12.00`), following CLDR's currency spacing rule. Tags are case-insensitive, accept `_` for `-`, and the bare languages `en`, `de`, `fr`, `ja` mean en-US, de-DE, fr-FR, ja-JP.

## Data

`data/currencies.tsv` lists 177 codes: 155 circulating currencies, 9 funds and units of account (BOV, CHE, CHW, CLF, COU, MXV, USN, UYI, UYW), the 4 precious metals (XAG, XAU, XPD, XPT), and 9 other ISO codes (XBA, XBB, XBC, XBD, XDR, XSU, XUA, XTS for testing, and XXX for no currency). `data/symbols.tsv` holds each supported locale's symbols. Both files are byte-identical to blood-currency's and are embedded into the package with `go:embed`, so the binary needs no files at run time. A test checks that the embedded copies match the files and their checksums.

**Source and license:** [Unicode CLDR](https://github.com/unicode-org/cldr-json) release 49.1.0 (JSON), under the [Unicode License v3](https://www.unicode.org/license.txt): currency list, numeric codes, English names, symbols, and number patterns. ISO 4217 minor units that differ from CLDR's display digits (such as IQD 3, HUF 2, and none for XAU), four missing numeric codes (BYN, SLE, XCG, ZWG) and SVC were encoded by hand as facts. No ISO 4217 standard text is included. [data/NOTICE](data/NOTICE) records the exact files and changes and reproduces the Unicode license.

To rebuild the TSV files from CLDR, use `tools/gen_data.py --from-cldr DIR` in [blood-currency](https://github.com/coreyhaines31/blood-currency) and copy them into `data/`.

## Limits of v1

- Five locales only: en-US, de-DE, fr-FR, ja-JP and en-IN. Other locales are refused, not approximated.
- No accounting format (`($1.00)`), no compact format (`$1.2K`), no plural names (`1.00 US dollars`), and no parsing of formatted amounts such as `1.234,50 €`.
- No exchange rates or currency conversion.
- No cash rounding (CHF to 0.05) and no historical currencies or validity dates.
- Prefix spacing is only decided from ASCII characters; a mark ending in a non-ASCII letter, such as `元` in ja-JP, gets no space.
- Minor-unit integers are `int64`; amounts beyond that range fail with `ErrOverflow`. Decimal amounts are limited to 96 bits and 28 decimal places.
- Currency names are English only.

## Related

[Invoice Command](https://github.com/coreyhaines31/invoicecommand) is Corey Haines's free, open-source invoicing app.

## Other Go base libraries

- [go-countries](https://github.com/coreyhaines31/go-countries): normalizes country names and codes to ISO 3166 codes and lists states and provinces
- [go-language-tags](https://github.com/coreyhaines31/go-language-tags): parses and canonicalizes BCP 47 language tags and reports the language and script
- [go-units](https://github.com/coreyhaines31/go-units): converts and formats length, mass, volume, temperature, and data sizes
- [go-holidays](https://github.com/coreyhaines31/go-holidays): checks public holidays and business days for a country and adds a number of business days
- [go-recurrence](https://github.com/coreyhaines31/go-recurrence): parses an iCalendar RRULE and lists the dates it produces
- [go-file-types](https://github.com/coreyhaines31/go-file-types): identifies a file from its leading bytes and extension and returns the MIME type
- [go-slugs](https://github.com/coreyhaines31/go-slugs): turns a title into a URL slug, including accents and non-Latin scripts
- [go-cron](https://github.com/coreyhaines31/go-cron): parses a cron expression and returns the next run times
- [go-test-data](https://github.com/coreyhaines31/go-test-data): generates fake names, emails, addresses, and dates from a seed

## License

MIT, Copyright (c) 2026 Corey Haines. See [LICENSE](LICENSE). The bundled CLDR-derived data keeps the Unicode License v3; see [data/NOTICE](data/NOTICE).
