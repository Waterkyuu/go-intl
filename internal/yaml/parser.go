// Package yaml parses YAML streams and resolves translation catalogs.
package yaml

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// maxDepth bounds recursive descent and expanded alias chains.
const maxDepth = 256

// kind identifies a YAML representation node.
type kind uint8

const (
	// scalar includes implicit empty values.
	scalar kind = iota
	// mapping stores successive key and value pairs in source order.
	mapping
	// sequence stores ordered items.
	sequence
	// alias refers to the last preceding anchor of the same name.
	alias
)

// node preserves presentation details needed for implicit typing and event checks.
type node struct {
	// kind identifies the node's grammar production.
	kind kind
	// line is the one-based input line.
	line int
	// value holds scalar text or an alias name.
	value string
	// style is the scalar indicator or a colon for plain text.
	style byte
	// flow distinguishes bracketed collections from block collections.
	flow bool
	// anchor names this node within its document.
	anchor string
	// tag is the expanded explicit tag, or empty for implicit typing.
	tag string
	// children retains duplicate keys until catalog validation.
	children []*node
}

// document records the root and explicit document boundaries.
type document struct {
	// root owns the parsed tree.
	root *node
	// start indicates a directives-end marker.
	start bool
	// end indicates an explicit document-end marker.
	end bool
}

// parser advances through normalized lines without expanding aliases.
type parser struct {
	// depth tracks open block and flow productions.
	depth int
	// lines includes an empty final entry after a trailing line break.
	lines []string
	// row is the current zero-based line index.
	row int
	// col is the byte offset within the current line.
	col int
	// tags maps tag handles to prefixes in the current document.
	tags map[string]string
}

// syntaxError aborts recursive descent at the first malformed token.
type syntaxError string

// parse returns all documents or a line-numbered syntax error.
func parse(data []byte) (docs []document, err error) {
	input := strings.ReplaceAll(string(data), "\r\n", "\n")
	input = strings.ReplaceAll(input, "\r", "\n")
	if !utf8.ValidString(input) {
		return nil, fmt.Errorf("invalid YAML UTF-8")
	}
	for i, c := range input {
		control := c < ' ' && c != '\n' && c != '\t'
		extended := c >= 127 && c < 160 && c != 0x85
		if control || extended || c == 0xfffe || c == 0xffff {
			return nil, fmt.Errorf("invalid YAML character at byte %d", i)
		}
	}
	p := parser{lines: strings.Split(input, "\n")}
	// Syntax failures never expose a partial stream. Re-throw unrelated panics.
	defer func() {
		if v := recover(); v != nil {
			message, ok := v.(syntaxError)
			if !ok {
				panic(v)
			}
			docs = nil
			err = fmt.Errorf("YAML line %d: %s", p.row+1, message)
		}
	}()
	docs = []document{}
	p.skip()
	for !p.eof() {
		if p.marker("...") {
			p.col = 3
			p.finish()
			continue
		}
		p.tags = make(map[string]string)
		directives := p.directives()
		doc := document{start: p.marker("---")}
		if directives && !doc.start {
			panic(syntaxError("expected --- after directive"))
		}
		if doc.start {
			p.col = 3
			doc.root = p.child(-1, false, false)
		} else {
			doc.root = p.block(-1, true, false)
		}
		if p.marker("...") {
			doc.end = true
			p.col = 3
			p.finish()
		} else if !p.eof() && !p.marker("---") {
			panic(syntaxError("unexpected content after document"))
		}
		docs = append(docs, doc)
	}
	return docs, nil
}

// directives accepts version and tag declarations and ignores reserved directives.
func (p *parser) directives() bool {
	start := p.row
	var version bool
	for p.col == 0 && p.peek() == '%' {
		line, _, _ := strings.Cut(p.rest(), " #")
		fields := strings.Fields(line)
		switch fields[0] {
		case "%YAML":
			if version || len(fields) != 2 {
				panic(syntaxError("invalid YAML directive"))
			}
			major, minor, ok := strings.Cut(fields[1], ".")
			_, err := strconv.ParseUint(minor, 10, 32)
			if !ok || major != "1" || err != nil {
				panic(syntaxError("unsupported YAML version"))
			}
			version = true
		case "%TAG":
			if len(fields) != 3 {
				panic(syntaxError("invalid TAG directive"))
			}
			handle := fields[1]
			if !strings.HasPrefix(handle, "!") || !strings.HasSuffix(handle, "!") {
				panic(syntaxError("invalid tag handle"))
			}
			if p.tags[handle] != "" {
				panic(syntaxError("duplicate tag directive"))
			}
			p.tags[handle] = fields[2]
		case "%":
			panic(syntaxError("empty directive"))
		}
		p.row++
		p.skip()
	}
	return p.row != start
}

// eof reports exhaustion of the input stream.
func (p *parser) eof() bool { return p.row >= len(p.lines) }

