package intl

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// mockNumber supplies hand-specified decimal spellings and CLDR categories for five test languages.
type mockNumber struct {
	// value preserves the original Go numeric type, including both integer boundaries.
	value any
	// text is the exact decimal input spelling.
	text string
	// adjusted is the independently specified result of subtracting one.
	adjusted string
	// cardinal lists categories in en, fr, ar, ru, zh order.
	cardinal [5]string
	// shifted lists categories after subtracting one in the same language order.
	shifted [5]string
}

// mockObservation records one execution, including observable callback order and complete diagnostics.
type mockObservation struct {
	// Loader identifies runtime, Go AOT, binary AOT or the unoptimized interpreter.
	Loader string `json:"loader"`
	// Output is the returned translation, including an empty result on failure.
	Output string `json:"output"`
	// Error preserves the complete error text when execution fails.
	Error string `json:"error"`
	// Trace records parameter conversions and rich-text callbacks in execution order.
	Trace []string `json:"trace"`
}

// mockRecord contains enough information to independently audit one generated example.
type mockRecord struct {
	// ID uniquely identifies the message key.
	ID string `json:"id"`
	// Feature identifies one of forty independently specified message shapes.
	Feature string `json:"feature"`
	// Locale is the caller's requested language.
	Locale string `json:"locale"`
	// SourceLocale owns the pattern and supplies formatting rules after fallback.
	SourceLocale string `json:"source_locale"`
	// Pattern is the exact ICU input, before optimization or escaping.
	Pattern string `json:"pattern"`
	// Arguments describes numeric types, callback behavior and argument contents without JSON precision loss.
	Arguments map[string]string `json:"arguments"`
	// Expected is calculated without the production parser, plural rules or formatters.
	Expected string `json:"expected"`
	// ExpectedError is the required diagnostic fragment; empty means success.
	ExpectedError string `json:"expected_error"`
	// ExpectedTrace is the independently specified observable evaluation order.
	ExpectedTrace []string `json:"expected_trace"`
	// Results contains all three loading paths plus execution without interpolation plans.
	Results []mockObservation `json:"results"`
}

// mockTranslation retains typed inputs separately from the reviewable JSON record.
type mockTranslation struct {
	// record contains the template, expectations and recorded observations.
	record mockRecord
	// count is the actual typed numeric argument supplied to the library.
	count any
	// ordinal is a separate count selected to cover English ordinal suffix boundaries.
	ordinal int
}

// translationTestCatalog identifies one independently constructed catalog loading path.
type translationTestCatalog struct {
	// name identifies the loading path in test failures.
	name string
	// catalog owns its immutable message instructions and execution plans.
	catalog *Catalog
}

// translationTestCatalogs builds the runtime, Go AOT and binary AOT variants of the same messages.
func translationTestCatalogs(t testing.TB, catalog *Catalog) []translationTestCatalog {
	t.Helper()
	compiled, err := NewCompiled(catalog.compiledData(), WithDateTime())
	if err != nil {
		t.Fatal(err)
	}
	var data bytes.Buffer
	if err := catalog.WriteCompiled(&data); err != nil {
		t.Fatal(err)
	}
	binary, err := LoadCompiled(data.Bytes(), WithDateTime())
	if err != nil {
		t.Fatal(err)
	}
	return []translationTestCatalog{
		{name: "runtime", catalog: catalog},
		{name: "Go-AOT", catalog: compiled},
		{name: "binary-AOT", catalog: binary},
	}
}

