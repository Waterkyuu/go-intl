# Ahead-of-time compilation

AOT compiles translation files and ICU patterns during the build. Runtime loading still validates compiled data and constructs catalog indexes and locale formatters. It uses the existing renderer and preserves language matching, per-key fallback, namespaces, empty translations, `Raw`, and `Has`.

## Load existing catalogs with v0.3.0

The v0.2 compiled format remains compatible. Keep existing artifacts when upgrading. If an older generated constructor takes no arguments, regenerate it with the application's compiler before passing options.

`GenerateGo` and `WriteCompiled` omit runtime options. If the application uses `intl.WithFallbacks` or `intl.WithLocaleFallbacks`, reapply those options at load time. Zone fields default to localized GMT offsets. To retain localized names, use the call matching your artifact.

| Artifact | Load with localized zone names |
| --- | --- |
| Generated Go package | `locales.NewCatalog(intl.WithTimeZoneNames())` |
| Compiled Go records | `intl.NewCompiled(data, intl.WithTimeZoneNames())` |
| Binary bytes | `intl.LoadCompiled(blob, intl.WithTimeZoneNames())` |

## Choose a deployment model

| Requirement | Approach | Translation updates |
| --- | --- | --- |
| Translations ship with the application | Generate Go data; call its constructor once | Regenerate and rebuild the application |
| Update translations independently of the executable | Generate a binary file; read it and call `intl.LoadCompiled` once | Regenerate the file, load a new catalog, and rebind translators |
| Ship compiled binary data inside one executable | Embed the binary file with `go:embed`; call `intl.LoadCompiled` once | Regenerate and rebuild the application |
| Compile new raw translation resources at runtime | Keep `LoadFS` or `LoadNamespacesFS` followed by `intl.New` | Load new sources and build a new catalog |

Use AOT when build-time translation validation or startup work matters. It does not make warmed rendering faster by itself, imply zero allocations, or guarantee lower total memory or executable size. Generated Go can increase Go compilation work for large catalogs. Avoid rebuilding a catalog for each key or request.

## Prepare sources and align versions

The examples use an application module named `example.com/intl-demo`. Substitute the application's actual module path in imports. Use the same go-intl version for generation and runtime loading. The following command selects v0.3.0 for both.

```sh
go get github.com/waterkyuu/go-intl@v0.3.0
```

Run the following generation commands from the application module root. `go run github.com/waterkyuu/go-intl/cmd/go-intl` uses the version selected by that module, rather than an unrelated globally installed CLI.

Create `locales/en.json`:

```json
{"auth":{"hello":"Hello, {name}!","items":"{n, plural, one {# item} other {# items}}"}}
```

Create `locales/fr.json`:

```json
{"auth":{"hello":"Bonjour, {name}!"}}
```

The default locale must have a source. The compiler uses the existing source loaders and rejects invalid ICU, invalid locales, and duplicate keys before replacing an output file. The output extension does not select its format: use `-format go` or `-format binary` explicitly when needed.

## Generate Go data

```sh
go run github.com/waterkyuu/go-intl/cmd/go-intl compile -default en -package locales -out locales/locales_gen.go ./locales
```

The default format is Go and the default constructor is `NewCatalog`; use `-func` to choose another name. The generated file belongs to the application's `locales` package and imports the go-intl runtime. Call its constructor once at startup:

```go
package main

import (
	"fmt"
	"log"

	"example.com/intl-demo/locales"
	"github.com/waterkyuu/go-intl"
)

// main loads generated Go data once and binds a scoped translator.
func main() {
	catalog, err := locales.NewCatalog()
	if err != nil {
		log.Fatal(err)
	}
	t := catalog.Translations("fr", "auth")
	fmt.Println(t("hello", intl.Values{"name": "Ada"})) // Bonjour, Ada!
	fmt.Println(t("items", intl.Values{"n": 2}))        // 2 items (English fallback)
}
```

The constructor calls `intl.NewCompiled`, without reading JSON or parsing ICU at runtime. Deploy the executable; the source translation files are not runtime dependencies.

For `go generate`, add `locales/generate.go`:

```go
package locales

//go:generate go run github.com/waterkyuu/go-intl/cmd/go-intl compile -default en -package locales -out locales_gen.go .
```

Run generation before tests and builds; `go build` does not run generators automatically:

```sh
go generate ./locales
go test ./...
go build ./...
```

If generated artifacts are tracked, CI can regenerate and check for a diff in those artifacts. Otherwise, generate them before compilation in each build. Respect the project's existing generated-file and ignore rules.

## Generate a binary file

```sh
go run github.com/waterkyuu/go-intl/cmd/go-intl compile -default en -format binary -out locales.intl ./locales
```

For independent translation updates, read the artifact and load it once:

```go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/waterkyuu/go-intl"
)

// main reads compiled data once and reuses its catalog for translation.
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
	fmt.Println(t("hello", intl.Values{"name": "Ada"})) // Bonjour, Ada!
	fmt.Println(t("items", intl.Values{"n": 2}))        // 2 items (English fallback)
}
```

Deploy `locales.intl` with the executable. This example resolves it against the process working directory; choose a resource path appropriate to the application's deployment. Regenerating an external artifact does not require rebuilding the executable when the compiled format is compatible. Loading a new file does not mutate an existing catalog: publish a new catalog and rebind translators using the application's synchronization model.

For a single executable with embedded binary data, put `locales.intl` beside the Go source and replace the `os` import and file read with an embedded variable:

```go
import _ "embed"

// compiledLocales contains the binary artifact generated before the Go build.
//go:embed locales.intl
var compiledLocales []byte

// Load constructs a catalog from the embedded artifact.
func Load() (*intl.Catalog, error) {
	return intl.LoadCompiled(compiledLocales)
}
```

This snippet also needs the go-intl import. Embedded binary data still passes through `LoadCompiled`; embedding source JSON and calling `intl.New` remains dynamic compilation. Changes to embedded artifacts require rebuilding the executable.

## Namespace files and native Go sources

For inputs such as `locales/en/auth.json`, add `-layout namespaces` to either compilation command. The immediate parent directory supplies the locale, and the filename stem supplies the namespace. Keep relative keys inside the file: `{"hello":"Hello, {name}!"}` becomes `auth.hello`; an outer `auth` object would create `auth.auth.hello`. Render with `catalog.Translations("fr", "auth")` as above.

Applications with native `intl.Define` sources can use a separate build-time generator: assemble and compile the sources with `intl.New`, then call `catalog.GenerateGo(writer, packageName, functionName)` or `catalog.WriteCompiled(writer)`. Keep that source-compilation step out of the application's runtime loading path.

## Validate and regenerate

- Check generated and dynamically compiled catalogs against representative messages, including interpolation, plurals, namespace lookup, missing-key fallback and empty translations. Compare `Raw` and `Has` when the application relies on them.
- Keep the compiler and runtime aligned when upgrading go-intl. Compiled catalogs carry format versions; an incompatible runtime returns an error asking for regeneration. Treat the public `Compiled*` types as generator-owned data, not a hand-authored instruction API.
- Loaders retain their input-isolation contract: callers can reuse or change supplied byte buffers or compiled Go records after loading returns. AOT loading still performs validation and allocation.
- Measure loading through the first translation separately from warmed rendering. Cumulative allocated bytes are not retained heap or peak process memory. Go-data startup benchmarks can exclude static input storage that is already present before measurement.
