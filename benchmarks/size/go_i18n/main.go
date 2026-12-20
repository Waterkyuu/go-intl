package main

import (
	"fmt"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

// main translates the same single English key using go-i18n.
func main() {
	b := i18n.NewBundle(language.English)
	b.MustAddMessages(language.English, &i18n.Message{ID: "ready", Other: "Ready"})
	t := i18n.NewLocalizer(b, "en")
	fmt.Println(t.MustLocalize(&i18n.LocalizeConfig{MessageID: "ready"}))
}
