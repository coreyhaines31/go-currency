// Command currency looks up ISO 4217 currencies and rounds, converts and
// formats amounts. Run `currency --help` for usage.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/coreyhaines31/go-currency"
)

// outcome is what a command prints and its exit status: 0 success, 1 bad
// input, 2 bad usage.
type outcome struct {
	status int
	out    string
	err    string
}

func main() {
	os.Exit(emit(run(os.Args[1:]), os.Stdout, os.Stderr))
}

// emit writes an outcome and returns the exit status. Error text is trimmed
// and ends with one newline.
func emit(o outcome, stdout, stderr io.Writer) int {
	if o.out != "" {
		if _, err := io.WriteString(stdout, o.out); err != nil {
			return 1
		}
	}
	if o.err != "" {
		fmt.Fprintln(stderr, strings.Trim(o.err, " \t\n\r\v\f"))
	}
	return o.status
}

func ok(out string) outcome { return outcome{status: 0, out: out} }

func badInput(msg string) outcome {
	return outcome{status: 1, err: "currency: " + msg + "\n"}
}

func badUsage(msg string) outcome {
	return outcome{status: 2, err: "currency: " + msg + "\nRun `currency --help` for usage.\n"}
}

// args holds parsed flags and operands. The CLI parses arguments by hand
// instead of with package flag because flags may follow operands and a
// leading '-' can start a negative amount.
type args struct {
	operands []string
	json     bool
	help     bool
	showCode bool
	locale   *string
	mode     *string
	kind     *string
}

func parseArgs(argv []string) (args, error) {
	var a args
	for i := 0; i < len(argv); i++ {
		arg := argv[i]
		switch {
		case arg == "--json":
			a.json = true
		case arg == "-h" || arg == "--help":
			a.help = true
		case arg == "--code":
			a.showCode = true
		case arg == "--locale" || arg == "--mode" || arg == "--kind":
			if i+1 >= len(argv) {
				return a, fmt.Errorf("%s needs a value", arg)
			}
			i++
			value := argv[i]
			switch arg {
			case "--locale":
				a.locale = &value
			case "--mode":
				a.mode = &value
			default:
				a.kind = &value
			}
		case strings.HasPrefix(arg, "--locale="):
			v := strings.ReplaceAll(arg, "--locale=", "")
			a.locale = &v
		case strings.HasPrefix(arg, "--mode="):
			v := strings.ReplaceAll(arg, "--mode=", "")
			a.mode = &v
		case strings.HasPrefix(arg, "--kind="):
			v := strings.ReplaceAll(arg, "--kind=", "")
			a.kind = &v
		case strings.HasPrefix(arg, "-") && len(arg) > 1 && !isNumberStart(arg):
			return a, fmt.Errorf("unknown option %s", arg)
		default:
			a.operands = append(a.operands, arg)
		}
	}
	return a, nil
}

// isNumberStart reports whether an argument that starts with '-' is a
// negative number such as -12.5.
func isNumberStart(arg string) bool {
	b := arg[1]
	return ('0' <= b && b <= '9') || b == '.'
}

// run runs the command line argv (without the program name).
func run(argv []string) outcome {
	a, err := parseArgs(argv)
	if err != nil {
		return badUsage(err.Error())
	}
	if len(a.operands) == 0 && !a.help {
		return outcome{status: 2, err: usage}
	}
	if a.help {
		return ok(usage)
	}
	cmd, n := a.operands[0], len(a.operands)-1
	switch cmd {
	case "help":
		return ok(usage)
	case "info":
		if n != 1 {
			return badUsage("info takes one CODE")
		}
		return info(a)
	case "list":
		if n != 0 {
			return badUsage("list takes no arguments")
		}
		return list(a)
	case "locales":
		if n != 0 {
			return badUsage("locales takes no arguments")
		}
		return locales(a)
	case "round":
		if n != 2 {
			return badUsage("round takes AMOUNT CODE")
		}
		return round(a)
	case "to-minor":
		if n != 2 {
			return badUsage("to-minor takes AMOUNT CODE")
		}
		return toMinor(a)
	case "from-minor":
		if n != 2 {
			return badUsage("from-minor takes INTEGER CODE")
		}
		return fromMinor(a)
	case "format":
		if n != 2 {
			return badUsage("format takes AMOUNT CODE")
		}
		return format(a)
	}
	return badUsage("unknown command " + cmd)
}

// js returns a JSON string literal for s, leaving '&', '<', '>' and
// non-ASCII text unescaped.
func js(s string) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return strings.TrimSuffix(b.String(), "\n")
}

func minorText(c currency.Currency) string {
	if !c.HasMinorUnits {
		return "none"
	}
	return strconv.Itoa(c.MinorUnits)
}

func minorJSON(c currency.Currency) string {
	if !c.HasMinorUnits {
		return "null"
	}
	return strconv.Itoa(c.MinorUnits)
}

func currencyJSON(c currency.Currency) string {
	return fmt.Sprintf(`{"code":%s,"numeric":%s,"name":%s,"minor_units":%s,"kind":%s}`,
		js(c.Code), js(c.Numeric), js(c.Name), minorJSON(c), js(c.Kind.String()))
}

