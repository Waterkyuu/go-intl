package intl

import (
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Currency formats major units using CLDR standard precision, symbols and
// patterns for the supplied currency code. Decimal ties round away from zero.
func (l Locale) Currency(amount float64, code string) (string, error) {
	form, symbol, precision := l.catalog.locales[l.chain[0]].numbers.Currency(code)
	if form == nil {
		return "", fmt.Errorf("currency %q: unrecognized currency code", code)
	}
	sign := 0
	if math.Signbit(amount) && !math.IsNaN(amount) {
		sign = 1
	}
	pattern := &form.Patterns[sign]
	if form.Patterns[sign+2] != *pattern && currencyTouchesLetter(pattern.Text, symbol) {
		pattern = &form.Patterns[sign+2]
	}
	before, after, _ := strings.Cut(pattern.Text, "#")
	var buf [96]byte
	out := appendCurrencyAffix(buf[:0], before, symbol)
	switch {
	case math.IsNaN(amount):
		out = append(out, form.NaN...)
	case math.IsInf(amount, 0):
		out = append(out, form.Infinity...)
	default:
		out = form.AppendAmount(
			out,
			pattern,
			math.Abs(amount),
			precision,
		)
	}
	return string(appendCurrencyAffix(out, after, symbol)), nil
}

// appendCurrencyAffix substitutes the currency marker without allocating a temporary string.
func appendCurrencyAffix(dst []byte, affix, symbol string) []byte {
	before, after, ok := strings.Cut(affix, "¤")
	dst = append(dst, before...)
	if !ok {
		return dst
	}
	dst = append(dst, symbol...)
	return append(dst, after...)
}

// currencyTouchesLetter identifies the symbol edge that faces the monetary amount.
func currencyTouchesLetter(pattern, symbol string) bool {
	if strings.Index(pattern, "¤") < strings.IndexByte(pattern, '#') {
		last, _ := utf8.DecodeLastRuneInString(strings.TrimRightFunc(symbol, unicode.IsMark))
		return unicode.IsLetter(last)
	}
	first, _ := utf8.DecodeRuneInString(symbol)
	return unicode.IsLetter(first)
}
