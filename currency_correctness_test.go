package intl

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// currencyAnswers indexes rows of shared answers without duplicating formatted strings.
func currencyAnswers(t *testing.T) map[string][][]string {
	t.Helper()
	rows := cldrFixtures(t, "currency.csv", 2843, "locales,codes,positive,negative")
	byTag := make(map[string][][]string)
	for i, row := range rows {
		if slices.Contains(row, "") {
			t.Fatalf("empty currency field in row %d", i+2)
		}
		for _, tag := range strings.Fields(row[0]) {
			byTag[tag] = append(byTag[tag], row)
		}
	}
	if len(byTag) != 766 {
		t.Fatalf("expected 766 published currency locales, got %d", len(byTag))
	}
	return byTag
}

// checkCurrencyLocale verifies each code exactly once per sign against the frozen answers.
func checkCurrencyLocale(t *testing.T, tag string, rows [][]string) {
	t.Helper()
	l := linguisticLocale(t, tag)
	seen := make(map[string]bool, 308)
	for _, row := range rows {
		for _, code := range strings.Fields(row[1]) {
			if len(code) != 3 || seen[code] {
				t.Fatalf("%s: invalid or duplicate currency %q", tag, code)
			}
			seen[code] = true
			for i, amount := range []float64{1234567.875, -1234567.875} {
				want := strings.ReplaceAll(row[2+i], "{code}", code)
				got, err := l.Currency(amount, code)
				if got != want || err != nil {
					t.Fatalf("%s Currency(%.3f, %q) = %q, %v, want %q", tag, amount, code, got, err, want)
				}
			}
		}
	}
	if len(seen) != 308 {
		t.Fatalf("%s: expected 308 currency codes, got %d", tag, len(seen))
	}
}

// TestCurrencyPublished checks all CLDR 48.2 currencies, including historical codes.
func TestCurrencyPublished(t *testing.T) {
	answers := currencyAnswers(t)
	for _, tag := range slices.Sorted(maps.Keys(answers)) {
		checkCurrencyLocale(t, tag, answers[tag])
	}
	t.Logf("checked %d signed currency answers in %d locales", len(answers)*308*2, len(answers))
}

// TestCurrencyRegions checks both symbol and format selection when the script is omitted.
func TestCurrencyRegions(t *testing.T) {
	answers := currencyAnswers(t)
	pairs := cldrFixtures(t, "regions.csv", 24, "region,expanded")
	for _, pair := range pairs {
		checkCurrencyLocale(t, pair[0], answers[pair[1]])
	}
	t.Logf("checked %d signed currency answers for %d regional tags", len(pairs)*308*2, len(pairs))
}

// TestCurrencyRounding computes the expected amount using integer arithmetic
// with one extra decimal digit, including ties, carries and negative zero.
func TestCurrencyRounding(t *testing.T) {
	l := linguisticLocale(t, "en")
	checked := 0
	for _, tc := range []struct {
		// code selects a distinct standard currency scale.
		code string
		// prefix is the English symbol and any required spacing.
		prefix string
		// scale counts fractional digits.
		scale int
	}{
		{"JPY", "¥", 0},
		{"USD", "$", 2},
		{"KWD", "KWD\u00a0", 3},
		{"CLF", "CLF\u00a0", 4},
	} {
		factor := 1
		for range tc.scale {
			factor *= 10
		}
		for _, base := range []int{0, 1, 9, 99, 999, 9999, 99999, 999999, 9999999} {
			for _, extra := range []int{0, 1, 4, 5, 6, 9} {
				raw := base*10 + extra
				rounded := (raw + 5) / 10
				whole := strconv.Itoa(rounded / factor)
				for i := len(whole) - 3; i > 0; i -= 3 {
					whole = whole[:i] + "," + whole[i:]
				}
				text := tc.prefix + whole
				if tc.scale != 0 {
					text += fmt.Sprintf(".%0*d", tc.scale, rounded%factor)
				}
				for _, sign := range []float64{1, -1} {
					amount := sign * float64(raw) / float64(factor*10)
					want := text
					if sign < 0 {
						want = "-" + want
					}
					got, err := l.Currency(amount, tc.code)
					if err != nil || got != want {
						t.Errorf("Currency(%v, %q) = %q, %v, want %q", amount, tc.code, got, err, want)
					}
					checked++
				}
			}
		}
	}
	t.Logf("checked %d independent decimal rounding cases", checked)
}
