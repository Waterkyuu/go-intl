package intl

import (
	"bytes"
	"testing"
	"time"
)

// TestTimeZoneNames loads the same compiled messages with both zone policies.
// The nested clock must honor the loader's options and the instant's actual offset.
func TestTimeZoneNames(t *testing.T) {
	sources := []Source{Define("en", map[string]string{
		"event": "{v, date, short} {v, time, short} {n, plural, other {{v, time, long} / {v, time, full}}}",
	})}
	base, err := New("en", sources)
	if err != nil {
		t.Fatal(err)
	}
	var data bytes.Buffer
	if err := base.WriteCompiled(&data); err != nil {
		t.Fatal(err)
	}
	compiled := base.compiledData()
	ny := calendarLocation(t)
	for _, tc := range []struct {
		// when is the local clock value including its time zone.
		when time.Time
		// date is the expected short calendar date.
		date string
		// offsets gives the default short and full zone fields.
		offsets [2]string
		// names gives the requested short and full zone fields.
		names [2]string
	}{
		{time.Date(2026, 1, 2, 3, 4, 5, 0, ny), "1/2/26", [2]string{"GMT-5", "GMT-05:00"}, [2]string{"EST", "Eastern Standard Time"}},
		{time.Date(2026, 7, 2, 3, 4, 5, 0, ny), "7/2/26", [2]string{"GMT-4", "GMT-04:00"}, [2]string{"EDT", "Eastern Daylight Time"}},
		{time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("CUSTOM", 19800)), "1/2/26", [2]string{"GMT+5:30", "GMT+05:30"}, [2]string{"CUSTOM", "CUSTOM"}},
		{time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), "1/2/26", [2]string{"GMT", "GMT"}, [2]string{"UTC", "UTC"}},
	} {
		for _, named := range []bool{false, true} {
			var opts []Option
			zones := tc.offsets
			if named {
				opts = append(opts, WithTimeZoneNames())
				zones = tc.names
			}
			for name, load := range map[string]func() (*Catalog, error){
				"New":          func() (*Catalog, error) { return New("en", sources, opts...) },
				"NewCompiled":  func() (*Catalog, error) { return NewCompiled(compiled, opts...) },
				"LoadCompiled": func() (*Catalog, error) { return LoadCompiled(data.Bytes(), opts...) },
			} {
				c, err := load()
				if err != nil {
					t.Fatal(err)
				}
				en := c.Locale("en")
				long, full := "3:04:05\u202fAM "+zones[0], "3:04:05\u202fAM "+zones[1]
				want := tc.date + " 3:04\u202fAM " + long + " / " + full
				if got := en.Text("event", Values{"v": tc.when, "n": 2}); got != want {
					t.Errorf("%s event = %q, want %q", name, got, want)
				}
				for style, expected := range map[DateStyle]string{Long: long, Full: full} {
					if got := en.Time(tc.when, style); got != expected {
						t.Errorf("%s %s = %q, want %q", name, style, got, expected)
					}
				}
			}
		}
	}
}

// TestQuotedDateTime confirms that literal text and standalone dates need no option.
func TestQuotedDateTime(t *testing.T) {
	source := Define("en", map[string]string{"example": "'{v, date}'"})
	c, err := New("en", []Source{source})
	if err != nil {
		t.Fatal(err)
	}
	if c.locales[0].zones != nil {
		t.Fatal("unexpected time zone resolver for a literal")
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
	catalog, err := New("fr", sources)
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

// TestRegionalCalendarTags guards the CLDR likely-script mapping for language
// and region pairs. Dropping the region first selects a different calendar.
func TestRegionalCalendarTags(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for _, tc := range []struct {
		// tag omits the default script for the region.
		tag string
		// date is the published regional short date.
		date string
		// clock is the published regional short time.
		clock string
	}{
		{"zh-HK", "2/1/2026", "上午3:04"},
		{"zh-SG", "02/01/26", "上午3:04"},
		{"zh-MY", "2026/1/2", "上午3:04"},
		{"zh-Hant", "2026/1/2", "凌晨3:04"},
		{"zh", "2026/1/2", "03:04"},
	} {
		source := Define(tc.tag, map[string]string{"event": "{v, date, short} {v, time, short}"})
		catalog, err := New(tc.tag, []Source{source})
		if err != nil {
			t.Fatal(err)
		}
		l := catalog.Locale(tc.tag)
		if got := l.Text("event", Values{"v": when}); got != tc.date+" "+tc.clock {
			t.Errorf("%s event = %q, want %s %s", tc.tag, got, tc.date, tc.clock)
		}
	}
}
