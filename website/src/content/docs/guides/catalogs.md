---
title: Translation files
description: Define and use JSON, YAML, TOML, CSV, and native Go catalogs, from disk or embedded in an executable.
sidebar:
  order: 2
---

## Choose a file layout

`LoadFS` reads the locale from the filename: `locales/en.json` is English and `locales/fr-CA.json` is Canadian French. JSON, YAML, TOML, and CSV produce the same catalog. For feature files such as `locales/en/auth.json`, use `LoadNamespacesFS` instead; see [namespaces](../namespaces/).

## Create a project

Use Go 1.25 or later. Run these commands in a new directory:

```sh
mkdir intl-files
cd intl-files
go mod init example.com/intl-files
go get github.com/waterkyuu/go-intl
mkdir locales
```

The following sections define equivalent files in each format. The complete loading example uses JSON; the same API loads the other formats by their file extensions.

## JSON definitions

JSON accepts nested objects and flat dotted keys. Objects are containers; their leaves must be strings, not numbers, booleans, arrays, or null.

```json title="locales/en.json"
{
  "auth": {
    "hello": "Hello, {name}!",
    "items": "{n, plural, one {# item} other {# items}}",
    "optional": "Default text"
  }
}
```

```json title="locales/fr.json"
{
  "auth": {
    "hello": "Bonjour, {name}!",
    "optional": ""
  }
}
```

The missing French `auth.items` falls back to English. The explicitly empty `auth.optional` stays empty.

## YAML definitions

Nested mappings become dotted keys: `auth` → `hello` becomes `auth.hello`. Quote ICU messages, especially messages starting with `{` or containing `#`. All message leaves must be strings: use `"42"` and `"true"` when those are display text.

```yaml title="locales/en.yaml"
auth:
  hello: "Hello, {name}!"
  items: "{n, plural, one {# item} other {# items}}"
  optional: "Default text"
```

```yaml title="locales/fr.yaml"
auth:
  hello: "Bonjour, {name}!"
  optional: ""
```

Both `.yaml` and `.yml` extensions are supported.

## TOML definitions

Tables become key prefixes. A quoted dotted key such as `"auth.hello"` at the document root also works. Do not define the same key again inside `[auth]`. Values must be strings.

```toml title="locales/en.toml"
[auth]
hello = "Hello, {name}!"
items = "{n, plural, one {# item} other {# items}}"
optional = "Default text"
```

```toml title="locales/fr.toml"
[auth]
hello = "Bonjour, {name}!"
optional = ""
```

## CSV definitions

CSV uses full keys and requires the header `key,message`. Quote fields containing commas, quotes, or newlines using standard CSV quoting. The patterns below contain commas, so their fields are quoted.

```csv title="locales/en.csv"
key,message
auth.hello,"Hello, {name}!"
auth.items,"{n, plural, one {# item} other {# items}}"
auth.optional,Default text
```

```csv title="locales/fr.csv"
key,message
auth.hello,"Bonjour, {name}!"
auth.optional,
```

## Load and use the files

`LoadFS` decodes files; `New` validates locale tags, rejects duplicate keys, and compiles message patterns. Check both errors before using the catalog.

```go title="main.go"
package main

import (
    "fmt"
    "log"
    "os"

    "github.com/waterkyuu/go-intl"
)

// main loads JSON translations and renders French messages.
func main() {
    sources, err := intl.LoadFS(os.DirFS("."), "locales/*.json")
    if err != nil {
        log.Fatal(err)
    }
    catalog, err := intl.New("en", sources...)
    if err != nil {
        log.Fatal(err)
    }
    t := catalog.Translations("fr", "auth")
    fmt.Println(t("hello", intl.Values{"name": "Ada"}))
    fmt.Println(t("items", intl.Values{"n": 2}))
    fmt.Printf("optional=%q\n", t("optional"))
}
```

Run:

```sh
go run .
```

Output:

```text
Bonjour, Ada!
2 items
optional=""
```

To load another format, replace the `LoadFS` call in the example with the corresponding call below.

| Format         | Loading call                                   |
| -------------- | ---------------------------------------------- |
| JSON           | `intl.LoadFS(os.DirFS("."), "locales/*.json")` |
| YAML (`.yaml`) | `intl.LoadFS(os.DirFS("."), "locales/*.yaml")` |
| YAML (`.yml`)  | `intl.LoadFS(os.DirFS("."), "locales/*.yml")`  |
| TOML           | `intl.LoadFS(os.DirFS("."), "locales/*.toml")` |
| CSV            | `intl.LoadFS(os.DirFS("."), "locales/*.csv")`  |

Run again; the equivalent files produce the same output:

```sh
go run .
```

Paths are relative to the supplied `fs.FS`. Here `os.DirFS(".")` means the process working directory: run from the project root. Every pattern must match at least one file. Several patterns may mix formats if they contribute distinct keys per locale. Loading all the equivalent formats above together would duplicate `auth.hello` and fail.

## Embed source files

To ship JSON inside the executable, replace `main.go` with this complete alternative. Keep the two JSON files above. The directive's paths are relative to the Go file containing it.

```go title="main.go (embedded JSON alternative)"
package main

import (
    "embed"
    "fmt"
    "log"

    "github.com/waterkyuu/go-intl"
)

// files holds translations captured at Go build time.
//go:embed locales
var files embed.FS

// main compiles embedded source messages once at startup.
func main() {
    sources, err := intl.LoadFS(files, "locales/*.json")
    if err != nil {
        log.Fatal(err)
    }
    catalog, err := intl.New("en", sources...)
    if err != nil {
        log.Fatal(err)
    }
    t := catalog.Translations("fr", "auth")
    fmt.Println(t("hello", intl.Values{"name": "Ada"}))
    fmt.Println(t("items", intl.Values{"n": 2}))
    fmt.Printf("optional=%q\n", t("optional"))
}
```

Run to get the same three output lines:

```sh
go run .
```

Rebuild after editing embedded files. Embedding source JSON still parses JSON and compiles ICU at startup; [AOT](../aot/) moves that compilation into the build.

## Native Go definitions

`intl.Define(locale, map[string]string{...})` creates a source without a data file. Use full keys such as `auth.hello`; Go filenames and package names do not add prefixes. The [get started guide](../get-started/) contains a complete program.

Split large native catalogs across multiple `Define` calls, then pass every source to one `New`. Sources for the same locale must have disjoint keys. `Define` copies its input map; changing the original map does not change the catalog.

## Common errors and updates

| Symptom                | What to check                                                                  |
| ---------------------- | ------------------------------------------------------------------------------ |
| No matching files      | Working directory, filesystem root, extension, and glob                        |
| Invalid locale         | Use `en.json`, not `english.json`; use the namespace loader for `en/auth.json` |
| Non-string message     | Quote YAML/TOML display values; use strings at JSON leaves                     |
| Duplicate key          | Look for overlapping sources or nested/flat definitions of the same key        |
| Invalid pattern        | Check braces, supported formatters, and required `other` branches              |
| Default locale missing | Include an English source when calling `New("en", ...)`                        |

Load once and share the immutable catalog. To reload disk translations, build a new catalog, publish it using your application's synchronization, and bind new translators. Existing translators keep their original catalog.
