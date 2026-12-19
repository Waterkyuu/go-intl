package display_test

import (
	"testing"

	"github.com/waterkyuu/go-intl"
	"github.com/waterkyuu/go-intl/display"
	"golang.org/x/text/language"
)

// TestLanguageName checks that the UI locale determines the displayed name.
func TestLanguageName(t *testing.T) {
	catalog, err := intl.New("en", []intl.Source{intl.Define("en", nil), intl.Define("fr", nil)})
	if err != nil {
		t.Fatal(err)
	}
	for ui, want := range map[string]string{"en": "French", "fr": "français"} {
		if got := display.LanguageName(catalog.Locale(ui), language.French); got != want {
			t.Errorf("LanguageName(%s, fr) = %q, want %q", ui, got, want)
		}
	}
}
