// Package display provides localized names without linking the name tables
// into applications that only translate messages.
package display

import (
	"github.com/waterkyuu/go-intl"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
)

// LanguageName returns the name of tag in the selected UI language.
func LanguageName(locale intl.Locale, tag language.Tag) string {
	return display.Tags(locale.Tag()).Name(tag)
}
