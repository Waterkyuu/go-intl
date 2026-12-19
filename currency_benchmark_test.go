package intl

import "testing"

// BenchmarkCurrency measures formatting on an already selected locale.
func BenchmarkCurrency(b *testing.B) {
	for _, tc := range []struct {
		// tag selects a locale and its default digits.
		tag string
		// code selects the currency and standard fraction digits.
		code string
		// amount is expressed in major units.
		amount float64
	}{
		{"en", "USD", 1234.56},
		{"zh", "CNY", 1234567.89},
		{"de", "EUR", -1234567.89},
		{"hi", "INR", 1234567.89},
		{"ar-EG", "USD", -1234567.89},
		{"ja", "JPY", 1234.56},
		{"en", "KWD", 99.9995},
	} {
		b.Run(tc.tag+"/"+tc.code, func(b *testing.B) {
			catalog, err := New(tc.tag, []Source{Define(tc.tag, nil)})
			if err != nil {
				b.Fatal(err)
			}
			l := catalog.Locale(tc.tag)
			if got, err := l.Currency(tc.amount, tc.code); err != nil || got == "" {
				b.Fatalf("Currency returned %q, %v", got, err)
			}
			b.ReportAllocs()
			for b.Loop() {
				_, _ = l.Currency(tc.amount, tc.code)
			}
		})
	}
}
