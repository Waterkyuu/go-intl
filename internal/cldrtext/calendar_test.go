package cldrtext

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"
	"unicode/utf8"

	"golang.org/x/text/language"
)

// TestCalendarNames checks names that require inheritance, context, or era selection.
func TestCalendarNames(t *testing.T) {
	v := time.Date(2026, time.January, 2, 0, 4, 5, 0, time.UTC)
	for _, tc := range []struct {
		// tag selects a calendar through the public locale parser.
		tag string
		// width is the message instruction's width ID.
		width int
		// want is independent of the generated tables.
		want string
	}{
		// The Afar translation is unconfirmed. Published CLDR inherits the root month.
		{tag: "aa", width: 2, want: "2026 M01 2"},
		{tag: "ak", width: 0, want: "2, Ɔpɛpɔn, 2026"},
		{tag: "ann", width: 2, want: "2026 M01 2"},
		{tag: "fr", width: 2, want: "2 janvier 2026"},
		{tag: "fi", width: 3, want: "perjantai 2. tammikuuta 2026"},
		{tag: "th", width: 2, want: "2 มกราคม ค.ศ. 2026"},
		{tag: "es", width: 2, want: "2 de enero de 2026"},
		{tag: "und", width: 1, want: "2026-01-02"},
		{tag: "en-US-u-nu-latn", width: 0, want: "Jan 2, 2026"},
	} {
		if got := CalendarFor(language.MustParse(tc.tag)).Date(v, tc.width); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.tag, got, tc.want)
		}
	}
}

// TestCalendarTimes checks day period boundaries, local clock time and custom zones.
func TestCalendarTimes(t *testing.T) {
	en := CalendarFor(language.English)
	zh := CalendarFor(language.TraditionalChinese)
	for h, want := range map[int]string{0: "凌晨12:04", 5: "清晨5:04", 8: "上午8:04", 12: "中午12:04", 13: "下午1:04", 19: "晚上7:04"} {
		v := time.Date(2026, 1, 2, h, 4, 5, 0, time.UTC)
		if got := zh.Time(v, 1, ZoneName); got != want {
			t.Errorf("hour %d = %q, want %q", h, got, want)
		}
	}
	for h, want := range map[int]string{0: "12:04\u202fAM", 12: "12:04\u202fPM", 23: "11:04\u202fPM"} {
		v := time.Date(2026, 1, 2, h, 4, 5, 0, time.UTC)
		if got := en.Time(v, 1, ZoneName); got != want {
			t.Errorf("hour %d = %q, want %q", h, got, want)
		}
	}
	zone := strings.Repeat("custom", 30)
	v := time.Date(2026, 1, 2, 23, 4, 5, 0, time.FixedZone(zone, -9*3600))
	if got := en.Time(v, 3, ZoneName); got != "11:04:05\u202fPM "+zone {
		t.Fatalf("long custom zone = %q", got)
	}
	// Australian English retains the lowercase markers from its CLDR parent.
	if got := CalendarFor(language.MustParse("en-AU")).Time(v, 1, ZoneName); got != "11:04\u202fpm" {
		t.Errorf("Australian English short clock = %q", got)
	}
}

// TestCalendarDST checks the transition from standard to daylight time in a single location.
func TestCalendarDST(t *testing.T) {
	location, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	c := CalendarFor(language.English)
	for h, want := range map[int]string{6: "1:30:00\u202fAM Eastern Standard Time", 7: "3:30:00\u202fAM Eastern Daylight Time"} {
		v := time.Date(2026, 3, 8, h, 30, 0, 0, time.UTC).In(location)
		if got := c.Time(v, 3, ZoneName); got != want {
			t.Errorf("UTC hour %d = %q, want %q", h, got, want)
		}
	}
}

// locations restores the sorted list only in tests and benchmarks.
var locations = strings.Split(locationText, "\x00")

