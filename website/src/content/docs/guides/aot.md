---
title: Ahead-of-time compilation
description: Compile translations into generated Go data or binary catalogs, load and embed artifacts, and integrate regeneration into builds.
sidebar:
  order: 7
---

## What AOT does

Ahead-of-time compilation parses translation files and compiles ICU patterns during your build. The application loads compiled data instead of compiling source patterns at startup. It keeps the same translation calls, namespaces, language matching, per-key fallback, empty translations, `Has`, and `Raw`.

Date and time placeholders work by default. Compiled data stores the patterns. To show localized time zone names, pass the option when loading, using `locales.NewCatalog(intl.WithTimeZoneNames())` or `intl.LoadCompiled(data, intl.WithTimeZoneNames())`. The same data works with either setting.

Choose the deployment model based on how you update translations:

| Model                   | Runtime loading                            | Update procedure                                      |
| ----------------------- | ------------------------------------------ | ----------------------------------------------------- |
| Generated Go data       | Call the generated constructor             | Regenerate and rebuild the executable                 |
| External binary catalog | Read a file and call `intl.LoadCompiled`   | Generate a compatible artifact and load a new catalog |
| Embedded binary catalog | Call `intl.LoadCompiled` on embedded bytes | Regenerate and rebuild the executable                 |
| Source files            | `LoadFS` or `LoadNamespacesFS`, then `New` | Decode and compile new source files                   |

AOT moves source compilation into the build; it does not change the warmed renderer. Loading still validates data, allocates owned runtime structures, and constructs indexes and locale formatters.

## Prepare source translations

Use Go 1.25 or later. In a new directory:

```sh
mkdir intl-aot
cd intl-aot
go mod init example.com/intl-aot
go get github.com/waterkyuu/go-intl
mkdir locales
```

Create these files:

```yaml title="locales/en.yaml"
auth:
  hello: "Hello, {name}!"
  items: "{n, plural, one {# item} other {# items}}"
```

```yaml title="locales/fr.yaml"
auth:
  hello: "Bonjour, {name}!"
```

All commands below run from the project root. The compilation commands use your application's selected module version without a version suffix. Keep compiler and runtime versions aligned.

## Generate Go data

Compile the source files into a package named `locales`:

```sh
go run github.com/waterkyuu/go-intl/cmd/go-intl compile -default en -format go -package locales -out locales/locales_gen.go ./locales
```

The command creates `locales/locales_gen.go`. The default constructor is `NewCatalog`; change it with `-func` if needed. The output directory must already exist. Invalid sources fail generation before an existing output file is replaced.

The generated package import begins with your application's module path; replace `example.com/intl-aot` if your module has another name.

```go title="main.go"
package main

import (
    "fmt"
    "log"

    "example.com/intl-aot/locales"
    "github.com/waterkyuu/go-intl"
)

// main constructs a catalog from generated Go records once at startup.
func main() {
    catalog, err := locales.NewCatalog()
    if err != nil {
        log.Fatal(err)
    }
    t := catalog.Translations("fr", "auth")
    fmt.Println(t("hello", intl.Values{"name": "Ada"}))
    fmt.Println(t("items", intl.Values{"n": 2}))
}
```

Run:

```sh
go run .
go build -o intl-aot .
```

Output:

```text
Bonjour, Ada!
2 items
```

The second line comes from English fallback. The generated constructor calls `intl.NewCompiled`; it does not read YAML or parse ICU at runtime. Deploy the executable without the source YAML files. The generated Go file must be available when building, but it is not a separate runtime asset.

## Load an external binary catalog

Using the same source files, generate a binary artifact:

```sh
go run github.com/waterkyuu/go-intl/cmd/go-intl compile -default en -format binary -out locales.intl ./locales
```

The `-format` flag selects the output format; a filename extension alone does not select binary output. Replace `main.go` with this complete alternative:

```go title="main.go (external binary alternative)"
package main

import (
    "fmt"
    "log"
    "os"

    "github.com/waterkyuu/go-intl"
)

// main reads a compiled artifact and loads it once.
func main() {
    data, err := os.ReadFile("locales.intl")
    if err != nil {
        log.Fatal(err)
    }
    catalog, err := intl.LoadCompiled(data)
    if err != nil {
        log.Fatal(err)
    }
    t := catalog.Translations("fr", "auth")
    fmt.Println(t("hello", intl.Values{"name": "Ada"}))
    fmt.Println(t("items", intl.Values{"n": 2}))
}
```

Run to get the same two output lines:

```sh
go run .
```

Deploy both the executable and `locales.intl`. This example resolves the path from the process working directory; use your application's configured resource path in production.

To update translations independently, regenerate `locales.intl`, load it into a new catalog, and publish that catalog using your application's synchronization. Existing translators retain their old catalog and must be rebound. Failed loading should leave your previously published catalog in use.

## Embed a binary catalog

Generate `locales.intl` with the preceding command, then replace `main.go` with this alternative:

