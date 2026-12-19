package toml

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// quoted handles literal and basic strings. Keys cannot use triple quotes.
func (p *parser) quoted(multiline bool) string {
	quote := p.peek()
	p.rest = p.rest[1:]
	multiline = multiline && len(p.rest) >= 2 && p.rest[0] == quote && p.rest[1] == quote
	if multiline {
		p.rest = p.rest[2:]
		p.take('\n')
	}
	var out strings.Builder
	start := p.rest
	for p.rest != "" {
		c := p.peek()
		if c == '\n' && !multiline {
			panic(syntaxError("newline in single-line string"))
		}
		if c == '\\' && quote == '"' {
			out.WriteString(start[:len(start)-len(p.rest)])
			p.rest = p.rest[1:]
			if multiline && strings.HasPrefix(strings.TrimLeft(p.rest, " \t"), "\n") {
				p.rest = strings.TrimLeft(p.rest, " \t\n")
			} else {
				out.WriteRune(p.escape())
			}
			start = p.rest
			continue
		}
		p.rest = p.rest[1:]
		if c != quote {
			continue
		}
		if multiline {
			count := 1
			for count < 5 && p.take(quote) {
				count++
			}
			if count < 3 {
				continue
			}
		}
		end := len(start) - len(p.rest) - 1
		if multiline {
			end -= 2
		}
		if out.Len() == 0 {
			return start[:end]
		}
		out.WriteString(start[:end])
		return out.String()
	}
	panic(syntaxError("unterminated string"))
}

// escape decodes a basic string escape, rejecting non-scalar Unicode values.
func (p *parser) escape() rune {
	c := p.peek()
	if c == 0 {
		panic(syntaxError("incomplete escape"))
	}
	p.rest = p.rest[1:]
	var width int
	switch c {
	case '"', '\\':
		return rune(c)
	case 'b':
		return '\b'
	case 't':
		return '\t'
	case 'n':
		return '\n'
	case 'f':
		return '\f'
	case 'r':
		return '\r'
	case 'e':
		return 27
	case 'x':
		width = 2
	case 'u':
		width = 4
	case 'U':
		width = 8
	default:
		panic(syntaxError("unknown escape"))
	}
	if len(p.rest) < width {
		panic(syntaxError("short Unicode escape"))
	}
	v, err := strconv.ParseUint(p.rest[:width], 16, 32)
	if err != nil || !utf8.ValidRune(rune(v)) {
		panic(syntaxError("invalid Unicode escape"))
	}
	p.rest = p.rest[width:]
	return rune(v)
}
