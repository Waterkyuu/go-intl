package main

import (
	"fmt"

	intl "github.com/waterkyuu/go-intl"
)

// main translates one static key without any CLI framework or file loading.
func main() {
	source := intl.Define("en", map[string]string{"ready": "Ready"})
	c, err := intl.New("en", []intl.Source{source})
	if err != nil {
		panic(err)
	}
	fmt.Println(c.Translations("en")("ready"))
}
