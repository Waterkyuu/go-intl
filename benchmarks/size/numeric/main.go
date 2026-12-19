package main

import (
	"fmt"
	"time"

	intl "github.com/waterkyuu/go-intl"
)

// main links message plurals, numeric helpers and relative time into the same executable.
func main() {
	source := intl.Define("en", map[string]string{"items": "{n, plural, one {# file} other {# files}}"})
	c, err := intl.New("en", []intl.Source{source})
	if err != nil {
		panic(err)
	}
	l := c.Locale("en")
	fmt.Println(
		c.Translations("en")("items", intl.Values{"n": 3}),
		l.Number(1234.567),
		l.Percent(0.25),
		l.RelativeTime(time.Unix(120, 0), time.Unix(0, 0)),
	)
}