// rest returns the unconsumed text before the next line break.
func (p *parser) rest() string {
	if p.eof() {
		return ""
	}
	return p.lines[p.row][p.col:]
}

// peek returns zero at a line boundary.
func (p *parser) peek() byte {
	if s := p.rest(); s != "" {
		return s[0]
	}
	return 0
}

// space consumes separation within a line.
func (p *parser) space() {
	for p.peek() == ' ' || p.peek() == '\t' {
		p.col++
	}
}

// separated checks for whitespace or end of line after an indicator.
func separated(s string) bool { return s == "" || s[0] == ' ' || s[0] == '\t' }

// indicator recognizes a separated block indicator.
func (p *parser) indicator(c byte) bool { return p.peek() == c && separated(p.rest()[1:]) }

// marker recognizes a document marker only at the left margin.
func (p *parser) marker(s string) bool {
	return p.col == 0 && strings.HasPrefix(p.rest(), s) && separated(p.rest()[len(s):])
}

// boundary reports a document boundary or end of stream.
func (p *parser) boundary() bool { return p.eof() || p.marker("---") || p.marker("...") }

// skip advances to the next content line, preserving its indentation.
func (p *parser) skip() {
	p.col = 0
	for !p.eof() {
		p.lines[p.row] = strings.TrimPrefix(p.lines[p.row], "\ufeff")
		for p.peek() == ' ' {
			p.col++
		}
		rest := strings.TrimLeft(p.rest(), "\t ")
		if rest != "" && rest[0] != '#' {
			return
		}
		p.row++
		p.col = 0
	}
}

// finish requires separation before any trailing comment and consumes the line.
func (p *parser) finish() {
	if !separated(p.rest()) {
		panic(syntaxError("expected whitespace"))
	}
	p.space()
	if p.peek() != 0 && p.peek() != '#' {
		panic(syntaxError("unexpected text after node"))
	}
	p.row++
	p.skip()
}

// empty creates a plain empty scalar at the current location.
func (p *parser) empty() *node { return &node{line: p.row + 1, style: ':'} }

// properties reads at most one tag and one anchor before the node.
func (p *parser) properties(n *node) {
	for p.peek() == '&' || p.peek() == '!' {
		if p.peek() == '&' {
			if n.anchor != "" {
				panic(syntaxError("duplicate anchor"))
			}
			n.anchor = p.name()
		} else {
			if n.tag != "" {
				panic(syntaxError("duplicate tag"))
			}
			n.tag = p.tag()
		}
		if !separated(p.rest()) {
			break
		}
		p.space()
	}
}

// name consumes an anchor or alias, allowing colons within the name.
func (p *parser) name() string {
	p.col++
	start := p.col
	for p.peek() != 0 && !strings.ContainsAny(p.rest()[:1], " \t[]{},") {
		p.col++
	}
	if start == p.col {
		panic(syntaxError("empty anchor or alias"))
	}
	return p.lines[p.row][start:p.col]
}

// tag expands shorthand handles and percent-encoded tag URI bytes.
func (p *parser) tag() string {
	p.col++
	start := p.col
	if p.peek() == '<' {
		value, _, ok := strings.Cut(p.rest()[1:], ">")
		if !ok || value == "" || strings.ContainsAny(value, " \t") {
			panic(syntaxError("invalid verbatim tag"))
		}
		p.col += len(value) + 2
		return unescapeTag(value)
	}
	for p.peek() != 0 && !strings.ContainsAny(p.rest()[:1], " \t[]{},") {
		p.col++
	}
	suffix := p.lines[p.row][start:p.col]
	if suffix == "" {
		return "!"
	}
	handle := "!"
	if name, tail, ok := strings.Cut(suffix, "!"); ok {
		handle = "!" + name + "!"
		suffix = tail
		if suffix == "" {
			panic(syntaxError("empty tag suffix"))
		}
	}
	prefix := p.tags[handle]
	if prefix == "" {
		switch handle {
		case "!":
			prefix = "!"
		case "!!":
			prefix = "tag:yaml.org,2002:"
		default:
			panic(syntaxError("unknown tag handle"))
		}
	}
	return unescapeTag(prefix + suffix)
}

// unescapeTag decodes URI escapes without treating plus signs as spaces.
func unescapeTag(s string) string {
	if !strings.Contains(s, "%") {
		return s
	}
	var out strings.Builder
	for {
		part, tail, ok := strings.Cut(s, "%")
		out.WriteString(part)
		if !ok {
			break
		}
		if len(tail) < 2 {
			panic(syntaxError("short tag escape"))
		}
		b, err := strconv.ParseUint(tail[:2], 16, 8)
		if err != nil {
			panic(syntaxError("invalid tag escape"))
		}
		out.WriteByte(byte(b))
		s = tail[2:]
	}
	if !utf8.ValidString(out.String()) {
		panic(syntaxError("invalid tag encoding"))
	}
	return out.String()
}
