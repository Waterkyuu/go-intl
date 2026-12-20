---
name: go-intl-best-practice
description: Implement or review internationalization in Go applications using github.com/waterkyuu/go-intl. Use for translation catalogs, locale negotiation, message fallback, ICU-style messages, localized formatting, AOT compilation, and the go-intl CLI.
metadata:
  version: "0.4"
---

# go-intl Best Practices

Use go-intl v0.3.0 with Go 1.25 or later. The package name is `intl`. To add it to a Go module, run `go get github.com/waterkyuu/go-intl@v0.3.0`.

## Build a catalog and translate messages

Call `intl.New` once at startup. Bind a translator to a language and an optional namespace. In this example, the French source supplies the title. The greeting and count fall back to English.

```go
package main

import (
	"fmt"
	"log"

	"github.com/waterkyuu/go-intl"
)

// main compiles the catalog once and binds a translator for one view.
func main() {
	catalog, err := intl.New("en", []intl.Source{
		intl.Define("en", map[string]string{
			"Inbox.title": "Inbox",
			"Inbox.hello": "Hello, {name}!",
			"Inbox.count": "{n, plural, =0 {No messages} one {# message} other {# messages}}",
		}),
		intl.Define("fr", map[string]string{
			"Inbox.title": "Boîte de réception",
		}),
	})
	if err != nil {
		log.Fatal(err)
	}

	t := catalog.Translations("fr", "Inbox")
	fmt.Println(t("title"))                             // Boîte de réception
	fmt.Println(t("hello", intl.Values{"name": "Ada"})) // Hello, Ada!
	fmt.Println(t("count", intl.Values{"n": 2}))        // 2 messages
}
```

Share the read-only `*intl.Catalog` across goroutines. Bind a translator per view or HTTP request. When the user changes language, bind a new translator. When messages change, build a new catalog and rebind translators. The caller owns each `intl.Values` map and go-intl only reads it.

## Task references

- [Messages and formatting](references/messages.md) covers plurals, branches, rich text, language names, numbers, dates and time zones.
- [Catalogs and CLI](references/catalogs-and-cli.md) covers loading and splitting sources, embedding files, extracting messages and checking coverage and arguments across languages.
- [AOT practices](references/aot.md) covers generating Go or binary catalogs and applying runtime options at load time.

## Locale selection and per-key fallback

| Use case | API | Behavior |
| --- | --- | --- |
| A configured language tag | `catalog.Locale("fr-CA")` | Match the closest supported language |
| HTTP language preferences | `catalog.Match(header)` | Negotiate `Accept-Language`, including quality weights |
| A translator for a view | `catalog.Translations("fr", "Inbox")` | Bind a language and optional namespace |
| A translator from an existing locale | `locale.Translations("Inbox")` | Keep the existing language selection |

- The first argument to `intl.New` is the application default language. Provide a source for that language.
- Invalid or unsupported language preferences select the default language, as do empty or malformed request headers.
- Pass sources as a `[]intl.Source` slice to `intl.New(defaultLocale, sources, options...)`.
- Without fallback options, resolve each key through the selected language, its loaded CLDR parents, the default's loaded parents, and finally the default language. A selected default stays first.
- Use `intl.WithFallbacks("fr", "de")` for shared fallback languages before the default. Use `intl.WithLocaleFallbacks(map[string][]string{"es-MX": {"es-ES", "es"}})` to replace automatic parents for a selected locale; these rules precede shared fallbacks. Explicit lists are literal and do not recurse or expand parents. All rule keys and targets must be loaded; empty locale lists skip automatic parents. The default is deferred to the end and duplicates are removed.
- `NewCompiled`, `LoadCompiled` and generated Go constructors accept the same options. Supply fallback rules and `intl.WithTimeZoneNames()` as needed at load time. Neither `WriteCompiled` nor `GenerateGo` stores these options.
- Plurals and number/date placeholders use **the language that supplies the message**. Standalone helpers such as `locale.Number` use the selected locale.
- An empty string is a valid translation: `Has` returns true, and fallback stops for that key. Omit the key when a translation is missing.
- `locale.Tag()` returns the matched supported tag. It can differ from the original preference and from the language supplying an individual message.

In an HTTP handler, set the language and cache headers before writing the response:

```go
// Inbox renders a title using this request's language preferences.
func Inbox(catalog *intl.Catalog) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		locale := catalog.Match(r.Header.Get("Accept-Language"))
		w.Header().Set("Content-Language", locale.Tag().String())
		w.Header().Add("Vary", "Accept-Language")
		t := locale.Translations("Inbox")
		_, _ = io.WriteString(w, t("title"))
	}
}
```

This snippet requires imports for `io`, `net/http`, and go-intl.

## Namespaces and errors

Keys use dotted paths such as `Inbox.title`. Keep complete sentences in messages, pass dynamic data through `intl.Values`, and express word order and plurals in the message pattern.

| Need | Call | Behavior |
| --- | --- | --- |
| Render text | `t("hello", intl.Values{"name": "Ada"})` | Accepts at most one Values map per call |
| Bind a namespace | `locale.Scope("Inbox")` | Returns a new Locale without modifying the original |
| Nest namespaces | `locale.Scope("Inbox").Scope("toolbar")` | Equivalent to `locale.Scope("Inbox.toolbar")` |
| Inspect errors | `locale.Scope("Inbox").Format("hello", values)` | Returns `(string, error)` |
| Check key presence | `locale.Scope("Inbox").Has("title")` | Includes fallback and empty translations |
| Read the original pattern | `locale.Scope("Inbox").Raw("count")` | Returns `(string, bool)`, including fallback |

After binding `Inbox`, `"title"` resolves to `Inbox.title`, and `"toolbar.save"` resolves to `Inbox.toolbar.save`.

When a translation file grows large, use `intl.LoadNamespacesFS` to load business files such as `locales/en/auth.json` and `locales/en/common.json` into one catalog. The immediate parent directory determines the locale, and the filename stem determines the namespace. Keep keys relative inside each file without an outer namespace object. `intl.LoadFS` still reads the locale from the filename without adding a namespace; `Scope` only binds a lookup prefix. See [Split a large translation file by namespace](references/catalogs-and-cli.md#split-a-large-translation-file-by-namespace) for the layout and loading example.

For native Go messages, split `intl.Define` declarations across files in one package, keeping full dotted keys. Assemble the returned sources into a `[]intl.Source`, then pass the slice to `intl.New(defaultLocale, sources)`. Go filenames do not add namespaces. See [Split native Go messages and assemble sources](references/catalogs-and-cli.md#split-native-go-messages-and-assemble-sources) for a complete example.

`Translator` and `Locale.Text` return the fully qualified key for missing messages, missing arguments, or invalid argument types. Use `Format` when the caller needs an error for logging, diagnostics, or strict validation. Detect missing keys with `errors.Is(err, intl.ErrMissingMessage)`. A formatting failure neither tries another language nor returns partial output.
