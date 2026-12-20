package yaml

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// atom reads one node after its properties, stopping before a possible colon.
func (p *parser) atom(n *node, parent int, flow bool) {
	switch p.peek() {
	case '*':
		if n.tag != "" || n.anchor != "" {
			panic(syntaxError("alias cannot have properties"))
		}
		n.kind = alias
		n.value = p.name()
	case '[', '{':
		p.collection(n, parent)
	case '\'', '"':
		n.style = p.peek()
		n.value = p.quoted(parent)
	case 0, '#':
	case '@', '`', '|', '>', ',', ']', '}', '%':
		panic(syntaxError("invalid scalar indicator"))
	default:
		if flow && p.peek() == '-' && len(p.rest()) > 1 && delimiter(p.rest()[1]) {
			panic(syntaxError("unexpected dash"))
		}
		if p.indicator('-') || p.indicator('?') {
			panic(syntaxError("unexpected block indicator"))
		}
		n.value = p.plain(flow)
		if flow {
			p.flowPlain(n, parent)
		}
	}
}

// plain reads a single line, retaining hashes and colons within plain text.
func (p *parser) plain(flow bool) string {
	s := p.rest()
	var end int
	for i := range len(s) {
		c := s[i]
		if c == '#' && (i == 0 || s[i-1] == ' ' || s[i-1] == '\t') {
			break
		}
		if flow && delimiter(c) {
			break
		}
		if c == ':' {
			if separated(s[i+1:]) || (flow && delimiter(s[i+1])) {
				break
			}
		}
		if c != ' ' && c != '\t' {
			end = i + 1
		}
	}
	if end == 0 {
		panic(syntaxError("expected plain scalar"))
	}
	p.col += end
	return s[:end]
}

// delimiter identifies punctuation reserved inside a flow collection.
func delimiter(c byte) bool {
	switch c {
	case '[', ']', '{', '}', ',':
		return true
	}
	return false
}

// flowSpace consumes separation and checks continuation indentation.
func (p *parser) flowSpace(parent int) {
	for {
		if p.peek() == '#' {
			if p.col != 0 && !separated(p.lines[p.row][p.col-1:]) {
				panic(syntaxError("missing separation before comment"))
			}
		}
		p.space()
		if p.peek() != 0 && p.peek() != '#' {
			return
		}
		p.row++
		p.col = 0
		if p.boundary() {
			panic(syntaxError("unterminated flow collection"))
		}
		for p.peek() == ' ' {
			p.col++
		}
		if p.col <= parent && strings.Trim(p.rest(), " \t") != "" && p.peek() != '#' {
			panic(syntaxError("flow indentation"))
		}
	}
}

// flowPlain folds multiline plain content within brackets.
func (p *parser) flowPlain(n *node, parent int) {
	var out strings.Builder
	for {
		row := p.row
		col := p.col
		p.flowSpace(parent)
		if p.row == row || delimiter(p.peek()) || p.peek() == ':' {
			break
		}
		if strings.Contains(p.lines[row][col:], "#") {
			panic(syntaxError("continued plain scalar after comment"))
		}
		for _, line := range p.lines[row+1 : p.row] {
			if strings.Contains(line, "#") {
				panic(syntaxError("continued plain scalar after comment"))
			}
		}
		if out.Len() == 0 {
			out.WriteString(n.value)
		}
		fold(&out, p.row-row)
		out.WriteString(p.plain(true))
	}
	if out.Len() != 0 {
		n.value = out.String()
	}
}

