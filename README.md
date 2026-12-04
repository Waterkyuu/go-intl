<div align="center">
  <img src="./assets/logo-go-intl.png" width="300" alt="go-intl logo"/>
  <h1>go-intl</h1>
  <p><em>A high-performance Go internationalization library with a simple API for sharing translations across terminal, desktop, and server applications.</em></p>
  <p style="color: #2879c9"><strong><em>go-intl is all gophers need</em></strong></p>
  <p><strong>English</strong> | <a href="./README.zh-CN.md">简体中文</a></p>
</div>

Pick a language once, then translate by key.

```go
t := catalog.Translations("en")
t("Inbox.title") // "Inbox"
```

A Bubble Tea model, a Fyne or MyGo window, an NSGo view, a Wails app’s local Go backend, and an HTTP handler can each select a language from the same immutable catalog.

Use the [go-intl CLI](#catalog-cli) to extract, check, merge and precompile translation catalogs.

## Performance

Apple M3 Pro, Go 1.27.1 (darwin/arm64). The ten interpolation cases use medians from the six-run v0.1.1 comparison. The two static lookups and the English plural retain the original three-run medians. Each cell reports `ns/op · B/op · allocs/op`. Speedup and memory ratio are go-i18n divided by go-intl for `ns/op` and `B/op`, respectively. A dash (`—`) means both libraries allocate zero.

<img src="./assets/benchmark.svg" width="100%" alt="13 translation benchmarks comparing go-intl and go-i18n by time, allocated bytes, allocation count, speedup, and memory ratio"/>

[v0.1.1 benchmark results](https://github.com/Waterkyuu/go-intl/releases/tag/v0.1.1) · [Original benchmarks and methodology](./PERFORMANCE.md)

[The design behind go-intl](https://waterkyuu.hashnode.dev/the-definitive-answer-to-internationalization-in-go-behind-go-intl-s-high-performance-design)

## Get started

The core package requires Go 1.25 or later. To try the example in a new module, run the commands below. In an existing Go module, run just the `go get` command.

```sh
mkdir intl-demo
cd intl-demo
go mod init example.com/intl-demo
go get github.com/waterkyuu/go-intl
```

Save this program as `main.go` in the demo module and run `go run .`. The import path ends in `go-intl` and the package name is `intl`.

```go
package main

import (
	"fmt"
	"log"

	"github.com/waterkyuu/go-intl"
)

func main() {
	catalog, err := intl.New("en",
		intl.Define("en", map[string]string{
			"Inbox.title": "Inbox",
			"Inbox.hello": "Hello, {name}!",
			"Inbox.count": "{n, plural, =0 {No unread messages} one {# unread message} other {# unread messages}}",
			"Inbox.state": "{online, select, true {Online} other {Offline}}",
		}),
		intl.Define("fr", map[string]string{
			"Inbox.title": "Boîte de réception",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}

	t := catalog.Translations("en", "Inbox")
	fmt.Println(t("title"))                              // Inbox
	fmt.Println(t("hello", intl.Values{"name": "Ada"}))  // Hello, Ada!
	fmt.Println(t("count", intl.Values{"n": 2}))         // 2 unread messages
	fmt.Println(t("state", intl.Values{"online": true})) // Online
}
```

To omit the namespace, pass the full key. This example uses the same catalog:

```go
fr := catalog.Translations("fr")
fmt.Println(fr("Inbox.title"))                      // Boîte de réception
fmt.Println(fr("Inbox.count", intl.Values{"n": 2})) // 2 unread messages
```

The first argument to `intl.New` sets the fallback language. Here, `"en"` supplies the missing French translation for `Inbox.count`. To change the fallback, pass the desired language tag and include a source for that language.

## Translation files

Put native definitions in ordinary `.go` files with `intl.Define`. The function snapshots the map. Load data files from disk or embed them in the application binary. With `intl.LoadFS`, each filename's stem is its BCP 47 language tag, such as `fr-CA.toml`. Multiple files for one language can contribute disjoint keys.

Place `locales/en.json` next to this Go file, then add more locales to the directory as needed.

```go
package locales

import (
	"embed"

	"github.com/waterkyuu/go-intl"
)

//go:embed locales/*
var files embed.FS

// Load compiles the embedded translations at application startup.
func Load() (*intl.Catalog, error) {
	sources, err := intl.LoadFS(files, "locales/*")
	if err != nil {
		return nil, err
	}
	return intl.New("en", sources...)
}
```

| Source | Example defining the same key |
| --- | --- |
| Go | `intl.Define("en", map[string]string{"Inbox.title": "Inbox"})` |
| JSON | `{"Inbox": {"title": "Inbox"}}` |
| TOML | `Inbox.title = "Inbox"` |
| YAML | `Inbox: {title: Inbox}` |
| CSV | Header `key,message`, followed by a row `Inbox.title,Inbox` |

JSON, TOML and YAML also accept dotted string keys. CSV supports quoted commas and multiline messages. Empty translations are valid. File decoding errors identify the file. Catalog construction reports the locale, key and source for invalid patterns and overlapping definitions.

### Split files by namespace

When a translation file grows large, split it by business feature. Use `intl.LoadNamespacesFS` to keep files such as `auth.json` and `common.json` inside each language directory. Each file contains relative keys; the loader adds its filename as the namespace so different features can use the same short keys.

```text
locales/
├── en/
│   ├── auth.json
│   └── common.json
└── fr/
    ├── auth.json
    └── common.json
```

For example, `locales/en/auth.json` contains:

```json
{
  "title": "Sign in",
  "form": {
    "submit": "Submit"
  }
}
```

In the embedded loader above, `files` is the `embed.FS` containing the `locales` directory. Replace the `LoadFS` call with:

```go
sources, err := intl.LoadNamespacesFS(files, "locales/*/*.json")
```

The immediate parent directory supplies the language, and the filename stem supplies the case-sensitive namespace. This file defines `auth.title` and `auth.form.submit`. Do not repeat the `auth` wrapper inside the file. Nested objects and dotted keys remain relative to that namespace.

After compiling the catalog, bind the namespace once for the view:

```go
t := catalog.Translations("en", "auth")
fmt.Println(t("title"))       // Sign in
fmt.Println(t("form.submit")) // Submit
```

The rendering snippet requires `fmt`.

All `LoadFS` formats and glob rules apply. Compile the returned sources with `intl.New` as above; language fallback and duplicate-key validation are unchanged. The existing `LoadFS` filename convention remains available.

## Languages, namespaces and errors

`catalog.Locale("fr-CA")` binds a client preference. `catalog.Match(header)` negotiates an HTTP `Accept-Language` header. Missing messages inherit from registered CLDR parents, then the configured default and its registered parents. Plurals and message placeholders use the language that supplied the pattern. Each request can safely retain its own selection.

```go
package web

import (
	"io"
	"net/http"

	"github.com/waterkyuu/go-intl"
)

// Inbox renders a title in the language negotiated for this request.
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

For a terminal or desktop app, store `catalog.Translations(preference, "Inbox")` in the model or window. Bind a new translator when the user changes language. Build a replacement catalog before publishing updated translations if your application supports reloads.

| Call | Result |
| --- | --- |
| `inbox := locale.Scope("Inbox")` | A namespace with `Text`, `Format`, `Has` and `Raw` |
| `inbox.Scope("toolbar").Text("save")` | The same message as `locale.Text("Inbox.toolbar.save")` |
| `inbox.Format("count", intl.Values{"n": 3})` | Rendered text and an inspectable error. Missing keys wrap `intl.ErrMissingMessage` |
| `inbox.Text("unknown")` | The fully qualified key on lookup or formatting failure |
| `inbox.Raw("count")` | Original ICU pattern and a presence flag |
| `inbox.Has("count")` | Whether the key exists anywhere in the fallback chain |

## Message syntax

| Feature | Pattern |
| --- | --- |
| Named value | `Hello, {name}` |
| Boolean or enum | `{role, select, admin {Manage} other {View}}` |
| Cardinal | `{n, plural, =0 {Empty} one {# item} other {# items}}` |
| Ordinal | `{n, selectordinal, one {#st} two {#nd} few {#rd} other {#th}}` |
| Offset | `{n, plural, offset:1 =1 {Just you} one {You and one guest} other {You and # guests}}` |
| Number | `{price, number}`, `{n, number, integer}`, `{share, number, percent}` |
| Date and time | `{when, date, long}`, `{when, time, short}` with a Go `time.Time` |
| Rich text | `Read <strong>{title}</strong>` with `intl.Values{"title": "Inbox", "strong": func(s string) string { return "**" + s + "**" }}` |
| Literal syntax | `'{name}'` renders literal braces. `''` renders one apostrophe |

Each `select`, `plural` or `selectordinal` requires an `other` case. Each case can contain nested messages. Exact plural selectors use the original count. The category and `#` use the adjusted count. Only the selected branch needs values. Rich-text callbacks return strings, so a UI can apply terminal styles or other presentation. For HTML output, pass translated text through the escaping appropriate to its output context.

Standalone locale helpers include `Number`, `Percent`, `Currency`, `Date`, `Time`, `LanguageName`, `List` and `RelativeTime`. Dates retain the location on the supplied `time.Time`. Currency accepts an ISO 4217 code and returns an error for unknown codes. `List` uses long conjunction patterns. `RelativeTime` uses elapsed durations with 24-hour days and months of one twelfth of a 365-day year.

Use `locale.RightToLeft()` to choose the layout direction for the selected language and script.

<a name="catalog-tooling"></a>

## Catalog CLI

Install the `go-intl` command with Go 1.25 or later.

```sh
go install github.com/waterkyuu/go-intl/cmd/go-intl@latest
go-intl --help
```

From the repository root, try the extraction, validation and merge commands with the English and Spanish messages shared by the client examples.

```sh
catalogs=$(mktemp -d)
go-intl extract -locale en ./examples/clients/internal/counter > "$catalogs/en.json"
go-intl extract -locale es ./examples/clients/internal/counter > "$catalogs/es.json"
go-intl check -base "$catalogs/en.json" "$catalogs/es.json"
go-intl merge -base "$catalogs/en.json" "$catalogs/es.json"
```

- `extract` reads `intl.Define` calls, including calls through an import alias, and writes JSON to standard output. The language tag and the keys and values of the `map[string]string` literal must be string literals. Go code can still call `intl.Define` with runtime values.
- `check` validates message patterns and exits with a nonzero status if a catalog is invalid or missing keys from the base catalog. Run it in CI to catch incomplete translations.
- `merge` fills missing keys with source text, preserves existing translations and writes flat JSON to standard output.
- `compile` validates translations at build time and emits Go data containing compiled instructions and interpolation descriptions. See [Ahead-of-time compilation](#ahead-of-time-compilation).

## Ahead-of-time compilation

AOT moves translation file decoding and ICU pattern parsing into the build process. The generated constructor uses `intl.NewCompiled` and the existing renderer. `Source` and `New` remain available for dynamic loading. Both paths preserve `Raw`, `Has`, empty translations, namespaces, language negotiation and fallback behavior.

For files such as `locales/en.json` and `locales/fr.yaml`, generate a Go file in your application's `locales` package:

```sh
mkdir -p locales
go-intl compile -default en -package locales -func NewCatalog \
  -out locales/locales_gen.go ./locales
```

Inputs can be individual files, quoted globs or directories. The default `-layout files` reads supported files directly inside each directory, deriving the locale from the filename. JSON, YAML, TOML and CSV use the same loading rules as `LoadFS`. Overlapping paths load each file once; duplicate keys across different files are rejected. Directory entries and message keys have deterministic ordering, with locale priority retained for language matching ties. Without `-out`, or with `-out -`, the generated file is written to standard output. With `-out`, validation and generation finish before the destination is replaced.

For `locales/en/auth.json` and `locales/fr/auth.json`, use the namespace layout:

```sh
go-intl compile -default en -layout namespaces -package locales \
  -out locales/locales_gen.go ./locales
```

This reads supported files one directory below the locale root, using the parent directory as the language and the filename stem as the namespace, just like `LoadNamespacesFS`.

After generation, call the constructor once during application startup:

```go
catalog, err := locales.NewCatalog()
if err != nil {
    log.Fatal(err)
}
t := catalog.Translations("fr", "auth")
fmt.Println(t("hello", intl.Values{"name": "Ada"}))
```

To integrate generation into a package, place this directive in `locales/generate.go`:

```go
package locales

//go:generate go run github.com/waterkyuu/go-intl/cmd/go-intl compile -default en -layout namespaces -package locales -out locales_gen.go .
```

Run `go generate ./locales` before `go build ./...`; `go build` does not run generators automatically. This command uses the CLI from your application's selected module version. Keep the generator and runtime versions aligned. Generated data includes a format version; an incompatible runtime returns an error asking you to regenerate it. Treat the exported `Compiled*` types as generator-owned data rather than hand-authoring opcodes. Applications using Go-defined sources can call `catalog.GenerateGo(writer, "locales", "NewCatalog")` after `intl.New` to generate the same representation.

AOT targets startup time and startup allocations. Loading still validates instructions and builds locale formatters, indexes, matchers and fallback chains. It copies program slices so later changes to the supplied data cannot affect the catalog. Generated Go retains original patterns for `Raw` and adds compiled data, so it can increase binary size; it does not promise a lower total memory footprint or faster warmed translations. No separate translation data file is required at runtime.

Compare startup and warmed rendering with the same fixtures:

```sh
go test -run '^$' -bench '^BenchmarkAOT(Startup|Translate)$' -benchmem -count=2 .
```

Startup benchmarks cover 1,024 literal, interpolation or complex messages. The `retained-B/catalog` metric estimates incremental live Go heap after garbage collection across 32 catalogs; it excludes the already-retained input fixtures and generated static data, and does not measure total process memory or binary size.

### AOT performance

For a single 19.35 MiB JSON file with 100,000 keys, Go-data AOT made loading through the first translation **6.45–7.33× faster**; binary-file AOT made it **2.66–3.09× faster**. Each value is the mean of two runs, with ten fresh catalogs per case per run.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./assets/aot-benchmark.dark.svg"/>
  <source media="(prefers-color-scheme: light)" srcset="./assets/aot-benchmark.svg"/>
  <img src="./assets/aot-benchmark.svg" width="100%" alt="Loading through first translation and startup allocations for JSON, Go-data AOT and binary-file AOT with 100,000 keys"/>
</picture>

The README automatically selects the light or dark SVG to match your device's theme.

These timings include catalog loading and the first translation, with a warm filesystem cache. They exclude Go compilation and process startup, and do not represent warmed single-key rendering speedups. See [PERFORMANCE.md](./PERFORMANCE.md#large-file-aot-first-translation) for full measurements and reproduction commands.

## Runnable integrations

The client examples live in a separate Go module to keep the core independent of UI frameworks. All four examples share one English and Spanish message definition and include headless view tests. The client module requires Go 1.27.3 or later.

```sh
cd examples/clients
go run ./bubbletea -locale es
go run ./fyne -locale es
go run ./mygo -locale es
go run ./nsgo -locale es
go test ./...
```

Run the HTTP example from the repository root with `go test -run ExampleCatalog_Match -v`. Run all core and CLI tests with `go test -race ./...`.

The callable translator and message conventions follow next-intl. Go catalog extraction and merge follow the workflow familiar to go-i18n users. [next-intl translations](https://next-intl.dev/docs/usage/translations) · [go-i18n](https://github.com/nicksnyder/go-i18n)

## Agent skill

Install [go-intl-best-practice](skills/go-intl-best-practice/SKILL.md) to teach your agent how to use go-intl.

[Codex Marketplace](https://developers.openai.com/plugins/build/plugins#add-a-marketplace-from-the-cli):

```bash
codex plugin marketplace add Waterkyuu/go-intl
codex plugin add go-intl@go-intl
```

[Claude Code](https://code.claude.com/docs/en/plugins/create-marketplace):

```bash
claude plugin marketplace add Waterkyuu/go-intl
claude plugin install go-intl@go-intl
```

## Contributing

To report a bug, submit a patch, or benchmark a change, start with the [contributing guide](CONTRIBUTING.md). For community concerns, see the [code of conduct](CODE_OF_CONDUCT.md). To report a vulnerability privately, follow the [security policy](SECURITY.md).

## License

go-intl is available under the [MIT License](LICENSE). The generated CLDR data carries the [Unicode License v3](internal/cldrtext/LICENSE).
