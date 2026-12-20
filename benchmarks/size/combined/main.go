package main

import (
	"fmt"

	intl "github.com/waterkyuu/go-intl"
)

// main exercises all three public numeric helpers alongside a static message.
func main() {
	source := intl.Define("en", map[string]string{"ready": "Ready"})
	c, err := intl.New("en", []intl.Source{source})
	if err != nil {
		panic(err)
	}
	l := c.Locale("en")
	price, err := l.Currency(1234.56, "USD")
	if err != nil {
		panic(err)
	}
	fmt.Println(
		l.Text("ready"),
		l.Number(1234.567),
		l.Percent(0.375),
		price,
	)
}
