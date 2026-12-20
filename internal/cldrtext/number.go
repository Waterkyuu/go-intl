package cldrtext

import (
	"bytes"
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
	// monetary preserves the currency scale and rounds ties away from zero.
	monetary
)

// decimalLayout describes a single magnitude after selecting the signed CLDR pattern.
type decimalLayout struct {
	// digits maps ASCII digit values to the selected numbering system.
	digits *[10]rune
	// group separates adjacent groups of integer digits.
	group string
	// decimal separates the integer from its fraction.
	decimal string
	// primary counts digits in the rightmost group.
	primary int
	// secondary counts digits in preceding groups.
	secondary int
	// minimum sets the smallest leading digit count that enables grouping.
	minimum int
	// precision limits the fraction, with trailing zeros required for currency.
	precision int
	// style controls scaling and tie handling.
	style Style
}

// floatDigits keeps the shortest round-trip decimal, including leading
// fractional zeros. Scaling and rounding happen on those digits.
func floatDigits(scratch []byte, value float64) []byte {
	return strconv.AppendFloat(
		scratch[:0],
		value,
		'f',
		-1,
		64,
	)
}

// Float formats the shortest decimal representation without multiplying the binary float.
func (n Numbers) Float(value float64, style Style) string {
	var scratch [64]byte
	digits := floatDigits(scratch[:], value)
	if digits[0] == '+' {
		digits = digits[1:]
	}
	return numbers[numberRows[n]].render(digits, style)
}

// Text formats an exact signed decimal from a message, including integers outside int64.
func (n Numbers) Text(value string, style Style) string {
	f := &numbers[numberRows[n]]
	shortASCII := len(value) <= f.patterns[0].primary && f.digits[0] == '0'
	if style != Percent && shortASCII && !strings.ContainsAny(value, "-.") {
		return value
	}
	var scratch [64]byte
	return f.render(append(scratch[:0], value...), style)
}

// render selects the signed affixes before passing the unsigned decimal to the shared writer.
func (f *NumberFormat) render(digits []byte, style Style) string {
	var index int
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
	layout := decimalLayout{
		digits: &f.digits, group: f.group, decimal: f.decimal,
		primary: pattern.primary, secondary: pattern.secondary, minimum: f.minimum,
		style: style,
	}
	if style == Decimal {
		layout.precision = 3
	}
	var buf [96]byte
	out := append(buf[:0], pattern.prefix...)
	out = layout.appendMagnitude(out, digits)
	return string(append(out, pattern.suffix...))
}

// AppendAmount appends a nonnegative finite amount using the currency's fixed precision.
func (f *CurrencyFormat) AppendAmount(
	dst []byte,
	pattern *CurrencyPattern,
	amount float64,
	precision int,
) []byte {
	layout := decimalLayout{
		digits: &f.Digits, group: f.Group, decimal: f.Decimal,
		primary: int(pattern.Primary), secondary: int(pattern.Secondary), minimum: f.Minimum,
		style: monetary, precision: precision,
	}
	var scratch [64]byte
	return layout.appendMagnitude(dst, floatDigits(scratch[:], amount))
}

// appendMagnitude owns the mutable, unsigned decimal bytes. Round before grouping
// because a carry can add an integer digit and change every separator position.
func (f *decimalLayout) appendMagnitude(dst, digits []byte) []byte {
	point := bytes.IndexByte(digits, '.')
	if point < 0 {
		point = len(digits)
	} else {
		digits = append(digits[:point], digits[point+1:]...)
	}
	if f.style == Percent {
		point += 2
	}
	end := point + f.precision
	if len(digits) > end && roundUp(digits, end, f.style) {
		i := end - 1
		for i >= 0 && digits[i] == '9' {
			digits[i] = '0'
			i--
		}
		if i < 0 {
			// Reuse the first discarded position for the trailing zero.
			digits[0], digits[end] = '1', '0'
			point++
			end++
		} else {
			digits[i]++
		}
	}
	if f.style == Decimal {
		end = min(end, len(digits))
		for end > point && digits[end-1] == '0' {
			end--
		}
	}
	for len(digits) < end {
		digits = append(digits, '0')
	}
	for point > 1 && digits[0] == '0' {
		digits = digits[1:]
		point--
		end--
	}
	return f.appendLocalized(dst, digits[:end], point)
}

// roundUp implements the currency tie rule and ties to even for other styles.
func roundUp(digits []byte, end int, style Style) bool {
	if digits[end] != '5' {
		return digits[end] > '5'
	}
	if style == monetary || digits[end-1]%2 == 1 {
		return true
	}
	for _, digit := range digits[end+1:] {
		if digit != '0' {
			return true
		}
	}
	return false
}

// appendLocalized finds the first group boundary once. Later boundaries are
// separated by the secondary width, including for Indian digit grouping.
func (f *decimalLayout) appendLocalized(dst, digits []byte, point int) []byte {
	last := point - f.primary
	next := point
	if last >= f.minimum {
		next = (last-1)%f.secondary + 1
	}
	for i, digit := range digits {
		if i == point {
			dst = append(dst, f.decimal...)
		} else if i == next && i <= last {
			dst = append(dst, f.group...)
			next += f.secondary
		}
		dst = utf8.AppendRune(dst, f.digits[digit-'0'])
	}
	return dst
}