// mockNumbers specifies expected categories explicitly instead of calling the production CLDR machinery.
func mockNumbers() []mockNumber {
	return []mockNumber{
		{value: -24, text: "-24", adjusted: "-25",
			cardinal: [5]string{"other", "other", "many", "few", "other"},
			shifted:  [5]string{"other", "other", "many", "many", "other"}},
		{value: 0, text: "0", adjusted: "-1",
			cardinal: [5]string{"other", "one", "zero", "many", "other"},
			shifted:  [5]string{"one", "one", "one", "one", "other"}},
		{value: 1, text: "1", adjusted: "0",
			cardinal: [5]string{"one", "one", "one", "one", "other"},
			shifted:  [5]string{"other", "one", "zero", "many", "other"}},
		{value: 2, text: "2", adjusted: "1",
			cardinal: [5]string{"other", "other", "two", "few", "other"},
			shifted:  [5]string{"one", "one", "one", "one", "other"}},
		{value: 3, text: "3", adjusted: "2",
			cardinal: [5]string{"other", "other", "few", "few", "other"},
			shifted:  [5]string{"other", "other", "two", "few", "other"}},
		{value: 22, text: "22", adjusted: "21",
			cardinal: [5]string{"other", "other", "many", "few", "other"},
			shifted:  [5]string{"other", "other", "many", "one", "other"}},
		{value: 12345, text: "12345", adjusted: "12344",
			cardinal: [5]string{"other", "other", "many", "many", "other"},
			shifted:  [5]string{"other", "other", "many", "few", "other"}},
		{value: 1.5, text: "1.5", adjusted: "0.5",
			cardinal: [5]string{"other", "one", "other", "other", "other"},
			shifted:  [5]string{"other", "one", "other", "other", "other"}},
		{value: int64(math.MinInt64), text: "-9223372036854775808", adjusted: "-9223372036854775809",
			cardinal: [5]string{"other", "other", "few", "many", "other"},
			shifted:  [5]string{"other", "other", "few", "many", "other"}},
		{value: uint64(math.MaxUint64), text: "18446744073709551615", adjusted: "18446744073709551614",
			cardinal: [5]string{"other", "other", "many", "many", "other"},
			shifted:  [5]string{"other", "other", "many", "many", "other"}},
	}
}

// mockDecimal formats the fixture's exact ASCII decimal using independent, fixed locale conventions.
// It deliberately does not call localizedNumber, numberText, x/text or any production formatter.
func mockDecimal(raw, locale string) string {
	group, decimal, minus := ",", ".", "-"
	switch locale {
	case "fr", "ru":
		group, decimal = "\u00a0", ","
	case "ar":
		group, decimal, minus = "٬", "٫", "\u061c-"
	}
	negative := strings.HasPrefix(raw, "-")
	integer, fraction, _ := strings.Cut(strings.TrimPrefix(raw, "-"), ".")
	var out strings.Builder
	if negative {
		out.WriteString(minus)
	}
	for i, digit := range integer {
		if i > 0 && (len(integer)-i)%3 == 0 {
			out.WriteString(group)
		}
		if locale == "ar" {
			digit = '٠' + digit - '0'
		}
		out.WriteRune(digit)
	}
	if fraction != "" {
		out.WriteString(decimal)
		for _, digit := range fraction {
			if locale == "ar" {
				digit = '٠' + digit - '0'
			}
			out.WriteRune(digit)
		}
	}
	return out.String()
}

// mockBranches builds all category bodies without deriving the expected selected category.
func mockBranches(body string) string {
	var out strings.Builder
	for _, category := range []string{"zero", "one", "two", "few", "many", "other"} {
		out.WriteString(category + " {" + strings.ReplaceAll(body, "$category", category) + "} ")
	}
	return out.String()
}

