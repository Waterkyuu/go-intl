package intl

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// numberAnswers indexes published defaults, explicit alternate systems and the 24 regional equivalents.
func numberAnswers(t *testing.T) map[string][]string {
	t.Helper()
	rows := cldrFixtures(t, "numbers.csv", 910,
		"locale,digits,100,101,1234.5,12345,positive,negative,percent,negativePercent,nan,infinity")
	answers := make(map[string][]string, len(rows)+24)
	for _, row := range rows {
		if answers[row[0]] != nil || len([]rune(row[1])) != 10 || slices.Contains(row, "") {
			t.Fatalf("invalid number row %q", row)
		}
		answers[row[0]] = row
	}
	for _, pair := range cldrFixtures(t, "regions.csv", 24, "region,expanded") {
		if answers[pair[0]] != nil || answers[pair[1]] == nil {
			t.Fatalf("invalid regional mapping %v", pair)
		}
		answers[pair[0]] = answers[pair[1]]
	}
	return answers
}

// TestNumericPublished compares helpers and ICU output against independent JSON-derived answers.
func TestNumericPublished(t *testing.T) {
	answers := numberAnswers(t)
	patterns := map[string]string{
		"decimal": "{n, number}", "integer": "{n, number, integer}",
		"percent": "{n, number, percent}", "pound": "{n, plural, other {#}}",
	}
	for tag, row := range answers {
		c, err := New(tag, []Source{Define(tag, patterns)})
		if err != nil {
			t.Fatal(err)
		}
		l := c.Locale(tag)
		actual := []string{l.Number(100), l.Number(101), l.Number(1234.5), l.Number(12345),
			l.Number(1234567.875), l.Number(-1234567.875), l.Percent(12345.67), l.Percent(-12345.67),
			l.Number(math.NaN()), l.Number(math.Inf(1))}
		for i, got := range actual {
			if got != row[i+2] {
				t.Fatalf("%s column %d: got %q, want %q", tag, i+2, got, row[i+2])
			}
		}
		for _, tc := range []struct {
			// key selects the message syntax.
			key string
			// value is the argument before scaling or rounding.
			value float64
			// column references the independent expected result.
			column int
		}{
			{"decimal", -1234567.875, 7}, {"integer", 12345.4, 5}, {"percent", -12345.67, 9}, {"pound", 1234567.875, 6},
		} {
			got, err := l.Format(tc.key, Values{"n": tc.value})
			if err != nil || got != row[tc.column] {
				t.Fatalf("%s %s = %q, %v, want %q", tag, tc.key, got, err, row[tc.column])
			}
		}
	}
	t.Logf("checked %d number outputs across %d configurations", len(answers)*14, len(answers))
}

// TestNumericRounding checks exact decimal ties, sign retention, carry propagation and extreme floats.
func TestNumericRounding(t *testing.T) {
	l := linguisticLocale(t, "en")
	for _, tc := range []struct {
		// value supplies the signed decimal input.
		value float64
		// decimal rounds to at most three places.
		decimal string
		// percent rounds after the decimal shift.
		percent string
	}{
		{0.125, "0.125", "12%"}, {0.135, "0.135", "14%"}, {-0.125, "-0.125", "-12%"},
		{1.2345, "1.234", "123%"}, {1.2355, "1.236", "124%"}, {1.2345001, "1.235", "123%"},
		{9.9995, "10", "1,000%"}, {999.9995, "1,000", "100,000%"}, {0.999, "0.999", "100%"},
		{math.Copysign(0, -1), "-0", "-0%"}, {math.SmallestNonzeroFloat64, "0", "0%"},
		{math.Inf(-1), "-∞", "-∞%"}, {math.NaN(), "NaN", "NaN%"},
	} {
		if got := l.Number(tc.value); got != tc.decimal {
			t.Errorf("Number(%g) = %q, want %q", tc.value, got, tc.decimal)
		}
		if got := l.Percent(tc.value); got != tc.percent {
			t.Errorf("Percent(%g) = %q, want %q", tc.value, got, tc.percent)
		}
	}
	large := strings.ReplaceAll(l.Percent(math.MaxFloat64), ",", "")
	if large != "17976931348623157"+strings.Repeat("0", 294)+"%" {
		t.Errorf("overflow in percent: %s", large)
	}
}

// relativeCount substitutes digits without calling any formatter. Three-digit values can include grouping.
func relativeCount(row []string, n int) string {
	if n >= 100 {
		return row[n-100+2]
	}
	digits := []rune(row[1])
	return strings.Map(func(r rune) rune { return digits[r-'0'] }, strconv.Itoa(n))
}

