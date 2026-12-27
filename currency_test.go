package currency

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"testing"
)

func digits(code string) int {
	n, err := MinorUnits(code)
	if err != nil {
		return 99
	}
	return n
}

func TestMinorUnitsForCommonCurrencies(t *testing.T) {
	want := map[string]int{
		"USD": 2, "EUR": 2, "JPY": 0, "KRW": 0, "BHD": 3, "KWD": 3,
		"TND": 3, "CLF": 4, "UYW": 4, "IQD": 3, "HUF": 2,
	}
	for code, n := range want {
		if got := digits(code); got != n {
			t.Errorf("MinorUnits(%s) = %d, want %d", code, got, n)
		}
	}
}

func TestLookupIgnoresASCIICase(t *testing.T) {
	a, err := Lookup("usd")
	if err != nil {
		t.Fatal(err)
	}
	b, err := Lookup("UsD")
	if err != nil {
		t.Fatal(err)
	}
	if a.Code != "USD" || b.Code != "USD" {
		t.Errorf("codes = %q, %q", a.Code, b.Code)
	}
	if a.Numeric != "840" || a.Name != "US Dollar" || a.Kind != Circulating {
		t.Errorf("Lookup(usd) = %+v", a)
	}
}

func TestUnknownCodesAreRejected(t *testing.T) {
	for _, code := range []string{"ZZZ", "", "US", "USDX", "CNH"} {
		if c, ok := Find(code); ok {
			t.Errorf("Find(%q) = %+v, want none", code, c)
		}
	}
	_, err := Lookup("abc")
	var unknown *UnknownCurrencyError
	if !errors.As(err, &unknown) || unknown.Code != "abc" {
		t.Errorf("Lookup(abc) error = %v, want UnknownCurrencyError{abc}", err)
	}
	if _, err := MinorUnits("abc"); !errors.As(err, &unknown) {
		t.Errorf("MinorUnits(abc) error = %v", err)
	}
}

func TestFundsAndMetalsAreIncluded(t *testing.T) {
	gold, err := Lookup("xau")
	if err != nil {
		t.Fatal(err)
	}
	if gold.Kind != Metal || gold.HasMinorUnits || gold.Numeric != "959" {
		t.Errorf("Lookup(xau) = %+v", gold)
	}
	clf, _ := Lookup("CLF")
	if clf.Kind != Fund {
		t.Errorf("CLF kind = %v", clf.Kind)
	}
	_, err = MinorUnits("XAU")
	var none *NoMinorUnitsError
	if !errors.As(err, &none) || none.Code != "XAU" {
		t.Errorf("MinorUnits(XAU) error = %v, want NoMinorUnitsError", err)
	}
}

func TestNumericLookupPadsWithZeros(t *testing.T) {
	cases := map[string]string{"8": "ALL", "008": "ALL", "840": "USD", "1234": "", "": "", "001": "", "84a": ""}
	for numeric, want := range cases {
		c, ok := FindNumeric(numeric)
		if want == "" {
			if ok {
				t.Errorf("FindNumeric(%q) = %s, want none", numeric, c.Code)
			}
			continue
		}
		if !ok || c.Code != want {
			t.Errorf("FindNumeric(%q) = %s, %v; want %s", numeric, c.Code, ok, want)
		}
	}
}

func TestAllListsEveryCurrencySortedAndUnique(t *testing.T) {
	xs := All()
	if len(xs) != 177 {
		t.Fatalf("len(All()) = %d, want 177", len(xs))
	}
	counts := map[Kind]int{}
	for i, c := range xs {
		counts[c.Kind]++
		if i > 0 && xs[i-1].Code >= c.Code {
			t.Errorf("All() not sorted at %s, %s", xs[i-1].Code, c.Code)
		}
	}
	if counts[Circulating] != 155 || counts[Fund] != 9 || counts[Metal] != 4 || counts[Special] != 9 {
		t.Errorf("kind counts = %v", counts)
	}
	xs[0].Code = "changed"
	if All()[0].Code != "AED" {
		t.Error("All() returned shared storage")
	}
}

func TestKindNames(t *testing.T) {
	for k, want := range map[Kind]string{Circulating: "circulating", Fund: "fund", Metal: "metal", Special: "special"} {
		if k.String() != want {
			t.Errorf("%d.String() = %q, want %q", k, k.String(), want)
		}
	}
}

// The bundled data must stay byte-identical to blood-currency's data files at
// commit 5538e805428d263366c3f48484046faf0da5907e, and the embedded copy must
// match the files on disk.
func TestBundledDataMatchesFiles(t *testing.T) {
	files := []struct {
		path, embedded, sha256 string
	}{
		{"data/currencies.tsv", currenciesTSV, "0ba0b5f9038db2341f862524ebd3d2f16a6336d03cbf8a7e71bb3a72f54633cc"},
		{"data/symbols.tsv", symbolsTSV, "f25a0c08c4396d8020dec1ed8f58f170a1a751ad8ffd0eae4ad0b5cdf212ccbf"},
	}
	for _, f := range files {
		disk, err := os.ReadFile(f.path)
		if err != nil {
			t.Fatal(err)
		}
		if string(disk) != f.embedded {
			t.Errorf("embedded %s differs from the file", f.path)
		}
		sum := sha256.Sum256(disk)
		if got := hex.EncodeToString(sum[:]); got != f.sha256 {
			t.Errorf("%s sha256 = %s, want %s (blood-currency's copy)", f.path, got, f.sha256)
		}
	}
	if _, err := parseData(currenciesTSV, symbolsTSV); err != nil {
		t.Fatal(err)
	}
}
