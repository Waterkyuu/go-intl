package cldrtext

import (
	"slices"
	"strings"

	"golang.org/x/text/language"
)

// Form indexes the six relative-time patterns for a single unit and direction.
type Form uint8

const (
	// other is the unconditional fallback.
	other Form = iota
	// zero denotes the zero category.
	zero
	// one denotes the singular category.
	one
	// two denotes the dual category.
	two
	// few denotes the small plural category.
	few
	// many denotes the large plural category.
	many
)

// String returns the ICU selector corresponding to the form.
func (f Form) String() string {
	return [...]string{"other", "zero", "one", "two", "few", "many"}[f]
}

// Rules holds the bound cardinal and ordinal program indices.
type Rules [2]uint8

// RulesFor resolves overrides before the language default. A missing program selects other.
func RulesFor(tag language.Tag) Rules {
	name, _, _ := strings.Cut(tag.String(), "-u-")
	for {
		if i, ok := slices.BinarySearch(pluralLocales[:], name); ok {
			return pluralPrograms[i]
		}
		cut := strings.LastIndexByte(name, '-')
		if cut < 0 {
			return Rules{}
		}
		name = name[:cut]
	}
}

// Cardinal classifies a nonnegative integer without constructing decimal text.
func (r Rules) Cardinal(value uint64) Form {
	return classify(r[0], reduced(value), 0, 0, 0, 0)
}

// reduced preserves exact comparisons and all decimal moduli without overflowing 32-bit ints.
func reduced(value uint64) int {
	if value < 10000000 {
		return int(value)
	}
	return 10000000 + int(value%10000000)
}

// operand retains a nonzero high part for long inputs, including subnormal fractions.
func operand(text string) int {
	var value int
	if len(text) > 7 {
		if strings.Trim(text[:len(text)-7], "0") != "" {
			value = 1
		}
		text = text[len(text)-7:]
	}
	for i := range len(text) {
		value = value*10 + int(text[i]-'0')
	}
	return value
}

// Select accepts a signed plain decimal, retaining visible zeros for v and f.
func (r Rules) Select(text string, ordinal bool) Form {
	id := r[0]
	if ordinal {
		id = r[1]
	}
	if id == 0 {
		return other
	}
	whole, frac, _ := strings.Cut(strings.TrimPrefix(text, "-"), ".")
	short := strings.TrimRight(frac, "0")
	return classify(id, operand(whole), len(frac), len(short), operand(frac), operand(short))
}
