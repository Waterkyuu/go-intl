// Package cldrtext provides read-only CLDR calendar, currency, list and relative-time data.
package cldrtext

import (
	"slices"
	"strings"

	"golang.org/x/text/feature/plural"
	"golang.org/x/text/language"
)

//go:generate go run ./gen

// Table indexes one deduplicated CLDR locale row.
type Table uint16

// For selects the language's table, following CLDR parent tags to the neutral root.
func For(tag language.Tag) Table {
	for {
		name, _, _ := strings.Cut(tag.String(), "-u-")
		if i, ok := slices.BinarySearch(locales[:], name); ok {
			return Table(localeRows[i])
		}
		tag = tag.Parent()
	}
}

// ListParts returns the separator and suffix for pair, start, middle or end positions (0–3).
func (t Table) ListParts(position int) (string, string) {
	row := &rows[t]
	return words[row[2*position]], words[row[2*position+1]]
}

// Now returns the locale's name for the current instant, when available.
func (t Table) Now() string {
	return words[rows[t][8]]
}

// Relative returns the long numeric pattern for a unit in ascending duration order.
func (t Table) Relative(unit int, past bool, form plural.Form) string {
	direction := 0
	if past {
		direction = 1
	}
	return words[rows[t][9+(2*unit+direction)*6+int(form)]]
}

// CurrencyPattern keeps the grouping rules with the affixes that select them.
type CurrencyPattern struct {
	// Text uses # for the amount and ¤ for the localized symbol.
	Text string
	// Primary is the size of the rightmost integer group.
	Primary uint8
	// Secondary is the size of each preceding group.
	Secondary uint8
}

// CurrencyFormat contains a locale's standard monetary affixes and decimal notation.
type CurrencyFormat struct {
	// Digits indexes a decimal digit by its numeric value.
	Digits [10]rune
	// Patterns contains standard positive, negative and their alphabetic-symbol variants.
	Patterns [4]CurrencyPattern
	// Group separates integer digit groups.
	Group string
	// Decimal separates major and fractional units.
	Decimal string
	// Infinity names an unbounded magnitude.
	Infinity string
	// NaN names an indeterminate magnitude.
	NaN string
	// Minimum is the minimum leading digit count needed to show a group separator.
	Minimum int
}

// numericIndex selects a shared locale key while keeping currency symbols independently linkable.
func numericIndex(tag language.Tag) int {
	nu := tag.TypeForKey("nu")
	for {
		name, _, _ := strings.Cut(tag.String(), "-u-")
		if nu != "" {
			if i, ok := slices.BinarySearch(numericLocales[:], name+"-u-nu-"+nu); ok {
				return i
			}
		}
		if i, ok := slices.BinarySearch(numericLocales[:], name); ok {
			return i
		}
		tag = tag.Parent()
	}
}

// Currency looks up an ASCII code case-insensitively. A nil format means
// the code is absent from the pinned CLDR region history.
func Currency(tag language.Tag, code string) (*CurrencyFormat, string, int) {
	var upper [3]byte
	if len(code) != len(upper) {
		return nil, "", 0
	}
	for i := range upper {
		upper[i] = code[i] &^ 0x20 // Fold ASCII lowercase to uppercase.
		if upper[i] < 'A' || upper[i] > 'Z' {
			return nil, "", 0
		}
	}
	unit, ok := slices.BinarySearch(currencyCodes[:], string(upper[:]))
	if !ok {
		return nil, "", 0
	}
	row := currencyRows[numericIndex(tag)]
	start := int(row[1])
	entries := currencyExceptions[currencyStarts[start]:currencyStarts[start+1]]
	id := currencyDefaults[unit]
	if i, found := slices.BinarySearchFunc(entries, unit, func(entry [2]uint16, target int) int {
		return int(entry[0]) - target
	}); found {
		id = entries[i][1]
	}
	symbol := currencyCodes[unit]
	if id != 0 {
		symbol = currencySymbolText[currencySymbolOffsets[id]:currencySymbolOffsets[int(id)+1]]
	}
	return &currencies[row[0]], symbol, int(currencyDigits[unit])
}

// numberPattern describes the field boundaries and grouping for one signed style.
type numberPattern struct {
	// prefix precedes the localized magnitude.
	prefix string
	// suffix follows the localized magnitude.
	suffix string
	// primary counts digits immediately left of the decimal point.
	primary int
	// secondary counts subsequent groups from right to left.
	secondary int
}

// NumberFormat binds the decimal and percent styles for a single numbering system.
type NumberFormat struct {
	// digits translates ASCII digits, including nonconsecutive numbering systems.
	digits [10]rune
	// patterns holds positive and negative decimals followed by positive and negative percentages.
	patterns [4]numberPattern
	// group separates adjacent digit groups.
	group string
	// decimal precedes fraction digits.
	decimal string
	// infinity names an unbounded magnitude.
	infinity string
	// nan names an indeterminate value.
	nan string
	// minimum is the smallest leading digit count that enables grouping.
	minimum int
}

// NumbersFor binds decimal and percent formatting once per dictionary.
func NumbersFor(tag language.Tag) *NumberFormat {
	return &numbers[numberRows[numericIndex(tag)]]
}
