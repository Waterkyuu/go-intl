---
title: Namespaces
description: Split translations into language directories and feature files, load mixed formats, and render scoped messages with fallback.
sidebar:
  order: 3
---

## Organize messages by feature

A namespace is a case-sensitive key prefix: `auth.title` and `common.title` are different messages. A translator scoped to `auth` accepts `t("title")`.

| File layout            | Loader             | Locale                | Prefix               |
| ---------------------- | ------------------ | --------------------- | -------------------- |
| `locales/fr.yaml`      | `LoadFS`           | Filename stem `fr`    | Keys inside the file |
| `locales/fr/auth.yaml` | `LoadNamespacesFS` | Immediate parent `fr` | Filename stem `auth` |

The layout is explicit. `LoadFS` does not automatically recognize language directories.

## Prepare the project

```sh
mkdir intl-namespaces
cd intl-namespaces
go mod init example.com/intl-namespaces
go get github.com/waterkyuu/go-intl
mkdir -p locales/en locales/fr
```

Create the following files. Mixing formats is optional; using YAML for every namespace also works.

```text
intl-namespaces/
├── go.mod
├── main.go
└── locales/
    ├── en/
    │   ├── auth.yaml
    │   ├── common.toml
    │   └── settings.account.json
    └── fr/
        ├── auth.yaml
        └── common.toml
```

```yaml title="locales/en/auth.yaml"
title: "Sign in"
hello: "Hello, {name}!"
form:
  submit: "Continue"
```

```yaml title="locales/fr/auth.yaml"
title: "Connexion"
hello: "Bonjour, {name}!"
```

```toml title="locales/en/common.toml"
cancel = "Cancel"
```

```toml title="locales/fr/common.toml"
cancel = "Annuler"
```

```json title="locales/en/settings.account.json"
{ "title": "Account settings" }
```

`title` in `auth.yaml` becomes `auth.title`; `form.submit` becomes `auth.form.submit`. Do not wrap these files in another `auth:` mapping: that creates `auth.auth.title`. The dotted filename `settings.account.json` creates the prefix `settings.account`.

## Load and translate

Save this as `main.go`. Every pattern must match at least one file; use filesystem slash paths, including on Windows.

```go title="main.go"
package main

import (
    "fmt"
    "log"
    "os"

    "github.com/waterkyuu/go-intl"
)

// main loads feature files and renders scoped French translations.
func main() {
    sources, err := intl.LoadNamespacesFS(os.DirFS("."),
        "locales/*/*.yaml",
        "locales/*/*.toml",
        "locales/*/*.json",
    )
    if err != nil {
        log.Fatal(err)
    }
    catalog, err := intl.New("en", sources...)
    if err != nil {
        log.Fatal(err)
    }
    auth := catalog.Translations("fr", "auth")
    common := catalog.Translations("fr", "common")
    account := catalog.Translations("fr", "settings", "account")
    fmt.Println(auth("title"))
    fmt.Println(auth("hello", intl.Values{"name": "Ada"}))
    fmt.Println(auth("form.submit"))
    fmt.Println(common("cancel"))
    fmt.Println(account("title"))
}
```

Run from the project root:

```sh
go run .
```

Output:

```text
Connexion
Bonjour, Ada!
Continue
Annuler
Account settings
```

Fallback applies per full key. French provides the title and greeting; English supplies the missing form button and account title. A message from `common` cannot satisfy a missing `auth` key.

## Scope an already selected locale

The following code can be added after the existing translation calls in `main`:

```go
locale := catalog.Locale("fr")
authForm := locale.Scope("auth").Scope("form")
fmt.Println(authForm.Text("submit")) // Continue
```

Scopes append prefixes. A translator scoped to `auth` expects `title`, not `auth.title`. Use an unscoped translator for full keys. `locale.Translations("auth")` binds a callable translator from the selected locale.

## Embed the namespace directory

In the complete program above, replace the `os` import with `embed`. Add this variable between the imports and `main`, and pass `files` instead of `os.DirFS(".")` to `LoadNamespacesFS`:

```go
// files contains the namespace directory captured at build time.
//go:embed locales
var files embed.FS
```

Keep the patterns and other calls unchanged. Run to get the same output:

```sh
go run .
```

Rebuild after changing embedded files. See [source embedding](../catalogs/#embed-source-files) for a full embedding example.

## Migrate an existing locale file

If `locales/en.yaml` contains `auth: {title: "Sign in"}`, move the contents of `auth` to `locales/en/auth.yaml` as `title: "Sign in"`. Repeat for other locales and features. Switch the loader to `LoadNamespacesFS` with `locales/*/*.yaml`. Callers using `auth.title` need no changes.

Remove the old copies from the loaded sources to avoid duplicate keys. Filename stems are case-sensitive: `Auth.yaml` defines a different namespace from `auth.yaml`. Keep the locale immediately above the file: `locales/en/screens/auth.yaml` would incorrectly use `screens` as its locale.

For native Go definitions, split sources across Go files but keep full keys in every `Define` map. Go filenames do not add namespaces.

## Check and compile the same layout

Use `-layout namespaces` with the CLI. The [CLI guide](../cli/#work-with-namespace-files) covers extraction, checking, and merging. [AOT compilation](../aot/#compile-namespace-directories) uses the same layout, keys, and fallback behavior.
