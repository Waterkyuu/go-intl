---
title: Message patterns
description: Use interpolation, select, plurals, ordinals, number and date patterns, literal quoting, and rich text with complete examples.
sidebar:
  order: 5
---

## Run the examples

Messages use ICU-style patterns. They work identically in native Go, JSON, YAML, TOML, CSV, and AOT catalogs. In a new directory, initialize a project:

```sh
go mod init example.com/intl-messages
go get github.com/waterkyuu/go-intl
```

Create `main.go`. This program defines every pattern used below and supplies every required argument:

```go title="main.go"
package main

import (
    "fmt"
    "log"
    "time"

    "github.com/waterkyuu/go-intl"
)

// main renders each supported message construct with explicit arguments.
func main() {
    catalog, err := intl.New("en", []intl.Source{
        intl.Define("en", map[string]string{
            "hello":   "Hello, {name}!",
            "role":    "{role, select, admin {Manage users} other {View users}}",
            "enabled": "{enabled, select, true {Enabled} other {Disabled}}",
            "items":   "{n, plural, =0 {No items} one {# item} other {# items}}",
            "guests":  "{n, plural, offset:1 =0 {Nobody came} =1 {Only you came} one {You and # guest} other {You and # guests}}",
            "place":   "{n, selectordinal, one {#st} two {#nd} few {#rd} other {#th}}",
            "amount":  "Total: {n, number}",
            "share":   "Progress: {n, number, percent}",
            "day":     "Published: {when, date, long}",
            "literal": "Write '{name}' and ''quoted''.",
            "rich":    "Read <strong>{title}</strong>",
        })}, intl.WithDateTime())
    if err != nil {
        log.Fatal(err)
    }
    t := catalog.Translations("en")
    fmt.Println(t("hello", intl.Values{"name": "Ada"}))
    fmt.Println(t("role", intl.Values{"role": "admin"}))
    fmt.Println(t("enabled", intl.Values{"enabled": false}))
    for _, n := range []int{0, 1, 2} {
        fmt.Println(t("items", intl.Values{"n": n}))
    }
    fmt.Println(t("guests", intl.Values{"n": 3}))
    fmt.Println(t("place", intl.Values{"n": 22}))
    fmt.Println(t("amount", intl.Values{"n": 1234.5}))
    fmt.Println(t("share", intl.Values{"n": 0.25}))
    when := time.Date(2026, time.January, 2, 15, 4, 5, 0, time.UTC)
    fmt.Println(t("day", intl.Values{"when": when}))
    fmt.Println(t("literal"))
    fmt.Println(t("rich", intl.Values{
        "title":  "the guide",
        "strong": func(s string) string { return "**" + s + "**" },
    }))
}
```

Run:

```sh
go run .
```

Output:

```text
Hello, Ada!
Manage users
Disabled
No items
1 item
2 items
You and 2 guests
22nd
Total: 1,234.5
Progress: 25%
Published: January 2, 2026
Write {name} and 'quoted'.
Read **the guide**
```

## Interpolate named values

`{name}` inserts the argument named `name`. Names must match the `intl.Values` keys. Ordinary interpolation uses the value's textual representation; use `{n, number}` for localized numeric punctuation. Missing arguments cause a formatting error, which the callable translator reports as the message key. Use `Locale.Format` to receive the error.

## Select a branch

`select` chooses a branch by a string or boolean value. Every selection requires `other`, which handles values without an explicit branch. In the example, `admin` selects `Manage users` and `false` selects `Disabled`.

Branches can contain interpolation or nested selections. Only the selected branch needs its arguments. For example, `{role, select, admin {Hello, {name}} other {Welcome}}` needs `name` only when `role` is `admin`.

## Choose cardinal plural forms

`plural` accepts numeric values. An exact selector such as `=0` takes priority; otherwise the message language's CLDR plural category selects `zero`, `one`, `two`, `few`, `many`, or `other`. Always provide `other`. Different languages need different categories: do not implement plurals by appending `s` in Go code.

`#` inserts the localized count inside plural branches. With `offset:1`, exact selectors compare the original count, while categories and `#` use the count minus one. In `guests`, `n=3` therefore renders two guests in addition to the recipient. Offsets must be nonnegative integers.

## Choose ordinal forms

`selectordinal` uses ordinal categories. English `22` selects `two` and produces `22nd`. Keep the suffixes inside the translated pattern; other languages have different ordinal rules.

## Format numbers, dates, and times inside messages

Pass `intl.WithDateTime()` to `intl.New` if any translation uses a date or time placeholder. A missing option produces an error with the locale and key at construction, even if the placeholder occurs inside a nested branch. Number and percent patterns work without this option.

| Pattern                | Value       | Behavior                                  |
| ---------------------- | ----------- | ----------------------------------------- |
| `{n, number}`          | Number      | Localized grouping and decimal separators |
| `{n, number, integer}` | Number      | Integer formatting                        |
| `{n, number, percent}` | Ratio       | `0.25` becomes `25%` in English           |
| `{when, date, long}`   | `time.Time` | Localized date                            |
| `{when, time, short}`  | `time.Time` | Localized time                            |

Date and time styles are `short`, `medium`, `long`, and `full`; omitted style uses the default medium style. A date string is not a `time.Time`: parse it before formatting. Convert the value to the user's timezone explicitly if needed. Arbitrary ICU skeletons and currency styles in message patterns are not supported. For currency, lists, and other standalone operations, use [locale formatting helpers](../formatting/).

## Write literal punctuation

Quote syntax characters with apostrophes: `'{name}'` prints `{name}`. Two apostrophes print one apostrophe. Ordinary text such as `Don't` is accepted without quoting the whole word. Keep the file format's escaping separate from the message syntax: JSON strings still require JSON escapes.

## Render rich text

A tag such as `<strong>...</strong>` calls a non-nil `func(string) string` supplied under the same name in `intl.Values`. The callback receives the rendered inner content and returns text to insert into the result. Nested tags can wrap already rendered inner content.

The example produces Markdown. The API returns a string, not a UI component tree or sanitized HTML. When displaying HTML, escape untrusted content and follow the rendering framework's rules; do not mark the whole message trusted merely because it passed through a rich-text callback.

## Validate patterns before deployment

`intl.New` and the CLI compiler reject malformed patterns during construction or generation. Runtime values are checked when rendering. Test representative branches and counts, including `0`, `1`, and language-specific categories. See [locales and errors](../locales/) for `Format`, `Has`, and `Raw`.
