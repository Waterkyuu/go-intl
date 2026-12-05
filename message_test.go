package intl

import (
	"bytes"
	"math"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/language"
)

// TestMessageRendering exercises ICU features across locales and numeric representations.
func TestMessageRendering(t *testing.T) {
	for _, tc := range []struct {
		// source is the ICU template supplied by the translator.
		source string
		// tag controls plural rules and locale-aware output.
		tag language.Tag
		// values bind the template's arguments.
		values Values
		// want is the expected visible text.
		want string
	}{
		{"", language.English, nil, ""},
		{"Don't say ''hello'' to '{me}'", language.English, nil, "Don't say 'hello' to {me}"},
		{"Hi {name}!", language.English, Values{"name": "Sam"}, "Hi Sam!"},
		{"Hi {name}!", language.English, Values{"name": ""}, "Hi !"},
		{"Item {id}.", language.English, Values{"id": 42}, "Item 42."},
		{"{id}", language.English, Values{"id": ""}, ""},
		{"{id}", language.English, Values{"id": 42}, "42"},
		{"{id} online", language.English, Values{"id": "Ada"}, "Ada online"},
		{"Time: {id}", language.English, Values{"id": time.Minute}, "Time: 1m0s"},
		{"'{ID}' {id}''s item", language.English, Values{"id": 42}, "{ID} 42's item"},
		{"{x}{y}", language.English, Values{"x": "A", "y": "B"}, "AB"},
		{strings.Repeat("{x}.", 100), language.English, Values{"x": "abc"}, strings.Repeat("abc.", 100)},
		{"'{from}' {x}{y} → {x}''s.", language.English, Values{"x": "甲", "y": ""}, "{from} 甲 → 甲's."},
		{"{x} / {n, number}", language.English, Values{"x": "total", "n": 12345}, "total / 12,345"},
		{"{enabled, select, true {on} false {off} other {?}}",
			language.English, Values{"enabled": false}, "off"},
		{"{n, plural, other {# files} one {# file} =1 {exactly #}}",
			language.English, Values{"n": 1}, "exactly 1"},
		{"{n, plural, offset:1 =0 {nobody} one {you and one guest} other {you and # guests}}",
			language.English, Values{"n": 3}, "you and 2 guests"},
		{"{n, plural, offset:08 one {one} other {#}}",
			language.English, Values{"n": 9}, "one"},
		{"{n, plural, offset:1 other {#}}",
			language.English, Values{"n": int64(math.MinInt64)}, "-9,223,372,036,854,775,809"},
		{"{n, plural, offset:1 one {one} other {#}}",
			language.German, Values{"n": 2.5}, "1,5"},
		{"{n, plural, one {one} few {few} many {many} other {other}}",
			language.Russian, Values{"n": int64(100000021)}, "one"},
		{"{n, plural, one {one} few {few} many {many} other {other}}",
			language.Russian, Values{"n": 1.5}, "other"},
		{"{n, plural, one {one} few {few} many {many} other {other}}",
			language.Russian, Values{"n": -24}, "few"},
		{"{n, plural, one {one} two {two} few {few} other {other}}",
			language.Arabic, Values{"n": 2}, "two"},
		{"{n, plural, one {one} other {other}}", language.Chinese, Values{"n": 1}, "other"},
		{"{n, plural, =18446744073709551615 {exact} other {other}}",
			language.English, Values{"n": uint64(math.MaxUint64)}, "exact"},
		{"{n, plural, =18446744073709551614 {wrong} other {other}}",
			language.English, Values{"n": uint64(math.MaxUint64)}, "other"},
		{"{n, selectordinal, one {#st} two {#nd} few {#rd} other {#th}}",
			language.English, Values{"n": 22}, "22nd"},
		{"{n, plural, other {# {m, plural, other {#}} #}}",
			language.English, Values{"n": 2, "m": 3}, "2 3 2"},
		{"{n, plural, other {'#' <b>#</b> {s, select, other {#}}}}",
			language.English, Values{"n": 4, "s": "x", "b": func(s string) string { return "[" + s + "]" }}, "# [4] #"},
		{"{x, select, a {{absent}} other {ok}}", language.English, Values{"x": "b"}, "ok"},
		{"{n, number} / {n, number, integer}", language.German, Values{"n": 1234.5}, "1.234,5 / 1.234"},
		{"{n, number, percent}", language.English, Values{"n": 0.15}, "15%"},
		{"2 < 3 and <br/>", language.English, nil, "2 < 3 and <br/>"},
	} {
		t.Run(tc.source+"/"+tc.tag.String(), func(t *testing.T) {
			m, err := compileMessage(tc.source)
			if err != nil {
				t.Fatal(err)
			}
			if m.raw != tc.source {
				t.Fatalf("raw = %q, want %q", m.raw, tc.source)
			}
			d := newDictionary(tc.tag)
			got, err := m.render(&d, tc.values)
			if err != nil || got != tc.want {
				t.Fatalf("render = %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}

// stringFunc lets a test observe when a value is converted to text.
type stringFunc func() string

// String evaluates the function at the current occurrence of the argument.
func (f stringFunc) String() string { return f() }

// TestRepeatedInterpolation evaluates a Stringer separately at each position, in source order.
func TestRepeatedInterpolation(t *testing.T) {
	c, err := New("en", Define("en", map[string]string{"message": "{name} says hi to {name}"}))
	if err != nil {
		t.Fatal(err)
	}
	names := []string{"Bob", "Ada"}
	values := Values{"name": stringFunc(func() string {
		name := names[0]
		names = names[1:]
		return name
	})}
	if got := c.Translations("en")("message", values); got != "Bob says hi to Ada" {
		t.Errorf("got %q, want Bob says hi to Ada", got)
	}
}

// TestComplexInterpolation preserves lazy branches, evaluation order and errors through every loading path.
func TestComplexInterpolation(t *testing.T) {
	long := strings.Repeat("x", 4096)
	for _, tc := range []struct {
		// name identifies a rendering contract exercised by the interpolation plan.
		name string
		// pattern contains a complex message with ordinary substitutions inside a child body.
		pattern string
		// want is the expected successful output or empty output on failure.
		want string
		// trace records the required order of Stringer and tag evaluations.
		trace string
		// wantErr identifies the expected error, if any.
		wantErr string
		// mutate makes the tag replace a later argument to detect eager value resolution.
		mutate bool
		// invalidTag makes the callback invalid so its children must not execute.
		invalidTag bool
	}{
		{name: "select", pattern: "{s, select, yes {{next}/{next}} other {{missing}}}",
			want: "1/2", trace: "value,value"},
		{name: "surrounded", pattern: "before {s, select, yes {'{x}' {next}''s} other {{missing}}} after",
			want: "before {x} 1's after", trace: "value"},
		{name: "plural", pattern: "{n, plural, one {{missing}} other {{next}/{next}}}",
			want: "1/2", trace: "value,value"},
		{name: "ordinal", pattern: "{n, selectordinal, two {second {next}} other {{missing}}}",
			want: "second 1", trace: "value"},
		{name: "offset", pattern: "{n, plural, offset:1 one {{next}} other {{missing}}}",
			want: "1", trace: "value"},
		{name: "nested", pattern: "{s, select, yes {{t, select, yes {{next}/{next}} other {{missing}}}} other {{missing}}}",
			want: "1/2", trace: "value,value"},
		{name: "rich-text", pattern: "before <b>Hello {next}/{next}!</b> after",
			want: "before [Hello 1/2!] after", trace: "value,value,tag"},
		{name: "mutation", pattern: "<b>{next}</b>{next}", want: "[1]changed", trace: "value,tag", mutate: true},
		{name: "mixed-number", pattern: "before {s, select, yes {{next}/{next}} other {{missing}}} {n, number}",
			want: "before 1/2 2", trace: "value,value"},
		{name: "pound", pattern: "{n, plural, other {{next}/#/{next}}}",
			want: "1/2/2", trace: "value,value"},
		{
			name:    "pound-scopes",
			pattern: "{n, plural, other {{s, select, yes {{next}} other {?}} # {m, plural, other {{next}/#}} #}}",
			want:    "1 2 2/3 2",
			trace:   "value,value",
		},
		{name: "empty", pattern: "{s, select, yes {{empty}} other {{missing}}}"},
		{name: "long", pattern: "{s, select, yes {start{long}/{long}end} other {{missing}}}",
			want: "start" + long + "/" + long + "end"},
		{name: "unselected", pattern: "{s, select, yes {OK} other {{missing}}}", want: "OK"},
		{name: "missing", pattern: "{s, select, yes {{missing}} other {OK}}", wantErr: `missing value for "missing"`},
		{name: "partial-error", pattern: "before {s, select, yes {{next}/{missing}} other {OK}} after",
			trace: "value", wantErr: `missing value for "missing"`},
		{name: "invalid-tag", pattern: "before <b>{next}</b>", wantErr: `requires func(string) string`, invalidTag: true},
	} {
		catalog, err := New("en", Define("en", map[string]string{"message": tc.pattern}))
		if err != nil {
			t.Fatal(err)
		}
		for _, loader := range []struct {
			// name identifies a catalog construction path.
			name string
			// load returns the source or reconstructs it without parsing Raw.
			load func(*Catalog) (*Catalog, error)
		}{
			{name: "runtime", load: func(c *Catalog) (*Catalog, error) { return c, nil }},
			{name: "Go", load: func(c *Catalog) (*Catalog, error) { return NewCompiled(c.compiledData()) }},
			{name: "binary", load: func(c *Catalog) (*Catalog, error) {
				var out bytes.Buffer
				if err := c.WriteCompiled(&out); err != nil {
					return nil, err
				}
				return LoadCompiled(out.Bytes())
			}},
		} {
			t.Run(tc.name+"/"+loader.name, func(t *testing.T) {
				loaded, err := loader.load(catalog)
				if err != nil {
					t.Fatal(err)
				}
				values := Values{"s": "yes", "t": "yes", "n": 2, "m": 3, "empty": "", "long": long}
				trace := []string{}
				var count int
				// Each occurrence records its evaluation instead of reusing an earlier conversion.
				values["next"] = stringFunc(func() string {
					trace = append(trace, "value")
					count++
					return strconv.Itoa(count)
				})
				// The callback runs after its child and may change an argument used later in the message.
				values["b"] = func(text string) string {
					trace = append(trace, "tag")
					if tc.mutate {
						values["next"] = "changed"
					}
					return "[" + text + "]"
				}
				if tc.invalidTag {
					values["b"] = true
				}
				got, err := loaded.Locale("en").Format("message", values)
				if tc.wantErr == "" {
					if err != nil {
						t.Fatal(err)
					}
				} else if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v; want %q", err, tc.wantErr)
				}
				if got != tc.want || strings.Join(trace, ",") != tc.trace {
					t.Fatalf(
						"output/trace = %q/%q; want %q/%q",
						got,
						strings.Join(trace, ","),
						tc.want,
						tc.trace,
					)
				}
			})
		}
	}
}

// TestDateTimeArguments checks that the message format and width reach the calendar formatter.
func TestDateTimeArguments(t *testing.T) {
	d := newDictionary(language.French)
	when := time.Date(2026, time.May, 4, 18, 15, 0, 0, time.UTC)
	for _, kind := range []string{"date", "time"} {
		for _, style := range []string{"", "short", "medium", "long", "full"} {
			pattern := "{v, " + kind
			if style != "" {
				pattern += ", " + style
			}
			m, err := compileMessage(pattern + "}")
			if err != nil {
				t.Fatal(err)
			}
			want := formatDateTime(d.dates, when, kind, style)
			got, err := m.render(&d, Values{"v": when})
			if err != nil || got != want {
				t.Errorf("%s/%s = %q, %v; want %q", kind, style, got, err, want)
			}
		}
	}
}

// TestMessageValidation ensures malformed or excessively deep input fails at load time.
func TestMessageValidation(t *testing.T) {
	for _, s := range []string{
		"{", "}", "{}", "{x", "{x garbage}", "{x, unknown}", "{x, number, unrecognized}",
		"{x, plural, one {x}}", "{x, select, other {1} other {2}}", "{x, plural, few {x}",
		"{x, plural, =1.0 {x} =01 {y} other {z}}", "{x, plural, =. {x} other {z}}",
		"{x, plural, plenty {x} other {y}}", "{x, plural, offset:-1 other {x}}",
		"<a>", "<a></b>", "<a x='y'>value</a>", "{x, date, enormous}",
		strings.Repeat("<b>", 65) + strings.Repeat("</b>", 65),
	} {
		if _, err := compileMessage(s); err == nil {
			t.Errorf("accepted malformed input %q", s)
		}
	}
}

// TestMessageArgumentErrors checks that rendering failures discard the partial string.
func TestMessageArgumentErrors(t *testing.T) {
	d := newDictionary(language.English)
	for source, value := range map[string]any{
		"{missing}{x}": 1, "{x} then {missing}": 1,
		"{missing}": nil, "{x} online": nil, "Hello, {x}": nil,
		"Hi {missing}!": nil, "Hi {x}!": nil, "Total: {x, number}.": "12",
		"prefix {missing}": nil, "prefix {x, plural, other {#}}": "2", "{x, number}": math.Inf(1),
		"{x, date}": 1, "<x>a</x>": (func(string) string)(nil),
	} {
		m, err := compileMessage(source)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := m.render(&d, Values{"x": value}); err == nil || got != "" {
			t.Errorf("%q returned %q, %v", source, got, err)
		}
	}
}

// FuzzCompileMessage checks that arbitrary message data is safe to compile and render.
func FuzzCompileMessage(f *testing.F) {
	d := newDictionary(language.English)
	for _, seed := range []string{"{n, plural, one {a} other {#}}", "{", "'{'", "<b>{n}</b>", "{\xff}"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source string) {
		if m, err := compileMessage(source); err == nil {
			_, _ = m.render(&d, Values{"n": 2})
		}
	})
}
