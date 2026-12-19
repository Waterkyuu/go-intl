// Package toml decodes TOML 1.1 documents for the catalog loader.
package toml

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// maxDepth bounds both syntactic nesting and logical paths built with dotted keys.
const maxDepth = 256

// parser owns the remaining suffix of a validated document.
type parser struct {
	// rest starts at the next unconsumed byte.
	rest string
	// keys is scratch space for the current dotted path, consumed before parsing its value.
	keys []string
}

// syntaxError unwinds recursive parsing only as far as Parse.
type syntaxError string

// Parse returns tables as maps, arrays as slices and typed scalar leaves.
// It never returns a partial document after a syntax error.
func Parse(data []byte) (result map[string]any, err error) {
	input := strings.ReplaceAll(strings.TrimPrefix(string(data), "\ufeff"), "\r\n", "\n")
	if !utf8.ValidString(input) {
		return nil, fmt.Errorf("invalid TOML UTF-8")
	}
	for i, c := range input {
		control := c < ' ' && c != '\n' && c != '\t'
		if control || c == 127 {
			return nil, fmt.Errorf("invalid TOML character at byte %d", i)
		}
	}
	p := parser{rest: input, keys: []string{}}
	// Convert only our own syntax failures. Programming errors must propagate.
	defer func() {
		if v := recover(); v != nil {
			message, ok := v.(syntaxError)
			if !ok {
				panic(v)
			}
			line := 1 + strings.Count(input[:len(input)-len(p.rest)], "\n")
			err = fmt.Errorf("TOML line %d: %s", line, message)
		}
	}()
	root := newTable(0)
	current := root
	p.layout()
	for p.rest != "" {
		if p.take('[') {
			array := p.take('[')
			path := p.path()
			p.require(']')
			if array {
				p.require(']')
			}
			current = root.header(path, array)
		} else {
			p.assign(current)
		}
		p.space()
		if p.rest != "" && p.peek() != '#' && p.peek() != '\n' {
			panic(syntaxError("unexpected text after statement"))
		}
		p.layout()
	}
	return root.values, nil
}

// peek returns a NUL sentinel at EOF. Raw NULs are forbidden throughout TOML.
func (p *parser) peek() byte {
	if p.rest == "" {
		return 0
	}
	return p.rest[0]
}

// take consumes one matching punctuation byte.
func (p *parser) take(c byte) bool {
	if p.peek() != c {
		return false
	}
	p.rest = p.rest[1:]
	return true
}

// require consumes mandatory punctuation.
func (p *parser) require(c byte) {
	if !p.take(c) {
		panic(syntaxError(fmt.Sprintf("expected %q", c)))
	}
}

// space skips horizontal whitespace without crossing a statement boundary.
func (p *parser) space() { p.rest = strings.TrimLeft(p.rest, " \t") }

// layout skips comments and whitespace between statements or collection entries.
func (p *parser) layout() {
	for {
		p.space()
		if p.take('#') {
			_, p.rest, _ = strings.Cut(p.rest, "\n")
			continue
		}
		if !p.take('\n') {
			return
		}
	}
}

// path parses bare and quoted components. The returned slice lasts until the next call.
func (p *parser) path() []string {
	keys := p.keys[:0]
	for {
		if len(keys) >= maxDepth {
			panic(syntaxError("key too deep"))
		}
		p.space()
		if p.peek() == '"' || p.peek() == '\'' {
			keys = append(keys, p.quoted(false))
		} else {
			start := p.rest
			for bare(p.peek()) {
				p.rest = p.rest[1:]
			}
			if len(start) == len(p.rest) {
				panic(syntaxError("expected key"))
			}
			keys = append(keys, start[:len(start)-len(p.rest)])
		}
		p.space()
		if !p.take('.') {
			p.keys = keys
			return keys
		}
	}
}

// bare reports whether c can occur in an unquoted key.
func bare(c byte) bool {
	lower := c | 32
	letter := lower >= 'a' && lower <= 'z'
	return letter || digit(c) || c == '-' || c == '_'
}

// table tracks the legal ways to extend each subtable during parsing.
type table struct {
	// values is the decoded map returned to the loader.
	values map[string]any
	// children holds open tables, including the latest element of each table array.
	children map[string]*table
	// depth includes the path to this table from the root.
	depth int
	// declared distinguishes headers from implicit parents.
	declared bool
	// dotted marks parents defined by a dotted assignment.
	dotted bool
	// array marks elements created by double brackets.
	array bool
}

// newTable creates a namespace at the given logical depth.
func newTable(depth int) *table {
	if depth > maxDepth {
		panic(syntaxError("table too deep"))
	}
	return &table{values: make(map[string]any), children: make(map[string]*table), depth: depth}
}

// parent descends through open tables. Inline tables are closed once assigned.
func (t *table) parent(path []string, dotted bool) (*table, string) {
	for _, key := range path[:len(path)-1] {
		next := t.children[key]
		if next == nil {
			if _, exists := t.values[key]; exists {
				panic(syntaxError("cannot extend a value"))
			}
			next = newTable(t.depth + 1)
			t.values[key] = next.values
			t.children[key] = next
		}
		if dotted {
			if next.declared {
				panic(syntaxError("cannot redefine a table with a dotted key"))
			}
			next.dotted = true
		}
		t = next
	}
	return t, path[len(path)-1]
}

// header declares an implicit parent or starts a new table array element.
func (t *table) header(path []string, array bool) *table {
	parent, key := t.parent(path, false)
	child := parent.children[key]
	value, exists := parent.values[key]
	switch {
	case array:
		if exists && (child == nil || !child.array) {
			panic(syntaxError("conflicting table array"))
		}
		items := []any{}
		if exists {
			items = value.([]any)
		}
		child = newTable(parent.depth + 1)
		child.array = true
		parent.values[key] = append(items, child.values)
	case exists:
		if child == nil || child.declared || child.dotted {
			panic(syntaxError("duplicate table"))
		}
	default:
		child = newTable(parent.depth + 1)
		parent.values[key] = child.values
	}
	parent.children[key] = child
	child.declared = true
	return child
}

// assign parses a key and value relative to the active table.
func (p *parser) assign(t *table) {
	parent, key := t.parent(p.path(), true)
	if _, exists := parent.values[key]; exists {
		panic(syntaxError(fmt.Sprintf("duplicate key %q", key)))
	}
	p.require('=')
	p.space()
	parent.values[key] = p.value(parent.depth + 1)
}

// value dispatches a single value and leaves its delimiter for the caller.
func (p *parser) value(depth int) any {
	if depth > maxDepth {
		panic(syntaxError("value too deep"))
	}
	switch p.peek() {
	case '"', '\'':
		return p.quoted(true)
	case '[':
		p.rest = p.rest[1:]
		items := []any{}
		p.layout()
		for !p.take(']') {
			items = append(items, p.value(depth+1))
			if !p.more(']') {
				break
			}
		}
		return items
	case '{':
		p.rest = p.rest[1:]
		inline := newTable(depth)
		p.layout()
		for !p.take('}') {
			p.assign(inline)
			if !p.more('}') {
				break
			}
		}
		return inline.values
	default:
		return p.scalar()
	}
}

// more requires a comma or the closing delimiter after a collection entry.
func (p *parser) more(end byte) bool {
	p.layout()
	if p.take(end) {
		return false
	}
	p.require(',')
	p.layout()
	return true
}
