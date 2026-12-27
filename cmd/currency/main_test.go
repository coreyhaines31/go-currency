package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func status(argv ...string) int { return run(argv).status }

func TestExamplesSucceed(t *testing.T) {
	cases := []struct {
		argv []string
		want string
	}{
		{[]string{"info", "JPY"}, "code: JPY\nnumeric: 392\nname: Japanese Yen\nminor units: 0\nkind: circulating\n"},
		{[]string{"info", "XAU"}, "code: XAU\nnumeric: 959\nname: Gold\nminor units: none\nkind: metal\n"},
		{[]string{"round", "12.345", "USD"}, "12.35\n"},
		{[]string{"round", "12.345", "USD", "--mode", "half-even"}, "12.34\n"},
		{[]string{"round", "-0.001", "USD"}, "0.00\n"},
		{[]string{"format", "1234.5", "EUR", "--locale", "de-DE"}, "1.234,50\u00a0€\n"},
		{[]string{"format", "1234567.89", "INR", "--locale", "en-IN"}, "₹12,34,567.89\n"},
		{[]string{"format", "-1234.5", "USD"}, "-$1,234.50\n"},
		{[]string{"format", "-1234.5", "USD", "--code"}, "-USD\u00a01,234.50\n"},
		{[]string{"format", "1", "USD", "--code", "--locale", "de"}, "1,00\u00a0USD\n"},
		{[]string{"to-minor", "12.34", "usd"}, "1234\n"},
		{[]string{"to-minor", "12.345", "USD", "--mode", "half-even"}, "1234\n"},
		{[]string{"from-minor", "1500", "JPY"}, "1500\n"},
		{[]string{"from-minor", "1500", "USD"}, "15.00\n"},
		{[]string{"from-minor", "-5", "USD"}, "-0.05\n"},
		{[]string{"from-minor", "+5", "USD"}, "0.05\n"},
		{[]string{"from-minor", "-9223372036854775808", "USD"}, "-92233720368547758.08\n"},
		{[]string{"list", "--kind=metal"}, "XAG\t961\tnone\tSilver\nXAU\t959\tnone\tGold\nXPD\t964\tnone\tPalladium\nXPT\t962\tnone\tPlatinum\n"},
		{[]string{"locales"}, "en-US\nde-DE\nfr-FR\nja-JP\nen-IN\n"},
		{[]string{"--locale=x", "info", "USD"}, "code: USD\nnumeric: 840\nname: US Dollar\nminor units: 2\nkind: circulating\n"},
	}
	for _, c := range cases {
		o := run(c.argv)
		if o.status != 0 || o.out != c.want || o.err != "" {
			t.Errorf("currency %v = %d %q %q, want 0 %q", c.argv, o.status, o.out, o.err, c.want)
		}
	}
	list := run([]string{"list"}).out
	if lines := strings.Count(list, "\n"); lines != 177 || !strings.HasPrefix(list, "AED\t784\t2\tUnited Arab Emirates Dirham\n") {
		t.Errorf("list printed %d lines starting %q", lines, list[:40])
	}
}

func TestJSONOutput(t *testing.T) {
	cases := []struct {
		argv []string
		want string
	}{
		{[]string{"info", "usd", "--json"}, `{"code":"USD","numeric":"840","name":"US Dollar","minor_units":2,"kind":"circulating"}`},
		{[]string{"info", "XAU", "--json"}, `{"code":"XAU","numeric":"959","name":"Gold","minor_units":null,"kind":"metal"}`},
		{[]string{"info", "STN", "--json"}, `{"code":"STN","numeric":"930","name":"São Tomé & Príncipe Dobra","minor_units":2,"kind":"circulating"}`},
		{[]string{"--json", "round", "12.345", "USD", "--mode", "half-even"}, `{"amount":"12.34","code":"USD","minor_units":2,"mode":"half-even"}`},
		{[]string{"round", "12.345", "usd", "--mode=up", "--json"}, `{"amount":"12.35","code":"USD","minor_units":2,"mode":"away-from-zero"}`},
		{[]string{"to-minor", "1.5", "JPY", "--mode=half-even", "--json"}, `{"minor":2,"code":"JPY","minor_units":0}`},
		{[]string{"from-minor", "-5", "USD", "--json"}, `{"amount":"-0.05","code":"USD","minor":-5}`},
		{[]string{"format", "1234567.89", "INR", "--locale", "en-IN", "--json"}, `{"formatted":"₹12,34,567.89","code":"INR","locale":"en-IN"}`},
		{[]string{"format", "1", "usd", "--code", "--json", "--locale=ja_jp"}, `{"formatted":"USD` + "\u00a0" + `1.00","code":"USD","locale":"ja-JP"}`},
		{[]string{"locales", "--json"}, `["en-US","de-DE","fr-FR","ja-JP","en-IN"]`},
	}
	for _, c := range cases {
		o := run(c.argv)
		if o.status != 0 || o.out != c.want+"\n" {
			t.Errorf("currency %v = %d %q, want %q", c.argv, o.status, o.out, c.want)
		}
	}
	listed := run([]string{"list", "--json", "--kind", "metal"}).out
	if !strings.HasPrefix(listed, `[{"code":"XAG"`) || !strings.HasSuffix(listed, "]\n") {
		t.Errorf("list --json --kind metal = %q", listed)
	}
	var all []struct {
		Code       string `json:"code"`
		MinorUnits *int   `json:"minor_units"`
	}
	if err := json.Unmarshal([]byte(run([]string{"list", "--json"}).out), &all); err != nil {
		t.Fatal(err)
	}
	if len(all) != 177 || all[176].Code != "ZWG" {
		t.Errorf("list --json has %d entries", len(all))
	}
}

