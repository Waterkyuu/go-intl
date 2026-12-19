package cldrtext

import (
	"testing"
	"time"
	_ "time/tzdata"

	"golang.org/x/text/language"
)

// BenchmarkZoneClock measures a complete clock render with a preselected calendar.
func BenchmarkZoneClock(b *testing.B) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		b.Fatal(err)
	}
	jan := time.Date(2026, 1, 2, 12, 34, 56, 0, ny)
	jul := time.Date(2026, 7, 2, 12, 34, 56, 0, ny)
	for _, tc := range []struct {
		// name describes the location and name form.
		name string
		// tag selects the calendar's language.
		tag string
		// instant carries the location being formatted.
		instant time.Time
		// width selects a short or full zone field.
		width int
	}{
		{"standard", "en", jan, 3}, {"daylight", "fr", jul, 3}, {"short", "en", jul, 2},
		{"GMT", "en-GB", jan, 2}, {"custom", "en", jan.In(time.FixedZone("CUSTOM", 9000)), 3},
		{"UTC", "en", jan.UTC(), 3},
	} {
		b.Run(tc.name, func(b *testing.B) {
			cal := CalendarFor(language.MustParse(tc.tag))
			b.ReportAllocs()
			for b.Loop() {
				cal.Time(tc.instant, tc.width, ZoneName)
			}
		})
	}
	b.Run("offset", func(b *testing.B) {
		cal := CalendarFor(language.English)
		b.ReportAllocs()
		for b.Loop() {
			cal.Time(jan, 3, nil)
		}
	})
	b.Run("spread", func(b *testing.B) {
		times := make([]time.Time, len(locations))
		for i, loc := range locations {
			times[i] = jan.In(time.FixedZone(loc, -18000))
		}
		calendars := make([]Calendar, len(calendarTags))
		for i := range calendars {
			calendars[i] = Calendar(i)
		}
		b.ReportAllocs()
		j, k := 0, 0
		for b.Loop() {
			calendars[j].Time(times[k], 3, ZoneName)
			j = (j + 1) % len(calendars)
			k = (k + 1) % len(times)
		}
	})
}
