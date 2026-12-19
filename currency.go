package intl

import (
	"bytes"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/waterkyuu/go-intl/internal/cldrtext"
)

// Currency formats major units using CLDR standard precision, symbols and
// patterns for the supplied currency code. Decimal ties round away from zero.
func (l Locale) Currency(amount float64, code string) (string, error) {
	form, symbol, precision := cldrtext.Currency(l.Tag(), code)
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
		out = appendCurrencyNumber(out, form, pattern, math.Abs(amount), precision)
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

// appendCurrencyNumber rounds a nonnegative finite magnitude and emits its localized digits.
func appendCurrencyNumber(
	out []byte,
	form *cldrtext.CurrencyFormat,
	pattern *cldrtext.CurrencyPattern,
	amount float64,
	precision int,
) []byte {
	var scratch [64]byte
	// Reserve one leading zero for a carry such as 9.995 -> 10.00.
	digits := strconv.AppendFloat(scratch[:1], amount, 'f', -1, 64)
	digits[0] = '0'
	point := bytes.IndexByte(digits, '.')
	if point < 0 {
		point = len(digits)
	} else {
		digits = append(digits[:point], digits[point+1:]...)
	}
	end := point + precision
	if end < len(digits) && digits[end] >= '5' {
		i := end - 1
		for digits[i] == '9' {
			digits[i] = '0'
			i--
		}
		digits[i]++
	}
	for len(digits) < end {
		digits = append(digits, '0')
	}
	start := 0
	if digits[0] == '0' {
		start = 1
	}
	primary, secondary := int(pattern.Primary), int(pattern.Secondary)
	group := point-start >= primary+form.Minimum
	for i := start; i < end; i++ {
		remaining := point - i
		switch {
		case i == point:
			out = append(out, form.Decimal...)
		case group && i > start && remaining >= primary && (remaining-primary)%secondary == 0:
			out = append(out, form.Group...)
		}
		out = utf8.AppendRune(out, form.Digits[digits[i]-'0'])
	}
	return out
}
