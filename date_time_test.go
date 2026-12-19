package intl

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// TestDateTimeOption checks that all constructors reject unconfigured placeholders
// before a translator could silently fall back to displaying the message key.
func TestDateTimeOption(t *testing.T) {
	for _, pattern := range []string{"{v, date}", "{n, plural, other {{v, time, short}}}"} {
		t.Run(pattern, func(t *testing.T) {
			sources := []Source{Define("en", nil), Define("fr", map[string]string{"event": pattern})}
			c, err := New("en", sources, WithDateTime())
			if err != nil {
				t.Fatal(err)
			}
			var data bytes.Buffer
			if err := c.WriteCompiled(&data); err != nil {
				t.Fatal(err)
			}
			for name, load := range map[string]func() (*Catalog, error){
				"New":          func() (*Catalog, error) { return New("en", sources) },
				"NewCompiled":  func() (*Catalog, error) { return NewCompiled(c.compiledData()) },
				"LoadCompiled": func() (*Catalog, error) { return LoadCompiled(data.Bytes()) },
			} {
				got, err := load()
				if got != nil || err == nil || !strings.Contains(err.Error(), `fr key "event"`) ||
					!strings.Contains(err.Error(), "intl.WithDateTime()") {
					t.Errorf("%s returned %v, %v", name, got, err)
				}
			}
		})
	}
}

// TestQuotedDateTime confirms that literal text and standalone dates need no option.
func TestQuotedDateTime(t *testing.T) {
	source := Define("en", map[string]string{"example": "'{v, date}'"})
	c, err := New("en", []Source{source})
	if err != nil {
		t.Fatal(err)
	}
	if c.locales[0].dates != nil {
		t.Fatal("unexpected date formatter for a literal")
	}
	en := c.Locale("en")
	if got := en.Text("example"); got != "{v, date}" {
		t.Fatalf("quoted date = %q", got)
	}
	if got := en.Date(time.Date(2026, time.May, 4, 0, 0, 0, 0, time.UTC), Short); got != "5/4/26" {
		t.Fatalf("standalone date = %q", got)
	}
}

// TestCalendarFallback checks that a selected date branch uses the language
// supplying the message, even when the requested locale has its own formatter.
func TestCalendarFallback(t *testing.T) {
	sources := []Source{
		Define("fr", map[string]string{"event": "{n, plural, one {{v, date, long}} other {{v, time, short}}}"}),
		Define("en", nil),
	}
	catalog, err := New("fr", sources, WithDateTime())
	if err != nil {
		t.Fatal(err)
	}
	locale := catalog.Locale("en")
	when := time.Date(2026, time.January, 5, 17, 42, 0, 0, time.UTC)
	for n, want := range map[int]string{1: "5 janvier 2026", 2: "17:42"} {
		if got := locale.Text("event", Values{"v": when, "n": n}); got != want {
			t.Errorf("n=%d: got %q, want %q", n, got, want)
		}
	}
	if got := locale.Date(when, DateStyle("unknown")); got != "Jan 5, 2026" {
		t.Errorf("unknown date style = %q", got)
	}
}
