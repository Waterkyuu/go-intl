package intl

import (
	"encoding/csv"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"
)

// cldrFixtures reads frozen CLDR answers without invoking the production generator.
func cldrFixtures(t *testing.T, filename string, count int, header string) [][]string {
	t.Helper()
	file, err := os.Open("internal/cldrtext/testdata/" + filename)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != count+1 || !slices.Equal(rows[0], strings.Split(header, ",")) {
		t.Fatalf("%s: expected header %q and %d records, got %d total rows", filename, header, count, len(rows))
	}
	return rows[1:]
}

// calendarLocation uses IANA rules so winter and summer exercise different zone names.
func calendarLocation(t *testing.T) *time.Location {
	t.Helper()
	location, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	return location
}

// calendarWidths follows the fixture columns, independently of the runtime width IDs.
var calendarWidths = []DateStyle{Short, Medium, Long, Full}

// calendarAnswers loads eight expected strings per published locale.
func calendarAnswers(t *testing.T, filename string) map[string][]string {
	t.Helper()
	rows := cldrFixtures(
		t,
		filename,
		766,
		"locale,jan_short,jan_medium,jan_long,jan_full,jul_short,jul_medium,jul_long,jul_full",
	)
	answers := make(map[string][]string, len(rows))
	for _, row := range rows {
		tag := row[0]
		if tag == "" || answers[tag] != nil || slices.Contains(row[1:], "") {
			t.Fatalf("%s: missing answer or invalid locale %q", filename, tag)
		}
		answers[tag] = row[1:]
	}
	return answers
}

// calendarViews shares one standalone catalog and three message loaders across related cases.
type calendarViews struct {
	// plain exercises standalone helpers without message programs.
	plain *Catalog
	// loaders starts with the runtime catalog, followed by both compiled formats.
	loaders []translationTestCatalog
}

// calendarCatalogs builds the same eight message patterns for every supplied tag.
func calendarCatalogs(t *testing.T, tags []string) calendarViews {
	t.Helper()
	patterns := map[string]string{}
	for _, kind := range []string{"date", "time"} {
		for _, width := range calendarWidths {
			patterns[kind+"."+string(width)] = "{when, " + kind + ", " + string(width) + "}"
		}
	}
	sources := make([]Source, 0, len(tags))
	empty := make([]Source, 0, len(tags))
	for _, tag := range tags {
		sources = append(sources, Define(tag, patterns))
		empty = append(empty, Define(tag, nil))
	}
	plain, err := New(tags[0], empty, WithTimeZoneNames())
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := New(tags[0], sources, WithTimeZoneNames())
	if err != nil {
		t.Fatal(err)
	}
	return calendarViews{plain: plain, loaders: translationTestCatalogs(t, catalog, WithTimeZoneNames())}
}

// calendarCase describes a single CLDR expectation shared by all five entry points.
type calendarCase struct {
	// tag is the requested locale, possibly without its default script.
	tag string
	// when preserves the sample's civil time and IANA location.
	when time.Time
	// kind selects the date or time formatter.
	kind string
	// width selects the published pattern length.
	width DateStyle
	// want is the exact UTF-8 answer, including spaces and direction marks.
	want string
}

// check compares every entry point to the independent answer, never to another formatter.
func (views calendarViews) check(t *testing.T, tc calendarCase) {
	t.Helper()
	bound := views.loaders[0].catalog
	for _, view := range []*Catalog{views.plain, bound} {
		locale := view.Locale(tc.tag)
		format := locale.Date
		if tc.kind == "time" {
			format = locale.Time
		}
		if got := format(tc.when, tc.width); got != tc.want {
			t.Errorf("%s %s %s %s helper (messages=%t) = %q, want %q",
				tc.tag, tc.when, tc.kind, tc.width, view == bound, got, tc.want)
		}
	}
	for _, loader := range views.loaders {
		key := tc.kind + "." + string(tc.width)
		got, err := loader.catalog.Locale(tc.tag).Format(key, Values{"when": tc.when})
		if err != nil || got != tc.want {
			t.Errorf("%s %s %s %s = %q, %v, want %q", tc.tag, tc.when, key, loader.name, got, err, tc.want)
		}
	}
}

// checkMatrix isolates each tag so the catalog matcher cannot substitute a sibling locale.
func checkMatrix(t *testing.T, kind string, answers map[string][]string) {
	t.Helper()
	location := calendarLocation(t)
	instants := []time.Time{
		time.Date(2026, time.January, 2, 3, 4, 5, 0, location),
		time.Date(2026, time.July, 18, 20, 25, 38, 0, location),
	}
	for _, tag := range slices.Sorted(maps.Keys(answers)) {
		views := calendarCatalogs(t, []string{tag})
		for i, when := range instants {
			for j, width := range calendarWidths {
				views.check(t, calendarCase{
					tag: tag, when: when, kind: kind, width: width,
					want: answers[tag][i*len(calendarWidths)+j],
				})
			}
		}
	}
	t.Logf("checked %d %s cases in %d locales through five entry points",
		len(answers)*len(instants)*len(calendarWidths), kind, len(answers))
}