// mockTranslations produces exactly forty shapes times five languages times ten numeric inputs.
func mockTranslations() []mockTranslation {
	features := []string{
		"literal", "empty", "value", "greeting", "repeated", "adjacent", "quoted",
		"select", "lazy-select", "select-stringer", "nested-select", "surrounded-select", "sibling-selects",
		"cardinal", "cardinal-pound", "cardinal-mixed", "exact", "offset-category", "offset-pound", "offset-exact",
		"ordinal", "ordinal-pound", "tag", "nested-tags", "sibling-tags", "tag-mutation", "tag-select",
		"nested-pounds", "select-pound-literal", "number", "integer", "percent", "date-fallback", "time-fallback",
		"empty-argument", "long-argument", "missing-argument", "invalid-tag", "missing-selector", "invalid-date",
	}
	locales := []struct {
		// tag selects a CLDR language and the corresponding category column.
		tag string
		// greeting is static translated text authored for this mock locale.
		greeting string
		// person supplies Unicode parameter text in the same language.
		person string
	}{
		{tag: "en", greeting: "Hello", person: "Ada"},
		{tag: "fr", greeting: "Bonjour", person: "Élodie"},
		{tag: "ar", greeting: "مرحبًا", person: "ليلى"},
		{tag: "ru", greeting: "Привет", person: "Ира"},
		{tag: "zh", greeting: "你好", person: "小明"},
	}
	ordinals := [...]int{1, 2, 3, 4, 11, 12, 13, 21, 22, 23}
	englishOrdinals := [...]string{"one", "two", "few", "other", "other", "other", "other", "one", "two", "few"}
	lengths := [...]int{0, 1, 127, 128, 129, 255, 256, 257, 1024, 4096}
	cases := make([]mockTranslation, 0, 2000)
	for _, feature := range features {
		for column, locale := range locales {
			for variant, count := range mockNumbers() {
				id := fmt.Sprintf("mock.%04d", len(cases))
				name := locale.person + "-" + id
				row := mockTranslation{
					count: count.value, ordinal: ordinals[variant],
					record: mockRecord{
						ID: id, Feature: feature, Locale: locale.tag, SourceLocale: locale.tag,
						Arguments: map[string]string{
							"n": count.text, "n_type": fmt.Sprintf("%T", count.value), "name": name,
							"name_mode": "stable Stringer", "s": "yes", "t": "yes", "empty": "",
							"o": strconv.Itoa(ordinals[variant]), "long_length": strconv.Itoa(lengths[variant]),
							"when": "2026-05-04T18:15:09+01:00 BENCH", "ratio": "0.25",
						},
						ExpectedTrace: []string{}, Results: []mockObservation{},
					},
				}
				r := &row.record
				number := mockDecimal(count.text, locale.tag)
				adjusted := mockDecimal(count.adjusted, locale.tag)
				category, shifted := count.cardinal[column], count.shifted[column]
				ordinal := "other"
				if locale.tag == "en" {
					ordinal = englishOrdinals[variant]
				} else if locale.tag == "fr" && ordinals[variant] == 1 {
					ordinal = "one"
				}
				oneName, twoNames := []string{"name"}, []string{"name", "name"}
				switch feature {
				case "literal":
					r.Pattern = locale.greeting + " " + id + " '' '{name}'"
					r.Expected = locale.greeting + " " + id + " ' {name}"
				case "empty":
				case "value":
					r.Pattern, r.Expected, r.ExpectedTrace = "{name}", name, oneName
				case "greeting":
					r.Pattern, r.Expected = locale.greeting+", {name}!", locale.greeting+", "+name+"!"
					r.ExpectedTrace = oneName
				case "repeated":
					r.Pattern, r.Expected, r.ExpectedTrace = "{name}/{name}", name+"/"+name, twoNames
				case "adjacent":
					r.Pattern, r.Expected, r.ExpectedTrace = "{name}{empty}{name}", name+name, twoNames
				case "quoted":
					r.Pattern, r.Expected, r.ExpectedTrace = "'{name}' {name}''s", "{name} "+name+"'s", oneName
				case "select":
					r.Pattern = "{s, select, yes {Hello {name}} no {Bye {name}} other {Guest}}"
					r.Arguments["s"] = []string{"yes", "no", "unknown"}[variant%3]
					r.Expected = "Guest"
					if variant%3 != 2 {
						r.Expected = []string{"Hello ", "Bye "}[variant%3] + name
						r.ExpectedTrace = oneName
					}
				case "lazy-select":
					r.Pattern, r.Expected = "{s, select, yes {{name}} other {{missing}}}", name
					r.ExpectedTrace = oneName
				case "select-stringer":
					r.Pattern, r.Expected = "{s, select, yes {{name}/{name}} other {{missing}}}", "1/2"
					r.Arguments["s"], r.Arguments["name_mode"] = "Stringer(yes)", "incrementing Stringer"
					r.ExpectedTrace = []string{"selector", "name", "name"}
				case "nested-select":
					r.Pattern = "{s, select, yes {{t, select, yes {{name}/{name}} other {{missing}}}} other {{missing}}}"
					r.Expected, r.ExpectedTrace = name+"/"+name, twoNames
				case "surrounded-select":
					r.Pattern, r.Expected = "before {s, select, yes {{name}} other {{missing}}} after", "before "+name+" after"
					r.ExpectedTrace = oneName
				case "sibling-selects":
					r.Pattern = "{s, select, yes {{name}} other {{missing}}}/{t, select, yes {{name}} other {{missing}}}"
					r.Expected, r.ExpectedTrace = name+"/"+name, twoNames
				case "cardinal":
					r.Pattern, r.Expected = "{n, plural, "+mockBranches("$category:{name}")+"}", category+":"+name
					r.ExpectedTrace = oneName
				case "cardinal-pound":
					r.Pattern = "{n, plural, " + mockBranches("# $category:{name}") + "}"
					r.Expected, r.ExpectedTrace = number+" "+category+":"+name, oneName
				case "cardinal-mixed":
					r.Pattern, r.Expected = "{n, plural, other {{name}/#/{name}}}", name+"/"+number+"/"+name
					r.ExpectedTrace = twoNames
				case "exact":
					r.Pattern = "{n, plural, one {Category {name}} other {Other {name}} =" + count.text + " {Exact {name}}}"
					r.Expected, r.ExpectedTrace = "Exact "+name, oneName
				case "offset-category":
					r.Pattern, r.Expected = "{n, plural, offset:1 "+mockBranches(
						"$category:{name}",
					)+"}", shifted+":"+name
					r.ExpectedTrace = oneName
				case "offset-pound":
					r.Pattern = "{n, plural, offset:1 " + mockBranches("#/$category/{name}") + "}"
					r.Expected, r.ExpectedTrace = adjusted+"/"+shifted+"/"+name, oneName
				case "offset-exact":
					r.Pattern = "{n, plural, offset:1 other {Wrong} =" + count.text + " {Exact {name}/#}}"
					r.Expected, r.ExpectedTrace = "Exact "+name+"/"+adjusted, oneName
				case "ordinal":
					r.Pattern, r.Expected = "{o, selectordinal, "+mockBranches("$category:{name}")+"}", ordinal+":"+name
					r.ExpectedTrace = oneName
				case "ordinal-pound":
					r.Pattern = "{o, selectordinal, " + mockBranches("# $category:{name}") + "}"
					r.Expected = mockDecimal(strconv.Itoa(row.ordinal), locale.tag) + " " + ordinal + ":" + name
					r.ExpectedTrace = oneName
				case "tag":
					r.Pattern, r.Expected = "<b>Hello {name}!</b>", "[Hello "+name+"!]"
					r.ExpectedTrace = []string{"name", "b"}
				case "nested-tags":
					r.Pattern, r.Expected = "<b><i>{name}</i></b>", "[("+name+")]"
					r.ExpectedTrace = []string{"name", "i", "b"}
				case "sibling-tags":
					r.Pattern, r.Expected = "<b>{name}</b>/<i>{name}</i>", "["+name+"]/("+name+")"
					r.ExpectedTrace = []string{"name", "b", "name", "i"}
				case "tag-mutation":
					r.Pattern, r.Expected = "<b>{name}</b>{name}", "["+name+"]changed"
					r.ExpectedTrace = []string{"name", "b"}
				case "tag-select":
					r.Pattern, r.Expected = "<b>{s, select, yes {Hello {name}} other {{missing}}}</b>", "[Hello "+name+"]"
					r.ExpectedTrace = []string{"name", "b"}
				case "nested-pounds":
					r.Pattern = "{n, plural, other {# <b>{o, plural, other {#/{name}}}</b> #}}"
					r.Expected = number + " [" + mockDecimal(
						strconv.Itoa(row.ordinal),
						locale.tag,
					) + "/" + name + "] " + number
					r.ExpectedTrace = []string{"name", "b"}
				case "select-pound-literal":
					r.Pattern = "{n, plural, other {# {s, select, yes {#/{name}} other {Wrong}} #}}"
					r.Expected, r.ExpectedTrace = number+" #/"+name+" "+number, oneName
				case "number":
					r.Pattern, r.Expected, r.ExpectedTrace = "{n, number}/{name}", number+"/"+name, oneName
				case "integer":
					rounded := count.text
					if rounded == "1.5" {
						rounded = "2"
					}
					r.Pattern, r.Expected = "{n, number, integer}/{name}", mockDecimal(rounded, locale.tag)+"/"+name
					r.ExpectedTrace = oneName
				case "percent":
					percent := "25%"
					switch locale.tag {
					case "fr", "ru":
						percent = "25\u00a0%"
					case "ar":
						percent = "٢٥٪\u061c"
					}
					r.Pattern, r.Expected, r.ExpectedTrace = "{name}: {ratio, number, percent}", name+": "+percent, oneName
				case "date-fallback":
					r.SourceLocale = "en"
					r.Pattern, r.Expected, r.ExpectedTrace = "When {when, date, long}: {name}", "When May 4, 2026: "+name, oneName
				case "time-fallback":
					r.SourceLocale = "en"
					r.Pattern, r.Expected, r.ExpectedTrace = "At {when, time, short}: {name}", "At 6:15\u202fPM: "+name, oneName
				case "empty-argument":
					r.Pattern, r.Expected = "{s, select, yes {{empty}{name}{empty}} other {{missing}}}", name
					r.ExpectedTrace = oneName
				case "long-argument":
					long := strings.Repeat("x", lengths[variant])
					r.Pattern = "{s, select, yes {<{long}>/{name}/{long}} other {{missing}}}"
					r.Expected, r.ExpectedTrace = "<"+long+">/"+name+"/"+long, oneName
				case "missing-argument":
					r.Pattern, r.ExpectedError = "{n, plural, other {prefix{name}{missing}}}", `missing value for "missing"`
					r.ExpectedTrace = oneName
				case "invalid-tag":
					r.Pattern, r.ExpectedError = "prefix <bad>{name}</bad>", `tag "bad" requires func(string) string`
					r.Arguments["bad"] = "typed nil callback"
				case "missing-selector":
					r.Pattern, r.ExpectedError = "{absent, select, yes {{name}} other {OK}}", `missing value for "absent"`
				case "invalid-date":
					r.Pattern, r.ExpectedError = "{name}/{when, date}", `argument "when" requires time.Time`
					r.Arguments["when"], r.ExpectedTrace = "not-a-time", oneName
				default:
					panic("unsupported mock feature: " + feature)
				}
				cases = append(cases, row)
			}
		}
	}
	return cases
}

