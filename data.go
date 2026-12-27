package currency

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// The bundled data, embedded byte for byte from data/. Source: Unicode CLDR
// 49.1.0 (Unicode License v3) plus ISO 4217 facts encoded by hand; see
// data/NOTICE.
var (
	//go:embed data/currencies.tsv
	currenciesTSV string
	//go:embed data/symbols.tsv
	symbolsTSV string
)

type dataTables struct {
	currencies []Currency                   // sorted by code
	byCode     map[string]int               // code -> index in currencies
	symbols    map[string]map[string]string // locale tag -> code -> symbol
}

var tables = sync.OnceValue(func() *dataTables {
	t, err := parseData(currenciesTSV, symbolsTSV)
	if err != nil {
		panic("currency: bundled data is invalid: " + err.Error())
	}
	return t
})

// tsvRows returns the fields of each non-empty line that is not a # comment.
func tsvRows(text string) [][]string {
	var rows [][]string
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		rows = append(rows, strings.Split(line, "\t"))
	}
	return rows
}

func parseData(currencies, symbols string) (*dataTables, error) {
	t := &dataTables{byCode: map[string]int{}, symbols: map[string]map[string]string{}}
	kinds := map[string]Kind{"circulating": Circulating, "fund": Fund, "metal": Metal, "special": Special}
	for _, f := range tsvRows(currencies) {
		if len(f) != 5 {
			return nil, fmt.Errorf("currencies.tsv: want 5 fields, got %q", f)
		}
		c := Currency{Code: f[0], Numeric: f[1], Name: f[4]}
		if f[2] != "-" {
			n, err := strconv.Atoi(f[2])
			if err != nil {
				return nil, fmt.Errorf("currencies.tsv: %s: bad minor units %q", f[0], f[2])
			}
			c.MinorUnits, c.HasMinorUnits = n, true
		}
		kind, ok := kinds[f[3]]
		if !ok {
			return nil, fmt.Errorf("currencies.tsv: %s: bad kind %q", f[0], f[3])
		}
		c.Kind = kind
		if n := len(t.currencies); n > 0 && t.currencies[n-1].Code >= c.Code {
			return nil, fmt.Errorf("currencies.tsv: %s is out of order", c.Code)
		}
		t.byCode[c.Code] = len(t.currencies)
		t.currencies = append(t.currencies, c)
	}
	for _, f := range tsvRows(symbols) {
		if len(f) != 3 {
			return nil, fmt.Errorf("symbols.tsv: want 3 fields, got %q", f)
		}
		if t.symbols[f[0]] == nil {
			t.symbols[f[0]] = map[string]string{}
		}
		t.symbols[f[0]][f[1]] = f[2]
	}
	return t, nil
}
