// Command bubbletea runs the translated counter in a terminal.
package main

import (
	"flag"
	"log"

	tea "charm.land/bubbletea/v2"
	intl "github.com/waterkyuu/go-intl"
	"github.com/waterkyuu/go-intl/examples/clients/internal/counter"
)

// model keeps the numeric state independent of the display language.
type model struct {
	// languages holds one bound translator per language in tab order.
	languages []intl.Translator
	// active selects the translator used by the next render.
	active int
	// count is the current number of items.
	count int
}

// newModel resolves the initial preference and binds each language before the first frame.
func newModel(catalog *intl.Catalog, preferred string) model {
	selected := catalog.Locale(preferred).Tag().String()
	m := model{languages: []intl.Translator{}}
	for i, code := range []string{"en", "pl", "es"} {
		if code == selected {
			m.active = i
		}
		m.languages = append(m.languages, catalog.Translations(code, "Counter"))
	}
	return m
}

// Init starts the model without an initial command.
func (m model) Init() tea.Cmd { return nil }

// Update handles space and tab independently so a language change preserves the count.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "space":
			m.count++
		case "tab":
			m.active = (m.active + 1) % len(m.languages)
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

// View formats the current count using the locale's plural forms.
func (m model) View() tea.View {
	t := m.languages[m.active]
	title := t("title") + "  /  " + t("language")
	count := t("items", intl.Values{"n": m.count})
	return tea.NewView(title + "\n\n" + count + "\n\n" + t("help"))
}

// main binds the requested language before entering the Bubble Tea event loop.
func main() {
	locale := flag.String("locale", "en", "Display language")
	flag.Parse()
	catalog, err := counter.NewCatalog()
	if err != nil {
		log.Fatal(err)
	}
	if _, err := tea.NewProgram(newModel(catalog, *locale)).Run(); err != nil {
		log.Fatal(err)
	}
}