// TestRelativePublished checks all 527 distinct signed intervals in each published and regional locale.
func TestRelativePublished(t *testing.T) {
	numbers := numberAnswers(t)
	byLocale := map[string][][]string{}
	for _, row := range cldrFixtures(t, "relative.csv", 1890, "locales,unit,counts,past,future") {
		for _, tag := range strings.Fields(row[0]) {
			byLocale[tag] = append(byLocale[tag], row)
		}
	}
	if len(byLocale) != 766 {
		t.Fatalf("expected 766 published locales, got %d", len(byLocale))
	}
	ref := time.Unix(0, 0)
	widths := map[string]int64{
		"second": 1,
		"minute": 60,
		"hour":   3600,
		"day":    86400,
		"week":   604800,
		"month":  2628000,
		"year":   31536000,
	}
	checked := 0
	for tag, values := range numbers {
		if strings.Contains(tag, "-u-nu-") {
			continue
		}
		l := linguisticLocale(t, tag)
		seen := map[int64]bool{}
		for _, row := range byLocale[values[0]] {
			width := widths[row[1]]
			for _, text := range strings.Fields(row[2]) {
				n, err := strconv.Atoi(text)
				if err != nil || n < 0 || n > 101 || width == 0 {
					t.Fatalf("invalid fixture row %v", row)
				}
				digits := relativeCount(values, n)
				for direction, sign := range []int64{-1, 1} {
					if n == 0 && sign < 0 {
						continue
					}
					seconds := sign * width * int64(n)
					if seen[seconds] {
						t.Fatalf("%s repeats interval %d", tag, seconds)
					}
					seen[seconds] = true
					want := strings.ReplaceAll(row[3+direction], "{0}", digits)
					if got := l.RelativeTime(time.Unix(seconds, 0), ref); got != want {
						t.Fatalf("%s %+d %s = %q, want %q", tag, sign*int64(n), row[1], got, want)
					}
				}
			}
		}
		if len(seen) != 527 {
			t.Fatalf("%s: checked %d intervals", tag, len(seen))
		}
		checked += len(seen)
	}
	if checked != 416330 {
		t.Fatalf("checked %d relative answers", checked)
	}
	t.Logf("checked %d signed relative time outputs", checked)
}

// TestNumericDecimalTies derives half-even results from integer arithmetic at three display scales.
func TestNumericDecimalTies(t *testing.T) {
	c, err := New("en", []Source{Define("en", map[string]string{"whole": "{n, number, integer}"})})
	if err != nil {
		t.Fatal(err)
	}
	l := c.Locale("en")
	for _, base := range []int{0, 1, 2, 3, 8, 9, 10, 11, 18, 19, 98, 99, 100, 101, 998, 999} {
		for extra := range 10 {
			rounded := base
			if extra > 5 || extra == 5 && base%2 == 1 {
				rounded++
			}
			for _, sign := range []string{"", "-"} {
				raw := float64(10*base + extra)
				if sign == "-" {
					raw = -raw
				}
				integer := strconv.Itoa(rounded)
				if rounded == 1000 {
					integer = "1,000"
				}
				decimal := "0"
				if rounded == 1000 {
					decimal = "1"
				} else if rounded > 0 {
					decimal = "0." + strings.TrimRight(strconv.Itoa(1000 + rounded)[1:], "0")
				}
				got, err := l.Format("whole", Values{"n": raw / 10})
				if err != nil || got != sign+integer {
					t.Fatalf("integer(%g) = %q, %v, want %s%s", raw/10, got, err, sign, integer)
				}
				if got := l.Percent(raw / 1000); got != sign+integer+"%" {
					t.Fatalf("Percent(%g) = %q, want %s%s%%", raw/1000, got, sign, integer)
				}
				if got := l.Number(raw / 10000); got != sign+decimal {
					t.Fatalf("Number(%g) = %q, want %s%s", raw/10000, got, sign, decimal)
				}
			}
		}
	}
}

// TestNumericStyleIsolation uses one dictionary for all styles. Rounding, scale
// and monetary separators must remain independent of the shared digit writer.
func TestNumericStyleIsolation(t *testing.T) {
	for _, tc := range []struct {
		// tag selects the locale and any explicit numbering system.
		tag string
		// value is supplied unchanged to all three helpers.
		value float64
		// code selects the currency precision.
		code string
		// number is the trimmed decimal result.
		number string
		// percent is the rounded percentage.
		percent string
		// price includes the currency-specific affixes and decimal separator.
		price string
	}{
		{
			tag: "en", value: 1.2345, code: "KWD",
			number: "1.234", percent: "123%", price: "KWD\u00a01.235",
		},
		{
			tag: "en", value: -0.005, code: "USD",
			number: "-0.005", percent: "-0%", price: "-$0.01",
		},
		{
			tag: "fr-CH", value: 1234.5, code: "USD",
			number: "1'234,5", percent: "123'450%", price: "1'234.50\u00a0$US",
		},
		{
			tag: "zh-u-nu-hanidec", value: 999.9995, code: "USD",
			number: "一,〇〇〇", percent: "一〇〇,〇〇〇%", price: "US$一,〇〇〇.〇〇",
		},
		{
			tag: "hi-u-nu-deva", value: 1234567.875, code: "USD",
			number: "१२,३४,५६७.८७५", percent: "१२,३४,५६,७८८%", price: "$१२,३४,५६७.८८",
		},
	} {
		t.Run(tc.tag, func(t *testing.T) {
			l := linguisticLocale(t, tc.tag)
			if got := l.Number(tc.value); got != tc.number {
				t.Errorf("Number = %q, want %q", got, tc.number)
			}
			if got, err := l.Currency(tc.value, tc.code); err != nil || got != tc.price {
				t.Errorf("Currency = %q, %v, want %q", got, err, tc.price)
			}
			if got := l.Percent(tc.value); got != tc.percent {
				t.Errorf("Percent = %q, want %q", got, tc.percent)
			}
		})
	}
}
