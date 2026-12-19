package intl

import (
	"strconv"
	"strings"
	"time"

	"github.com/waterkyuu/go-intl/internal/cldrtext"
)

// List joins items using the selected locale's long CLDR conjunction patterns.
// Items are copied verbatim, including empty strings. The patterns use static
// conjunctions and do not adapt to the pronunciation of the following item.
func (l Locale) List(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	}
	table := cldrtext.For(l.Tag())
	if len(items) == 2 {
		separator, suffix := table.ListParts(0)
		return items[0] + separator + items[1] + suffix
	}
	start, afterStart := table.ListParts(1)
	middle, afterMiddle := table.ListParts(2)
	end, afterEnd := table.ListParts(3)
	n := len(start) + len(afterStart) + (len(items)-3)*(len(middle)+len(afterMiddle)) + len(end) + len(afterEnd)
	for _, item := range items {
		n += len(item)
	}
	var text strings.Builder
	text.Grow(n)
	text.WriteString(items[0])
	text.WriteString(start)
	text.WriteString(items[1])
	text.WriteString(afterStart)
	for _, item := range items[2 : len(items)-1] {
		text.WriteString(middle)
		text.WriteString(item)
		text.WriteString(afterMiddle)
	}
	text.WriteString(end)
	text.WriteString(items[len(items)-1])
	text.WriteString(afterEnd)
	return text.String()
}

// relativeSeconds orders units from seconds through years as in the CLDR rows.
// A month is one twelfth of a 365-day year.
var relativeSeconds = [...]uint64{1, 60, 3600, 86400, 7 * 86400, 365 * 86400 / 12, 365 * 86400}

// RelativeTime describes target relative to reference using the largest elapsed
// unit from seconds to years. It rounds to the nearest integer with ties toward
// the future. Days are 24 hours and months are one twelfth of a 365-day year.
func (l Locale) RelativeTime(target, reference time.Time) string {
	// Compare wall clocks even when only one input carries a monotonic reading.
	past := target.Round(0).Before(reference)
	if past {
		target, reference = reference, target
	}
	seconds := uint64(target.Unix()) - uint64(reference.Unix())
	nanos := target.Nanosecond() - reference.Nanosecond()
	if nanos < 0 {
		seconds--
		nanos += 1e9
	}
	unit := len(relativeSeconds) - 1
	for unit > 0 && seconds < relativeSeconds[unit] {
		unit--
	}
	// Only the remainder needs nanosecond precision, even across millennia.
	width := relativeSeconds[unit]
	count := seconds / width
	remainder := seconds%width*1e9 + uint64(nanos)
	half := width * 500000000
	if remainder > half || (remainder == half && !past) {
		count++
	}
	d := &l.catalog.locales[l.chain[0]]
	table := cldrtext.For(d.tag)
	if count == 0 && table.Now() != "" {
		return table.Now()
	}
	pattern := table.Relative(unit, past, d.rules.Cardinal(count))
	// Some forms, such as Arabic duals, include the count in the word itself.
	before, after, hasNumber := strings.Cut(pattern, "{0}")
	if !hasNumber {
		return pattern
	}
	return before + d.numbers.Text(strconv.FormatUint(count, 10), cldrtext.Decimal) + after
}