// mockObserve supplies fresh state for each execution so equal results also require equal side effects.
func mockObserve(row mockTranslation, loader string, render func(Values) (string, error)) mockObservation {
	trace := []string{}
	args := row.record.Arguments
	length, _ := strconv.Atoi(args["long_length"])
	values := Values{
		"n": row.count, "o": row.ordinal, "s": args["s"], "t": "yes", "empty": "", "ratio": 0.25,
		"long": strings.Repeat("x", length), "bad": (func(string) string)(nil),
		"when": time.Date(
			2026,
			time.May,
			4,
			18,
			15,
			9,
			0,
			time.FixedZone("BENCH", 3600),
		),
	}
	var calls int
	// Repeated arguments must invoke the Stringer at each occurrence, even when its text is stable.
	values["name"] = stringFunc(func() string {
		trace = append(trace, "name")
		calls++
		if row.record.Feature == "select-stringer" {
			return strconv.Itoa(calls)
		}
		return args["name"]
	})
	if row.record.Feature == "select-stringer" {
		// Selection itself is observable and must precede evaluation of the selected body.
		values["s"] = stringFunc(func() string {
			trace = append(trace, "selector")
			return "yes"
		})
	}
	// A callback may mutate later arguments; loading must never resolve runtime values eagerly.
	values["b"] = func(text string) string {
		trace = append(trace, "b")
		if row.record.Feature == "tag-mutation" {
			values["name"] = "changed"
		}
		return "[" + text + "]"
	}
	// The inner callback records its position before the enclosing callback runs.
	values["i"] = func(text string) string {
		trace = append(trace, "i")
		return "(" + text + ")"
	}
	if row.record.Feature == "invalid-date" {
		values["when"] = "not-a-time"
	}
	output, err := render(values)
	result := mockObservation{Loader: loader, Output: output, Trace: trace}
	if err != nil {
		result.Error = err.Error()
	}
	return result
}

