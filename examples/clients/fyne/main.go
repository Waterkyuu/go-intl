// Command fyne displays a localized counter in a desktop window.
package main

import (
	"flag"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	intl "github.com/waterkyuu/go-intl"
	"github.com/waterkyuu/go-intl/examples/clients/internal/counter"
)

// counterView builds a localized counter whose button updates the count.
func counterView(t intl.Translator) *fyne.Container {
	count := 0
	label := widget.NewLabel(t("items", intl.Values{"n": count}))
	button := widget.NewButton(t("add"), func() {
		count++
		label.SetText(t("items", intl.Values{"n": count}))
	})
	return container.NewVBox(label, button)
}

// main selects the display language before opening the window.
func main() {
	locale := flag.String("locale", "en", "Display language")
	flag.Parse()
	t, err := counter.Messages(*locale)
	if err != nil {
		log.Fatal(err)
	}
	a := app.New()
	window := a.NewWindow(t("title"))
	window.SetContent(counterView(t))
	window.Resize(fyne.NewSize(360, 240))
	window.ShowAndRun()
}