// failure turns a library error into an outcome.
func failure(err error) outcome {
	var (
		unknown *currency.UnknownCurrencyError
		none    *currency.NoMinorUnitsError
		invalid *currency.InvalidAmountError
		inexact *currency.InexactAmountError
		mode    *currency.UnknownRoundingError
		locale  *currency.UnknownLocaleError
	)
	switch {
	case errors.As(err, &unknown):
		return badInput("unknown currency code " + unknown.Code)
	case errors.As(err, &none):
		return badInput(none.Code + " has no minor units")
	case errors.As(err, &invalid):
		return badInput(fmt.Sprintf("invalid amount \"%s\": %s", invalid.Input, invalid.Reason))
	case errors.As(err, &inexact):
		return badInput(fmt.Sprintf("%s has %d minor digits; pass --mode to round", inexact.Code, inexact.MinorUnits))
	case errors.As(err, &mode):
		return badUsage("unknown rounding mode " + mode.Name)
	case errors.As(err, &locale):
		return badUsage("unsupported locale " + locale.Tag + " (supported: en-US, de-DE, fr-FR, ja-JP, en-IN)")
	}
	return badInput("amount is out of range")
}

// amountAndCurrency reads the AMOUNT CODE operands and the rounding mode, in
// the order their errors are reported.
func amountAndCurrency(a args) (currency.Decimal, currency.Currency, currency.Rounding, error) {
	amount, err := currency.ParseAmount(a.operands[1])
	if err != nil {
		return amount, currency.Currency{}, 0, err
	}
	c, err := currency.Lookup(a.operands[2])
	if err != nil {
		return amount, c, 0, err
	}
	mode := currency.DefaultRounding()
	if a.mode != nil {
		mode, err = currency.ParseRounding(*a.mode)
	}
	return amount, c, mode, err
}

func info(a args) outcome {
	c, err := currency.Lookup(a.operands[1])
	if err != nil {
		return failure(err)
	}
	if a.json {
		return ok(currencyJSON(c) + "\n")
	}
	return ok(fmt.Sprintf("code: %s\nnumeric: %s\nname: %s\nminor units: %s\nkind: %s\n",
		c.Code, c.Numeric, c.Name, minorText(c), c.Kind))
}

func list(a args) outcome {
	kind := ""
	if a.kind != nil {
		kind = *a.kind
	}
	switch kind {
	case "", "circulating", "fund", "metal", "special":
	default:
		return badUsage("unknown kind " + kind)
	}
	var items []string
	for _, c := range currency.All() {
		if kind != "" && c.Kind.String() != kind {
			continue
		}
		if a.json {
			items = append(items, currencyJSON(c))
		} else {
			items = append(items, fmt.Sprintf("%s\t%s\t%s\t%s\n", c.Code, c.Numeric, minorText(c), c.Name))
		}
	}
	if a.json {
		return ok("[" + strings.Join(items, ",") + "]\n")
	}
	return ok(strings.Join(items, ""))
}

func locales(a args) outcome {
	tags := currency.LocaleTags()
	if !a.json {
		return ok(strings.Join(tags, "\n") + "\n")
	}
	for i, tag := range tags {
		tags[i] = js(tag)
	}
	return ok("[" + strings.Join(tags, ",") + "]\n")
}

func round(a args) outcome {
	amount, c, mode, err := amountAndCurrency(a)
	if err != nil {
		return failure(err)
	}
	r, err := currency.RoundWith(amount, c, mode)
	if err != nil {
		return failure(err)
	}
	if a.json {
		return ok(fmt.Sprintf(`{"amount":%s,"code":%s,"minor_units":%s,"mode":%s}`+"\n",
			js(r.String()), js(c.Code), minorJSON(c), js(mode.String())))
	}
	return ok(r.String() + "\n")
}

func toMinor(a args) outcome {
	amount, c, mode, err := amountAndCurrency(a)
	if err != nil {
		return failure(err)
	}
	var n int64
	if a.mode != nil {
		n, err = currency.ToMinorRounded(amount, c, mode)
	} else {
		n, err = currency.ToMinor(amount, c)
	}
	if err != nil {
		return failure(err)
	}
	if a.json {
		return ok(fmt.Sprintf(`{"minor":%d,"code":%s,"minor_units":%s}`+"\n", n, js(c.Code), minorJSON(c)))
	}
	return ok(fmt.Sprintf("%d\n", n))
}

func fromMinor(a args) outcome {
	raw := a.operands[1]
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return badInput(fmt.Sprintf("invalid integer \"%s\"", raw))
	}
	c, err := currency.Lookup(a.operands[2])
	if err != nil {
		return failure(err)
	}
	d, err := currency.FromMinor(n, c)
	if err != nil {
		return failure(err)
	}
	if a.json {
		return ok(fmt.Sprintf(`{"amount":%s,"code":%s,"minor":%d}`+"\n", js(d.String()), js(c.Code), n))
	}
	return ok(d.String() + "\n")
}

func format(a args) outcome {
	amount, c, mode, err := amountAndCurrency(a)
	if err != nil {
		return failure(err)
	}
	tag := "en-US"
	if a.locale != nil {
		tag = *a.locale
	}
	locale, err := currency.ParseLocale(tag)
	if err != nil {
		return failure(err)
	}
	display := currency.DisplaySymbol
	if a.showCode {
		display = currency.DisplayCode
	}
	text, err := currency.FormatWith(amount, c, currency.FormatOptions{Locale: locale, Display: display, Rounding: mode})
	if err != nil {
		return failure(err)
	}
	if a.json {
		return ok(fmt.Sprintf(`{"formatted":%s,"code":%s,"locale":%s}`+"\n", js(text), js(c.Code), js(locale.Tag())))
	}
	return ok(text + "\n")
}
