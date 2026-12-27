package main

// usage is the help text. Like the Blood CLI, --help prints it without a
// trailing newline.
const usage = `Usage: currency <command> [arguments] [options]

Commands:
  info CODE                    Show a currency: code, numeric code, name, minor units
  list [--kind KIND]           List every currency (KIND: circulating, fund, metal, special)
  round AMOUNT CODE            Round AMOUNT to the currency's minor units
  to-minor AMOUNT CODE         Convert AMOUNT to an integer count of minor units
  from-minor INTEGER CODE      Convert a count of minor units back to an amount
  format AMOUNT CODE           Format AMOUNT for a locale
  locales                      List the supported locales
  help                         Show this help

Options:
  --json                       Print JSON instead of text
  --locale TAG                 format: en-US (default), de-DE, fr-FR, ja-JP, en-IN
  --code                       format: show the code (USD) instead of the symbol ($)
  --mode MODE                  round, format, to-minor: half-away-from-zero (default for
                               round and format), half-even, half-toward-zero,
                               away-from-zero, toward-zero, ceiling, floor. to-minor
                               fails on extra decimal places unless a mode is given.
  -h, --help                   Show this help

AMOUNT is a plain decimal such as 12.34 or -0.5 (no grouping, no exponent).
Exit status: 0 on success, 1 on bad input such as an unknown code, 2 on bad usage.

Examples:
  currency info JPY
  currency round 12.345 USD
  currency format 1234.5 EUR --locale de-DE
  currency format 1234567.89 INR --locale en-IN
  currency list --json`
