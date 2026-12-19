package benchmarks

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/bep/golocales"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	intl "github.com/waterkyuu/go-intl"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
	"golang.org/x/text/number"
)

// syntaxComparison pairs messages with equal observable output and explicit implementation scope.
type syntaxComparison struct {
	// name starts with native, template or formatter-adapter to identify the comparison's scope.
	name string
	// locale supplies the same language to both implementations.
	locale string
	// pattern uses go-intl message syntax.
	pattern string
	// values contains prepared go-intl arguments.
	values intl.Values
	// reference contains the equivalent go-i18n message and cardinal forms.
	reference i18n.Message
	// referenceValues contains prepared Go template data, including any formatting callbacks.
	referenceValues map[string]any
	// count selects a native go-i18n cardinal form without providing template data implicitly.
	count any
	// want specifies the independently checked output shared by both implementations.
	want string
}

// comparisonBold applies the same string-producing callback in both rich-text implementations.
func comparisonBold(text string) string { return "[" + text + "]" }

// comparisonIdentity isolates tag execution from callback string allocation.
func comparisonIdentity(text string) string { return text }

// syntaxComparisons covers native overlap and labels equivalent Go template expressions separately.
// Ordinal rules, plural offsets and nested independent plural counts have no native go-i18n equivalent.
// Those remain covered by the root module's BenchmarkMessageSyntax rather than a synthetic comparison.
func syntaxComparisons() []syntaxComparison {
	cases := []syntaxComparison{
		{name: "native/literal/plain", locale: "en", pattern: "Ready",
			reference: i18n.Message{Other: "Ready"}, want: "Ready"},
		{name: "native/literal/quoted", locale: "en", pattern: "Don't say ''hello'' to '{name}'",
			reference: i18n.Message{Other: "Don't say 'hello' to {name}"}, want: "Don't say 'hello' to {name}"},
		{name: "native/interpolation/string", locale: "en", pattern: "Hello, {name}!",
			values: intl.Values{"name": "Ada"}, reference: i18n.Message{Other: "Hello, {{.name}}!"},
			referenceValues: map[string]any{"name": "Ada"}, want: "Hello, Ada!"},
		{name: "native/interpolation/integer", locale: "en", pattern: "Item {id}.",
			values: intl.Values{"id": 42}, reference: i18n.Message{Other: "Item {{.id}}."},
			referenceValues: map[string]any{"id": 42}, want: "Item 42."},
		{name: "native/interpolation/repeated", locale: "en", pattern: "{name} says hi to {name}",
			values: intl.Values{"name": "Ada"}, reference: i18n.Message{Other: "{{.name}} says hi to {{.name}}"},
			referenceValues: map[string]any{"name": "Ada"}, want: "Ada says hi to Ada"},
		{name: "template/select/boolean", locale: "en", pattern: "{enabled, select, true {On} other {Off}}",
			values: intl.Values{"enabled": true}, reference: i18n.Message{Other: "{{if .enabled}}On{{else}}Off{{end}}"},
			referenceValues: map[string]any{"enabled": true}, want: "On"},
		{name: "template/select/interpolation", locale: "en",
			pattern:         "{role, select, admin {Hello, {name}!} other {Guest}}",
			values:          intl.Values{"role": "admin", "name": "Ada"},
			reference:       i18n.Message{Other: `{{if eq .role "admin"}}Hello, {{.name}}!{{else}}Guest{{end}}`},
			referenceValues: map[string]any{"role": "admin", "name": "Ada"}, want: "Hello, Ada!"},
		{
			name:    "template/select/interpolation-repeated",
			locale:  "en",
			pattern: "{role, select, admin {{name} says hi to {name}} other {Guest}}",
			values:  intl.Values{"role": "admin", "name": "Ada"},
			reference: i18n.Message{
				Other: `{{if eq .role "admin"}}{{.name}} says hi to {{.name}}{{else}}Guest{{end}}`,
			},
			referenceValues: map[string]any{"role": "admin", "name": "Ada"},
			want:            "Ada says hi to Ada",
		},
		{
			name:    "template/select/interpolation-surrounded",
			locale:  "en",
			pattern: "Before {role, select, admin {Hello, {name}!} other {Guest}} after",
			values:  intl.Values{"role": "admin", "name": "Ada"},
			reference: i18n.Message{
				Other: `Before {{if eq .role "admin"}}Hello, {{.name}}!{{else}}Guest{{end}} after`,
			},
			referenceValues: map[string]any{"role": "admin", "name": "Ada"},
			want:            "Before Hello, Ada! after",
		},
		{name: "template/select/interpolation-long", locale: "en",
			pattern:         "{role, select, admin {Hello, {name}!} other {Guest}}",
			values:          intl.Values{"role": "admin", "name": strings.Repeat("x", 4096)},
			reference:       i18n.Message{Other: `{{if eq .role "admin"}}Hello, {{.name}}!{{else}}Guest{{end}}`},
			referenceValues: map[string]any{"role": "admin", "name": strings.Repeat("x", 4096)},
			want:            "Hello, " + strings.Repeat("x", 4096) + "!"},
		{name: "native/plural/interpolation", locale: "en",
			pattern: "{n, plural, one {Hello, {name}!} other {Hello, {name}!}}",
			values:  intl.Values{"n": 7, "name": "Ada"}, count: 7,
			reference:       i18n.Message{One: "Hello, {{.name}}!", Other: "Hello, {{.name}}!"},
			referenceValues: map[string]any{"n": 7, "name": "Ada"}, want: "Hello, Ada!"},
		{name: "native/plural/interpolation-repeated", locale: "en",
			pattern: "{n, plural, one {{name} invited {name}} other {{name} invited {name}}}",
			values:  intl.Values{"n": 7, "name": "Ada"}, count: 7,
			reference:       i18n.Message{One: "{{.name}} invited {{.name}}", Other: "{{.name}} invited {{.name}}"},
			referenceValues: map[string]any{"n": 7, "name": "Ada"}, want: "Ada invited Ada"},
		{name: "native/plural/interpolation-pound", locale: "en",
			pattern: "{n, plural, one {{name} has # item} other {{name} has # items}}",
			values:  intl.Values{"n": 7, "name": "Ada"}, count: 7,
			reference:       i18n.Message{One: "{{.name}} has {{.n}} item", Other: "{{.name}} has {{.n}} items"},
			referenceValues: map[string]any{"n": 7, "name": "Ada"}, want: "Ada has 7 items"},
		{name: "template/nested/select-interpolation", locale: "en",
			pattern: "{role, select, admin {{enabled, select, true {Hello, {name}!} other {Offline}}} other {Guest}}",
			values:  intl.Values{"role": "admin", "enabled": true, "name": "Ada"},
			reference: i18n.Message{
				Other: `{{if eq .role "admin"}}{{if .enabled}}Hello, {{.name}}!{{else}}Offline{{end}}{{else}}Guest{{end}}`,
			},
			referenceValues: map[string]any{"role": "admin", "enabled": true, "name": "Ada"}, want: "Hello, Ada!"},
		{name: "template/select/unselected-missing-value", locale: "en",
			pattern: "{role, select, admin {{missing}} other {Guest}}", values: intl.Values{"role": "guest"},
			reference:       i18n.Message{Other: `{{if eq .role "admin"}}{{.missing}}{{else}}Guest{{end}}`},
			referenceValues: map[string]any{"role": "guest"}, want: "Guest"},
		{name: "template/plural/exact", locale: "en", pattern: "{n, plural, =0 {Empty} one {# item} other {# items}}",
			values: intl.Values{"n": 0}, count: 0,
			reference:       i18n.Message{One: "{{.n}} item", Other: "{{if eq .n 0}}Empty{{else}}{{.n}} items{{end}}"},
			referenceValues: map[string]any{"n": 0}, want: "Empty"},
		{name: "template/rich-text/literal", locale: "en", pattern: "Read <b>Inbox</b>",
			values: intl.Values{"b": comparisonBold}, reference: i18n.Message{Other: `Read {{call .b "Inbox"}}`},
			referenceValues: map[string]any{"b": comparisonBold}, want: "Read [Inbox]"},
		{name: "template/rich-text/interpolation", locale: "en", pattern: "Read <b>{title}</b>",
			values:          intl.Values{"b": comparisonBold, "title": "Inbox"},
			reference:       i18n.Message{Other: "Read {{call .b .title}}"},
			referenceValues: map[string]any{"b": comparisonBold, "title": "Inbox"}, want: "Read [Inbox]"},
		{name: "template/rich-text/identity", locale: "en", pattern: "Read <b>{title}</b>",
			values:          intl.Values{"b": comparisonIdentity, "title": "Inbox"},
			reference:       i18n.Message{Other: "Read {{call .b .title}}"},
			referenceValues: map[string]any{"b": comparisonIdentity, "title": "Inbox"}, want: "Read Inbox"},
		{name: "template/rich-text/nested", locale: "en", pattern: "Read <b><i>{title}</i></b>",
			values:          intl.Values{"b": comparisonBold, "i": comparisonBold, "title": "Inbox"},
			reference:       i18n.Message{Other: "Read {{call .b (call .i .title)}}"},
			referenceValues: map[string]any{"b": comparisonBold, "i": comparisonBold, "title": "Inbox"},
			want:            "Read [[Inbox]]"},
		{name: "template/nested/plural-rich-text", locale: "en", pattern: "{n, plural, other {<b># items</b>}}",
			values: intl.Values{"n": 7, "b": comparisonBold}, count: 7,
			reference:       i18n.Message{Other: `{{call .b (printf "%d items" .n)}}`},
			referenceValues: map[string]any{"n": 7, "b": comparisonBold}, want: "[7 items]"},
	}
	for _, selected := range []struct {
		// name identifies the matching case's position or fallback.
		name string
		// role is the shared selector.
		role string
		// want is the selected body.
		want string
	}{
		{name: "first", role: "admin", want: "Manage"},
		{name: "last", role: "guest", want: "Read"},
		{name: "fallback", role: "unknown", want: "View"},
	} {
		cases = append(cases, syntaxComparison{
			name: "template/select/" + selected.name, locale: "en",
			pattern: "{role, select, admin {Manage} guest {Read} other {View}}",
			values:  intl.Values{"role": selected.role},
			reference: i18n.Message{
				Other: `{{if eq .role "admin"}}Manage{{else if eq .role "guest"}}Read{{else}}View{{end}}`,
			},
			referenceValues: map[string]any{"role": selected.role}, want: selected.want,
		})
	}
	var pattern, reference strings.Builder
	pattern.WriteString("{role, select,")
	for i := range 16 {
		fmt.Fprintf(
			&pattern,
			" role%d {Role %d}",
			i,
			i,
		)
		prefix := "{{else if"
		if i == 0 {
			prefix = "{{if"
		}
		fmt.Fprintf(
			&reference,
			`%s eq .role "role%d"}}Role %d`,
			prefix,
			i,
			i,
		)
	}
	pattern.WriteString(" other {Guest}}")
	reference.WriteString("{{else}}Guest{{end}}")
	for _, selected := range []struct {
		// name identifies a position in the larger select.
		name string
		// role is the shared selector.
		role string
		// want is the expected body.
		want string
	}{
		{name: "first", role: "role0", want: "Role 0"},
		{name: "last", role: "role15", want: "Role 15"},
		{name: "fallback", role: "unknown", want: "Guest"},
	} {
		cases = append(cases, syntaxComparison{
			name: "template/select/many/" + selected.name, locale: "en", pattern: pattern.String(),
			values: intl.Values{"role": selected.role}, reference: i18n.Message{Other: reference.String()},
			referenceValues: map[string]any{"role": selected.role}, want: selected.want,
		})
	}
	for _, cardinal := range []struct {
		// name identifies the plural category or numeric representation.
		name string
		// locale selects the native CLDR cardinal rules.
		locale string
		// value is go-intl's numeric input.
		value any
		// count is go-i18n's supported plural input; decimals require a prepared string.
		count any
		// want is an independent expected category.
		want string
	}{
		{name: "en/one", locale: "en", value: 1, count: 1, want: "one"},
		{name: "en/other", locale: "en", value: 7, count: 7, want: "other"},
		{name: "ru/negative", locale: "ru", value: -24, count: -24, want: "few"},
		{name: "ru/fraction", locale: "ru", value: 1.5, count: "1.5", want: "other"},
		{name: "ru/large-integer", locale: "ru", value: int64(100000021), count: int64(100000021), want: "one"},
		{name: "ar/zero", locale: "ar", value: 0, count: 0, want: "zero"},
		{name: "ar/one", locale: "ar", value: 1, count: 1, want: "one"},
		{name: "ar/two", locale: "ar", value: 2, count: 2, want: "two"},
		{name: "ar/few", locale: "ar", value: 3, count: 3, want: "few"},
		{name: "ar/many", locale: "ar", value: 11, count: 11, want: "many"},
		{name: "ar/other", locale: "ar", value: 100, count: 100, want: "other"},
		{name: "zh/other", locale: "zh", value: 1, count: 1, want: "other"},
	} {
		cases = append(cases, syntaxComparison{
			name:    "native/plural/" + cardinal.name,
			locale:  cardinal.locale,
			pattern: "{n, plural, zero {zero} one {one} two {two} few {few} many {many} other {other}}",
			values:  intl.Values{"n": cardinal.value},
			count:   cardinal.count,
			reference: i18n.Message{
				Zero:  "zero",
				One:   "one",
				Two:   "two",
				Few:   "few",
				Many:  "many",
				Other: "other",
			},
			referenceValues: map[string]any{"n": cardinal.value},
			want:            cardinal.want,
		})
	}
	for _, n := range []int{1, 7} {
		want := "1 item"
		if n == 7 {
			want = "7 items"
		}
		cases = append(cases, syntaxComparison{
			name: fmt.Sprintf("native/plural/pound-%d", n), locale: "en",
			pattern: "{n, plural, one {# item} other {# items}}", values: intl.Values{"n": n}, count: n,
			reference:       i18n.Message{One: "{{.n}} item", Other: "{{.n}} items"},
			referenceValues: map[string]any{"n": n}, want: want,
		})
	}
	return append(cases, formattingComparisons()...)
}

