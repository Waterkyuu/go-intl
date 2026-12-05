---
title: Locales and fallback
description: Select application languages, negotiate Accept-Language, understand per-key fallback, and handle message errors.
sidebar:
  order: 4
---

## Select a language

Use `catalog.Locale("fr-CA")` for an explicit user preference. Use `catalog.Match(header)` for an HTTP `Accept-Language` value containing weighted preferences. Both return a bound `Locale`; its `Tag()` reports the selected supported language, which can differ from the requested tag.

In a new Go project, run:

```sh
go mod init example.com/intl-locales
go get github.com/waterkyuu/go-intl
```

Save this program as `main.go`:

```go title="main.go"
package main

import (
    "errors"
    "fmt"
    "log"

    "github.com/waterkyuu/go-intl"
)

// main demonstrates regional fallback, matching, and error-aware rendering.
func main() {
    catalog, err := intl.New("en",
        []intl.Source{
            intl.Define("en", map[string]string{
                "auth.title":    "Sign in",
                "auth.hello":    "Hello, {name}!",
                "auth.help":     "Contact support",
                "auth.optional": "Default text",
            }),
            intl.Define("fr", map[string]string{
                "auth.title": "Connexion",
            }),
            intl.Define("fr-CA", map[string]string{
                "auth.hello":    "Allô, {name}!",
                "auth.optional": "",
            }),
        })
    if err != nil {
        log.Fatal(err)
    }
    locale := catalog.Locale("fr-CA")
    auth := locale.Scope("auth")
    fmt.Println(locale.Tag())
    fmt.Println(auth.Text("hello", intl.Values{"name": "Ada"}))
    fmt.Println(auth.Text("title"))
    fmt.Println(auth.Text("help"))
    fmt.Printf("optional=%q, present=%t\n", auth.Text("optional"), auth.Has("optional"))
    fmt.Println(catalog.Match("fr-CA, fr;q=0.8, en;q=0.5").Tag())
    fmt.Println(catalog.Match("").Tag())
    fmt.Println(auth.Text("missing"))
    _, err = auth.Format("missing")
    fmt.Println("missing:", errors.Is(err, intl.ErrMissingMessage))
    _, err = auth.Format("hello")
    fmt.Println("argument error:", err != nil)
    raw, found := auth.Raw("title")
    fmt.Printf("raw=%q, found=%t\n", raw, found)
}
```

Run:

```sh
go run .
```

Output:

```text
fr-CA
Allô, Ada!
Connexion
Contact support
optional="", present=true
fr-CA
en
auth.missing
missing: true
argument error: true
raw="Connexion", found=true
```

## Understand per-key fallback

For the example above, a Canadian French lookup checks `fr-CA`, then its registered French parent, then the English default. Locale relationships follow CLDR parent rules; they are not arbitrary string-prefix matching.

The greeting is Canadian French, the title comes from French, and help comes from English. An explicitly empty message is a successful lookup and stops fallback. Omit a key if it should inherit another language's translation.

A fallback message uses the formatting and plural rules of the language supplying that message. Standalone helpers such as `locale.Number` use the selected locale instead. The default locale must have a source, even if its map is empty.

## Configure optional fallback languages

In v0.2, `New` accepts a source slice followed by optional fallback settings. Pass the slice directly, without `sources...`. Existing native Go definitions must be wrapped in `[]intl.Source{...}`. You do not need fallback options to continue using the default language as a fallback.

The following examples assume all named languages have loaded sources:

```go
catalog, err := intl.New("en", sources)
catalog, err = intl.New("en", sources, intl.WithFallbacks("fr", "de"))
```

The second call gives Italian the chain `it → fr → de → en`. The default language is automatically deferred to the last fallback, even if explicitly listed earlier. When the default itself is selected, it is checked first and is not repeated.

Override automatic CLDR parents for specific selected languages with `WithLocaleFallbacks`:

```go
catalog, err := intl.New("en", sources,
    intl.WithFallbacks("fr"),
    intl.WithLocaleFallbacks(map[string][]string{
        "zh-HK": {"zh-TW"},
        "es-MX": {"es-ES", "es"},
    }),
)
```

This checks `es-MX → es-ES → es → fr → en`. A rule matches the final selected locale, not the raw user preference. If no rule matches, automatic parent lookup remains in place before shared fallbacks. An explicit empty list skips automatic parents, while retaining shared fallbacks and the default. Explicit lists do not expand parents or recursively apply other rules.

All rule keys and targets must be valid, loaded locales; otherwise initialization fails. Repeated list entries are normalized and deduplicated. Canonical duplicate rule keys are rejected. Both options snapshot their inputs, so subsequent changes to the original map or slice do not affect catalogs. Repeating an option replaces its entire corresponding list or rule map.

The default's loaded parents remain reachable before the final default. With regional default `en-GB`, a French lookup now checks `fr → en → en-GB`, rather than `fr → en-GB → en`. Review overlapping messages in the default and its parents when migrating. Selecting `en-GB` directly still checks its own messages first.

`NewCompiled`, `LoadCompiled`, and regenerated Go constructors accept the same options. Binary and instruction formats are unchanged. Fallback options are runtime policy and are not serialized by `WriteCompiled` or `GenerateGo`; pass them when constructing the runtime catalog. Regenerate Go output with the v0.2 compiler to pass options to its constructor.

## Match request preferences

`Match` understands quality weights in `Accept-Language`. A missing, malformed, or entirely unsupported preference uses the application default. `Locale` matches one preference to the supported languages. Always use `Tag()` when reporting the result instead of echoing untrusted input or assuming an exact match.

The [HTTP integration](../integrations/#http-language-negotiation) includes a complete server and requests showing the result.

## Handle missing messages and invalid arguments

| API                                                  | Success                                          | Missing key or formatting failure |
| ---------------------------------------------------- | ------------------------------------------------ | --------------------------------- |
| `locale.Text(key, values...)` or callable translator | Rendered string                                  | Fully qualified key               |
| `locale.Format(key, values...)`                      | Rendered string and nil error                    | Error; no partial message         |
| `locale.Has(key)`                                    | Whether any message exists in the fallback chain | False if absent everywhere        |
| `locale.Raw(key)`                                    | Original ICU pattern and true                    | Empty string and false if absent  |

`Has` includes fallback and considers an empty translation present. It does not check whether you supplied the values required to render a message. `Raw` returns a pattern, so it can still contain `{name}` or plural branches.

Use `errors.Is(err, intl.ErrMissingMessage)` to recognize an absent key. Other errors can indicate missing arguments or incorrect value types. Formatting failure does not retry another language: fix the arguments or pattern instead. Pass zero or one `intl.Values` map per call.

## Change language or reload translations

For a language change, bind a new translator from the same catalog: `t = catalog.Translations(nextLanguage, "auth")`. For file updates, load sources and construct a new catalog before publishing it to readers. An existing locale or translator keeps its original catalog. Coordinate replacement through your application's ownership or synchronization; do not share a mutable values map between simultaneous renders.
