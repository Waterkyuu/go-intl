package yaml

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// core is the expanded prefix of YAML's standard tag handle.
const core = "tag:yaml.org,2002:"

// resolver owns the alias graph and expansion budget for one catalog.
type resolver struct {
	// targets binds each alias at its position in the source, before shadowing.
	targets map[*node]*node
	// active identifies collections on the current traversal path.
	active map[*node]bool
	// budget bounds work on repeated subtrees, including nested merges.
	budget int
}

// Catalog resolves a single string-keyed document. Aliases and merges are
// expanded only after parsing so malformed streams cannot leak partial results.
func Catalog(data []byte) (map[string]any, error) {
	docs, err := parse(data)
	if err != nil {
		return nil, err
	}
	if len(docs) > 1 {
		return nil, errors.New("unexpected second YAML document")
	}
	if len(docs) == 0 || docs[0].root.kind != mapping {
		return nil, errors.New("expected a YAML mapping with string keys")
	}
	r := resolver{
		targets: make(map[*node]*node),
		active:  make(map[*node]bool),
		budget:  10000 + len(data),
	}
	root := docs[0].root
	if err := r.bind(root, make(map[string]*node)); err != nil {
		return nil, err
	}
	return r.object(root, 0)
}

// bind records references in serialization order without traversing aliases.
func (r *resolver) bind(n *node, anchors map[string]*node) error {
	if n.anchor != "" {
		anchors[n.anchor] = n
	}
	if n.kind == alias {
		target := anchors[n.value]
		if target == nil {
			return fmt.Errorf("unknown YAML alias %q at line %d", n.value, n.line)
		}
		r.targets[n] = target
	}
	for _, child := range n.children {
		if err := r.bind(child, anchors); err != nil {
			return err
		}
	}
	return nil
}

// target dereferences one alias. An alias cannot carry an anchor itself.
func (r *resolver) target(n *node) *node {
	if n.kind == alias {
		return r.targets[n]
	}
	return n
}

// object applies explicit keys first, then inherits missing keys from left to right.
func (r *resolver) object(n *node, depth int) (map[string]any, error) {
	if n.kind != mapping {
		return nil, fmt.Errorf("expected YAML mapping at line %d", n.line)
	}
	if r.active[n] {
		return nil, fmt.Errorf("recursive YAML alias at line %d", n.line)
	}
	r.budget -= 1 + len(n.children)/2
	if depth >= maxDepth || r.budget < 0 {
		return nil, errors.New("YAML expansion limit exceeded")
	}
	r.active[n] = true
	defer delete(r.active, n)
	result := make(map[string]any, len(n.children)/2)
	var merge *node
	for i := 0; i < len(n.children); i += 2 {
		key := n.children[i]
		value := r.target(n.children[i+1])
		if key.mergeKey() {
			if merge != nil {
				return nil, fmt.Errorf("duplicate YAML merge at line %d", key.line)
			}
			merge = value
			continue
		}
		if !key.isString() {
			return nil, fmt.Errorf("YAML key at line %d must be a string", key.line)
		}
		if _, exists := result[key.value]; exists {
			return nil, fmt.Errorf("duplicate YAML key %q at line %d", key.value, key.line)
		}
		switch {
		case value.kind == mapping:
			nested, err := r.object(value, depth+1)
			if err != nil {
				return nil, err
			}
			result[key.value] = nested
		case value.isString():
			result[key.value] = value.value
		default:
			return nil, fmt.Errorf("message %q at line %d must be a string or mapping", key.value, value.line)
		}
	}
	if merge != nil {
		if err := r.inherit(result, merge, depth+1); err != nil {
			return nil, err
		}
	}
	return result, nil
}

// inherit implements shallow merges. A sequence's first definition wins.
func (r *resolver) inherit(dst map[string]any, merge *node, depth int) error {
	sources := []*node{merge}
	if merge.kind == sequence {
		sources = merge.children
	}
	for _, source := range sources {
		inherited, err := r.object(r.target(source), depth)
		if err != nil {
			return err
		}
		for key, value := range inherited {
			if _, exists := dst[key]; !exists {
				dst[key] = value
			}
		}
	}
	return nil
}

// mergeKey distinguishes plain or explicitly tagged merges from quoted text.
func (n *node) mergeKey() bool {
	if n.kind != scalar || n.value != "<<" {
		return false
	}
	return n.tag == core+"merge" || (n.tag == "" && n.style == ':')
}

// isString keeps plain numbers, booleans, timestamps and nulls out of catalogs.
// Quoting or an explicit string tag always preserves the original text.
func (n *node) isString() bool {
	if n.kind != scalar {
		return false
	}
	if n.tag != "" && n.tag != "!" {
		return n.tag == core+"str"
	}
	if n.style != ':' {
		return true
	}
	s := n.value
	switch s {
	case "", "~", "null", "Null", "NULL", "true", "True", "TRUE", "false", "False", "FALSE", "<<":
		return false
	case ".nan", ".NaN", ".NAN", ".inf", ".Inf", ".INF", "+.inf", "+.Inf", "+.INF", "-.inf", "-.Inf", "-.INF":
		return false
	}
	if !strings.ContainsAny(s[:1], "0123456789+-.") {
		return true
	}
	if len(s) > 4 && s[4] == '-' && timestamp(s) {
		return false
	}
	plain := strings.ReplaceAll(s, "_", "")
	if _, err := strconv.ParseInt(plain, 0, 64); err == nil {
		return false
	}
	if _, err := strconv.ParseUint(plain, 0, 64); err == nil {
		return false
	}
	if strings.ContainsAny(plain, "iInNxX") {
		return true
	}
	_, err := strconv.ParseFloat(plain, 64)
	return err != nil
}

// timestamp recognizes the calendar and timestamp forms reserved by the loader.
func timestamp(s string) bool {
	for _, layout := range []string{"2006-1-2", "2006-1-2 15:4:5", "2006-1-2T15:4:5Z07:00", "2006-1-2t15:4:5Z07:00"} {
		if _, err := time.Parse(layout, s); err == nil {
			return true
		}
	}
	return false
}