// formattingComparisons times external formatters through cached Go templates for go-i18n.
// Both sides use the same underlying x/text and golocales versions, selected by this module.
// Function values use the built-in call action so go-i18n retains its normal template cache;
// setting LocalizeConfig.Funcs would instead reparse templates on every translation.
func formattingComparisons() []syntaxComparison {
	cases := []syntaxComparison{}
	for _, localized := range []struct {
		// locale selects localized digits and separators.
		locale string
		// grouped is the expected grouped integer.
		grouped string
		// small is the expected ungrouped integer.
		small string
		// decimal is the expected decimal output.
		decimal string
		// percent is the expected formatted ratio.
		percent string
	}{
		{locale: "en", grouped: "12,345", small: "7", decimal: "1,234.5", percent: "25%"},
		{locale: "fr", grouped: "12\u00a0345", small: "7", decimal: "1\u00a0234,5", percent: "25\u00a0%"},
		{locale: "ar", grouped: "١٢٬٣٤٥", small: "٧", decimal: "١٬٢٣٤٫٥", percent: "٢٥٪\u061c"},
	} {
		printer := message.NewPrinter(language.MustParse(localized.locale))
		// These callbacks execute for each placeholder during the timed translation.
		decimal := func(value any) string { return printer.Sprint(number.Decimal(value)) }
		percent := func(value any) string { return printer.Sprint(number.Percent(value)) }
		for _, numeric := range []struct {
			// name identifies the formatting style.
			name string
			// style supplies the go-intl number style.
			style string
			// value is the same numeric argument on both sides.
			value any
			// format performs formatting inside go-i18n's timed template execution.
			format func(any) string
			// want is the independent expected output.
			want string
		}{
			{name: "small-int", value: 7, format: decimal, want: localized.small},
			{name: "grouped", value: 12345, format: decimal, want: localized.grouped},
			{name: "decimal", value: 1234.5, format: decimal, want: localized.decimal},
			{name: "percent", style: ", percent", value: 0.25, format: percent, want: localized.percent},
		} {
			cases = append(cases, syntaxComparison{
				name: "formatter-adapter/number/" + numeric.name + "/" + localized.locale, locale: localized.locale,
				pattern: "{n, number" + numeric.style + "}", values: intl.Values{"n": numeric.value},
				reference:       i18n.Message{Other: "{{call .format .n}}"},
				referenceValues: map[string]any{"n": numeric.value, "format": numeric.format}, want: numeric.want,
			})
		}
		for _, repeat := range []int{1, 3} {
			cases = append(cases, syntaxComparison{
				name: fmt.Sprintf(
					"formatter-adapter/plural/pound-%d/%s",
					repeat,
					localized.locale,
				),
				locale:  localized.locale,
				pattern: "{n, plural, other {" + strings.TrimSuffix(strings.Repeat("# / ", repeat), " / ") + "}}",
				values:  intl.Values{"n": 12345},
				count:   12345,
				reference: i18n.Message{
					Other: strings.TrimSuffix(strings.Repeat("{{call .format .n}} / ", repeat), " / "),
				},
				referenceValues: map[string]any{"n": 12345, "format": decimal},
				want:            strings.TrimSuffix(strings.Repeat(localized.grouped+" / ", repeat), " / "),
			})
		}
	}
	printer := message.NewPrinter(language.English)
	// Integer rounding matches go-intl's x/text MaxFractionDigits(0) path.
	integer := func(value any) string { return printer.Sprint(number.Decimal(value, number.MaxFractionDigits(0))) }
	cases = append(cases, syntaxComparison{
		name: "formatter-adapter/number/integer", locale: "en", pattern: "{n, number, integer}",
		values: intl.Values{"n": 1234.5}, reference: i18n.Message{Other: "{{call .format .n}}"},
		referenceValues: map[string]any{"n": 1234.5, "format": integer}, want: "1,234",
	})
	// The formatter accepts the full unsigned domain even though go-i18n's PluralCount does not.
	decimal := func(value any) string { return printer.Sprint(number.Decimal(value)) }
	cases = append(cases, syntaxComparison{
		name: "formatter-adapter/number/uint64", locale: "en", pattern: "{n, number}",
		values: intl.Values{"n": uint64(math.MaxUint64)}, reference: i18n.Message{Other: "{{call .format .n}}"},
		referenceValues: map[string]any{"n": uint64(math.MaxUint64), "format": decimal},
		want:            "18,446,744,073,709,551,615",
	})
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
	dates := golocales.New("en")
	for _, calendar := range []struct {
		// kind selects date or time syntax.
		kind string
		// style specifies the requested width, including the default.
		style string
		// format is the same CLDR formatter used by go-intl for this width.
		format func(time.Time) string
		// want is the independently specified expected output.
		want string
	}{
		{kind: "date", style: "default", format: dates.FormatDateMedium, want: "May 4, 2026"},
		{kind: "date", style: "short", format: dates.FormatDateShort, want: "5/4/26"},
		{kind: "date", style: "medium", format: dates.FormatDateMedium, want: "May 4, 2026"},
		{kind: "date", style: "long", format: dates.FormatDateLong, want: "May 4, 2026"},
		{kind: "date", style: "full", format: dates.FormatDateFull, want: "Monday, May 4, 2026"},
		{kind: "time", style: "default", format: dates.FormatTimeMedium, want: "6:15:09\u202fpm"},
		{kind: "time", style: "short", format: dates.FormatTimeShort, want: "6:15\u202fpm"},
		{kind: "time", style: "medium", format: dates.FormatTimeMedium, want: "6:15:09\u202fpm"},
		{kind: "time", style: "long", format: dates.FormatTimeLong, want: "6:15:09\u202fpm BENCH"},
		{kind: "time", style: "full", format: dates.FormatTimeFull, want: "6:15:09\u202fpm BENCH"},
	} {
		suffix := ", " + calendar.style
		if calendar.style == "default" {
			suffix = ""
		}
		cases = append(cases, syntaxComparison{
			name: "formatter-adapter/" + calendar.kind + "/" + calendar.style, locale: "en",
			pattern: "{when, " + calendar.kind + suffix + "}", values: intl.Values{"when": when},
			reference:       i18n.Message{Other: "{{call .format .when}}"},
			referenceValues: map[string]any{"when": when, "format": calendar.format}, want: calendar.want,
		})
	}
	return cases
}

