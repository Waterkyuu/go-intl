package intl

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	// largeAOTMessageCount exercises a single locale file with one hundred thousand keys.
	largeAOTMessageCount = 100_000
	// largeAOTBody makes the source substantially larger than a catalog of short labels.
	largeAOTBody = "Review your account settings and notification preferences before continuing. " +
		"Changes apply to all active sessions and can be updated from your profile. "
)

// largeAOTProbe identifies the first message rendered in a newly constructed catalog.
type largeAOTProbe struct {
	// name identifies the message representation in benchmark output.
	name string
	// key is relative to the screen namespace.
	key string
	// values supplies reusable arguments without including caller map construction in timing.
	values Values
	// want verifies that both construction paths produce the same first translation.
	want string
}

// largeAOTLoader constructs a fresh catalog through one measured startup path.
type largeAOTLoader struct {
	// name identifies the construction path.
	name string
	// load returns a fresh catalog without rendering a message.
	load func() (*Catalog, error)
}

// largeAOTProbes selects one untouched message of each rendering representation.
func largeAOTProbes() []largeAOTProbe {
	return []largeAOTProbe{
		{name: "literal", key: "message000019", want: "Message 000019. " + largeAOTBody + "Ready."},
		{name: "interpolation", key: "message000001", values: Values{"name": "Ada"},
			want: "Message 000001. " + largeAOTBody + "Hello, Ada!"},
		{name: "plural", key: "message000000", values: Values{"n": 7},
			want: "Message 000000. " + largeAOTBody + "7 items"},
	}
}

// largeAOTFixture writes an actual JSON file and prepares its equivalent generator-owned data.
// Fixture creation and ICU compilation are outside the measured startup operations.
func largeAOTFixture(t testing.TB, size int) (fs.FS, CompiledCatalog, int) {
	t.Helper()
	messages := make(map[string]string, size)
	for i := range size {
		pattern := fmt.Sprintf("Message %06d. ", i) + largeAOTBody
		switch i % 20 {
		case 0:
			pattern += "{n, plural, one {# item} other {# items}}"
		case 1, 2, 3:
			pattern += "Hello, {name}!"
		default:
			pattern += "Ready."
		}
		messages[fmt.Sprintf("screen.message%06d", i)] = pattern
	}
	data, err := json.Marshal(messages)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "en.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	files := os.DirFS(dir)
	sources, err := LoadFS(files, "en.json")
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := New("en", sources...)
	if err != nil {
		t.Fatal(err)
	}
	var compiled bytes.Buffer
	if err := catalog.WriteCompiled(&compiled); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "locales.intl"), compiled.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return files, catalog.compiledData(), len(data)
}

// largeAOTLoaders separates dynamic file decoding from loading the representation emitted by GenerateGo.
func largeAOTLoaders(files fs.FS, data CompiledCatalog) []largeAOTLoader {
	return []largeAOTLoader{
		{name: "JSON", load: func() (*Catalog, error) {
			sources, err := LoadFS(files, "en.json")
			if err != nil {
				return nil, err
			}
			return New("en", sources...)
		}},
		{name: "AOT", load: func() (*Catalog, error) { return NewCompiled(data) }},
		{name: "AOTFile", load: func() (*Catalog, error) {
			compiled, err := fs.ReadFile(files, "locales.intl")
			if err != nil {
				return nil, err
			}
			return LoadCompiled(compiled)
		}},
	}
}

// BenchmarkLargeCatalogFirstTranslation measures loading through the first successful translation.
// first-key-ns/op separately measures exactly one Format call per fresh catalog, including clock overhead.
// File creation, AOT compilation and argument map construction are excluded from both measurements.
func BenchmarkLargeCatalogFirstTranslation(b *testing.B) {
	files, data, sourceBytes := largeAOTFixture(b, largeAOTMessageCount)
	for _, probe := range largeAOTProbes() {
		b.Run(probe.name, func(b *testing.B) {
			for _, loader := range largeAOTLoaders(files, data) {
				b.Run(loader.name, func(b *testing.B) {
					var firstKey time.Duration
					b.ReportAllocs()
					for b.Loop() {
						catalog, err := loader.load()
						if err != nil {
							b.Fatal(err)
						}
						view := catalog.Locale("en").Scope("screen")
						start := time.Now()
						text, err := view.Format(probe.key, probe.values)
						firstKey += time.Since(start)
						if err != nil || text != probe.want {
							b.Fatalf(
								"first translation = %q, %v; want %q",
								text,
								err,
								probe.want,
							)
						}
					}
					b.ReportMetric(float64(firstKey)/float64(b.N), "first-key-ns/op")
					b.ReportMetric(float64(sourceBytes)/(1024*1024), "source-MiB")
				})
			}
		})
	}
}

// TestLargeAOTFixture checks each representation against known output without a large unit-test fixture.
func TestLargeAOTFixture(t *testing.T) {
	files, data, sourceBytes := largeAOTFixture(t, 20)
	invalidFixture := len(data.Locales) != 1 || len(data.Locales[0].Messages) != 20 || sourceBytes == 0
	if invalidFixture {
		t.Fatal("fixture does not contain the requested messages")
	}
	for _, loader := range largeAOTLoaders(files, data) {
		for _, probe := range largeAOTProbes() {
			t.Run(loader.name+"/"+probe.name, func(t *testing.T) {
				catalog, err := loader.load()
				if err != nil {
					t.Fatal(err)
				}
				view := catalog.Locale("en").Scope("screen")
				text, err := view.Format(probe.key, probe.values)
				if err != nil || text != probe.want {
					t.Fatalf(
						"first translation = %q, %v; want %q",
						text,
						err,
						probe.want,
					)
				}
				if raw, ok := view.Raw(probe.key); !ok || !strings.Contains(raw, largeAOTBody) {
					t.Fatal("raw source was not preserved")
				}
			})
		}
	}
}
