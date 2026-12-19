package intl

import (
	"bytes"
	"strings"
	"testing"
)

// TestValidateTranslations covers value families, nested branches and compiler-decoded literals.
func TestValidateTranslations(t *testing.T) {
	tests := []struct {
		// name identifies the compatibility rule under test.
		name string
		// base supplies the reference pattern.
		base string
		// target supplies the translated pattern.
		target string
		// want lists the ordered diagnostic suffixes, or is empty for compatible patterns.
		want string
	}{
		{name: "literal", base: "Hello", target: "Bonjour"},
		{name: "empty literal", base: "Hello", target: ""},
		{name: "order and repetition", base: "{a} {b}", target: "{b} {a} {b}"},
		{name: "renamed", base: "{name}", target: "{username}",
			want: "missing argument \"name\"\nfr: key \"message\": unexpected argument \"username\""},
		{name: "empty parameterized", base: "{name}", target: "", want: `missing argument "name"`},
		{name: "extra argument", base: "Hello", target: "{name}", want: `unexpected argument "name"`},
		{name: "number to date", base: "{n, number}", target: "{n, date}",
			want: `argument "n": expected number, got date/time`},
		{name: "date to number", base: "{n, time}", target: "{n, number}",
			want: `argument "n": expected date/time, got number`},
		{name: "lost numeric formatting", base: "{n, number}", target: "{n}",
			want: `argument "n": expected number, got value`},
		{name: "new typed requirement", base: "{n}", target: "{n, date}",
			want: `argument "n": expected value, got date/time`},
		{name: "number styles", base: "{n, number, integer}", target: "{n, number, percent}"},
		{name: "date styles", base: "{when, date, short}", target: "{when, time, full}"},
		{name: "plural categories", base: "{n, plural, offset:1 one {# item} other {# items}}",
			target: "{n, plural, =0 {None} few {# items} many {# items} other {# items}}"},
		{name: "ordinal and number", base: "{n, selectordinal, other {#th}}", target: "{n, number}"},
		{name: "select and interpolation", base: "{role, select, admin {Admin} other {Guest}}", target: "{role}"},
		{name: "typed interpolation", base: "{n} {n, number}", target: "{n, plural, other {#}}"},
		{name: "multiple typed uses", base: "{n, number} {n, date}", target: "{n, number}",
			want: `argument "n": expected number + date/time, got number`},
		{name: "nested branch argument", base: "{role, select, admin {<b>{name}</b>} other {Guest}}",
			target: "{role, select, admin {<b>Hello</b>} other {Guest}}", want: `missing argument "name"`},
		{name: "extra nested argument", base: "{n, plural, other {#}}",
			target: "{n, plural, one {{extra}} other {#}}", want: `unexpected argument "extra"`},
		{name: "missing tag", base: "Click <link>details</link>", target: "Details",
			want: `missing rich-text tag "link"`},
		{name: "extra tag", base: "Details", target: "<link>Details</link>",
			want: `unexpected rich-text tag "link"`},
		{name: "tag becomes value", base: "<link>Details</link>", target: "{link}",
			want: `argument "link": expected rich-text callback, got value`},
		{name: "nested tags", base: "<b><i>{name}</i></b>", target: "<i><b>{name}</b></i>"},
		{name: "tag and interpolation", base: "<b>{name}</b>{b}", target: "<b>{name}</b>"},
		{name: "quoted syntax", base: "'{fake}' '<link>' {name}", target: "{name}"},
		{name: "self-closing literal", base: "<br/> {name}", target: "{name}"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			catalog, err := New("en",
				[]Source{
					Define("en", map[string]string{"message": tc.base}),
					Define("fr", map[string]string{"message": tc.target}),
				}, WithDateTime())
			if err != nil {
				t.Fatal(err)
			}
			// Construction stays permissive; compatibility checks are explicitly requested.
			if err := catalog.ValidateTranslations(); tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if want := `fr: key "message": ` + tc.want; err == nil || err.Error() != want {
				t.Fatalf("got %v, want %s", err, want)
			}
		})
	}
}

// TestValidateTranslationsCoverage checks explicit coverage, actual default selection and stable aggregation.
func TestValidateTranslationsCoverage(t *testing.T) {
	catalog, err := New("en-GB",
		[]Source{
			Define("fr-CA", map[string]string{"a": "{renamed}"}),
			Define("fr", map[string]string{"a": "{name}", "b": "{n, date}", "extra": "{anything}"}),
			Define("en-GB", map[string]string{"a": "{name}"}),
			Define("en-GB", map[string]string{"b": "{n, number}"}),
			Define("en", map[string]string{"a": "{name}", "b": "{n, number}"}),
		}, WithDateTime())
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		`fr: key "b": argument "n": expected number, got date/time`,
		`fr-CA: key "a": missing argument "name"`,
		`fr-CA: key "a": unexpected argument "renamed"`,
		`fr-CA: missing "b"`,
	}, "\n")
	// Compiled entry points must retain the same checks without reparsing source patterns.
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
	for _, candidate := range []*Catalog{catalog, compiled, binary} {
		if err := candidate.ValidateTranslations(); err == nil || err.Error() != want {
			t.Fatalf("got %v, want %s", err, want)
		}
		if !candidate.Locale("fr-CA").Has("b") {
			t.Fatal("validation changed runtime fallback")
		}
	}
}
