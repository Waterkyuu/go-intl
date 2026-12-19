package intl

import (
	"math"
	"testing"
)

// TestCurrencyCLDR checks currency affixes, bidirectional marks, grouping and local digits.
func TestCurrencyCLDR(t *testing.T) {
	cases := []struct {
		// tag selects a packaged CLDR currency convention.
		tag string
		// positive is the formatted positive USD amount.
		positive string
		// negative is the formatted negative USD amount.
		negative string
	}{
		{"en", "$1,234,567.20", "-$1,234,567.20"},
		{"de", "1.234.567,20\u00a0$", "-1.234.567,20\u00a0$"},
		{"fr", "1\u202f234\u202f567,20\u00a0$US", "-1\u202f234\u202f567,20\u00a0$US"},
		{"hi", "$12,34,567.20", "-$12,34,567.20"},
		{"hi-u-nu-deva", "$१२,३४,५६७.२०", "-$१२,३४,५६७.२०"},
		{"fa", "\u200e$۱٬۲۳۴٬۵۶۷٫۲۰", "\u200e−\u200e$۱٬۲۳۴٬۵۶۷٫۲۰"},
		{"ar", "\u200f1,234,567.20\u00a0US$", "\u200f\u200e-1,234,567.20\u00a0US$"},
		{"ar-EG", "\u200f١٬٢٣٤٬٥٦٧٫٢٠\u00a0US$", "\u061c-\u200f١٬٢٣٤٬٥٦٧٫٢٠\u00a0US$"},
	}
	for _, tc := range cases {
		loc := linguisticLocale(t, tc.tag)
		for amount, want := range map[float64]string{1234567.2: tc.positive, -1234567.2: tc.negative} {
			got, err := loc.Currency(amount, "USD")
			if err != nil || got != want {
				t.Errorf("%s Currency(%v) = %q, %v; want %q", tc.tag, amount, got, err, want)
			}
		}
	}
}

// TestCurrencyPrecision checks alphabetic symbols, non-finite values and decimal carries.
func TestCurrencyPrecision(t *testing.T) {
	loc := linguisticLocale(t, "en")
	cases := []struct {
		// amount supplies a magnitude in major currency units.
		amount float64
		// code supplies an ISO currency with a known standard scale.
		code string
		// want includes the expected symbol and any required alphabetic-symbol spacing.
		want string
	}{
		{-0.001, "USD", "-$0.00"},
		{math.Copysign(0, -1), "USD", "-$0.00"},
		{math.Inf(-1), "USD", "-$∞"},
		{math.NaN(), "USD", "$NaN"},
		{0.125, "USD", "$0.13"},
		{1.005, "USD", "$1.01"},
		{999.995, "USD", "$1,000.00"},
		{-9.5, "JPY", "-¥10"},
		{99.9995, "KWD", "KWD\u00a0100.000"},
	}
	for _, tc := range cases {
		got, err := loc.Currency(tc.amount, tc.code)
		if err != nil || got != tc.want {
			t.Errorf("Currency(%v, %q) = %q, %v; want %q", tc.amount, tc.code, got, err, tc.want)
		}
	}
}

// TestCurrencyStandard checks scales that changed in CLDR, new codes, mixed
// case, four-digit rounding and the distinction between standard and cash.
func TestCurrencyStandard(t *testing.T) {
	for _, tc := range []struct {
		// tag selects a published locale or its regional abbreviation.
		tag string
		// code is the currency identifier passed to the public method.
		code string
		// amount is in major units before rounding.
		amount float64
		// want preserves the exact CLDR spaces and symbol widths.
		want string
	}{
		{"en", "AMD", 0.49, "AMD\u00a00.49"},
		{"en", "HUF", 1234.56, "HUF\u00a01,235"},
		{"en", "uSd", -0.005, "-$0.01"},
		{"en", "UYW", -9.99995, "-UYW\u00a010.0000"},
		{"en", "CLF", 0.00005, "CLF\u00a00.0001"},
		{"en", "CHF", 1.03, "CHF\u00a01.03"},
		{"en", "MRU", 1, "MRU\u00a01.00"},
		{"en", "SLE", 1, "SLE\u00a01.00"},
		{"en", "VES", 1, "VES\u00a01.00"},
		{"en", "XCG", 1, "Cg.1.00"},
		{"en", "ZWG", 1, "ZWG\u00a01.00"},
		{"zh-CN", "CNY", 12.34, "¥12.34"},
		{"zh-SG", "CNY", 12.34, "CN¥12.34"},
		{"es", "CAD", 9999.99, "9999,99\u00a0CAD"},
		{"es", "CAD", 9999.995, "10.000,00\u00a0CAD"},
		{"dv", "CHF", 1234567.875, "CHF\u00a012,34,567.88"},
		{"dv", "USD", 1234567.875, "US$\u00a01,234,567.88"},
		{"en", "USD", math.SmallestNonzeroFloat64, "$0.00"},
	} {
		got, err := linguisticLocale(t, tc.tag).Currency(tc.amount, tc.code)
		if err != nil || got != tc.want {
			t.Errorf("%s Currency(%v, %q) = %q, %v, want %q", tc.tag, tc.amount, tc.code, got, err, tc.want)
		}
	}
}

// TestCurrencyInvalidCode rejects malformed ASCII, Unicode lookalikes and unknown units.
func TestCurrencyInvalidCode(t *testing.T) {
	l := linguisticLocale(t, "en")
	for _, code := range []string{"", "US", "USDD", " USD", "U$D", "XYZ", "C1Y", "ＵＳＤ", "uſd", "US\x00"} {
		if got, err := l.Currency(1, code); err == nil || got != "" {
			t.Errorf("Currency(1, %q) = %q, %v, expected an error", code, got, err)
		}
	}
}
