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

// calendarFixtures reads fixed CLDR answers without invoking the production generator.
func calendarFixtures(t *testing.T, filename string) [][]string {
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
	return rows
}

// TestCalendarDates checks four Gregorian widths in winter and summer for all published locales.
func TestCalendarDates(t *testing.T) {
	rows := calendarFixtures(t, "dates.csv")
	if len(rows) != 767 || len(rows[0]) != 9 {
		t.Fatal("expected header and 766 date rows")
	}
	days := []time.Time{
		time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC),
	}
	styles := []DateStyle{Short, Medium, Long, Full}
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		tag := row[0]
		if seen[tag] {
			t.Fatalf("duplicate locale %s", tag)
		}
		seen[tag] = true
		catalog, err := New(tag, []Source{Define(tag, nil)})
		if err != nil {
			t.Fatal(err)
		}
		locale := catalog.Locale(tag)
		for i, day := range days {
			for j, style := range styles {
				want := row[1+i*len(styles)+j]
				if got := locale.Date(day, style); got != want {
					t.Errorf("%s %s %s = %q, want %q", tag, day, style, got, want)
				}
			}
		}
	}
	t.Logf("checked %d Gregorian dates in %d locales", len(seen)*len(styles)*len(days), len(seen))
}

// calendarCatalogs builds independent standalone, configured, and precompiled views.
func calendarCatalogs(t *testing.T, rows [][]string) (*Catalog, []translationTestCatalog) {
	t.Helper()
	locales := map[string]bool{}
	seen := map[string]bool{}
	patterns := map[string]string{}
	for _, row := range rows {
		id := strings.Join(row[:4], "/")
		if seen[id] {
			t.Fatalf("duplicate %s", id)
		}
		seen[id] = true
		kind, width := row[2], row[3]
		if kind != "date" && kind != "time" || !slices.Contains(dateStyles[:], width) || row[8] == "" {
			t.Fatalf("invalid %s", id)
		}
		patterns[kind+"."+width] = "{when, " + kind + ", " + width + "}"
		locales[row[0]] = true
	}
	if len(locales) != 135 || len(patterns) != 8 {
		t.Fatalf("got %d locales and %d patterns", len(locales), len(patterns))
	}
	sources := make([]Source, 0, len(locales))
	empty := make([]Source, 0, len(locales))
	for _, tag := range slices.Sorted(maps.Keys(locales)) {
		sources = append(sources, Define(tag, patterns))
		empty = append(empty, Define(tag, nil))
	}
	plain, err := New("ak", empty)
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := New("ak", sources, WithDateTime())
	if err != nil {
		t.Fatal(err)
	}
	return plain, translationTestCatalogs(t, catalog)
}

// TestCalendarCLDR527 replays every original difference through five entry points.
func TestCalendarCLDR527(t *testing.T) {
	rows := calendarFixtures(t, "calendar.csv")
	if len(rows) != 528 || len(rows[0]) != 10 || rows[0][8] != "cldr_48.2" {
		t.Fatal("expected header and 527 CLDR observations")
	}
	location, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	plain, loaders := calendarCatalogs(t, rows[1:])
	catalog := loaders[0].catalog
	for _, row := range rows[1:] {
		id := strings.Join(row[:4], "/")
		tag, kind, width, want := row[0], row[2], row[3], row[8]
		when, err := time.ParseInLocation(time.RFC3339, row[1], location)
		if err != nil || when.Location() != location {
			t.Fatalf("%s: expected a New York instant, got %v, %v", id, when, err)
		}
		for _, view := range []*Catalog{plain, catalog} {
			locale := view.Locale(tag)
			format := locale.Date
			if kind == "time" {
				format = locale.Time
			}
			if got := format(when, DateStyle(width)); got != want {
				t.Errorf("%s helper (prebound=%t) = %q, want %q", id, view == catalog, got, want)
			}
		}
		for _, loader := range loaders {
			got, err := loader.catalog.Locale(tag).Format(kind+"."+width, Values{"when": when})
			if err != nil || got != want {
				t.Errorf("%s %s = %q, %v, want %q", id, loader.name, got, err, want)
			}
		}
	}
	t.Logf("checked %d CLDR cases with two helpers and %d catalog loaders", len(rows)-1, len(loaders))
}
