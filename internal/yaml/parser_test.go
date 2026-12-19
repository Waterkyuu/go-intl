package yaml

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestStream preserves properties, collection styles and explicit document markers.
func TestStream(t *testing.T) {
	input := "---\na: &x [!!str true, 'hi']\nb: *x\n...\n--- {}\n"
	// want records both documents in upstream event notation.
	const want = `+STR
+DOC ---
+MAP
=VAL :a
+SEQ [] &x
=VAL <tag:yaml.org,2002:str> :true
=VAL 'hi
-SEQ
=VAL :b
=ALI *x
-MAP
-DOC ...
+DOC ---
+MAP {}
-MAP
-DOC
-STR
`
	docs, err := parse([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if got := events(docs); got != want {
		t.Fatalf("unexpected events %q", got)
	}
}

// TestEventSuite checks all valid events and invalid streams in data-2022-01-17.
func TestEventSuite(t *testing.T) {
	dir := os.Getenv("YAML_TEST_SUITE")
	if dir == "" {
		t.Skip("set YAML_TEST_SUITE to the extracted YAML test suite")
	}
	var valid, invalid int
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Name() != "in.yaml" {
			return nil
		}
		base := filepath.Dir(path)
		id, err := filepath.Rel(dir, base)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		docs, parseErr := parse(data)
		if _, err := os.Stat(filepath.Join(base, "error")); err == nil {
			invalid++
			if parseErr == nil {
				t.Errorf("%s accepted invalid", id)
			}
			return nil
		}
		valid++
		if parseErr != nil {
			t.Errorf("%s %v", id, parseErr)
			return nil
		}
		expected, err := os.ReadFile(filepath.Join(base, "test.event"))
		if err != nil {
			return err
		}
		if got := events(docs); got != string(expected) {
			t.Errorf("%s events got %q want %q", id, got, expected)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if valid != 308 || invalid != 94 {
		t.Fatalf("unexpected suite counts %d and %d", valid, invalid)
	}
}

// events serializes a stream using the upstream event notation.
func events(docs []document) string {
	var out strings.Builder
	out.WriteString("+STR\n")
	for _, doc := range docs {
		out.WriteString("+DOC")
		if doc.start {
			out.WriteString(" ---")
		}
		out.WriteByte('\n')
		writeNode(&out, doc.root)
		out.WriteString("-DOC")
		if doc.end {
			out.WriteString(" ...")
		}
		out.WriteByte('\n')
	}
	out.WriteString("-STR\n")
	return out.String()
}

// writeNode preserves scalar style, collection style, tags, anchors and aliases.
func writeNode(out *strings.Builder, n *node) {
	switch n.kind {
	case scalar:
		out.WriteString("=VAL")
	case alias:
		out.WriteString("=ALI *" + n.value + "\n")
		return
	case mapping:
		out.WriteString("+MAP")
		if n.flow {
			out.WriteString(" {}")
		}
	case sequence:
		out.WriteString("+SEQ")
		if n.flow {
			out.WriteString(" []")
		}
	}
	if n.anchor != "" {
		out.WriteString(" &" + n.anchor)
	}
	if n.tag != "" {
		out.WriteString(" <" + n.tag + ">")
	}
	if n.kind == scalar {
		out.WriteByte(' ')
		out.WriteByte(n.style)
		escape := strings.NewReplacer("\\", "\\\\", "\n", "\\n", "\r", "\\r", "\t", "\\t", "\x00", "\\0", "\b", "\\b")
		out.WriteString(escape.Replace(n.value))
	}
	out.WriteByte('\n')
	for _, child := range n.children {
		writeNode(out, child)
	}
	if n.kind == mapping {
		out.WriteString("-MAP\n")
	}
	if n.kind == sequence {
		out.WriteString("-SEQ\n")
	}
}