// TestGeneratedCalendars exercises every emitted row, width and time zone name reference.
func TestGeneratedCalendars(t *testing.T) {
	if !slices.IsSorted(calendarTags[:]) || !slices.IsSorted(locations) {
		t.Fatal("calendar indexes must be sorted")
	}
	v := time.Date(2024, 2, 29, 23, 59, 59, 0, time.FixedZone("America/New_York", -5*3600))
	for i, name := range calendarTags {
		c := Calendar(i)
		for width := range 4 {
			for _, got := range []string{c.Date(v, width), c.Time(v, width, ZoneName)} {
				if got == "" || !utf8.ValidString(got) || strings.Contains(got, "↑↑↑") || strings.Contains(got, "∅∅∅") {
					t.Errorf("invalid %s width %d = %q", name, width, got)
				}
			}
		}
	}
	for _, span := range zoneSpans {
		start := span >> 8
		if !utf8.ValidString(zoneText[start : start+(span&255)]) {
			t.Fatalf("invalid zone name span %d", span)
		}
	}
}

// TestZoneNameMatrix freezes all 2,626,812 lookups from the dense CLDR 48.2 tables
// at 993d7a1, including empty names. Review changes against Unicode on upgrades.
func TestZoneNameMatrix(t *testing.T) {
	// want covers sorted tags and locations, then short/full and standard/daylight.
	const want = "5618416f78456cb7aef6160e13219799786833db58b530a18f2f5a878b7a052e"
	h := sha256.New()
	var scratch [256]byte
	for i, tag := range calendarTags {
		_, _ = fmt.Fprintln(h, tag)
		for _, loc := range locations {
			_, _ = fmt.Fprintln(h, loc)
			idx, ok := zoneIndex(loc)
			if !ok {
				t.Fatalf("missing location %s", loc)
			}
			for _, full := range []bool{false, true} {
				for dst := range uint16(2) {
					prefix, suffix := Calendar(i).nameParts(idx+dst, full)
					name := append(scratch[:2], prefix...)
					name = append(name, suffix...)
					binary.LittleEndian.PutUint16(name, uint16(len(name)-2))
					h.Write(name)
				}
			}
		}
	}
	if got := fmt.Sprintf("%x", h.Sum(nil)); got != want {
		t.Fatalf("localized zone names differ from dense reference: %s", got)
	}
}

// TestCalendarMonthNames covers every month, including the last day of a leap February.
func TestCalendarMonthNames(t *testing.T) {
	fr := CalendarFor(language.French)
	haw := CalendarFor(language.MustParse("haw"))
	months := []string{
		"janvier", "février", "mars", "avril", "mai", "juin",
		"juillet", "août", "septembre", "octobre", "novembre", "décembre",
	}
	roman := []string{"i", "ii", "iii", "iv", "v", "vi", "vii", "viii", "ix", "x", "xi", "xii"}
	for i, name := range months {
		v := time.Date(2024, time.Month(i+1), 29, 0, 0, 0, 0, time.UTC)
		if got, want := fr.Date(v, 2), "29 "+name+" 2024"; got != want {
			t.Errorf("%v long = %q, want %q", v, got, want)
		}
		if got, want := haw.Date(v, 1), "29/"+roman[i]+"/24"; got != want {
			t.Errorf("%v short = %q, want %q", v, got, want)
		}
	}
}

// TestCalendarWeekdays checks Sunday-first indexing across a year boundary.
func TestCalendarWeekdays(t *testing.T) {
	fr := CalendarFor(language.French)
	start := time.Date(2023, 12, 31, 23, 59, 59, 0, time.UTC)
	for i, want := range []string{
		"dimanche 31 décembre 2023", "lundi 1 janvier 2024", "mardi 2 janvier 2024",
		"mercredi 3 janvier 2024", "jeudi 4 janvier 2024", "vendredi 5 janvier 2024", "samedi 6 janvier 2024",
	} {
		if got := fr.Date(start.AddDate(0, 0, i), 3); got != want {
			t.Errorf("weekday %d = %q, want %q", i, got, want)
		}
	}
}

