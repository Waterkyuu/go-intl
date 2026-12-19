package main

import (
	"fmt"
	"time"

	intl "github.com/waterkyuu/go-intl"
)

// main renders the same date and time message with localized zone names enabled.
func main() {
	source := intl.Define("en", map[string]string{
		"ready": "Ready",
		"event": "{v, date, full} {v, time, full}",
	})
	catalog, err := intl.New("en", []intl.Source{source}, intl.WithTimeZoneNames())
	if err != nil {
		panic(err)
	}
	locale := catalog.Locale("en")
	when := time.Date(2026, time.May, 4, 18, 15, 9, 0, time.UTC)
	fmt.Println(locale.Text("ready"), locale.Text("event", intl.Values{"v": when}))
}
