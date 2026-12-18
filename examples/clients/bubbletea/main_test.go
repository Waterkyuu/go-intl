package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	intl "github.com/waterkyuu/go-intl"
	"github.com/waterkyuu/go-intl/examples/clients/internal/counter"
)

// TestTranslatedView checks every key press against the visible count and controls.
func TestTranslatedView(t *testing.T) {
	catalog, err := counter.NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	if err := catalog.ValidateTranslations(); err != nil {
		t.Fatal(err)
	}
	var m tea.Model = newModel(catalog, "es-MX")
	space := tea.KeyPressMsg{Code: ' ', Text: " "}
	tab := tea.KeyPressMsg{Code: tea.KeyTab}
	for _, step := range []struct {
		// key is the input before rendering, or nil for the initial frame.
		key tea.Msg
		// count is the expected localized count line.
		count string
		// control identifies the language of the tab hint.
		control string
	}{
		{count: "0 artículos", control: "Idioma"},
		{key: space, count: "1 artículo", control: "Idioma"},
		{key: space, count: "2 artículos", control: "Idioma"},
		{key: tab, count: "2 items", control: "Language"},
		{key: tab, count: "2 elementy", control: "Język"},
		{key: space, count: "3 elementy", control: "Język"},
		{key: space, count: "4 elementy", control: "Język"},
		{key: space, count: "5 elementów", control: "Język"},
		{key: tab, count: "5 artículos", control: "Idioma"},
	} {
		if step.key != nil {
			m, _ = m.Update(step.key)
		}
		got := m.View().Content
		if !strings.Contains(got, "\n"+step.count+"\n") || !strings.Contains(got, "[tab] "+step.control) {
			t.Fatalf("unexpected view for %q: %q", step.count, got)
		}
	}
}

// TestInitialLanguage covers the default fallback and the Polish singular.
func TestInitialLanguage(t *testing.T) {
	catalog, err := counter.NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	for locale, want := range map[string]string{"pl": "1 element", "unknown": "1 item"} {
		m := newModel(catalog, locale)
		m.count = 1
		if got := m.View().Content; !strings.Contains(got, "\n"+want+"\n") {
			t.Errorf("view = %q, want %q", got, want)
		}
	}
}

// BenchmarkCounter measures the English view's translation calls without terminal I/O.
func BenchmarkCounter(b *testing.B) {
	catalog, err := counter.NewCatalog()
	if err != nil {
		b.Fatal(err)
	}
	t := catalog.Translations("en", "Counter")
	b.Run("help", func(b *testing.B) {
		for b.Loop() {
			t("help")
		}
	})
	b.Run("items", func(b *testing.B) {
		for b.Loop() {
			t("items", intl.Values{"n": 5})
		}
	})
}