```go title="main.go (embedded binary alternative)"
package main

import (
    _ "embed"
    "fmt"
    "log"

    "github.com/waterkyuu/go-intl"
)

// compiledLocales contains the artifact generated before the Go build.
//go:embed locales.intl
var compiledLocales []byte

// main loads compiled data embedded in the executable.
func main() {
    catalog, err := intl.LoadCompiled(compiledLocales)
    if err != nil {
        log.Fatal(err)
    }
    t := catalog.Translations("fr", "auth")
    fmt.Println(t("hello", intl.Values{"name": "Ada"}))
    fmt.Println(t("items", intl.Values{"n": 2}))
}
```

Run to get the same output, then build the executable:

```sh
go run .
go build -o intl-aot .
```

Deploy the executable alone. Embedded binary data still goes through validation and loading; it is different from embedding raw YAML and calling `New`.

## Regenerate during builds

For generated Go, add this file alongside `locales_gen.go`:

```go title="locales/generate.go"
package locales

//go:generate go run github.com/waterkyuu/go-intl/cmd/go-intl compile -default en -format go -package locales -out locales_gen.go .
```

Generation executes in the directive's directory, so `.` here means `locales`, not the project root. Run:

```sh
go generate ./locales
go test ./...
go build ./...
```

Go builds do not run generators automatically. For either binary model, run the binary compilation command before building or packaging. If artifacts are tracked, CI can regenerate and check those artifacts for a diff. Otherwise generate them in every build. Follow the repository's ignore rules.

## Compile namespace directories

For a separate project using `locales/en/auth.yaml` and `locales/fr/auth.yaml`, keep relative keys inside each file:

```yaml title="locales/en/auth.yaml (namespace layout)"
hello: "Hello, {name}!"
items: "{n, plural, one {# item} other {# items}}"
```

```yaml title="locales/fr/auth.yaml (namespace layout)"
hello: "Bonjour, {name}!"
```

Add `-layout namespaces` to compilation:

```sh
go run github.com/waterkyuu/go-intl/cmd/go-intl compile -layout namespaces -default en -format go -package locales -out locales/locales_gen.go ./locales
go run github.com/waterkyuu/go-intl/cmd/go-intl compile -layout namespaces -default en -format binary -out locales.intl ./locales
```

Choose the command for your deployment model. The earlier `main.go` programs still work and print the same output. Do not leave the old locale-file copies in this directory when switching layouts. See [namespaces](../namespaces/) for a larger directory example.

## Compile native Go definitions

For sources defined with `intl.Define`, a build-time generator can construct the catalog with `intl.New` and write compiled data. In the same application module, create `cmd/compile-locales/main.go`:

```go title="cmd/compile-locales/main.go"
package main

import (
    "bytes"
    "log"
    "os"

    "github.com/waterkyuu/go-intl"
)

// main compiles native definitions into a binary artifact during the build.
func main() {
    catalog, err := intl.New("en",
        []intl.Source{
            intl.Define("en", map[string]string{
                "auth.hello": "Hello, {name}!",
                "auth.items": "{n, plural, one {# item} other {# items}}",
            }),
            intl.Define("fr", map[string]string{
                "auth.hello": "Bonjour, {name}!",
            }),
        })
    if err != nil {
        log.Fatal(err)
    }
    var out bytes.Buffer
    if err := catalog.WriteCompiled(&out); err != nil {
        log.Fatal(err)
    }
    if err := os.WriteFile("locales.intl", out.Bytes(), 0644); err != nil {
        log.Fatal(err)
    }
}
```

Run the generator from the module root:

```sh
go run ./cmd/compile-locales
```

It creates `locales.intl` without command output. Use either binary-loading `main.go` above and run:

```sh
go run .
```

The application prints `Bonjour, Ada!` and `2 items` again. In a real project, import and assemble your existing native sources in the generator instead of duplicating their definitions.

To emit Go data instead, replace `catalog.WriteCompiled(&out)` with `catalog.GenerateGo(&out, "locales", "NewCatalog")` and write the buffer to `locales/locales_gen.go`; create that directory first. Then use the generated-Go application above. Both methods accept an `io.Writer` and return an error. Keep source compilation in the generator: calling `New` in application startup retains that compilation work.

Alternatively, [extract native definitions with the CLI](../cli/#extract-native-go-definitions), then compile the extracted files with the commands above.

## Troubleshoot and upgrade

| Problem                                 | Resolution                                                                                    |
| --------------------------------------- | --------------------------------------------------------------------------------------------- |
| Generated package cannot be imported    | Check the module path and generate the Go file before building                                |
| Missing embed pattern                   | Generate `locales.intl` beside the Go file before the Go build                                |
| Wrong output format                     | Specify `-format go` or `-format binary` explicitly                                           |
| Invalid locale in a namespace directory | Add `-layout namespaces` and keep the locale as the immediate parent                          |
| Unsupported compiled format version     | Align compiler/runtime versions and regenerate artifacts                                      |
| Changes do not appear                   | Regenerate, rebuild embedded artifacts, or load a new external catalog and rebind translators |

Compiled artifacts carry version and integrity checks; handle `LoadCompiled` errors. Public compiled record types are intended for generated data, not manually authored instructions. Loaders own their runtime data, so callers may reuse supplied buffers after loading returns. Test representative messages, fallback, and empty translations when updating compiler or runtime versions.
