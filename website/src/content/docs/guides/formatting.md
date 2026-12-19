---
title: Locale formatting
description: Format numbers, percentages, currencies, dates, times, lists, language names, and relative time without message patterns.
sidebar:
  order: 6
---

## Use a bound locale

A `Locale` exposes formatting helpers independently of translated message keys. These helpers use the selected locale. They are useful for prices, table cells, language pickers, and timestamps; use [message patterns](../messages/) when translated sentences need to control word order.

In a new directory, prepare a project:

```sh
go mod init example.com/intl-formatting
go get github.com/waterkyuu/go-intl
```

Create `main.go`:

```go title="main.go"
package main

import (
    "fmt"
    "log"
    "time"

    "github.com/waterkyuu/go-intl"
    "github.com/waterkyuu/go-intl/display"
    "golang.org/x/text/language"
)

// main formats values without requiring message keys.
func main() {
    catalog, err := intl.New("en",
        []intl.Source{
            intl.Define("en", map[string]string{}),
            intl.Define("de", map[string]string{}),
            intl.Define("ar", map[string]string{}),
        })
    if err != nil {
        log.Fatal(err)
    }
    en := catalog.Locale("en")
    de := catalog.Locale("de")
    fmt.Println(en.Number(1234.5))
    fmt.Println(de.Number(1234.5))
    fmt.Println(en.Percent(0.25))
    price, err := en.Currency(1234.5, "USD")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(price)
    when := time.Date(2026, time.January, 2, 15, 4, 5, 0, time.UTC)
    fmt.Println(en.Date(when, intl.Long))
    fmt.Println(en.Time(when, intl.Short))
    fmt.Println(en.List([]string{"Ada", "Grace", "Linus"}))
    fmt.Println(en.RelativeTime(when.Add(-2*time.Hour), when))
    fmt.Println(display.LanguageName(en, language.French))
    fmt.Println("English RTL:", en.RightToLeft())
    fmt.Println("Arabic RTL:", catalog.Locale("ar").RightToLeft())
}
```

Run:

```sh
go run .
```

Output:

```text
1,234.5
1.234,5
25%
$1,234.50
January 2, 2026
3:04 PM
Ada, Grace, and Linus
2 hours ago
French
English RTL: false
Arabic RTL: true
```

The `en` clock output contains a narrow no-break space (`U+202F`) before `PM`. Day period labels follow the locale. For example, `en-AU` uses lowercase `pm`.

Empty sources register supported locales even when no messages are needed. Requesting a locale absent from the catalog can select another supported locale, so register the locales your UI offers.

## Numbers and percentages

`Number(float64)` formats decimal digits, grouping, and separators. `Percent(float64)` takes a ratio: pass `0.25` for 25 percent, not `25`. These methods return display strings; keep the original numeric values for calculations and sorting.

## Currency

`Currency(amount, code)` accepts major units and an ISO 4217 currency code, such as `USD`, `EUR`, or `JPY`. It returns `(string, error)`; handle an invalid code instead of displaying an empty value. The currency chooses precision, while the selected locale chooses separators, symbol placement, and monetary patterns. Decimal ties round away from zero.

For a price stored as integer cents, convert deliberately before calling the helper. Do not pass `123450` expecting it to mean `$1,234.50`.

## Dates, times, and timezones

`Date(time.Time, style)` and `Time(time.Time, style)` support `intl.Short`, `intl.Medium`, `intl.Long`, and `intl.Full`. An empty style uses medium. Formatting preserves the value's location; it does not infer the user's timezone from their language.

For example, add this after `when` is defined in the complete program:

```go
zone := time.FixedZone("UTC+02", 2*60*60)
fmt.Println(en.Time(when.In(zone), intl.Short)) // 5:04 PM
```

Use `time.LoadLocation` for a real IANA timezone and handle its error. Parse timestamps into `time.Time` before formatting.

When a pattern includes a time zone, the default output uses the offset at that instant. For example, in English, `intl.Full` shows `GMT-05:00` in New York in January and `GMT-04:00` in July. Construct the catalog with `intl.New("en", sources, intl.WithTimeZoneNames())` to show `Eastern Standard Time` and `Eastern Daylight Time` instead. This option also applies to time placeholders in messages. If CLDR lacks a name for a mapped zone, the formatter uses the localized offset.

## Lists

`List([]string)` joins items with localized long conjunction patterns. It returns an empty string for no items and the item itself for one item. Items are inserted verbatim: translate individual labels first, then join them. The helper does not escape HTML or adjust conjunctions to a following word's pronunciation.

## Relative time

`RelativeTime(target, reference)` describes the target relative to an explicit reference. Pass a fixed reference in tests for deterministic results. Units run from seconds through years; the largest elapsed unit is rounded to an integer. A day is 24 hours and a month is one twelfth of a 365-day year. This is elapsed-time formatting, so do not use it to calculate calendar billing periods or local calendar-day boundaries.

## Language names and writing direction

`display.LanguageName(en, language.French)` gives a display name in the selected UI language. The optional `display` package lives in the same Go module. Import it only when you need the name tables.

`RightToLeft()` reports the selected writing system's direction, including explicit script subtags. Apply the result to the UI's layout direction. The application controls the layout of widgets and HTML elements.
