package toml

import (
	"math"
	"strconv"
	"strings"
)

// scalar reads a single bare value, allowing a space between a date and time.
func (p *parser) scalar() any {
	start := p.rest
	for p.rest != "" {
		if strings.IndexByte(" \t\n,#]}", p.peek()) >= 0 {
			dateSpace := len(start)-len(p.rest) == 10 && start[4] == '-' && p.peek() == ' '
			if !dateSpace || len(p.rest) < 2 || !digit(p.rest[1]) {
				break
			}
		}
		p.rest = p.rest[1:]
	}
	s := start[:len(start)-len(p.rest)]
	switch s {
	case "true", "false":
		return s == "true"
	case "inf", "+inf":
		return math.Inf(1)
	case "-inf":
		return math.Inf(-1)
	case "nan", "+nan", "-nan":
		return math.NaN()
	}
	date := len(s) >= 10 && s[4] == '-' && s[7] == '-'
	if date || (len(s) >= 5 && s[2] == ':') {
		return temporal(s)
	}
	return number(s)
}

// digit recognizes decimal ASCII digits.
func digit(c byte) bool { return '0' <= c && c <= '9' }

// number enforces TOML spelling before using Go's numeric conversions.
func number(s string) any {
	base := 10
	if len(s) > 2 && s[0] == '0' {
		switch s[1] {
		case 'b':
			base = 2
		case 'o':
			base = 8
		case 'x':
			base = 16
		}
	}
	if base != 10 {
		digits := s[2:]
		for i, c := range digits {
			if c == '_' && (i == 0 || i == len(digits)-1 || digits[i-1] == '_') {
				panic(syntaxError("misplaced underscore"))
			}
		}
		v, err := strconv.ParseInt(strings.ReplaceAll(digits, "_", ""), base, 64)
		if err != nil || digits[0] == '+' || digits[0] == '-' {
			panic(syntaxError("invalid integer"))
		}
		return v
	}
	unsigned := s
	if s != "" && (s[0] == '+' || s[0] == '-') {
		unsigned = s[1:]
	}
	if unsigned == "" || !digit(unsigned[0]) {
		panic(syntaxError("expected value"))
	}
	if len(unsigned) > 1 && unsigned[0] == '0' && !strings.ContainsAny(unsigned[1:2], ".eE") {
		panic(syntaxError("leading zero"))
	}
	if strings.ContainsAny(s, ".eE") {
		if _, fraction, ok := strings.Cut(s, "."); ok && (fraction == "" || !digit(fraction[0])) {
			panic(syntaxError("expected fractional digits"))
		}
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			panic(syntaxError("invalid float"))
		}
		return v
	}
	v, err := strconv.ParseInt(s, 0, 64)
	if err != nil {
		panic(syntaxError("invalid integer"))
	}
	return v
}

// dateValue preserves local time semantics and all fractional digits.
type dateValue struct {
	// kind distinguishes date, time, local date-time and offset date-time.
	kind string
	// text uses a T separator, explicit seconds and an uppercase UTC suffix.
	text string
}

// decimal reads a fixed-width decimal field with an inclusive upper bound.
func decimal(s string, limit int) int {
	var v int
	for i := range len(s) {
		if !digit(s[i]) {
			panic(syntaxError("invalid date or time"))
		}
		v = v*10 + int(s[i]-'0')
	}
	if v > limit {
		panic(syntaxError("date or time out of range"))
	}
	return v
}

// validDate requires a Gregorian calendar date in YYYY-MM-DD form.
func validDate(s string) {
	if len(s) < 10 || s[7] != '-' {
		panic(syntaxError("invalid date"))
	}
	year := decimal(s[:4], 9999)
	month := decimal(s[5:7], 12)
	days := [...]int{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	if year%4 == 0 && (year%100 != 0 || year%400 == 0) {
		days[2]++
	}
	if decimal(s[8:10], days[month]) == 0 {
		panic(syntaxError("invalid day"))
	}
}

// clock checks the fixed hour and minute fields shared by times and offsets.
func clock(s string) {
	if len(s) < 5 || s[2] != ':' {
		panic(syntaxError("invalid time"))
	}
	decimal(s[:2], 23)
	decimal(s[3:5], 59)
}

// temporal validates a date or time without applying the host time zone.
func temporal(s string) dateValue {
	v := dateValue{kind: "time-local"}
	if s[4] == '-' {
		validDate(s)
		if len(s) == 10 {
			return dateValue{kind: "date-local", text: s}
		}
		if !strings.ContainsAny(s[10:11], " Tt") {
			panic(syntaxError("invalid date separator"))
		}
		v.kind = "datetime-local"
		v.text = s[:10] + "T"
		s = s[11:]
	}
	clock(s)
	v.text += s[:5]
	s = s[5:]
	if strings.HasPrefix(s, ":") {
		if len(s) < 3 {
			panic(syntaxError("invalid seconds"))
		}
		decimal(s[1:3], 59)
		end := 3
		if len(s) > 3 && s[3] == '.' {
			end++
			for end < len(s) && digit(s[end]) {
				end++
			}
			if end == 4 {
				panic(syntaxError("empty fractional seconds"))
			}
		}
		v.text += s[:end]
		s = s[end:]
	} else {
		v.text += ":00"
	}
	if s == "" {
		return v
	}
	if v.kind == "time-local" {
		panic(syntaxError("offset requires a date"))
	}
	v.kind = "datetime"
	switch {
	case s == "z" || s == "Z":
		v.text += "Z"
	case len(s) == 6 && (s[0] == '+' || s[0] == '-'):
		clock(s[1:])
		v.text += s
	default:
		panic(syntaxError("invalid time offset"))
	}
	return v
}
