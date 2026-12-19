package yaml

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// TestCatalog checks scalar preservation, anchor shadowing and merge precedence.
func TestCatalog(t *testing.T) {
	for input, want := range map[string]map[string]any{
		"key: &an:chor value\ncopy: *an:chor":         {"key": "value", "copy": "value"},
		"foo: |\n  x\n   ":                            {"foo": "x\n \n"},
		"a: &s One\nb: *s\nc: &s Two\nd: *s":          {"a": "One", "b": "One", "c": "Two", "d": "Two"},
		"a: !!str true\n'<<': 'null'\nb: 1st":         {"a": "true", "<<": "null", "b": "1st"},
		"x: >-\r\n  one\r\n  two\r\n\r\n  three\r\n":  {"x": "one two\nthree"},
		"x: one\n<<: [{x: two, y: three}, {y: four}]": {"x": "one", "y": "three"},
	} {
		got, err := Catalog([]byte(input))
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%q got %#v, %v", input, got, err)
		}
	}
}

// TestInvalidCatalog rejects syntax errors and valid YAML outside the catalog schema.
func TestInvalidCatalog(t *testing.T) {
	for _, input := range []string{
		"", "a: *missing", "a: &a {self: *a}", "a: &a {<<: *a}", "<<: [ok]",
		"a: yes\na: no", "<<: {}\n<<: {}", "a: one\n---\nb: two", "a: 2024-02-29",
		"a: 1.0e2", "a: 0xFF", "a: false", "a: null", "a: !!int '1'", "1: text",
		"key: \"value\"# comment", "a: \"x\ny\"", "k: >#comment", "a: \"\\uD800\"",
		"x: " + strings.Repeat("[", maxDepth+1), "x: \xff",
	} {
		if got, err := Catalog([]byte(input)); err == nil || got != nil {
			t.Errorf("accepted %q", input)
		}
	}
}

// TestExpansionLimit bounds acyclic aliases even when every merge key is distinct.
func TestExpansionLimit(t *testing.T) {
	var doc strings.Builder
	doc.WriteString("root: &a0 {x: hello}\n")
	for i := 1; i < 24; i++ {
		fmt.Fprintf(&doc, "k%[1]d: &a%[1]d {left: *a%[2]d, right: *a%[2]d}\n", i, i-1)
	}
	if _, err := Catalog([]byte(doc.String())); err == nil || !strings.Contains(err.Error(), "limit") {
		t.Fatalf("got %v", err)
	}
}

// FuzzCatalog exercises both parsing and reference resolution on unknown input.
func FuzzCatalog(f *testing.F) {
	f.Add([]byte("a: &a {x: hello}\nb: {<<: *a}"))
	f.Add([]byte("---\na: |\n  hello\n..."))
	f.Fuzz(func(t *testing.T, data []byte) { _, _ = Catalog(data) })
}
