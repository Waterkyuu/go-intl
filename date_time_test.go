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