// TestTranslationMock2000 checks independent expected text and side effects for 2000 messages and all loaders.
// GO_INTL_MOCK_RESULTS optionally writes JSONL observations for an external review; normal tests create no files.
func TestTranslationMock2000(t *testing.T) {
	cases := mockTranslations()
	if len(cases) != 2000 {
		t.Fatalf("generated %d cases, want 2000", len(cases))
	}
	messages := map[string]map[string]string{}
	for _, row := range cases {
		if messages[row.record.SourceLocale] == nil {
			messages[row.record.SourceLocale] = map[string]string{}
		}
		messages[row.record.SourceLocale][row.record.ID] = row.record.Pattern
	}
	sources := []Source{}
	for _, locale := range []string{"en", "fr", "ar", "ru", "zh"} {
		sources = append(sources, Define(locale, messages[locale]))
	}
	catalog, err := New("en", sources, WithDateTime())
	if err != nil {
		t.Fatal(err)
	}
	loaders := translationTestCatalogs(t, catalog)
	var encoder *json.Encoder
	if path := os.Getenv("GO_INTL_MOCK_RESULTS"); path != "" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		// Close only after every record has been checked and written, including failed observations.
		defer func() {
			if err := file.Close(); err != nil {
				t.Error(err)
			}
		}()
		encoder = json.NewEncoder(file)
		encoder.SetEscapeHTML(false)
	}
	var mismatches int
	for _, row := range cases {
		for _, loader := range loaders {
			view := loader.catalog.Locale(row.record.Locale)
			result := mockObserve(row, loader.name, func(values Values) (string, error) {
				return view.Format(row.record.ID, values)
			})
			row.record.Results = append(row.record.Results, result)
		}
		// Parse independently and execute original instructions without plans or terminal-branch shortcuts.
		parser := messageParser{source: row.record.Pattern}
		if err := parser.body(0, false, ""); err != nil {
			t.Fatal(err)
		}
		_, dictionary := catalog.Locale(row.record.Locale).lookup(row.record.ID)
		reference := mockObserve(row, "interpreter", func(values Values) (string, error) {
			var out strings.Builder
			renderer := messageRender{code: parser.code, locale: dictionary, values: values}
			if err := renderer.body(&out, 0, len(parser.code), nil); err != nil {
				return "", fmt.Errorf("format %s %q: %w", dictionary.tag, row.record.ID, err)
			}
			return out.String(), nil
		})
		row.record.Results = append(row.record.Results, reference)
		for _, result := range row.record.Results {
			errorMatches := result.Error == ""
			if row.record.ExpectedError != "" {
				errorMatches = strings.Contains(result.Error, row.record.ExpectedError)
			}
			textMatches := result.Output == row.record.Expected
			errorMatches = errorMatches && result.Error == reference.Error
			traceMatches := slices.Equal(result.Trace, row.record.ExpectedTrace)
			matches := textMatches && errorMatches && traceMatches
			if !matches {
				mismatches++
				if mismatches <= 10 {
					t.Logf(
						"mismatch %s/%s/%s: got %+v; expected %q / %q / %v",
						row.record.ID,
						row.record.Locale,
						row.record.Feature,
						result,
						row.record.Expected,
						row.record.ExpectedError,
						row.record.ExpectedTrace,
					)
				}
			}
		}
		if encoder != nil {
			if err := encoder.Encode(row.record); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Logf(
		"checked %d cases: 6000 loaded translations and 2000 unoptimized executions; mismatches=%d",
		len(cases),
		mismatches,
	)
	if mismatches != 0 {
		t.Fatalf("%d observations differ from independent expected output, errors or evaluation order", mismatches)
	}
}
