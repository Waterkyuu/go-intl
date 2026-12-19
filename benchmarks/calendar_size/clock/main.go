package main

import (
	"fmt"
	"time"

	intl "github.com/waterkyuu/go-intl"
)

// main adds a standalone clock with a localized zone offset to the single-key translation probe.
func main() {
	catalog, err := intl.New("en", []intl.Source{intl.Define("en", map[string]string{"ready": "Ready"})})
	if err != nil {
		panic(err)
	}
	locale := catalog.Locale("en")
	when := time.Date(2026, time.May, 4, 18, 15, 9, 0, time.UTC)
	fmt.Println(locale.Text("ready"), locale.Time(when, intl.Full))
}
