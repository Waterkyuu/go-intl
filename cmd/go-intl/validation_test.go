package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestCheckArguments exercises base selection and aggregates failures across files and namespaces.
func TestCheckArguments(t *testing.T) {
	for _, layout := range []string{"files", "namespaces"} {
		t.Run(layout, func(t *testing.T) {
			dir := t.TempDir()
			baseName, targetName, extraName := "en.json", "fr.json", "extra/en.json"
			prefix := ""
			if layout == "namespaces" {
				baseName, targetName, extraName = "en/auth.json", "fr/auth.json", "en/common.json"
				prefix = "auth."
			}
			base := putFixture(t, dir, baseName, `{
				"hello":"Hello {name}", "total":"Total {n, number}",
				"details":"Click <link>details</link>", "title":"Title"
			}`)
			target := putFixture(t, dir, targetName, `{
				"hello":"Bonjour {username}", "total":"Total {n, date}", "details":"Details"
			}`)
			extra := putFixture(t, dir, extraName, `{"extra":"Extra {value}"}`)
			want := []string{
				`fr: key "` + prefix + `details": missing rich-text tag "link"`,
			}
			if layout == "files" {
				want = append(want, `fr: missing "extra"`)
			}
			want = append(want,
				`fr: key "`+prefix+`hello": missing argument "name"`,
				`fr: key "`+prefix+`hello": unexpected argument "username"`,
				`fr: missing "`+prefix+`title"`,
				`fr: key "`+prefix+`total": argument "n": expected number, got date/time`,
			)
			if layout == "namespaces" {
				want = append(want, `fr: missing "common.extra"`)
			}
			var out bytes.Buffer
			err := run([]string{"check", "-layout", layout, "-base", base, target, extra, base, target}, &out)
			if err == nil || err.Error() != strings.Join(want, "\n") || out.Len() != 0 {
				t.Fatalf("check got %v, stdout %q; want %s", err, out.String(), strings.Join(want, "\n"))
			}
		})
	}
}

// TestCheckCompatibleArguments permits locale-specific structure while validating every target.
func TestCheckCompatibleArguments(t *testing.T) {
	dir := t.TempDir()
	base := putFixture(t, dir, "en.json", `{
		"hello":"<b>{name}</b> {n, plural, one {# item} other {# items}}",
		"when":"{when, date, short}", "empty":""
	}`)
	target := putFixture(t, dir, "fr.json", `{
		"hello":"{n, number, integer} <b>{name} {name}</b>",
		"when":"{when, time, long}", "empty":"", "extra":"{extra}"
	}`)
	var out bytes.Buffer
	if err := run([]string{"check", "-base", base, target}, &out); err != nil || out.Len() != 0 {
		t.Fatalf("compatible check got %v, stdout %q", err, out.String())
	}
	other := putFixture(t, dir, "de.json", `{"hello":"Hallo", "when":"{when, time}", "empty":""}`)
	if err := run([]string{"check", "-base", base, target, other}, &out); err == nil ||
		!strings.Contains(err.Error(), `de: key "hello": missing rich-text tag "b"`) {
		t.Fatalf("second target was not validated: %v", err)
	}
	// Reversing the explicit reference must reverse the expected value families.
	date := putFixture(t, dir, "es.json", `{"value":"{x, date}"}`)
	number := putFixture(t, dir, "it.json", `{"value":"{x, number}"}`)
	if err := run([]string{"check", "-base", date, number}, &out); err == nil ||
		err.Error() != `it: key "value": argument "x": expected date/time, got number` {
		t.Fatalf("-base did not select the contract: %v", err)
	}
}