// TestCalendarGMTFallback covers offset signs, fractional hours and the zero pattern.
func TestCalendarGMTFallback(t *testing.T) {
	c := CalendarFor(language.MustParse("yue-Hant"))
	for _, tc := range []struct {
		// seconds is the signed UTC offset.
		seconds int
		// short excludes redundant leading zeros and minutes.
		short string
		// long keeps the padded hour and minute fields.
		long string
	}{
		{seconds: 0, short: "GMT", long: "GMT"},
		{seconds: -5 * 3600, short: "GMT-5", long: "GMT-05:00"},
		{seconds: 5*3600 + 45*60, short: "GMT+5:45", long: "GMT+05:45"},
	} {
		if got := string(c.appendGMT(nil, tc.seconds, false)); got != tc.short {
			t.Errorf("short %d = %q", tc.seconds, got)
		}
		if got := string(c.appendGMT(nil, tc.seconds, true)); got != tc.long {
			t.Errorf("long %d = %q", tc.seconds, got)
		}
	}
}

// TestCalendarZoneNames checks that a blocked parent name falls back to GMT
// and that alternate IANA identifiers select the same localized name.
func TestCalendarZoneNames(t *testing.T) {
	c := CalendarFor(language.BritishEnglish)
	for _, tc := range []struct {
		// zone is the caller's IANA identifier.
		zone string
		// month selects standard or daylight time in New York.
		month time.Month
		// short is the expected zone label in the long clock style.
		short string
		// full is the specific localized zone name.
		full string
	}{
		{"America/New_York", time.January, "GMT-5", "Eastern Standard Time"},
		{"US/Eastern", time.July, "GMT-4", "Eastern Daylight Time"},
		{"Asia/Kolkata", time.January, "GMT+5:30", "India Standard Time"},
		{"Asia/Calcutta", time.January, "GMT+5:30", "India Standard Time"},
		{"Europe/Kyiv", time.January, "EET", "Eastern European Standard Time"},
		{"Europe/Kiev", time.January, "EET", "Eastern European Standard Time"},
	} {
		loc, err := time.LoadLocation(tc.zone)
		if err != nil {
			t.Fatal(err)
		}
		v := time.Date(2026, tc.month, 2, 3, 4, 5, 0, loc)
		for width, want := range map[int]string{2: tc.short, 3: tc.full} {
			if got := c.Time(v, width, ZoneName); got != "03:04:05 "+want {
				t.Errorf("%s width %d = %q, want zone %q", tc.zone, width, got, want)
			}
		}
	}
}

// TestCalendarUnnamedZone preserves numeric offsets from timestamps without
// an IANA identifier, including localized signs and surrounding literals.
func TestCalendarUnnamedZone(t *testing.T) {
	v := time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("", 5*3600+30*60))
	zh := CalendarFor(language.TraditionalChinese)
	fr := CalendarFor(language.French)
	west := time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("", -5*3600))
	for _, lookup := range []ZoneLookup{nil, ZoneName} {
		if got := zh.Time(v, 3, lookup); got != "凌晨3:04:05 [GMT+05:30]" {
			t.Errorf("full clock = %q", got)
		}
		if got := fr.Time(west, 2, lookup); got != "03:04:05 UTC−5" {
			t.Errorf("long clock = %q", got)
		}
	}
}

// TestZoneMisses checks fallback even when a custom key and a known ID collide.
func TestZoneMisses(t *testing.T) {
	if _, ok := zoneIndex(time.UTC.String()); ok {
		t.Fatal("review the built-in UTC shortcut for the new mapping")
	}
	for _, key := range []string{"Custom/Zone00445", "america/New_York", "America/New_York\x00", strings.Repeat("x", 256)} {
		if _, ok := zoneIndex(key); ok {
			t.Fatalf("unexpected match for %q", key)
		}
		v := time.Unix(0, 0).In(time.FixedZone(key, -18000))
		if got := string(CalendarFor(language.English).appendZone(nil, v, true, ZoneName)); got != key {
			t.Fatalf("got %q, want %q", got, key)
		}
	}
}
