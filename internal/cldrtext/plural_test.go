package cldrtext

import (
	"encoding/csv"
	"os"
	"strings"
	"testing"

	"golang.org/x/text/language"
)

// TestPluralSamples checks every plain decimal sample in both official supplemental rule sets.
func TestPluralSamples(t *testing.T) {
	file, err := os.Open("testdata/plurals.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, row := range rows[1:] {
		tag, err := language.Parse(row[0])
		if err != nil {
			t.Fatal(err)
		}
		rules := RulesFor(tag)
		for _, s := range strings.Fields(row[3]) {
			if got := rules.Select(s, row[1] == "ordinal").String(); got != row[2] {
				t.Fatalf("%s %s %s: got %q, want %q", row[0], row[1], s, got, row[2])
			}
			counts[row[1]]++
		}
	}
	if counts["cardinal"] != 12180 || counts["ordinal"] != 2645 {
		t.Fatalf("unexpected sample counts: %v", counts)
	}
}

// TestPluralEdges checks parent exceptions, decimal precision and modular arithmetic.
func TestPluralEdges(t *testing.T) {
	for _, tc := range []struct {
		// tag selects the cardinal program.
		tag string
		// input preserves the number of visible decimal places.
		input string
		// want is the expected ICU category.
		want Form
	}{
		{"pt-AO", "0", one}, {"bal-Latn", "1", one}, {"pt-PT", "0", other}, {"pt-BR", "0", one}, {"pt-PT", "0.5", other},
		{"en", "1.0", other}, {"en", "-1", one}, {"fr", "1000000", many},
		{"mt", "2", two}, {"mk", "11", other}, {"ar", "2.00001", other},
		{"ru", "18446744073709551621", one}, {"ru", "10000000000000000011", many},
		{"is", "0.000000000000010", one}, {"en", "10000001", other},
	} {
		if got := RulesFor(language.MustParse(tc.tag)).Select(tc.input, false); got != tc.want {
			t.Errorf("%s %s = %s, want %s", tc.tag, tc.input, got, tc.want)
		}
	}
}
