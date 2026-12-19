package intl

import (
	"testing"
	"time"
)

// BenchmarkNumeric compares public entry points after locale selection.
func BenchmarkNumeric(b *testing.B) {
	for _, tag := range []string{"en", "ar-EG", "ru"} {
		source := Define(tag, map[string]string{
			"cardinal": "{n, plural, one {one} few {few} many {many} other {other}}",
			"ordinal":  "{n, selectordinal, one {one} two {two} few {few} other {other}}",
			"pound":    "{n, plural, other {# files}}",
		})
		c, err := New(tag, []Source{source})
		if err != nil {
			b.Fatal(err)
		}
		l, tr := c.Locale(tag), c.Translations(tag)
		ref, target := time.Unix(0, 0), time.Unix(3*3600, 0)
		values := Values{"n": 12343}
		b.Run(tag+"/decimal", func(b *testing.B) {
			for b.Loop() {
				l.Number(-1234567.875)
			}
		})
		b.Run(tag+"/percent", func(b *testing.B) {
			for b.Loop() {
				l.Percent(0.375)
			}
		})
		b.Run(tag+"/relative", func(b *testing.B) {
			for b.Loop() {
				l.RelativeTime(target, ref)
			}
		})
		for _, key := range []string{"cardinal", "ordinal", "pound"} {
			b.Run(tag+"/"+key, func(b *testing.B) {
				for b.Loop() {
					tr(key, values)
				}
			})
		}
	}
}
