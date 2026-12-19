<div align="center">
  <img src="./assets/logo-go-intl.png" width="300" alt="go-intl logo"/>
  <h1>go-intl</h1>
  <p><em>A lightweight, high-performance Go internationalization library with a simple API for sharing translations across terminal, desktop, and server applications.</em></p>
  <p style="color: #2879c9"><strong><em>The ultimate answer to Go internationalization</em></strong></p>
  <p>
    <a href="https://waterkyuu.github.io/go-intl/"><img src="https://img.shields.io/badge/Docs-go--intl-ff8c1a.svg" alt="Docs"/></a>
    <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="MIT License"/></a>
    <a href="https://pkg.go.dev/github.com/waterkyuu/go-intl"><img src="https://pkg.go.dev/badge/github.com/waterkyuu/go-intl.svg" alt="Go Reference"/></a>
  </p>
  <p><strong>English</strong> · <a href="./README.zh-CN.md">简体中文</a> · <a href="./README.ja-JP.md">日本語</a> · <a href="./README.ko-KR.md">한국어</a> · <a href="./README.es-ES.md">Español</a> · <a href="./README.fr-FR.md">Français</a></p>
</div>

Pick a language once, then translate by key.

```go
t := catalog.Translations("en")
t("Inbox.title") // "Inbox"
```

A Bubble Tea model, a Fyne or MyGo window, an NSGo view, a Wails app’s local Go backend, and an HTTP handler can each select a language from the same immutable catalog.