func TestHelpExitsZero(t *testing.T) {
	for _, argv := range [][]string{{"--help"}, {"-h"}, {"help"}, {"format", "--help"}, {"bogus", "--help"}, {"help", "extra"}} {
		o := run(argv)
		if o.status != 0 || o.out != usage || o.err != "" {
			t.Errorf("currency %v = %d, err %q", argv, o.status, o.err)
		}
	}
	if !strings.HasPrefix(usage, "Usage: currency") || strings.HasSuffix(usage, "\n") {
		t.Error("usage should start with the synopsis and end without a newline")
	}
}

func TestBadInputExitsOne(t *testing.T) {
	cases := []struct {
		argv []string
		err  string
	}{
		{[]string{"info", "ZZZ"}, "unknown currency code ZZZ"},
		{[]string{"info", ""}, "unknown currency code"},
		{[]string{"round", "1,000", "USD"}, `invalid amount "1,000": unexpected character at position 2`},
		{[]string{"round", "abc", "USD"}, `invalid amount "abc": unexpected character at position 1`},
		{[]string{"round", "1.", "USD"}, `invalid amount "1.": expected a digit after the decimal point`},
		{[]string{"round", "-.5", "USD"}, `invalid amount "-.5": expected a digit before the decimal point`},
		{[]string{"round", "1", "XAU"}, "XAU has no minor units"},
		{[]string{"round", "79228162514264337593543950335", "USD"}, "amount is out of range"},
		{[]string{"round", "79228162514264337593543950336", "USD"}, `invalid amount "79228162514264337593543950336": amount is too large`},
		{[]string{"round", "abc", "ZZZ", "--mode", "sideways"}, `invalid amount "abc": unexpected character at position 1`},
		{[]string{"to-minor", "12.345", "USD"}, "USD has 2 minor digits; pass --mode to round"},
		{[]string{"to-minor", "1", "XAU"}, "XAU has no minor units"},
		{[]string{"to-minor", "92233720368547758.08", "USD"}, "amount is out of range"},
		{[]string{"from-minor", "1.5", "USD"}, `invalid integer "1.5"`},
		{[]string{"from-minor", "9223372036854775808", "USD"}, `invalid integer "9223372036854775808"`},
		{[]string{"from-minor", "1_000", "USD"}, `invalid integer "1_000"`},
		{[]string{"from-minor", "1", "XAU"}, "XAU has no minor units"},
		{[]string{"format", "1", "ABC"}, "unknown currency code ABC"},
		{[]string{"format", "1", "ABC", "--locale", "pt-BR"}, "unknown currency code ABC"},
	}
	for _, c := range cases {
		var stdout, stderr bytes.Buffer
		code := emit(run(c.argv), &stdout, &stderr)
		if code != 1 || stdout.Len() != 0 || stderr.String() != "currency: "+c.err+"\n" {
			t.Errorf("currency %v = %d %q %q, want 1 %q", c.argv, code, stdout.String(), stderr.String(), c.err)
		}
	}
}

func TestBadUsageExitsTwo(t *testing.T) {
	cases := []struct {
		argv []string
		err  string
	}{
		{[]string{"bogus"}, "unknown command bogus"},
		{[]string{"-"}, "unknown command -"},
		{[]string{"info"}, "info takes one CODE"},
		{[]string{"info", "USD", "EUR"}, "info takes one CODE"},
		{[]string{"list", "x"}, "list takes no arguments"},
		{[]string{"locales", "x"}, "locales takes no arguments"},
		{[]string{"round", "1"}, "round takes AMOUNT CODE"},
		{[]string{"to-minor"}, "to-minor takes AMOUNT CODE"},
		{[]string{"from-minor", "1"}, "from-minor takes INTEGER CODE"},
		{[]string{"format", "1", "USD", "x"}, "format takes AMOUNT CODE"},
		{[]string{"round", "1", "USD", "--mode", "sideways"}, "unknown rounding mode sideways"},
		{[]string{"format", "1", "USD", "--locale", "pt-BR"}, "unsupported locale pt-BR (supported: en-US, de-DE, fr-FR, ja-JP, en-IN)"},
		{[]string{"format", "1", "USD", "--locale"}, "--locale needs a value"},
		{[]string{"list", "--kind", "coins"}, "unknown kind coins"},
		{[]string{"list", "--kind", "Metal"}, "unknown kind Metal"},
		{[]string{"--frob"}, "unknown option --frob"},
		{[]string{"--help", "--frob"}, "unknown option --frob"},
		{[]string{"info", "ZZZ", "--frob"}, "unknown option --frob"},
	}
	for _, c := range cases {
		var stdout, stderr bytes.Buffer
		code := emit(run(c.argv), &stdout, &stderr)
		want := "currency: " + c.err + "\nRun `currency --help` for usage.\n"
		if code != 2 || stdout.Len() != 0 || stderr.String() != want {
			t.Errorf("currency %v = %d %q %q, want 2 %q", c.argv, code, stdout.String(), stderr.String(), want)
		}
	}
	for _, argv := range [][]string{{}, {"--json"}} {
		var stdout, stderr bytes.Buffer
		if code := emit(run(argv), &stdout, &stderr); code != 2 || stdout.Len() != 0 || stderr.String() != usage+"\n" {
			t.Errorf("currency %v = %d, want usage on stderr", argv, code)
		}
	}
	if status() != 2 || status("bogus") != 2 {
		t.Error("status helper disagrees")
	}
}
