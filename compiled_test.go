package intl

import (
	"bytes"
	"errors"
	"fmt"
	"go/format"
	"io"
	"math"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

// aotCatalog supplies every message representation plus regional and default fallbacks.
func aotCatalog(t testing.TB) *Catalog {
	t.Helper()
	patterns := map[string]string{
		"Menu.empty": "", "Menu.title": "Inbox", "Menu.file.open": "Open",
		"Menu.escape":  "Don't say ''hello'' to '{me}'",
		"Menu.hello":   "Hi '{friend}' {name} / {name}!",
		"Menu.plural":  "{n, plural, offset:1 =0 {none} one {one guest} other {# guests}}",
		"Menu.exact":   "{n, plural, =18446744073709551615 {exact} other {#}}",
		"Menu.ordinal": "{n, selectordinal, one {#st} two {#nd} few {#rd} other {#th}}",
		"Menu.select":  "{s, select, yes {{absent}} other {ok}}",
		"Menu.nested":  "{n, plural, other {# <b>{m, plural, other {#}}</b> # {s, select, other {#}}}}",
		"Menu.number":  "{n, number} / {n, number, integer} / {n, number, percent}",
		"Menu.rich":    "<b>Hello <i>{name}</i></b>",
	}
	for _, kind := range []string{"date", "time"} {
		for _, style := range dateStyles {
			patterns["Menu."+kind+style] = "{when, " + kind + ", " + style + "}"
		}
	}
	c, err := New("en-GB",
		[]Source{
			Define("fr-CA", map[string]string{"Menu.title": "Courrier"}),
			Define("fr", map[string]string{"Menu.title": "Messages", "Menu.empty": ""}),
			Define("en", map[string]string{"Menu.parent": "Help"}),
			Define("en-GB", patterns),
			Define("ar", map[string]string{"Menu.number": patterns["Menu.number"]}),
		}, WithDateTime())
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// TestCompiledParity compares output, errors, raw patterns and negotiation through both entry points.
func TestCompiledParity(t *testing.T) {
	want := aotCatalog(t)
	got, err := NewCompiled(want.compiledData(), WithDateTime())
	if err != nil {
		t.Fatal(err)
	}
	checkCompiledParity(t, want, got)
}

// checkCompiledParity exercises lookup and rendering contracts through any compiled loading path.
func checkCompiledParity(t *testing.T, want, got *Catalog) {
	t.Helper()
	for _, preference := range []string{"", "@", "ja", "en", "en-GB", "fr", "fr-CA", "fr-BE", "ar"} {
		for _, header := range []string{preference, preference + ";q=1,en;q=0.5"} {
			if got.Match(header).Tag() != want.Match(header).Tag() {
				t.Errorf("different negotiation for %q", header)
			}
		}
		actual, expected := got.Locale(preference).Scope("Menu"), want.Locale(preference).Scope("Menu")
		if actual.Tag() != expected.Tag() {
			t.Fatalf("different locale for %q", preference)
		}
		keys := []string{"missing", "parent", "empty", "title", "file.open", "escape", "hello", "plural",
			"exact", "ordinal", "select", "nested", "number", "rich"}
		for _, kind := range []string{"date", "time"} {
			for _, style := range dateStyles {
				keys = append(keys, kind+style)
			}
		}
		for _, key := range keys {
			for _, n := range []any{0, 1, 2, 22, -24, 1234.5, uint64(math.MaxUint64), int64(math.MinInt64), "bad"} {
				values := Values{
					"n": n, "m": 3, "name": "Ada", "s": "no",
					"when": time.Date(2026, time.May, 4, 18, 15, 0, 0, time.UTC),
					"b":    func(s string) string { return "[" + s + "]" },
					"i":    func(s string) string { return "(" + s + ")" },
				}
				compareCompiledFormat(t, actual, expected, key, values)
			}
			compareCompiledFormat(t, actual, expected, key, nil)
			gotRaw, gotHas := actual.Raw(key)
			wantRaw, wantHas := expected.Raw(key)
			if gotRaw != wantRaw || gotHas != wantHas || actual.Has(key) != expected.Has(key) {
				t.Errorf("different Raw/Has for %s/%s", preference, key)
			}
		}
	}
}

// compareCompiledFormat checks successful output and complete diagnostics, including missing error identity.
func compareCompiledFormat(t *testing.T, actual, expected Locale, key string, values Values) {
	t.Helper()
	got, gotErr := actual.Format(key, values)
	want, wantErr := expected.Format(key, values)
	if got != want || fmt.Sprint(gotErr) != fmt.Sprint(wantErr) {
		t.Fatalf("%s/%s: got %q, %v; want %q, %v", actual.Tag(), key, got, gotErr, want, wantErr)
	}
	if errors.Is(gotErr, ErrMissingMessage) != errors.Is(wantErr, ErrMissingMessage) {
		t.Fatal("missing error identity changed")
	}
}

// TestCompiledOwnership verifies input isolation and that Raw is never reparsed at startup.
func TestCompiledOwnership(t *testing.T) {
	data := CompiledCatalog{Version: compiledFormatVersion, DefaultLocale: "en", Locales: []CompiledLocale{
		{Locale: "en", Messages: []CompiledMessage{
			{Key: "plain", Raw: "{broken", Arguments: []CompiledArgument{{Key: "x"}, {Prefix: "/", Key: "x"}}},
			{Key: "code", Raw: "{also broken", Code: []CompiledInstruction{{Kind: uint8(opText), Text: "OK"}}},
		}},
	}}
	c, err := NewCompiled(data)
	if err != nil {
		t.Fatal(err)
	}
	data.Locales[0].Messages[0].Arguments[0].Key = "bad"
	data.Locales[0].Messages[1].Code[0].Text = "changed"
	data.Locales[0].Messages[0].Key = "changed"
	var calls int
	values := Values{"x": stringFunc(func() string {
		calls++
		return fmt.Sprint(calls)
	})}
	if text := c.Translations("en")("plain", values); text != "1/2" {
		t.Fatalf("input ownership or evaluation order changed: %q", text)
	}
	if text := c.Translations("en")("code"); text != "OK" {
		t.Fatalf("input mutation changed catalog: %q", text)
	}
}

// TestCompiledValidation rejects incompatible and malformed generated data before publication.
func TestCompiledValidation(t *testing.T) {
	for name, data := range map[string]CompiledCatalog{
		"version": {Version: compiledFormatVersion + 1},
		"default": {Version: compiledFormatVersion, DefaultLocale: "@"},
		"missing": {Version: compiledFormatVersion, DefaultLocale: "en"},
		"locale":  {Version: compiledFormatVersion, DefaultLocale: "en", Locales: []CompiledLocale{{Locale: "@"}}},
		"duplicate locale": {Version: compiledFormatVersion, DefaultLocale: "en", Locales: []CompiledLocale{
			{Locale: "en"}, {Locale: "EN"},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			if c, err := NewCompiled(data); c != nil || err == nil {
				t.Fatalf("invalid catalog returned %v, %v", c, err)
			}
		})
	}
	for name, msg := range map[string]CompiledMessage{
		"key": {Key: "a..b"},
		"conflict": {Key: "x", Arguments: []CompiledArgument{{Key: "n"}}, Code: []CompiledInstruction{
			{Kind: uint8(opText)},
		}},
		"suffix":   {Key: "x", Suffix: "bad"},
		"argument": {Key: "x", Arguments: []CompiledArgument{{}}},
	} {
		t.Run(name, func(t *testing.T) {
			data := CompiledCatalog{Version: compiledFormatVersion, DefaultLocale: "en",
				Locales: []CompiledLocale{{Locale: "en", Messages: []CompiledMessage{msg}}}}
			if c, err := NewCompiled(data); c != nil || err == nil {
				t.Fatalf("invalid message returned %v, %v", c, err)
			}
		})
	}
	data := aotCatalog(t).compiledData()
	data.Locales[0].Messages = append(data.Locales[0].Messages, data.Locales[0].Messages[0])
	if _, err := NewCompiled(data, WithDateTime()); err == nil {
		t.Fatal("duplicate keys accepted")
	}
}

// TestCompiledInstructions rejects every unsafe boundary and selector shape used by the renderer.
func TestCompiledInstructions(t *testing.T) {
	for name, code := range map[string][]instruction{
		"unknown":        {{kind: 255, text: "x"}},
		"empty argument": {{kind: opValue}},
		"literal jump":   {{kind: opText, end: 1}},
		"date style":     {{kind: opDate, text: "x", end: 4}},
		"negative style": {{kind: opTime, text: "x", end: -1}},
		"pound":          {{kind: opPound}},
		"orphan case":    {{kind: opCase, text: "other", end: 1}},
		"orphan offset":  {{kind: opOffset, text: "1"}},
		"backward":       {{kind: opTag, text: "b", end: -1}},
		"past end":       {{kind: opTag, text: "b", end: 2}},
		"no other":       {{kind: opSelect, text: "s", end: 1}},
		"empty selector": {{kind: opPlural, text: "n", end: 2}, {kind: opCase, end: 2}},
		"loop":           {{kind: opSelect, text: "s", end: 2}, {kind: opCase, text: "other", end: 1}},
		"case past end":  {{kind: opSelect, text: "s", end: 2}, {kind: opCase, text: "other", end: 3}},
		"nested past body": {
			{kind: opTag, text: "b", end: 2}, {kind: opTag, text: "b", end: 3}, {kind: opText},
		},
		"wrong selector": {{kind: opPlural, text: "n", end: 2}, {kind: opCase, text: "plenty", end: 2}},
		"uncanonical":    {{kind: opPlural, text: "n", end: 2}, {kind: opCase, text: "=01", end: 2}},
		"duplicate": {
			{kind: opSelect, text: "s", end: 3}, {kind: opCase, text: "other", end: 2},
			{kind: opCase, text: "other", end: 3},
		},
		"offset":        {{kind: opPlural, text: "n", end: 2}, {kind: opOffset, text: "-1"}},
		"select offset": {{kind: opSelect, text: "s", end: 2}, {kind: opOffset, text: "1"}},
	} {
		t.Run(name, func(t *testing.T) {
			if err := validateCompiledSegment(code, 0, len(code), 0, false); err == nil {
				t.Fatalf("accepted %v", code)
			}
		})
	}
	code := make([]instruction, maxMessageDepth+1)
	for i := range code {
		code[i] = instruction{kind: opTag, text: "b", end: len(code)}
	}
	if err := validateCompiledSegment(code, 0, len(code), 0, false); err == nil {
		t.Fatal("excessive nesting accepted")
	}
}

// TestGenerateGo checks deterministic, formatted output and rejects unusable declaration names.
func TestGenerateGo(t *testing.T) {
	c := aotCatalog(t)
	var expected bytes.Buffer
	if err := c.GenerateGo(&expected, "locales", "NewCatalog"); err != nil {
		t.Fatal(err)
	}
	for range 10 {
		var got bytes.Buffer
		if err := c.GenerateGo(
			&got,
			"locales",
			"NewCatalog",
		); err != nil ||
			!bytes.Equal(got.Bytes(), expected.Bytes()) {
			t.Fatalf("nondeterministic output: %v", err)
		}
	}
	formatted, err := format.Source(expected.Bytes())
	if err != nil || !bytes.Equal(formatted, expected.Bytes()) {
		t.Fatal("generated Go is not formatted")
	}
	if strings.Contains(expected.String(), "intl.New(") || !strings.Contains(expected.String(), "intl.NewCompiled(") {
		t.Fatal("generated Go does not use AOT construction")
	}
	for _, names := range [][2]string{{"_", "New"}, {"for", "New"}, {"p", "_"}, {"p", "init"},
		{"p", "intl"}, {"p", "main"}, {"p", "func"}, {"p", "a.b"}} {
		var got bytes.Buffer
		if err := c.GenerateGo(&got, names[0], names[1]); err == nil || got.Len() != 0 {
			t.Fatalf("accepted names %q", names)
		}
	}
	if err := c.GenerateGo(aotFailWriter{}, "p", "New"); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer error lost its cause: %v", err)
	}
}

// aotFailWriter simulates an output stream failing after compilation has succeeded.
type aotFailWriter struct{}

// Write always fails without accepting bytes.
func (aotFailWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

// FuzzCompiledRoundTrip ensures arbitrary valid templates retain the exact compiled representation.
func FuzzCompiledRoundTrip(f *testing.F) {
	for _, seed := range []string{"", "Hi {n}", "'{x}'", "<b>{n}</b>",
		"{n, plural, offset:1 one {#} other {{s, select, other {x}}}}"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source string) {
		c, err := New("en", []Source{Define("en", map[string]string{"x": source})}, WithDateTime())
		if err != nil {
			return
		}
		data := c.compiledData()
		restored, err := NewCompiled(data, WithDateTime())
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(data, restored.compiledData()) {
			t.Fatal("compiled representation changed")
		}
	})
}

// BenchmarkAOTStartup compares startup and retained catalog heap for identical message sets.
func BenchmarkAOTStartup(b *testing.B) {
	for name, pattern := range map[string]string{
		"literal":       "Ready",
		"interpolation": "Hi {name}!",
		"complex":       "Hi {name}: {n, plural, one {# item} other {# items}}",
	} {
		b.Run(name, func(b *testing.B) {
			messages := make(map[string]string, 1024)
			for i := range 1024 {
				messages[fmt.Sprintf("screen.item%04d", i)] = pattern
			}
			source := Define("en", messages)
			c, err := New("en", []Source{source})
			if err != nil {
				b.Fatal(err)
			}
			data := c.compiledData()
			for name, build := range map[string]func() (*Catalog, error){
				"New":         func() (*Catalog, error) { return New("en", []Source{source}) },
				"NewCompiled": func() (*Catalog, error) { return NewCompiled(data) },
			} {
				b.Run(name, func(b *testing.B) {
					heap := retainedCatalogHeap(b, build)
					b.ReportAllocs()
					for b.Loop() {
						if _, err := build(); err != nil {
							b.Fatal(err)
						}
					}
					b.ReportMetric(heap, "retained-B/catalog")
				})
			}
		})
	}
}

// retainedCatalogHeap estimates incremental live heap, excluding the already-owned source or generated data.
func retainedCatalogHeap(b *testing.B, build func() (*Catalog, error)) float64 {
	b.Helper()
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	catalogs := make([]*Catalog, 32)
	for i := range catalogs {
		c, err := build()
		if err != nil {
			b.Fatal(err)
		}
		catalogs[i] = c
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(catalogs)
	return float64(int64(after.HeapAlloc)-int64(before.HeapAlloc)) / float64(len(catalogs))
}

// BenchmarkAOTTranslate compares warmed calls with the same renderer, locale and reusable values.
func BenchmarkAOTTranslate(b *testing.B) {
	c := aotCatalog(b)
	compiled, err := NewCompiled(c.compiledData(), WithDateTime())
	if err != nil {
		b.Fatal(err)
	}
	for name, catalog := range map[string]*Catalog{"New": c, "NewCompiled": compiled} {
		b.Run(name, func(b *testing.B) {
			view := catalog.Locale("fr-CA").Scope("Menu")
			for _, key := range []string{"title", "hello", "plural", "missing"} {
				b.Run(key, func(b *testing.B) {
					values := Values{"name": "Ada", "n": 4}
					b.ReportAllocs()
					for b.Loop() {
						view.Text(key, values)
					}
				})
			}
		})
	}
}
