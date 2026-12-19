package intl

import (
	"testing"
	"time"
	_ "time/tzdata"
)

// BenchmarkParallelTime measures concurrent full-time translations with one shared
// locale or a rotating set of locales. All workers read the same two instants.
func BenchmarkParallelTime(b *testing.B) {
	location, err := time.LoadLocation("America/New_York")
	if err != nil {
		b.Fatal(err)
	}
	values := [2]Values{
		{"when": time.Date(2026, 1, 2, 3, 4, 5, 0, location)},
		{"when": time.Date(2026, 7, 2, 3, 4, 5, 0, location)},
	}
	tags := []string{
		"en",
		"fr",
		"de",
		"es",
		"ar",
		"fi",
		"hi",
		"it",
		"ja",
		"ko",
		"nl",
		"pl",
		"pt",
		"ru",
		"th",
		"zh-Hant",
	}
	sources := make([]Source, len(tags))
	for i, tag := range tags {
		sources[i] = Define(tag, map[string]string{"clock": "{when, time, full}"})
	}
	catalog, err := New("en", sources, WithTimeZoneNames())
	if err != nil {
		b.Fatal(err)
	}
	translations := make([]Translator, len(tags))
	for i, tag := range tags {
		translations[i] = catalog.Translations(tag)
	}
	for _, name := range []string{"hot", "spread"} {
		b.Run(name, func(b *testing.B) {
			active := translations
			if name == "hot" {
				active = active[:1]
			}
			b.ReportAllocs()
			b.RunParallel(func(pb *testing.PB) {
				i, season := 0, 0
				for pb.Next() {
					active[i]("clock", values[season])
					i++
					if i == len(active) {
						i = 0
						season ^= 1
					}
				}
			})
		})
	}
}
