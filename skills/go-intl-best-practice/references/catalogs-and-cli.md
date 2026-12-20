# Catalogs and CLI

## Choose a source

`intl.Define` copies the map when called. Later changes to the original map do not update the source or a compiled catalog. A source's `Locale()` returns its language tag, and `Messages()` returns a copy of its map.

Use `intl.LoadFS` for one file per language, such as `locales/en.json`, `locales/fr-CA.toml`, or `locales/zh-Hant.yaml`. To split translations by business namespace, use `intl.LoadNamespacesFS` with language directories and namespace filenames such as `locales/en/auth.json`, as shown below.

| Format | Definition of the same key |
| --- | --- |
| Go | `intl.Define("en", map[string]string{"Inbox.title": "Inbox"})` |
| JSON | `{"Inbox": {"title": "Inbox"}}` |
| TOML | `Inbox.title = "Inbox"` |
| YAML | `Inbox: {title: Inbox}` |
| CSV | Header `key,message`, followed by a row `Inbox.title,Inbox` |

JSON, TOML, and YAML accept nested objects or dotted keys with string leaves. Quote numeric or boolean text. CSV supports quoted commas and multiline messages. Empty translations are valid and do not mean a translation is missing.

Duplicate keys, including identical values, collisions between flattened nested and dotted keys, and invalid patterns cause errors. Multiple sources do not override one another in load order. Catalog construction errors include the language, key, and applicable source file information.

## Check TOML and YAML on upgrade

In v0.3.0, `LoadFS` and `LoadNamespacesFS` use built-in Go decoders for TOML 1.1 and YAML. Keep the existing file layout and loader calls. No external parser dependency is needed. Reload the application's files and check both diagnostics and decoded message text before rebuilding AOT artifacts.

Both decoders require string keys and string leaves and limit nesting to 256 levels. YAML accepts one mapping document, supports anchors and merge keys, and limits alias expansion. Leave a space before an inline comment, as in `title: "Inbox" # heading`. Check anchor punctuation and trailing whitespace in multiline messages if text changes.

## Split native Go messages and assemble sources

Keep native Go translations in one package and split `intl.Define` declarations into files by language and business namespace. Assemble the returned `Source` values into a slice before passing them to `intl.New`:

```text
translations/
├── account_en.go
├── catalog.go
└── common_en.go
```

`common_en.go`:

```go
package translations

import "github.com/waterkyuu/go-intl"

var enCommon = intl.Define("en", map[string]string{
	"common.cancel":  "Cancel",
	"common.confirm": "Confirm",
})
```

`account_en.go`:

```go
package translations

import "github.com/waterkyuu/go-intl"

var enAccount = intl.Define("en", map[string]string{
	"settings.account.title":   "Account settings",
	"settings.account.signOut": "Sign out",
})
```

`catalog.go`:

```go
package translations

import "github.com/waterkyuu/go-intl"

var en = []intl.Source{
	enCommon,
	enAccount,
}

// Load compiles the assembled sources once at application startup.
func Load() (*intl.Catalog, error) {
	return intl.New("en", en)
}
```

Pass the `en` slice directly as the source argument. Add each new source to this assembly list. For multiple languages, combine their source slices into one `[]intl.Source` before calling `intl.New`; each `intl.Define` already specifies its source language. Keep the assembly inside the translations package so callers only need to call `translations.Load()` and handle its error.

After loading the catalog, bind namespaces for rendering:

```go
common := catalog.Translations("en", "common")
account := catalog.Translations("en", "settings.account")

fmt.Println(common("cancel")) // Cancel
fmt.Println(account("title")) // Account settings
```

The rendering snippet requires `fmt`. Go files are compiled into the application; `LoadFS` and `LoadNamespacesFS` do not read Go source files. Keep full dotted keys in the maps: filenames do not add namespace prefixes. `Scope` and `Translations` bind lookup prefixes, so rendering can use relative keys. Splitting preserves per-key fallback and duplicate-key validation across sources; remove old copies of moved definitions. Keeping direct map literals in `intl.Define` calls also preserves CLI extraction support.

## Embed and load files at startup

Place resources such as `locales/en.json` beside this Go file:

```go
package translations

import (
	"embed"

	"github.com/waterkyuu/go-intl"
)

// files holds translation resources embedded into the application binary.
//
//go:embed locales/*
var files embed.FS

// Load compiles embedded messages before the application starts serving users.
func Load() (*intl.Catalog, error) {
	sources, err := intl.LoadFS(files, "locales/*.json")
	if err != nil {
		return nil, err
	}
	return intl.New("en", sources)
}
```

For external files, pass `os.DirFS` to the loader for the chosen layout. Patterns follow `io/fs` globbing with `path.Match` syntax. Every pattern must match at least one path; a file matched more than once is loaded only once.

Point globs at translation files. Both loaders read and decode resources; `intl.New` compiles patterns and checks conflicts across sources.

## Split a large translation file by namespace

When a single `locales/en.json` grows large, split it into smaller business namespace files inside each language directory. Use `intl.LoadNamespacesFS` to load this layout:

```text
translations/
├── catalog.go
└── locales/
    ├── en/
    │   ├── auth.json
    │   └── common.json
    └── fr/
        ├── auth.json
        └── common.json
```

The immediate parent directory supplies the language tag, and the filename stem supplies the case-sensitive namespace. Use relative keys inside each file without an outer namespace object. For example, move the contents of the original `auth` and `common` objects into these files.

`locales/en/auth.json`:

```json
{"title": "Sign in", "form": {"submit": "Submit"}}
```

`locales/en/common.json`:

```json
{"save": "Save"}
```

`locales/fr/auth.json`:

```json
{"title": "Connexion"}
```

`locales/fr/common.json`:

```json
{"save": "Enregistrer"}
```

Replace the flat-directory loader above with this `catalog.go` to load all split files at startup:

```go
package translations

import (
	"embed"

	"github.com/waterkyuu/go-intl"
)

// files holds translation files grouped by business namespace.
//
//go:embed locales
var files embed.FS

// Load compiles all embedded namespaces into one catalog at startup.
func Load() (*intl.Catalog, error) {
	sources, err := intl.LoadNamespacesFS(files, "locales/*/*.json")
	if err != nil {
		return nil, err
	}
	return intl.New("en", sources)
}
```

Bind a translator for each business namespace from the catalog returned by `Load`:

```go
locale := catalog.Locale("fr")
auth := locale.Translations("auth")
common := locale.Translations("common")

fmt.Println(auth("title"))       // Connexion
fmt.Println(common("save"))      // Enregistrer
fmt.Println(auth("form.submit")) // Submit (English fallback)
```

The rendering snippet requires `fmt`. In `en/auth.json`, `title` loads as the English message `auth.title`, and `form.submit` becomes `auth.form.submit`. Both nested objects and dotted keys work. Different namespaces can define their own `title` without conflicts. If the file contains an outer `auth` object, loading produces `auth.auth.title`, so remove that wrapper when splitting. `LoadNamespacesFS` adds the namespace prefix; `Scope` and `Translations` only bind lookup prefixes.

All namespaces for a language compile into one catalog, preserving per-key language fallback. Supported formats, glob rules, and overlapping-pattern deduplication match `LoadFS`. The pattern `locales/*/*.json` matches JSON files inside language directories. For deeper paths, the immediate parent directory must still be a language tag, for example `modules/account/en/auth.json`.

After moving messages into new files, remove their old copies from any monolithic files still being loaded. Duplicate keys cause errors even when their translations match.

## CLI: extract, check, and merge

For go-intl v0.3.0, install the matching CLI with `go install github.com/waterkyuu/go-intl/cmd/go-intl@v0.3.0`. To use the application's selected version directly, replace `go-intl` in the commands below with `go run github.com/waterkyuu/go-intl/cmd/go-intl` from the module root.

```sh
go-intl extract -locale en ./internal/translations > en.json
go-intl extract -locale fr ./internal/translations > fr.json
go-intl check -base en.json fr.json
go-intl merge -base en.json fr.json > fr.merged.json
```

The extraction example assumes `./internal/translations` contains `intl.Define` calls for en and fr. Substitute the project's actual directory.

