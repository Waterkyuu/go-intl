package main

import (
	"testing"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/waterkyuu/go-intl/examples/clients/internal/counter"
)

// TestTranslatedCounter presses the Spanish button and checks the count label.
func TestTranslatedCounter(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	translations, err := counter.Messages("es")
	if err != nil {
		t.Fatal(err)
	}
	view := counterView(translations)
	label := view.Objects[0].(*widget.Label)
	button := view.Objects[1].(*widget.Button)
	if button.Text != "Añadir uno" {
		t.Fatalf("button text = %q, want %q", button.Text, "Añadir uno")
	}
	for _, want := range []string{"0 artículos", "1 artículo", "2 artículos"} {
		if label.Text != want {
			t.Fatalf("count = %q, want %q", label.Text, want)
		}
		test.Tap(button)
	}
}
