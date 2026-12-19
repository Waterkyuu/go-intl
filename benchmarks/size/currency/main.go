package main

import (
	"fmt"

	intl "github.com/waterkyuu/go-intl"
)

// main adds a single standard currency call to the static translation baseline.
func main() {
	source := intl.Define("en", map[string]string{"ready": "Ready"})
	c, err := intl.New("en", []intl.Source{source})
	if err != nil {
		panic(err)
	}
	fmt.Println(c.Translations("en")("ready"))
	fmt.Println(c.Locale("en").Currency(1234.56, "USD"))
}