// prepare binds both implementations and warms their rendering paths after checking equal output.
func (tc syntaxComparison) prepare(t testing.TB) (intl.Translator, *i18n.Localizer, *i18n.LocalizeConfig) {
	t.Helper()
	source := intl.Define(tc.locale, map[string]string{"message": tc.pattern})
	catalog, err := intl.New(tc.locale, []intl.Source{source}, intl.WithDateTime())
	if err != nil {
		t.Fatal(err)
	}
	translate := catalog.Translations(tc.locale)
	if got, err := catalog.Locale(tc.locale).Format("message", tc.values); err != nil || got != tc.want {
		t.Fatalf(
			"go-intl = %q, %v; want %q",
			got,
			err,
			tc.want,
		)
	}
	tag := language.MustParse(tc.locale)
	bundle := i18n.NewBundle(tag)
	reference := tc.reference
	reference.ID = "message"
	// ICU falls back to other for missing categories; fill these to avoid a go-i18n fallback error.
	if tc.count != nil {
		for _, form := range []*string{&reference.Zero, &reference.One, &reference.Two, &reference.Few, &reference.Many} {
			if *form == "" {
				*form = reference.Other
			}
		}
	}
	bundle.MustAddMessages(tag, &reference)
	localizer := i18n.NewLocalizer(bundle, tc.locale)
	config := &i18n.LocalizeConfig{MessageID: "message", PluralCount: tc.count}
	if tc.referenceValues != nil {
		config.TemplateData = tc.referenceValues
	}
	if got, err := localizer.Localize(config); err != nil || got != tc.want {
		t.Fatalf(
			"go-i18n = %q, %v; want %q",
			got,
			err,
			tc.want,
		)
	}
	return translate, localizer, config
}

// TestSyntaxComparisonFixtures checks all paired outputs even when benchmarks are not requested.
func TestSyntaxComparisonFixtures(t *testing.T) {
	for _, tc := range syntaxComparisons() {
		t.Run(tc.name, func(t *testing.T) {
			tc.prepare(t)
		})
	}
}

// BenchmarkSyntaxComparison compares warmed public APIs with prepared maps and configurations.
// Use -benchmem to report ns/op, B/op and allocs/op; setup, parsing and validation are excluded.
// Adapter callbacks run inside the timed loop; no rendered or formatted output is precomputed.
func BenchmarkSyntaxComparison(b *testing.B) {
	for _, tc := range syntaxComparisons() {
		b.Run(tc.name, func(b *testing.B) {
			translate, localizer, config := tc.prepare(b)
			b.Run("go-intl", func(b *testing.B) {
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
			b.Run("go-i18n", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					localizer.MustLocalize(config)
				}
			})
		})
	}
}