- `extract` reads message definitions in `intl.Define` calls through the AST. It supports import aliases and does not execute the Go package.
- The locale, map keys, and map values must be string literals, and the map must be a direct `map[string]string` literal. Dynamic definitions work at runtime; CLI extraction requires direct literals.
- Directory scanning recursively reads Go files, skipping hidden subdirectories, vendor, and test files. Arguments are directory or file paths.
- `check` compiles patterns and uses the language selected by `-base` as the explicit reference. Each target must contain every base key with the same argument names and value families, including rich-text callbacks. Missing/extra arguments, type conflicts and missing/extra tags fail the command. Runtime fallback does not count toward coverage; extra target keys are allowed.
- `merge` accepts exactly one target file, preserves its keys and translations, including extra keys, and fills missing keys with base text.
- `extract` and `merge` write flat JSON to stdout. Write merged output to a separate file, then replace the target. When loading the result as a resource, use a language-tag filename such as `locales/fr.json`.

Base text added by `merge` becomes a **target-language** pattern. Runtime fallback uses the source pattern's own language rules, so plural behavior can differ between the two.

### Cross-language argument compatibility

Run the check in CI before shipping translations. Preserve parameter identifiers in translations: `{name}` becoming `{username}` reports both a missing and an unexpected argument. A numeric parameter becoming a date parameter reports a type mismatch. Removing an entire paired rich-text tag reports the missing callback even though the resulting message can still render.

Value families are ordinary interpolation/select, number/plural/selectordinal, date/time, and rich-text callbacks. Number styles are compatible with one another, as are date/time widths. Reusing a typed name in ordinary interpolation does not add another requirement; dropping all of its typed uses changes its family and fails. Preserve names even when changing argument order or repetition.

Checks collect arguments from all nested branches. Plural categories, selectors and tag nesting may differ; individual branch paths are not compared. Quoted ICU syntax and self-closing literal tags are text, not callback requirements. Empty translations count as present but still fail if the base requires arguments or tags. Do not silently remove such base requirements to make a check pass.

For example, base `"total": "<b>{name}</b>: {n, number}"` and target `"total": "{username}: {n, date}"` produce:

```text
fr: key "total": missing rich-text tag "b"
fr: key "total": argument "n": expected number, got date/time
fr: key "total": missing argument "name"
fr: key "total": unexpected argument "username"
```

Diagnostics are ordered by locale, full key and argument name, and failures exit nonzero. A successful check is silent. The same validation is available through an explicit `catalog.ValidateTranslations()` call against the catalog's default locale. `intl.New` continues to allow partial catalogs; runtime rendering still checks actual supplied values and only the selected branch's arguments.

### Namespace CLI layout

The default `-layout files` keeps the language-tag filename behavior above. Use `-layout namespaces` for explicit paths such as `locales/en/auth.json`, where the immediate parent is the locale and the case-sensitive filename stem is the namespace. Input formats and dotted namespace rules match `LoadNamespacesFS`.

For native definitions containing `auth.*` keys in both languages:

```sh
mkdir -p locales/en locales/fr
go-intl extract -layout namespaces -namespace auth -locale en ./internal/translations > locales/en/auth.json
go-intl extract -layout namespaces -namespace auth -locale fr ./internal/translations > locales/fr/auth.json
go-intl check -layout namespaces -base locales/en/auth.json locales/fr/auth.json
merged=$(mktemp -d)
mkdir -p "$merged/fr"
go-intl merge -layout namespaces -base locales/en/auth.json locales/fr/auth.json > "$merged/fr/auth.json"
go-intl check -layout namespaces -base locales/en/auth.json "$merged/fr/auth.json"
```

- Namespace extraction requires `-namespace`, selects only descendants of the dotted prefix, and removes that prefix once. `auth.title` becomes `title`; with `-namespace auth.errors`, `auth.errors.invalid` becomes `invalid`. A standalone `auth` key is not selected by `-namespace auth`. No matches is an error, and validation still covers all definitions for the chosen locale before filtering.
- `check` groups full message keys by locale across its explicit input files. Other namespaces do not satisfy missing keys. Runtime fallback does not count as coverage.
- `merge` requires equal, case-sensitive namespace stems, even across different input formats. It retains extra target keys and empty translations, and outputs relative-key JSON that can be loaded again without a doubled namespace prefix.
- Keep the target locale as the immediate parent and the original namespace stem with a `.json` extension for merged output. `auth.merged.json` is the `auth.merged` namespace. The `.json` extension makes the output format explicit even when the inputs use YAML, TOML or CSV. Replace the original target only after the temporary JSON passes validation.
- `check` and `merge` require explicit file paths; directory and quoted-glob expansion remains specific to `compile`. Extraction continues to read Go source paths and writes a single JSON object to stdout, with no automatic directory writes.