Use the [go-intl CLI](#catalog-cli) to extract, check, merge and precompile translation catalogs.

## Why use go-intl?

### Simplicity

Both examples use the same three messages from a preloaded inbox catalog.

**go-intl** binds the language and namespace once. Pass a key to `t` and supply values only when the message needs them.

```go
t := catalog.Translations("en", "Inbox")

t("title")                             // Inbox
t("hello", intl.Values{"name": "Ada"}) // Hello, Ada!
t("count", intl.Values{"n": 2})        // 2 unread messages
```

**go-i18n** uses a `LocalizeConfig` for each message.

```go
loc := i18n.NewLocalizer(bundle, "en")

loc.MustLocalize(&i18n.LocalizeConfig{
	MessageID: "Inbox.title",
})
loc.MustLocalize(&i18n.LocalizeConfig{
	MessageID:    "Inbox.hello",
	TemplateData: map[string]any{"name": "Ada"},
})
loc.MustLocalize(&i18n.LocalizeConfig{
	MessageID:   "Inbox.count",
	PluralCount: 2,
})
```

### Performance

In the benchmarks below, go-intl achieved a **9.05× speedup** over go-i18n for repeated lookups of the same key (12.9 vs. 116.8 ns) and a **4.14× speedup** for an English plural (81.2 vs. 336.5 ns). Both libraries made zero allocations for the repeated lookup.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./assets/benchmark.dark.svg"/>
  <source media="(prefers-color-scheme: light)" srcset="./assets/benchmark.svg"/>
  <img src="./assets/benchmark.svg" width="100%" alt="13 translation benchmarks comparing go-intl and go-i18n by time, allocated bytes, allocation count, speedup, and memory ratio"/>
</picture>

Measured on an Apple M3 Pro with Go 1.27.1 (darwin/arm64). The ten interpolation cases use medians from the six-run v0.1.1 comparison. The two static lookups and the English plural use the original three-run medians. Each cell reports `ns/op · B/op · allocs/op`. Speedup and memory ratio are go-i18n divided by go-intl for `ns/op` and `B/op`, respectively. A dash (`—`) means both libraries allocate zero.

[v0.1.1 benchmark results](https://github.com/Waterkyuu/go-intl/releases/tag/v0.1.1) · [Original benchmarks and methodology](./PERFORMANCE.md)

[The design behind go-intl](https://waterkyuu.hashnode.dev/the-definitive-answer-to-internationalization-in-go-behind-go-intl-s-high-performance-design)

### Smaller binaries with optional formatting data

For a program that translates one key, the go-intl executable was **26.3% smaller on macOS and 27.2% smaller on Linux** than the go-i18n executable. The plain Go baseline prints the same `Ready` string directly.

| Target | Plain Go | go-intl | go-i18n | go-intl increase over plain Go |
| --- | ---: | ---: | ---: | ---: |
| macOS arm64 | 1.50 MiB | **2.53 MiB** | 3.43 MiB | +1.03 MiB |
| Linux amd64 | 1.44 MiB | **2.58 MiB** | 3.55 MiB | +1.14 MiB |

In a separate [`LoadFS` example](./benchmarks/results/loaders-2026-12-20.md#executable-sizes), switching to the built-in TOML and YAML decoders reduced the executable size by 706.4 KiB on macOS and 772 KiB on Linux.

Date and time formatting works by default. Zone fields use localized GMT offsets. Pass `intl.WithTimeZoneNames()` for localized time zone names. Import `github.com/waterkyuu/go-intl/display` for localized language names.

[Reproduce the size comparison](./benchmarks/README.md#executable-size) with Go 1.27.1 and `-trimpath -ldflags='-s -w'`. The figures measure complete executables. The incremental cost depends on what your application already links.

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
		[]intl.Source{
			intl.Define("en", map[string]string{
				"Inbox.title": "Inbox",
				"Inbox.hello": "Hello, {name}!",
				"Inbox.count": "{n, plural, =0 {No unread messages} one {# unread message} other {# unread messages}}",
				"Inbox.state": "{online, select, true {Online} other {Offline}}",
			}),
			intl.Define("fr", map[string]string{
				"Inbox.title": "Boîte de réception",
			}),
		})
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

The first argument to `intl.New` sets the default language. It is also the final message fallback and must have a source. Without options, lookup checks the selected language, its loaded CLDR parents, the default's loaded parents, and finally the default language. When the default itself is selected, it is checked first.

Pass sources as a `[]intl.Source` slice. Fallback options are optional:

```go
catalog, err := intl.New("en", sources)
catalog, err = intl.New("en", sources, intl.WithFallbacks("fr"))
```

`WithFallbacks("fr", "de")` supplies a shared ordered list. `WithLocaleFallbacks` replaces automatic parent lookup for specific selected languages:

```go
catalog, err := intl.New("en", sources,
    intl.WithFallbacks("fr"),
    intl.WithLocaleFallbacks(map[string][]string{
        "zh-HK": {"zh-TW"},
        "es-MX": {"es-ES", "es"},
    }),
)
```

For `es-MX`, this checks `es-MX → es-ES → es → fr → en`. Rule keys and list entries must name loaded languages. Explicit lists do not expand parents or follow other rules. Empty locale lists skip automatic parents. Repeated languages are checked once; the default is always deferred to the end of fallback, even if explicitly listed earlier. Options snapshot their inputs. Formatting errors do not retry another language.

Version 0.2 changes the `New` source argument from variadic sources to a slice. See the [v0.2 migration guide](./MIGRATING-v0.2.md), including AOT configuration and the default-last lookup rule.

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
	return intl.New("en", sources)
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

### Optional formatting data

Date and time placeholders work in every catalog. To display localized time zone names, add `intl.WithTimeZoneNames()` when creating the catalog.

```go
catalog, err := intl.New("en", sources, intl.WithTimeZoneNames())
```

For a January instant in New York, an English full clock shows `GMT-05:00` by default and `Eastern Standard Time` with the option. The same setting applies to `Locale.Time` and time placeholders. Pass it at load time to `intl.NewCompiled`, `intl.LoadCompiled` or a generated constructor. The [size report](benchmarks/results/optional-zones-2026-12-20.md) compares both modes.

For language names, import `github.com/waterkyuu/go-intl/display` from the same module. Replace `locale.LanguageName(tag)` with `display.LanguageName(locale, tag)`.

Standalone locale helpers include `Number`, `Percent`, `Currency`, `Date`, `Time`, `List` and `RelativeTime`. Standalone `Date` and `Time` work without the option and retain the location on the supplied `time.Time`. Currency accepts an ISO 4217 code and returns an error for unknown codes. `List` uses long conjunction patterns. `RelativeTime` uses elapsed durations with 24-hour days and months of one twelfth of a 365-day year.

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
- `check` validates message patterns, key coverage and argument compatibility against the locale selected by `-base`. It exits with a nonzero status for invalid catalogs, missing keys, renamed/missing/extra arguments, incompatible value types or missing/extra rich-text tags. Run it in CI before shipping translations.
- `merge` fills missing keys with source text, preserves existing translations and writes flat JSON to standard output.
- `compile` validates translations at build time and emits compiled instructions and interpolation descriptions as Go source (`-format go`) or a binary data file (`-format binary`). See [Ahead-of-time compilation](#ahead-of-time-compilation).

### Cross-language argument checks

For each base key, targets must preserve argument names and value families: ordinary interpolation/select, numbers/plurals, dates/times, and rich-text callbacks. Number styles share one family; date and time styles share another. Argument order, repetition, tag nesting and branch selectors may differ. All branches contribute to each message's argument set; checks do not compare branches individually. Quoted ICU syntax and self-closing literal tags do not introduce arguments.

For example, if the base contains `"total": "<b>{name}</b>: {n, number}"` and French contains `"total": "{username}: {n, date}"`, checking reports:

```text
fr: key "total": missing rich-text tag "b"
fr: key "total": argument "n": expected number, got date/time
fr: key "total": missing argument "name"
fr: key "total": unexpected argument "username"
```

Diagnostics are ordered by locale, full key and argument name. Extra target keys are allowed. Empty translations count as present but still fail if the base requires arguments or tags. Runtime fallback does not satisfy coverage. In Go, call `catalog.ValidateTranslations()` explicitly to apply the same checks against the catalog's default locale; `intl.New` continues to allow partial translations. Actual Go values are checked when rendering.

### Namespace layout

The default `-layout files` uses language-tag filenames such as `en.json`. Use `-layout namespaces` for files such as `locales/en/auth.json`: the immediate parent directory supplies the locale, and the filename stem supplies the case-sensitive namespace, matching `LoadNamespacesFS`.

This example extracts the existing client messages into namespace files and checks a merged JSON file before replacing the target:

```sh
catalogs=$(mktemp -d)
mkdir -p "$catalogs/en" "$catalogs/es"
go-intl extract -layout namespaces -namespace Counter -locale en ./examples/clients/internal/counter > "$catalogs/en/Counter.json"
go-intl extract -layout namespaces -namespace Counter -locale es ./examples/clients/internal/counter > "$catalogs/es/Counter.json"
go-intl check -layout namespaces -base "$catalogs/en/Counter.json" "$catalogs/es/Counter.json"
merged=$(mktemp -d)
mkdir -p "$merged/es"
go-intl merge -layout namespaces -base "$catalogs/en/Counter.json" "$catalogs/es/Counter.json" > "$merged/es/Counter.json"
go-intl check -layout namespaces -base "$catalogs/en/Counter.json" "$merged/es/Counter.json"
```

Namespace extraction requires `-namespace`, selects full native keys beneath that dotted prefix, and removes it once: `Counter.title` becomes `title`. Dotted namespaces such as `auth.errors` work too. A message named exactly `auth` is separate from the descendants selected by `-namespace auth`. Extraction still validates all definitions for the selected locale before filtering; an unmatched namespace is an error.

`check` and `merge` take explicit file paths, not directory roots or quoted globs. Checking uses full keys across files for each locale, so `common.title` cannot satisfy a missing `auth.title`. Merging requires matching namespace stems, preserves extra target keys and empty translations, and writes relative keys as JSON. Keep the original namespace stem, the target locale as the immediate parent directory, and a `.json` extension when checking merged output. Never redirect output over an input file; replace the target only after validation succeeds.

## Ahead-of-time compilation

AOT moves translation file decoding and ICU pattern parsing into the build process, with two supported approaches below.

Both examples use these translations. Save `locales/en.json` as:

```json
{"hello": "Hello, {name}!"}
```

Save `locales/fr.json` as:

```json
{"hello": "Bonjour, {name}!"}
```

### Approach one: generate Go data

Run this command from your project root:

```sh
go-intl compile -default en -package locales \
  -out locales/locales_gen.go ./locales
```

The command reads the JSON, parses its templates and writes compiled message instructions to `locales/locales_gen.go`. This file belongs to your application's own `locales` package and is built with the application by the Go compiler.

Using the module name `example.com/intl-demo` from the getting-started example, write the application's `main.go` as:

```go
package main

import (
    "fmt"
    "log"

    "example.com/intl-demo/locales"
    "github.com/waterkyuu/go-intl"
)

// main loads generated Go data and renders one message.
func main() {
    catalog, err := locales.NewCatalog()
    if err != nil {
        log.Fatal(err)
    }
    t := catalog.Translations("fr")
    fmt.Println(t("hello", intl.Values{"name": "Ada"})) // Bonjour, Ada!
}
```

Run `go build .` to build the application. At startup, the generated `locales.NewCatalog()` calls `intl.NewCompiled`, without reading JSON or parsing ICU patterns. Deploy the application binary; after editing translations, regenerate the Go file and rebuild the application.

To use `go generate`, add this to `locales/generate.go`:

```go
package locales

//go:generate go run github.com/waterkyuu/go-intl/cmd/go-intl compile -default en -package locales -out locales_gen.go .
```

Then run `go generate ./locales` followed by `go build .`. `go build` does not run generators automatically.

For files stored as `locales/en/auth.json` and `locales/fr/auth.json`, add `-layout namespaces` to the generation command and use `catalog.Translations("fr", "auth")`. This is another input directory layout for the same approach.

### Approach two: generate a separate compiled file

Run this command from your project root:

```sh
go-intl compile -default en -format binary -out locales.intl ./locales
```

The command compiles the same JSON and ICU templates into `locales.intl`, a versioned go-intl binary data file containing compiled message instructions. Write the application's `main.go` as:

```go
package main

import (
    "fmt"
    "log"
    "os"

    "github.com/waterkyuu/go-intl"
)

// main loads a compiled file and renders one message.
func main() {
    data, err := os.ReadFile("locales.intl")
    if err != nil {
        log.Fatal(err)
    }
    catalog, err := intl.LoadCompiled(data)
    if err != nil {
        log.Fatal(err)
    }
    t := catalog.Translations("fr")
    fmt.Println(t("hello", intl.Values{"name": "Ada"})) // Bonjour, Ada!
}
```

After `go build .`, distribute the application binary and `locales.intl` together. This example resolves the file against the process working directory. After editing translations, regenerate `locales.intl` and reload the Catalog without rebuilding the application. Loading validates the file version, lengths, checksum and instruction structure without parsing JSON or ICU patterns.

To distribute only the application binary, replace the file read with `go:embed`, placing `locales.intl` beside the corresponding Go source file:

```go
import _ "embed"

// compiledLocales stores the embedded precompiled catalog.
//go:embed locales.intl
var compiledLocales []byte

// Inside main:
catalog, err := intl.LoadCompiled(compiledLocales)
```

Changes to an embedded file require rebuilding the application. `-format go` (the default) generates Go source, while `-format binary` generates a separate data file; the filename extension does not select the format. Both formats support `-layout namespaces`. Build tools using Go-defined sources can call `catalog.GenerateGo` or `catalog.WriteCompiled` to produce the corresponding artifact.

AOT primarily reduces startup time and startup allocations; rendering uses the existing engine. Keep the generator and runtime versions aligned, and regenerate data when its format version is incompatible. Dynamic loading remains available through `Source` and `New`.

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
