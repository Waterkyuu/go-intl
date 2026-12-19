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
		name := tag.String()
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

// currencyRow selects a format and a symbol table, respecting numbering-system overrides.
func currencyRow(tag language.Tag) [2]uint16 {
	nu := tag.TypeForKey("nu")
	for {
		name, _, _ := strings.Cut(tag.String(), "-u-")
		if nu != "" {
			if i, ok := slices.BinarySearch(currencyLocales[:], name+"-u-nu-"+nu); ok {
				return currencyRows[i]
			}
		}
		if i, ok := slices.BinarySearch(currencyLocales[:], name); ok {
			return currencyRows[i]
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
	row := currencyRow(tag)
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