// collection parses flow mappings, sequences and single-pair sequence entries.
func (p *parser) collection(n *node, parent int) {
	p.enter()
	defer func() { p.depth-- }()
	n.flow = true
	n.kind = sequence
	end := byte(']')
	if p.peek() == '{' {
		n.kind = mapping
		end = '}'
	}
	p.col++
	p.flowSpace(parent)
	for p.peek() != end {
		if p.peek() == ',' {
			panic(syntaxError("empty flow entry"))
		}
		explicit := p.indicator('?')
		if explicit {
			p.col++
			p.flowSpace(parent)
		}
		row := p.row
		key := p.flowItem(parent)
		p.flowSpace(parent)
		colon := p.peek() == ':'
		if !colon && !explicit && n.kind == sequence {
			n.children = append(n.children, key)
		} else {
			value := p.empty()
			if colon {
				if n.kind == sequence && !explicit && p.row != row {
					panic(syntaxError("multiline implicit key"))
				}
				p.col++
				p.flowSpace(parent)
				value = p.flowItem(parent)
				p.flowSpace(parent)
			}
			if n.kind == mapping {
				n.children = append(n.children, key, value)
			} else {
				pair := &node{kind: mapping, line: row + 1, flow: true, children: []*node{key, value}}
				n.children = append(n.children, pair)
			}
		}
		if p.peek() == end {
			break
		}
		if p.peek() != ',' {
			panic(syntaxError("expected comma"))
		}
		p.col++
		p.flowSpace(parent)
	}
	p.col++
}

// flowItem handles absent keys and values beside flow punctuation.
func (p *parser) flowItem(parent int) *node {
	n := p.empty()
	p.properties(n)
	if p.peek() == 0 || p.peek() == '#' {
		p.flowSpace(parent)
	}
	switch p.peek() {
	case ',', ']', '}':
		return n
	case ':':
		if separated(p.rest()[1:]) || delimiter(p.rest()[1]) {
			return n
		}
	}
	p.atom(n, parent, true)
	return n
}

// fold converts a single physical break to a space and preserves blank lines.
func fold(out *strings.Builder, breaks int) {
	if breaks == 1 {
		out.WriteByte(' ')
		return
	}
	out.WriteString(strings.Repeat("\n", breaks-1))
}

// quoted handles doubled single quotes, escapes and folded continuations.
func (p *parser) quoted(parent int) string {
	quote := p.peek()
	p.col++
	var out strings.Builder
	for {
		start := p.col
		for p.peek() != 0 && p.peek() != quote && (quote != '"' || p.peek() != '\\') {
			p.col++
		}
		part := p.lines[p.row][start:p.col]
		if p.peek() == 0 {
			out.WriteString(strings.TrimRight(part, " \t"))
			fold(&out, p.quotedBreak(parent))
			continue
		}
		out.WriteString(part)
		c := p.peek()
		p.col++
		if c == quote {
			if c == '\'' && p.peek() == c {
				p.col++
				out.WriteByte(c)
				continue
			}
			return out.String()
		}
		if p.peek() == 0 {
			out.WriteString(strings.Repeat("\n", p.quotedBreak(parent)-1))
		} else {
			out.WriteRune(p.escape())
		}
	}
}

// quotedBreak skips empty lines and checks indentation before continuation text.
func (p *parser) quotedBreak(parent int) int {
	start := p.row
	for {
		p.row++
		p.col = 0
		if p.boundary() {
			panic(syntaxError("unterminated quoted scalar"))
		}
		for p.peek() == ' ' {
			p.col++
		}
		spaces := p.col
		p.space()
		if p.peek() == 0 {
			continue
		}
		if spaces <= parent {
			panic(syntaxError("quoted scalar indentation"))
		}
		return p.row - start
	}
}

// escape decodes the YAML double-quoted escape repertoire.
func (p *parser) escape() rune {
	c := p.peek()
	p.col++
	if i := strings.IndexByte("0abtnvfre \"/\\\t", c); i >= 0 {
		return rune("\x00\a\b\t\n\v\f\r\x1b \"/\\\t"[i])
	}
	var width int
	switch c {
	case 'N':
		return 0x85
	case '_':
		return 0xa0
	case 'L':
		return 0x2028
	case 'P':
		return 0x2029
	case 'x':
		width = 2
	case 'u':
		width = 4
	case 'U':
		width = 8
	default:
		panic(syntaxError("invalid escape"))
	}
	if len(p.rest()) < width {
		panic(syntaxError("short escape"))
	}
	v, err := strconv.ParseUint(p.rest()[:width], 16, 32)
	if err != nil || !utf8.ValidRune(rune(v)) {
		panic(syntaxError("invalid Unicode escape"))
	}
	p.col += width
	return rune(v)
}
