package toml

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestParse checks decoding independently of the narrower catalog contract.
func TestParse(t *testing.T) {
	input := `fruit.name = 'lime'
[fruit.labels]
"full.name" = """
Green \
  lime\x21"""
[[products]]
info = { nums = [0x10, 1.2], active = true, }
[[products]]
at = 2024-02-29 07:32Z`
	got, err := Parse([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"fruit": map[string]any{"name": "lime", "labels": map[string]any{"full.name": "Green lime!"}},
		"products": []any{
			map[string]any{"info": map[string]any{"nums": []any{int64(16), 1.2}, "active": true}},
			map[string]any{"at": dateValue{kind: "datetime", text: "2024-02-29T07:32:00Z"}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v", got)
	}
}

// TestInvalid rejects namespace conflicts, invalid scalars and unbounded recursion.
func TestInvalid(t *testing.T) {
	for _, input := range []string{
		"a.b=1\n[a]", "x={}\nx.y=1", "[x]\n[[x]]", "a=[1 2]", "a=0x_1", "a=1__2",
		"a=2023-02-29", "a=00:30Z", `a="\uD800"`, "a='\x00'", "k=" + strings.Repeat("[", maxDepth+1),
		strings.Repeat("x.", maxDepth) + "x=1",
	} {
		if got, err := Parse([]byte(input)); err == nil || got != nil {
			t.Errorf("accepted %q", input)
		}
	}
}

// FuzzParse checks that malformed inputs never escape the parser as panics.
func FuzzParse(f *testing.F) {
	f.Add([]byte("a = [1979-05-27, { x = 'a' }]"))
	f.Fuzz(func(t *testing.T, data []byte) { _, _ = Parse(data) })
}

// TestDecoderSuite runs the upstream toml-test v2.2.0 decoder manifest when supplied.
func TestDecoderSuite(t *testing.T) {
	dir := os.Getenv("TOML_TEST")
	if dir == "" {
		t.Skip("set TOML_TEST to the toml-test tests directory")
	}
	read := func(name string) []byte {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	var valid, invalid int
	for name := range strings.Lines(string(read("files-toml-1.1.0"))) {
		base, ok := strings.CutSuffix(strings.TrimSpace(name), ".toml")
		if !ok {
			continue
		}
		got, err := Parse(read(base + ".toml"))
		if strings.HasPrefix(base, "invalid/") {
			invalid++
			if err == nil {
				t.Errorf("accepted %s", base)
			}
			continue
		}
		valid++
		var want any
		if decodeErr := json.Unmarshal(read(base+".json"), &want); decodeErr != nil {
			t.Fatal(decodeErr)
		}
		if err != nil || !matches(got, want) {
			t.Errorf("%s: %v, got %#v, want %#v", base, err, got, want)
		}
	}
	if valid != 214 || invalid != 467 {
		t.Fatalf("unexpected manifest counts %d and %d", valid, invalid)
	}
}

// matches compares tagged JSON recursively, including signed zero and NaN.
func matches(got, want any) bool {
	switch v := got.(type) {
	case map[string]any:
		w, ok := want.(map[string]any)
		if !ok || len(v) != len(w) {
			return false
		}
		for key, child := range v {
			if !matches(child, w[key]) {
				return false
			}
		}
		return true
	case []any:
		w, ok := want.([]any)
		if !ok || len(v) != len(w) {
			return false
		}
		for i, child := range v {
			if !matches(child, w[i]) {
				return false
			}
		}
		return true
	}
	w, ok := want.(map[string]any)
	if !ok {
		return false
	}
	value, _ := w["value"].(string)
	switch v := got.(type) {
	case string:
		return w["type"] == "string" && v == value
	case int64:
		return w["type"] == "integer" && strconv.FormatInt(v, 10) == value
	case bool:
		return w["type"] == "bool" && strconv.FormatBool(v) == value
	case float64:
		n, err := strconv.ParseFloat(value, 64)
		equal := math.Float64bits(v) == math.Float64bits(n) || (math.IsNaN(v) && math.IsNaN(n))
		return w["type"] == "float" && err == nil && equal
	case dateValue:
		if v.kind == "datetime" && w["type"] == v.kind {
			a, errA := time.Parse(time.RFC3339Nano, v.text)
			b, errB := time.Parse(time.RFC3339Nano, value)
			return errA == nil && errB == nil && a.Equal(b)
		}
		return w["type"] == v.kind && v.text == value
	}
	return false
}
