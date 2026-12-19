package yaml

import "strings"

// enter enforces one depth budget across block and flow collections.
func (p *parser) enter() {
	p.depth++
	if p.depth > maxDepth {
		panic(syntaxError("nesting limit exceeded"))
	}
}

// child parses content following a block indicator, allowing absent values.
func (p *parser) child(parent int, compact, indentless bool) *node {
	start := p.col
	p.space()
	if p.peek() != 0 && p.peek() != '#' {
		if strings.Contains(p.lines[p.row][start:p.col], "\t") {
			compact = false
		}
		return p.block(parent, compact, indentless)
	}
	n := p.empty()
	p.row++
	p.skip()
	if p.boundary() {
		return n
	}
	if p.col > parent || (indentless && p.col == parent && p.indicator('-')) {
		return p.block(parent, true, indentless)
	}
	return n
}

// block resolves the ambiguity between standalone nodes and implicit mapping keys.
// Properties on a preceding line belong to the collection, those on a key to the key.
func (p *parser) block(parent int, compact, indentless bool) *node {
	p.enter()
	defer func() { p.depth-- }()
	outer := p.empty()
	for {
		if p.peek() == '\t' {
			p.space()
			compact = false
		}
		row, indent := p.row, p.col
		n := p.empty()
		p.properties(n)
		if p.peek() == 0 || p.peek() == '#' {
			attach(outer, n)
			p.row++
			p.skip()
			sameSequence := indentless && p.col == parent && p.indicator('-')
			if p.boundary() || (p.col <= parent && !sameSequence) {
				return outer
			}
			compact = true
			continue
		}
		switch {
		case p.indicator('-'):
			if !compact || indent != p.col {
				panic(syntaxError("unexpected block sequence"))
			}
			outer.kind = sequence
			for !p.boundary() && p.col == indent && p.indicator('-') {
				p.col++
				item := p.child(indent, true, false)
				outer.children = append(outer.children, item)
			}
			return outer
		case p.indicator('?'):
			if !compact || indent != p.col {
				panic(syntaxError("unexpected explicit key"))
			}
			outer.kind = mapping
			p.pairs(outer, indent, nil)
			return outer
		case p.peek() == '|' || p.peek() == '>':
			p.blockScalar(n, parent)
			attach(n, outer)
			return n
		}
		if !p.indicator(':') {
			p.atom(n, parent, false)
		}
		end := p.col
		p.space()
		if p.indicator(':') {
			if !compact || p.row != row || p.col-indent > 1024 {
				panic(syntaxError("invalid implicit key"))
			}
			outer.kind = mapping
			p.pairs(outer, indent, n)
			return outer
		}
		p.col = end
		attach(n, outer)
		if n.kind == scalar && n.style == ':' {
			p.continuePlain(n, parent)
		} else {
			p.finish()
		}
		return n
	}
}

// attach transfers properties across a line break without accepting duplicates.
func attach(n, props *node) {
	if props.anchor == "" && props.tag == "" {
		return
	}
	if n.kind == alias {
		panic(syntaxError("alias cannot have properties"))
	}
	if props.tag != "" {
		if n.tag != "" {
			panic(syntaxError("duplicate tag"))
		}
		n.tag = props.tag
	}
	if props.anchor != "" {
		if n.anchor != "" {
			panic(syntaxError("duplicate anchor"))
		}
		n.anchor = props.anchor
	}
}

// pairs parses adjacent entries at one block indentation level.
func (p *parser) pairs(m *node, indent int, first *node) {
	for first != nil || (!p.boundary() && p.col == indent) {
		key := first
		first = nil
		var explicit bool
		switch {
		case key != nil:
		case p.indicator('?'):
			explicit = true
			p.col++
			key = p.child(indent, true, true)
			if p.col != indent || !p.indicator(':') {
				m.children = append(m.children, key, p.empty())
				continue
			}
		default:
			if p.peek() == '\t' {
				panic(syntaxError("tab in mapping indentation"))
			}
			row := p.row
			key = p.empty()
			p.properties(key)
			if !p.indicator(':') {
				p.atom(key, indent, false)
			}
			p.space()
			if p.row != row || !p.indicator(':') || p.col-indent > 1024 {
				panic(syntaxError("expected mapping key and colon"))
			}
		}
		p.col++
		value := p.child(indent, explicit, true)
		m.children = append(m.children, key, value)
	}
}

// continuePlain folds subsequent indented lines until a comment or dedent.
func (p *parser) continuePlain(n *node, parent int) {
	var out strings.Builder
	for {
		p.space()
		if p.peek() == '#' {
			p.row++
			p.skip()
			break
		}
		if p.peek() != 0 {
			panic(syntaxError("unexpected punctuation in plain scalar"))
		}
		prev := p.row
		p.row++
		p.col = 0
		for !p.eof() && strings.Trim(p.rest(), " \t") == "" {
			p.row++
		}
		if p.boundary() {
			break
		}
		for p.peek() == ' ' {
			p.col++
		}
		if p.col <= parent || p.peek() == '#' {
			p.skip()
			break
		}
		p.space()
		if p.peek() == '#' {
			p.skip()
			break
		}
		if out.Len() == 0 {
			out.WriteString(n.value)
		}
		fold(&out, p.row-prev)
		out.WriteString(p.plain(false))
	}
	if out.Len() != 0 {
		n.value = out.String()
	}
}

// blockScalar decodes literal and folded scalars with indentation and chomping.
func (p *parser) blockScalar(n *node, parent int) {
	n.style = p.peek()
	p.col++
	var chomp byte
	indent := -1
	for range 2 {
		c := p.peek()
		switch {
		case (c == '-' || c == '+') && chomp == 0:
			chomp = c
		case c >= '1' && c <= '9' && indent < 0:
			indent = int(c-'0') + max(parent, 0)
		default:
			continue
		}
		p.col++
	}
	if !separated(p.rest()) {
		panic(syntaxError("invalid block scalar header"))
	}
	p.space()
	if p.peek() != 0 && p.peek() != '#' {
		panic(syntaxError("invalid block scalar comment"))
	}
	p.row++
	p.col = 0
	var out strings.Builder
	var blanks, leading int
	var previousIndented bool
	for !p.boundary() {
		line := p.rest()
		if line == "" && p.row == len(p.lines)-1 {
			break
		}
		spaces := len(line) - len(strings.TrimLeft(line, " "))
		if spaces == len(line) && (indent < 0 || spaces <= indent) {
			blanks++
			leading = max(leading, spaces)
			p.row++
			continue
		}
		if indent < 0 {
			indent = max(spaces, parent+1)
			if leading > indent {
				panic(syntaxError("over-indented leading empty line"))
			}
		}
		if spaces < indent {
			if line[spaces] == '\t' {
				panic(syntaxError("tab in block scalar indentation"))
			}
			break
		}
		content := line[indent:]
		indented := separated(content)
		if out.Len() != 0 {
			if n.style == '>' && !indented && !previousIndented {
				fold(&out, blanks+1)
				blanks = 0
			} else {
				out.WriteByte('\n')
			}
		}
		out.WriteString(strings.Repeat("\n", blanks))
		blanks = 0
		out.WriteString(content)
		previousIndented = indented
		p.row++
	}
	if chomp != '-' && out.Len() != 0 {
		out.WriteByte('\n')
	}
	if chomp == '+' {
		out.WriteString(strings.Repeat("\n", blanks))
	}
	n.value = out.String()
	p.skip()
}
