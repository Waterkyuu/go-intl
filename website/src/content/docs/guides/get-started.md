---
title: Get started
description: Create a Go project, define translations, render messages, and understand language fallback and scoped translators.
sidebar:
  order: 1
---

## Install go-intl

Use Go 1.25 or later. Create a module in a new directory:

```sh
mkdir intl-demo
cd intl-demo
go mod init example.com/intl-demo
go get github.com/waterkyuu/go-intl
```

## Define and render messages

```go title="main.go"
package main

import (
    "fmt"
    "log"

    "github.com/waterkyuu/go-intl"
)

// main builds a catalog once and renders an inbox in French.
func main() {
    catalog, err := intl.New("en",
        []intl.Source{
            intl.Define("en", map[string]string{
                "Inbox.hello":  "Hello, {name}!",
                "Inbox.title":  "Inbox",
                "Inbox.unread": "{n, plural, one {# unread message} other {# unread messages}}",
            }),
            intl.Define("fr", map[string]string{
                "Inbox.hello": "Bonjour, {name}!",
            }),
        })
    if err != nil {
        log.Fatal(err)
    }
    t := catalog.Translations("fr", "Inbox")
    fmt.Println(t("hello", intl.Values{"name": "Ada"}))
    fmt.Println(t("title"))
    fmt.Println(t("unread", intl.Values{"n": 2}))
    fmt.Println(t("missing"))
}
```

Run it:

```sh
go run .
```

Output:

```text
Bonjour, Ada!
Inbox
2 unread messages
Inbox.missing
```

## Understand the calls

`Define` creates one locale source from a map. Keys are case-sensitive. The `Inbox.` prefix groups this screen's messages. The `{name}` placeholder receives its value from `intl.Values`, a map of names to Go values.

`New("en", ...)` compiles the sources and sets English as the default. Handle its error at startup: malformed patterns, duplicate keys, and invalid locale definitions should prevent a broken catalog from being used.

`Translations("fr", "Inbox")` binds the language and prefix. Calling `t("hello")` looks up `Inbox.hello`. Without the optional namespace, use full keys: `catalog.Translations("fr")("Inbox.title")` returns `Inbox`.

French supplies the greeting. English supplies the missing title and unread message; its plural selects `other` for `2`. A key absent from the entire fallback chain returns its fully qualified name. Use [error-aware formatting](../locales/#handle-missing-messages-and-invalid-arguments) to distinguish errors.

## Use the catalog in an application

Build the catalog once at startup. It is immutable and safe to share for concurrent reads. Bind a translator per request, window, or model, and pass it to the code that renders text. When users change language, bind a replacement. Keep mutable argument maps local to the operation using them.

| Format                                                  | Example file          | Loading API                        |
| ------------------------------------------------------- | --------------------- | ---------------------------------- |
| [Native Go](#define-and-render-messages)                | `messages.go`         | `intl.Define` + `intl.New`         |
| [JSON](../catalogs/#json-definitions)                   | `en.json`             | `intl.LoadFS` + `intl.New`         |
| [YAML](../catalogs/#yaml-definitions)                   | `en.yaml` or `en.yml` | `intl.LoadFS` + `intl.New`         |
| [TOML](../catalogs/#toml-definitions)                   | `en.toml`             | `intl.LoadFS` + `intl.New`         |
| [CSV](../catalogs/#csv-definitions)                     | `en.csv`              | `intl.LoadFS` + `intl.New`         |
| [Generated Go (AOT)](../aot/#generate-go-data)          | `locales_gen.go`      | Generated `NewCatalog` constructor |
| [Binary (AOT)](../aot/#load-an-external-binary-catalog) | `locales.intl`        | `intl.LoadCompiled`                |

All formats support the same message patterns. For per-feature files, [split translations into namespaces](../namespaces/) and load source files with `intl.LoadNamespacesFS` instead of `intl.LoadFS`.

## Continue with a complete workflow

- [Translation files](../catalogs/): definitions, loading, and embedding for every format.
- [Namespaces](../namespaces/): feature directories and scoped lookups.
- [Locales and fallback](../locales/): language negotiation and error handling.
- [Message patterns](../messages/): arguments, selections, plurals, and rich text.
- [Locale formatting](../formatting/): numbers, money, dates, lists, and relative time.
- [Ahead-of-time compilation](../aot/): generate Go data or binary catalogs before deployment.
- [Catalog CLI](../cli/): extract, check, merge, and compile translations.
- [Integrations](../integrations/): HTTP handlers and client applications.
