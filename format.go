package intl

import (
	"slices"
	"time"

	"github.com/waterkyuu/go-intl/internal/cldrtext"
	"golang.org/x/text/language"
)

// DateStyle selects a locale's CLDR date or time pattern.
type DateStyle string

const (
	// Short selects a compact numeric pattern.
	Short DateStyle = "short"
	// Medium selects the default pattern.
	Medium DateStyle = "medium"
	// Long selects a more descriptive pattern.
	Long DateStyle = "long"
	// Full selects the most detailed pattern.
	Full DateStyle = "full"
)

// WithDateTime enables ICU date and time placeholders in source and compiled catalogs.
// Without it, constructors reject messages containing these placeholders, even in nested branches.
// Standalone Locale.Date and Locale.Time calls work independently of this option.
func WithDateTime() Option {
	return func(options *catalogOptions) {
		options.dates = dateLocale
	}
}

// dateFormatter keeps both calendar entry points behind the catalog option
// so a translation-only executable can discard the formatting tables.
type dateFormatter interface {
	// Date formats a calendar date at the requested width.
	Date(time.Time, int) string
	// Time formats the local clock at the requested width.
	Time(time.Time, int) string
}

// dateLocale binds both message formatters to the language supplying the translation.
func dateLocale(tag language.Tag) dateFormatter {
	return cldrtext.CalendarFor(tag)
}

// width uses the compiled message order, with Medium at index zero for unknown styles.
func (s DateStyle) width() int {
	return max(0, slices.Index(dateStyles[:], string(s)))
}

// Date formats a date in the supplied time's location. The default style is Medium.
func (l Locale) Date(value time.Time, style DateStyle) string {
	d := &l.catalog.locales[l.chain[0]]
	if d.dates != nil {
		return d.dates.Date(value, style.width())
	}
	return cldrtext.CalendarFor(d.tag).Date(value, style.width())
}

// Time formats a clock time in the supplied time's location.
func (l Locale) Time(value time.Time, style DateStyle) string {
	d := &l.catalog.locales[l.chain[0]]
	if d.dates != nil {
		return d.dates.Time(value, style.width())
	}
	return cldrtext.CalendarFor(d.tag).Time(value, style.width())
}

// Number uses local digits and grouping, rounding to at most three decimals with ties to even.
func (l Locale) Number(value float64) string {
	return l.catalog.locales[l.chain[0]].numbers.Float(value, cldrtext.Decimal)
}

// Percent rounds a ratio to a whole percentage with ties to even, so 0.25 denotes 25 percent.
func (l Locale) Percent(ratio float64) string {
	return l.catalog.locales[l.chain[0]].numbers.Float(ratio, cldrtext.Percent)
}
