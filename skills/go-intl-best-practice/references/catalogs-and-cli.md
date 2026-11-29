# Catalogs and CLI

## Choose a source

`intl.Define` copies the map when called. Later changes to the original map do not update the source or a compiled catalog. A source's `Locale()` returns its language tag, and `Messages()` returns a copy of its map.

The filename stem is a BCP 47 tag, such as `en.json`, `fr-CA.toml`, or `zh-Hant.yaml`. Split one language across files such as `inbox/en.json` and `settings/en.json`, with disjoint keys.

| Format | Definition of the same key |
| --- | --- |
| Go | `intl.Define("en", map[string]string{"Inbox.title": "Inbox"})` |
| JSON | `{"Inbox": {"title": "Inbox"}}` |
| TOML | `Inbox.title = "Inbox"` |
| YAML | `Inbox: {title: Inbox}` |
| CSV | Header `key,message`, followed by a row `Inbox.title,Inbox` |

JSON, TOML, and YAML accept nested objects or dotted keys with string leaves. Quote numeric or boolean text. CSV supports quoted commas and multiline messages. Empty translations are valid and do not mean a translation is missing.

Duplicate keys, including identical values, collisions between flattened nested and dotted keys, and invalid patterns cause errors. Multiple sources do not override one another in load order. Catalog construction errors include the language, key, and applicable source file information.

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
	return intl.New("en", sources...)
}
```

For external files, use `os.DirFS` with `LoadFS`. Patterns follow `io/fs` globbing with `path.Match` syntax. For multiple directory levels, use explicit paths such as `locales/*/*.json` or multiple patterns. Every pattern must match at least one path; a file matched more than once is loaded only once.

Point globs at translation files. `LoadFS` reads and decodes resources; `intl.New` compiles patterns and checks conflicts across sources.

## CLI: extract, check, and merge

Install with `go install github.com/waterkyuu/go-intl/cmd/go-intl@latest`.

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
- `check` compiles message patterns and requires each target language to contain every base key. Runtime fallback does not count toward target-language key coverage.
- `merge` accepts exactly one target file, preserves its keys and translations, including extra keys, and fills missing keys with base text.
- `extract` and `merge` write flat JSON to stdout. Write merged output to a separate file, then replace the target. When loading the result as a resource, use a language-tag filename such as `locales/fr.json`.

Base text added by `merge` becomes a **target-language** pattern. Runtime fallback uses the source pattern's own language rules, so plural behavior can differ between the two.
