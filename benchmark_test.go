package intl

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

// benchmarkMessages builds a realistic namespace and an evenly distributed key trace.
func benchmarkMessages(size int) (map[string]string, []string) {
	messages := make(map[string]string, size+2)
	keys := make([]string, size)
	for i := range size {
		key := fmt.Sprintf("screen.label%05d", i)
		messages[key] = "Ready"
		keys[i] = key
	}
	queries := make([]string, size)
	for i := range queries {
		// Odd multiplication permutes every identifier in this power-of-two data set.
		queries[i] = strings.Clone(keys[(i*541+13)&(size-1)])
	}
	messages["screen.welcome"] = "Hello, {name}!"
	messages["screen.items"] = "{count, plural, one {# item} other {# items}}"
	return messages, queries
}

// BenchmarkCatalogBuild measures compilation from Go messages, excluding fixture generation.
func BenchmarkCatalogBuild(b *testing.B) {
	for _, size := range []int{16, 1024, 16384} {
		messages, _ := benchmarkMessages(size)
		source := Define("en", messages)
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := New("en", []Source{source}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkJSONStartup includes parsing a bundled locale file and compiling its catalog.
func BenchmarkJSONStartup(b *testing.B) {
	messages, _ := benchmarkMessages(1024)
	data, err := json.Marshal(messages)
	if err != nil {
		b.Fatal(err)
	}
	bundle := fstest.MapFS{"locales/en.json": {Data: data}}
	b.ReportAllocs()
	for b.Loop() {
		sources, err := LoadFS(bundle, "locales/*.json")
		if err != nil {
			b.Fatal(err)
		}
		if _, err := New("en", sources); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkTranslate measures successful public-API calls after catalog construction.
func BenchmarkTranslate(b *testing.B) {
	messages, queries := benchmarkMessages(1024)
	catalog, err := New("en", []Source{Define("en", messages)})
	if err != nil {
		b.Fatal(err)
	}
	t := catalog.Translations("en")
	locale := catalog.Locale("en")
	scoped := locale.Translations("screen")
	name := Values{"name": "Ada"}
	count := Values{"count": 7}
	b.Run("hot", func(b *testing.B) {
		key := queries[0]
		if got := t(key); got != "Ready" {
			b.Fatal(got)
		}
		for b.Loop() {
			t(key)
		}
	})
	b.Run("scoped", func(b *testing.B) {
		key := strings.TrimPrefix(queries[0], "screen.")
		if got := scoped(key); got != "Ready" {
			b.Fatal(got)
		}
		for b.Loop() {
			scoped(key)
		}
	})
	b.Run("spread", func(b *testing.B) {
		var i int
		for b.Loop() {
			t(queries[i&(len(queries)-1)])
			i++
		}
	})
	b.Run("interpolate", func(b *testing.B) {
		if got := t("screen.welcome", name); got != "Hello, Ada!" {
			b.Fatal(got)
		}
		for b.Loop() {
			t("screen.welcome", name)
		}
	})
	b.Run("inline-values", func(b *testing.B) {
		for b.Loop() {
			t("screen.welcome", Values{"name": "Ada"})
		}
	})
	b.Run("plural", func(b *testing.B) {
		if got := t("screen.items", count); got != "7 items" {
			b.Fatal(got)
		}
		for b.Loop() {
			t("screen.items", count)
		}
	})
	b.Run("bound-and-read", func(b *testing.B) {
		for b.Loop() {
			scoped("welcome", name)
		}
	})
	b.Run("bind-namespace-and-read", func(b *testing.B) {
		for b.Loop() {
			locale.Translations("screen")("welcome", name)
		}
	})
	b.Run("bind-and-read", func(b *testing.B) {
		for b.Loop() {
			catalog.Translations("en", "screen")("welcome", name)
		}
	})
	b.Run("parallel-hot", func(b *testing.B) {
		key := queries[0]
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				t(key)
			}
		})
	})
	b.Run("parallel-spread", func(b *testing.B) {
		b.RunParallel(func(pb *testing.PB) {
			var i int
			for pb.Next() {
				t(queries[i&(len(queries)-1)])
				i++
			}
		})
	})
}

// BenchmarkCatalogInterpolation1024 compares argument types that produce the same visible text.
func BenchmarkCatalogInterpolation1024(b *testing.B) {
	messages, _ := benchmarkMessages(1024)
	messages["screen.item"] = "Item {id}."
	catalog, err := New("en", []Source{Define("en", messages)})
	if err != nil {
		b.Fatal(err)
	}
	t := catalog.Translations("en")
	for _, id := range []any{"42", 42} {
		b.Run(fmt.Sprintf("%T", id), func(b *testing.B) {
			values := Values{"id": id}
			if got := t("screen.item", values); got != "Item 42." {
				b.Fatalf("got %q, want %q", got, "Item 42.")
			}
			for b.Loop() {
				t("screen.item", values)
			}
		})
	}
}

// BenchmarkLocalizedPlural exercises localized digits and grouping across the formatting path.
func BenchmarkLocalizedPlural(b *testing.B) {
	for locale, want := range map[string]string{"en": "12,345", "fr": "12\u202f345", "ar": "12,345", "ar-EG": "١٢٬٣٤٥"} {
		b.Run(locale, func(b *testing.B) {
			source := Define(locale, map[string]string{"items": "{count, plural, other {#}}"})
			catalog, err := New(locale, []Source{source})
			if err != nil {
				b.Fatal(err)
			}
			t := catalog.Translations(locale)
			values := Values{"count": 12345}
			if got := t("items", values); got != want {
				b.Fatalf("locale %s produced %q, want %q", locale, got, want)
			}
			for b.Loop() {
				t("items", values)
			}
		})
	}
}

// BenchmarkSingleInterpolation measures public translations with a bound translator and a prepared argument map.
func BenchmarkSingleInterpolation(b *testing.B) {
	for _, pattern := range []string{"{id}", "{id} online", "Hello, {id}", "Hello, {id}!", "Item {id}."} {
		catalog, err := New("en", []Source{Define("en", map[string]string{"message": pattern})})
		if err != nil {
			b.Fatal(err)
		}
		translate := catalog.Translations("en")
		for _, value := range []any{"Ada", 42} {
			name, want := "string", "Ada"
			if value == 42 {
				name, want = "int", "42"
			}
			args := Values{"id": value}
			b.Run(pattern+"/"+name, func(b *testing.B) {
				expected := strings.ReplaceAll(pattern, "{id}", want)
				if got := translate("message", args); got != expected {
					b.Fatalf("got %q, want %q", got, expected)
				}
				b.ReportAllocs()
				for b.Loop() {
					translate("message", args)
				}
			})
		}
	}
}

// BenchmarkPlainInterpolation exercises distinct, repeated, and longer sequences of arguments.
func BenchmarkPlainInterpolation(b *testing.B) {
	values := Values{"sender": "Bob", "recipient": "Ada", "name": "Bob", "id": 42, "long": strings.Repeat("x", 4096)}
	for _, tc := range []struct {
		// pattern is the message rendered by the public translator.
		pattern string
		// want is the expected result for the prepared argument map.
		want string
	}{
		{"{sender} invited {recipient}", "Bob invited Ada"},
		{"{name} says hi to {name}", "Bob says hi to Bob"},
		{"{id}/{id}", "42/42"},
		{strings.Repeat("{name} ", 12), strings.Repeat("Bob ", 12)},
		{"{long}/{long}", strings.Repeat("x", 4096) + "/" + strings.Repeat("x", 4096)},
	} {
		b.Run(tc.pattern, func(b *testing.B) {
			catalog, err := New("en", []Source{Define("en", map[string]string{"message": tc.pattern})})
			if err != nil {
				b.Fatal(err)
			}
			t := catalog.Translations("en")
			if got := t("message", values); got != tc.want {
				b.Fatalf("got %q, want %q", got, tc.want)
			}
			b.ReportAllocs()
			for b.Loop() {
				t("message", values)
			}
		})
	}
}

// messageSyntaxCase describes one successful translation with an independently specified result.
type messageSyntaxCase struct {
	// name identifies the syntax and input shape in benchmark output.
	name string
	// locale selects both the message language and its formatting rules.
	locale string
	// pattern is compiled before the measured translation loop.
	pattern string
	// values is prepared once so caller map construction is excluded from timing.
	values Values
	// want is the literal expected output, independent of the renderer under test.
	want string
}

// syntaxRole exercises enum arguments whose text is supplied by a Stringer.
type syntaxRole int

// String supplies the selector used by the benchmark's enum argument.
func (syntaxRole) String() string { return "admin" }

// syntaxBold supplies a deterministic rich-text callback whose allocation is part of rendering.
func syntaxBold(text string) string { return "[" + text + "]" }

// syntaxIdentity isolates tag rendering overhead from callback string allocation.
func syntaxIdentity(text string) string { return text }

// messageSyntaxCases covers syntax families, selected branches, nesting and numeric boundaries.
func messageSyntaxCases() []messageSyntaxCase {
	cases := []messageSyntaxCase{
		{name: "literal/plain", locale: "en", pattern: "Ready", want: "Ready"},
		{name: "literal/quoted", locale: "en", pattern: "Don't say ''hello'' to '{name}'",
			want: "Don't say 'hello' to {name}"},
		{name: "interpolation/string", locale: "en", pattern: "Hello, {name}!",
			values: Values{"name": "Ada"}, want: "Hello, Ada!"},
		{name: "interpolation/integer", locale: "en", pattern: "Item {id}.",
			values: Values{"id": 42}, want: "Item 42."},
		{name: "interpolation/repeated", locale: "en", pattern: "{name} says hi to {name}",
			values: Values{"name": "Ada"}, want: "Ada says hi to Ada"},
		{name: "select/first", locale: "en", pattern: "{role, select, admin {Manage} guest {Read} other {View}}",
			values: Values{"role": "admin"}, want: "Manage"},
		{name: "select/last", locale: "en", pattern: "{role, select, admin {Manage} guest {Read} other {View}}",
			values: Values{"role": "guest"}, want: "Read"},
		{name: "select/fallback", locale: "en", pattern: "{role, select, admin {Manage} guest {Read} other {View}}",
			values: Values{"role": "unknown"}, want: "View"},
		{name: "select/boolean", locale: "en", pattern: "{enabled, select, true {On} other {Off}}",
			values: Values{"enabled": true}, want: "On"},
		{name: "select/enum", locale: "en", pattern: "{role, select, admin {Manage} other {View}}",
			values: Values{"role": syntaxRole(0)}, want: "Manage"},
		{name: "select/interpolation", locale: "en", pattern: "{role, select, admin {Hello, {name}!} other {Guest}}",
			values: Values{"role": "admin", "name": "Ada"}, want: "Hello, Ada!"},
		{
			name:    "select/unselected-missing-value",
			locale:  "en",
			pattern: "{role, select, admin {{missing}} other {Guest}}",
			values:  Values{"role": "guest"},
			want:    "Guest",
		},
		{name: "plural/category-only", locale: "en", pattern: "{n, plural, one {item} other {items}}",
			values: Values{"n": 7}, want: "items"},
		{name: "plural/one", locale: "en", pattern: "{n, plural, one {# item} other {# items}}",
			values: Values{"n": 1}, want: "1 item"},
		{name: "plural/other", locale: "en", pattern: "{n, plural, one {# item} other {# items}}",
			values: Values{"n": 7}, want: "7 items"},
		{name: "plural/exact-first", locale: "en", pattern: "{n, plural, =0 {Empty} one {# item} other {# items}}",
			values: Values{"n": 0}, want: "Empty"},
		{name: "plural/exact-last", locale: "en", pattern: "{n, plural, one {one} other {other} =1 {Exact}}",
			values: Values{"n": 1}, want: "Exact"},
		{name: "plural/repeated-pound", locale: "en", pattern: "{n, plural, other {# / # / #}}",
			values: Values{"n": 12345}, want: "12,345 / 12,345 / 12,345"},
		{name: "plural/quoted-pound", locale: "en", pattern: "{n, plural, other {'#' #}}",
			values: Values{"n": 7}, want: "# 7"},
		{
			name:    "plural/ru/negative",
			locale:  "ru",
			pattern: "{n, plural, one {one} few {few} many {many} other {other}}",
			values:  Values{"n": -24},
			want:    "few",
		},
		{
			name:    "plural/ru/fraction",
			locale:  "ru",
			pattern: "{n, plural, one {one} few {few} many {many} other {other}}",
			values:  Values{"n": 1.5},
			want:    "other",
		},
		{
			name:    "plural/ru/large-integer",
			locale:  "ru",
			pattern: "{n, plural, one {one} few {few} many {many} other {other}}",
			values:  Values{"n": int64(100000021)},
			want:    "one",
		},
		{name: "plural/ar/two", locale: "ar", pattern: "{n, plural, one {one} two {two} few {few} other {other}}",
			values: Values{"n": 2}, want: "two"},
		{name: "plural/zh/other", locale: "zh", pattern: "{n, plural, one {one} other {other}}",
			values: Values{"n": 1}, want: "other"},
		{name: "plural/uint64-exact", locale: "en", pattern: "{n, plural, =18446744073709551615 {Exact} other {Other}}",
			values: Values{"n": uint64(math.MaxUint64)}, want: "Exact"},
		{name: "ordinal/one", locale: "en", pattern: "{n, selectordinal, one {#st} two {#nd} few {#rd} other {#th}}",
			values: Values{"n": 21}, want: "21st"},
		{name: "ordinal/two", locale: "en", pattern: "{n, selectordinal, one {#st} two {#nd} few {#rd} other {#th}}",
			values: Values{"n": 22}, want: "22nd"},
		{name: "ordinal/few", locale: "en", pattern: "{n, selectordinal, one {#st} two {#nd} few {#rd} other {#th}}",
			values: Values{"n": 23}, want: "23rd"},
		{name: "ordinal/other", locale: "en", pattern: "{n, selectordinal, one {#st} two {#nd} few {#rd} other {#th}}",
			values: Values{"n": 11}, want: "11th"},
		{name: "offset/integer", locale: "en", pattern: "{n, plural, offset:1 one {# guest} other {# guests}}",
			values: Values{"n": 7}, want: "6 guests"},
		{name: "offset/zero", locale: "en", pattern: "{n, plural, offset:0 one {# guest} other {# guests}}",
			values: Values{"n": 7}, want: "7 guests"},
		{name: "offset/exact", locale: "en", pattern: "{n, plural, offset:1 =7 {Exact} other {# guests}}",
			values: Values{"n": 7}, want: "Exact"},
		{name: "offset/fraction", locale: "en", pattern: "{n, plural, offset:1 other {# guests}}",
			values: Values{"n": 2.5}, want: "1.5 guests"},
		{name: "offset/int64-underflow", locale: "en", pattern: "{n, plural, offset:1 other {#}}",
			values: Values{"n": int64(math.MinInt64)}, want: "-9,223,372,036,854,775,809"},
		{name: "offset/uint64", locale: "en", pattern: "{n, plural, offset:1 other {#}}",
			values: Values{"n": uint64(math.MaxUint64)}, want: "18,446,744,073,709,551,614"},
		{name: "number/integer-rounding", locale: "en", pattern: "{n, number, integer}",
			values: Values{"n": 1234.5}, want: "1,234"},
		{name: "number/uint64", locale: "en", pattern: "{n, number}",
			values: Values{"n": uint64(math.MaxUint64)}, want: "18,446,744,073,709,551,615"},
		{name: "rich-text/literal", locale: "en", pattern: "Read <b>Inbox</b>",
			values: Values{"b": syntaxBold}, want: "Read [Inbox]"},
		{name: "rich-text/interpolation", locale: "en", pattern: "Read <b>{title}</b>",
			values: Values{"b": syntaxBold, "title": "Inbox"}, want: "Read [Inbox]"},
		{name: "rich-text/identity", locale: "en", pattern: "Read <b>{title}</b>",
			values: Values{"b": syntaxIdentity, "title": "Inbox"}, want: "Read Inbox"},
		{name: "rich-text/nested", locale: "en", pattern: "Read <b><i>{title}</i></b>",
			values: Values{"b": syntaxBold, "i": syntaxBold, "title": "Inbox"}, want: "Read [[Inbox]]"},
		{name: "nested/select-plural", locale: "en",
			pattern: "{role, select, admin {{n, plural, one {# item} other {# items}}} other {Guest}}",
			values:  Values{"role": "admin", "n": 7}, want: "7 items"},
		{name: "nested/plural-interpolation", locale: "en",
			pattern: "{n, plural, one {{name} has # item} other {{name} has # items}}",
			values:  Values{"n": 7, "name": "Ada"}, want: "Ada has 7 items"},
		{name: "nested/plural-plural", locale: "en", pattern: "{n, plural, other {# {m, plural, other {#}} #}}",
			values: Values{"n": 2, "m": 3}, want: "2 3 2"},
		{name: "nested/plural-rich-text", locale: "en", pattern: "{n, plural, other {<b># items</b>}}",
			values: Values{"n": 7, "b": syntaxBold}, want: "[7 items]"},
	}
	// A larger select distinguishes scanning costs from the usual two or three cases.
	var many strings.Builder
	many.WriteString("{role, select,")
	for i := range 16 {
		fmt.Fprintf(
			&many,
			" role%d {Role %d}",
			i,
			i,
		)
	}
	many.WriteString(" other {Guest}}")
	for _, selected := range []struct {
		// name identifies the selected branch's position.
		name string
		// role supplies a selector or an unmatched value.
		role string
		// want is the expected selected body.
		want string
	}{
		{name: "first", role: "role0", want: "Role 0"},
		{name: "last", role: "role15", want: "Role 15"},
		{name: "fallback", role: "unknown", want: "Guest"},
	} {
		cases = append(cases, messageSyntaxCase{
			name: "select/many/" + selected.name, locale: "en", pattern: many.String(),
			values: Values{"role": selected.role}, want: selected.want,
		})
	}
	for _, localized := range []struct {
		// locale selects localized digits and separators.
		locale string
		// grouped is the independently specified grouped integer output.
		grouped string
		// decimal is the independently specified fractional output.
		decimal string
		// percent is the independently specified ratio output.
		percent string
	}{
		{locale: "en", grouped: "12,345", decimal: "1,234.5", percent: "25%"},
		{locale: "fr", grouped: "12\u202f345", decimal: "1\u202f234,5", percent: "25\u00a0%"},
		{locale: "ar", grouped: "12,345", decimal: "1,234.5", percent: "25\u200e%\u200e"},
		{locale: "ar-EG", grouped: "١٢٬٣٤٥", decimal: "١٬٢٣٤٫٥", percent: "٢٥٪\u061c"},
	} {
		for _, numeric := range []struct {
			// name identifies the numeric syntax and input shape.
			name string
			// pattern selects the number style or a plural pound.
			pattern string
			// value is a prepared numeric argument.
			value any
			// want is the expected localized text.
			want string
		}{
			{name: "number/small-int", pattern: "{n, number}", value: 7,
				want: map[string]string{"en": "7", "fr": "7", "ar": "7", "ar-EG": "٧"}[localized.locale]},
			{name: "number/grouped", pattern: "{n, number}", value: 12345, want: localized.grouped},
			{name: "number/decimal", pattern: "{n, number}", value: 1234.5, want: localized.decimal},
			{name: "number/percent", pattern: "{n, number, percent}", value: 0.25, want: localized.percent},
			{name: "plural/grouped-pound", pattern: "{n, plural, other {#}}", value: 12345, want: localized.grouped},
		} {
			cases = append(cases, messageSyntaxCase{
				name: numeric.name + "/" + localized.locale, locale: localized.locale, pattern: numeric.pattern,
				values: Values{"n": numeric.value}, want: numeric.want,
			})
		}
	}
	// A fixed named zone avoids host timezone data and exercises zone-bearing time styles.
	when := time.Date(
		2026,
		time.May,
		4,
		18,
		15,
		9,
		0,
		time.FixedZone("BENCH", 3600),
	)
	for _, calendar := range []struct {
		// kind selects the date or time placeholder.
		kind string
		// style selects an explicit width or the default when empty.
		style string
		// want is the expected English output in the supplied fixed zone.
		want string
	}{
		{kind: "date", want: "May 4, 2026"},
		{kind: "date", style: "short", want: "5/4/26"},
		{kind: "date", style: "medium", want: "May 4, 2026"},
		{kind: "date", style: "long", want: "May 4, 2026"},
		{kind: "date", style: "full", want: "Monday, May 4, 2026"},
		{kind: "time", want: "6:15:09\u202fPM"},
		{kind: "time", style: "short", want: "6:15\u202fPM"},
		{kind: "time", style: "medium", want: "6:15:09\u202fPM"},
		{kind: "time", style: "long", want: "6:15:09\u202fPM BENCH"},
		{kind: "time", style: "full", want: "6:15:09\u202fPM BENCH"},
	} {
		style, suffix := calendar.style, ""
		if style == "" {
			style = "default"
		} else {
			suffix = ", " + calendar.style
		}
		cases = append(cases, messageSyntaxCase{
			name: calendar.kind + "/" + style, locale: "en", pattern: "{when, " + calendar.kind + suffix + "}",
			values: Values{"when": when}, want: calendar.want,
		})
	}
	return cases
}

// translator constructs a catalog and validates output before benchmark timing begins.
func (tc messageSyntaxCase) translator(t testing.TB) Translator {
	t.Helper()
	source := Define(tc.locale, map[string]string{"message": tc.pattern})
	catalog, err := New(tc.locale, []Source{source}, WithTimeZoneNames())
	if err != nil {
		t.Fatal(err)
	}
	locale := catalog.Locale(tc.locale)
	if got, err := locale.Format("message", tc.values); err != nil || got != tc.want {
		t.Fatalf(
			"Format = %q, %v; want %q",
			got,
			err,
			tc.want,
		)
	}
	return locale.Translations()
}

// TestMessageSyntaxFixtures validates every benchmark's expected output during ordinary test runs.
func TestMessageSyntaxFixtures(t *testing.T) {
	for _, tc := range messageSyntaxCases() {
		t.Run(tc.name, func(t *testing.T) {
			translate := tc.translator(t)
			if got := translate("message", tc.values); got != tc.want {
				t.Fatalf("translation = %q; want %q", got, tc.want)
			}
		})
	}
}

// BenchmarkMessageSyntax measures bound public translations after New, excluding setup and validation.
// Each case uses one message; argument cases reuse Values and literals omit arguments.
// Reported allocations include the renderer, library formatting and any rich-text callback.
// Run with go test -run '^$' -bench '^BenchmarkMessageSyntax$' -benchmem -cpu=1 -count=5 -benchtime=300ms .
func BenchmarkMessageSyntax(b *testing.B) {
	for _, tc := range messageSyntaxCases() {
		b.Run(tc.name, func(b *testing.B) {
			translate := tc.translator(b)
			b.ReportAllocs()
			if tc.values == nil {
				for b.Loop() {
					translate("message")
				}
				return
			}
			for b.Loop() {
				translate("message", tc.values)
			}
		})
	}
}
