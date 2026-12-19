package cldrtext

import (
	"bytes"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Style selects the decimal scale and signed affixes.
type Style uint8

const (
	// Decimal shows up to three fraction digits.
	Decimal Style = iota
	// Integer rounds a decimal to a whole number.
	Integer
	// Percent shifts the decimal point two places before integer rounding.
	Percent
)

// Float formats the shortest decimal representation without multiplying the binary float.
func (f *NumberFormat) Float(value float64, style Style) string {
	var scratch [64]byte
	digits := strconv.AppendFloat(scratch[:0], value, 'f', -1, 64)
	if math.IsInf(value, 1) {
		digits = digits[1:]
	}
	return f.render(digits, style)
}

// Text formats an exact signed decimal from a message, including integers outside int64.
func (f *NumberFormat) Text(value string, style Style) string {
	if style != Percent && len(value) <= f.patterns[0].primary && f.digits[0] == '0' &&
		!strings.ContainsAny(value, "-.") {
		return value
	}
	var scratch [64]byte
	return f.render(append(scratch[:0], value...), style)
}

// render owns its scratch space. A carry through all nines extends the zeroed magnitude by one digit.
func (f *NumberFormat) render(digits []byte, style Style) string {
	index := 0
	if style == Percent {
		index = 2
	}
	if digits[0] == '-' {
		index++
		digits = digits[1:]
	}
	pattern := &f.patterns[index]
	switch digits[0] {
	case 'N':
		return pattern.prefix + f.nan + pattern.suffix
	case 'I':
		return pattern.prefix + f.infinity + pattern.suffix
	}
	point := bytes.IndexByte(digits, '.')
	if point < 0 {
		point = len(digits)
	} else {
		digits = append(digits[:point], digits[point+1:]...)
	}
	precision := 0
	switch style {
	case Decimal:
		precision = 3
	case Percent:
		point += 2
		for len(digits) < point {
			digits = append(digits, '0')
		}
	}
	end := point + precision
	if len(digits) > end && roundUp(digits, end) {
		i := end - 1
		for i >= 0 && digits[i] == '9' {
			digits[i] = '0'
			i--
		}
		if i < 0 {
			digits = append(digits[:end], '0')
			digits[0] = '1'
			point++
			end++
		} else {
			digits[i]++
		}
	}
	end = min(end, len(digits))
	for end > point && digits[end-1] == '0' {
		end--
	}
	start := 0
	for start+1 < point && digits[start] == '0' {
		start++
	}
	var buf [96]byte
	out := append(buf[:0], pattern.prefix...)
	group := point-start >= pattern.primary+f.minimum
	for i := start; i < end; i++ {
		left := point - i
		if left == 0 {
			out = append(out, f.decimal...)
		} else if group && i > start && left >= pattern.primary &&
			(left-pattern.primary)%pattern.secondary == 0 {
			out = append(out, f.group...)
		}
		out = utf8.AppendRune(out, f.digits[digits[i]-'0'])
	}
	return string(append(out, pattern.suffix...))
}

// roundUp implements ties to even on decimal digits before localization.
func roundUp(digits []byte, end int) bool {
	if digits[end] != '5' {
		return digits[end] > '5'
	}
	return digits[end-1]%2 == 1 || len(bytes.Trim(digits[end+1:], "0")) != 0
}
