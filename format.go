package intl

import (
	"slices"
	"time"

	"github.com/waterkyuu/go-intl/internal/cldrtext"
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

// width uses the compiled message order, with Medium at index zero for unknown styles.
func (s DateStyle) width() int {
	return max(0, slices.Index(dateStyles[:], string(s)))
}

// Date formats a date in the supplied time's location. The default style is Medium.
func (l Locale) Date(value time.Time, style DateStyle) string {
	d := &l.catalog.locales[l.chain[0]]
	return d.dates.Date(value, style.width())
}

// Time formats a clock time in the supplied time's location.
// Zone fields use localized GMT offsets unless WithTimeZoneNames is set.
func (l Locale) Time(value time.Time, style DateStyle) string {
	d := &l.catalog.locales[l.chain[0]]
	return d.dates.FormatTime(value, style.width(), d.zones)
}

// Number uses local digits and grouping, rounding to at most three decimals with ties to even.
func (l Locale) Number(value float64) string {
	return l.catalog.locales[l.chain[0]].numbers.Float(value, cldrtext.Decimal)
}

// Percent rounds a ratio to a whole percentage with ties to even, so 0.25 denotes 25 percent.
func (l Locale) Percent(ratio float64) string {
	return l.catalog.locales[l.chain[0]].numbers.Float(ratio, cldrtext.Percent)
}

// WithTimeZoneNames enables localized short and full zone names for clock fields
// in messages and Locale.Time. The default is a localized numeric GMT offset.
// Supply this option again when loading a compiled catalog.
func WithTimeZoneNames() Option {
	return func(options *catalogOptions) { options.zones = cldrtext.ZoneName }
}

// WithDateTime is a temporary compatibility alias for the migration.
func WithDateTime() Option { return WithTimeZoneNames() }