// TestCalendarDates checks Gregorian date patterns in every published locale.
func TestCalendarDates(t *testing.T) {
	checkMatrix(t, "date", calendarAnswers(t, "dates.csv"))
}

// TestCalendarTimes checks winter and summer clock patterns in every published locale.
func TestCalendarTimes(t *testing.T) {
	checkMatrix(t, "time", calendarAnswers(t, "times.csv"))
}

// TestCalendarRegions checks scriptless tags against the expanded locales' frozen
// answers, so two equally incorrect runtime lookups cannot mask a regression.
func TestCalendarRegions(t *testing.T) {
	pairs := cldrFixtures(t, "regions.csv", 24, "region,expanded")
	for _, kind := range []string{"date", "time"} {
		published := calendarAnswers(t, kind+"s.csv")
		regional := make(map[string][]string, len(pairs))
		for _, pair := range pairs {
			short, expanded := pair[0], pair[1]
			parts := strings.Split(expanded, "-")
			if len(parts) != 3 || short != parts[0]+"-"+parts[2] || regional[short] != nil ||
				published[short] != nil || published[expanded] == nil {
				t.Fatalf("invalid or duplicate regional mapping %q", pair)
			}
			regional[short] = published[expanded]
		}
		checkMatrix(t, kind, regional)
	}
}

// TestCalendarTransitions takes UTC inputs to distinguish both occurrences
// of a repeated local hour and to catch accidental formatting in UTC.
func TestCalendarTransitions(t *testing.T) {
	location := calendarLocation(t)
	views := calendarCatalogs(t, []string{"en"})
	for _, tc := range []struct {
		// utc identifies an unambiguous instant on either side of a boundary.
		utc string
		// date is the local day in New York.
		date string
		// clock includes the specific name for the offset at that instant.
		clock string
	}{
		{"2024-03-01T04:59:59Z", "February 29, 2024", "11:59:59\u202fPM Eastern Standard Time"},
		{"2024-03-01T05:00:00Z", "March 1, 2024", "12:00:00\u202fAM Eastern Standard Time"},
		{"2026-01-01T04:59:59Z", "December 31, 2025", "11:59:59\u202fPM Eastern Standard Time"},
		{"2026-01-01T05:00:00Z", "January 1, 2026", "12:00:00\u202fAM Eastern Standard Time"},
		{"2026-03-08T06:59:59Z", "March 8, 2026", "1:59:59\u202fAM Eastern Standard Time"},
		{"2026-03-08T07:00:00Z", "March 8, 2026", "3:00:00\u202fAM Eastern Daylight Time"},
		{"2026-11-01T05:30:00Z", "November 1, 2026", "1:30:00\u202fAM Eastern Daylight Time"},
		{"2026-11-01T06:30:00Z", "November 1, 2026", "1:30:00\u202fAM Eastern Standard Time"},
	} {
		instant, err := time.Parse(time.RFC3339, tc.utc)
		if err != nil {
			t.Fatal(err)
		}
		when := instant.In(location)
		views.check(t, calendarCase{tag: "en", when: when, kind: "date", width: Long, want: tc.date})
		views.check(t, calendarCase{tag: "en", when: when, kind: "time", width: Full, want: tc.clock})
	}
}

// TestCalendarCLDR527 replays every original difference through five entry points.
func TestCalendarCLDR527(t *testing.T) {
	rows := cldrFixtures(
		t,
		"calendar.csv",
		527,
		"locale,instant,kind,width,pattern,numbering_system,golocales_v0.2.0,go_intl_ee0f08c,cldr_48.2,matched_before",
	)
	location := calendarLocation(t)
	locales := map[string]bool{}
	seen := map[string]bool{}
	patterns := map[string]bool{}
	var cases []calendarCase
	for _, row := range rows {
		id := strings.Join(row[:4], "/")
		tag, kind, width := row[0], row[2], DateStyle(row[3])
		if seen[id] || kind != "date" && kind != "time" || !slices.Contains(calendarWidths, width) || row[8] == "" {
			t.Fatalf("invalid or duplicate case %s", id)
		}
		seen[id] = true
		locales[tag] = true
		patterns[kind+"."+string(width)] = true
		when, err := time.ParseInLocation(time.RFC3339, row[1], location)
		if err != nil || when.Location() != location {
			t.Fatalf("%s: expected a New York instant, got %v, %v", id, when, err)
		}
		cases = append(cases, calendarCase{tag: tag, when: when, kind: kind, width: width, want: row[8]})
	}
	if len(locales) != 135 || len(patterns) != 8 {
		t.Fatalf("got %d locales and %d patterns", len(locales), len(patterns))
	}
	views := calendarCatalogs(t, slices.Sorted(maps.Keys(locales)))
	for _, tc := range cases {
		views.check(t, tc)
	}
	t.Logf("checked %d CLDR cases through five entry points", len(cases))
}
