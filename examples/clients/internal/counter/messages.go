// Package counter holds the same native Go translations for the terminal and desktop.
package counter

import intl "github.com/waterkyuu/go-intl"

// Messages selects the display language and scopes all client lookups to Counter.
func Messages(locale string) (intl.Translator, error) {
	catalog, err := NewCatalog()
	if err != nil {
		return nil, err
	}
	return catalog.Translations(locale, "Counter"), nil
}

// NewCatalog compiles the shared messages once for clients that switch languages.
func NewCatalog() (*intl.Catalog, error) {
	return intl.New(
		"en",
		[]intl.Source{
			intl.Define("en", map[string]string{
				"Counter.title":    "Counter",
				"Counter.items":    "{n, plural, one {# item} other {# items}}",
				"Counter.add":      "Add one",
				"Counter.help":     "[space] Add one   [tab] Language   [q] Quit",
				"Counter.language": "English",
			}),
			intl.Define("pl", map[string]string{
				"Counter.title":    "Licznik",
				"Counter.items":    "{n, plural, one {# element} few {# elementy} many {# elementów} other {# elementu}}",
				"Counter.add":      "Dodaj jeden",
				"Counter.help":     "[space] Dodaj jeden   [tab] Język   [q] Wyjdź",
				"Counter.language": "Polski",
			}),
			intl.Define("es", map[string]string{
				"Counter.title":    "Contador",
				"Counter.items":    "{n, plural, one {# artículo} other {# artículos}}",
				"Counter.add":      "Añadir uno",
				"Counter.help":     "[space] Añadir uno   [tab] Idioma   [q] Salir",
				"Counter.language": "Español",
			}),
		})
}
