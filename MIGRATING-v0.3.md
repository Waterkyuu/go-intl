# Migrating from go-intl v0.2 to v0.3

The module path stays `github.com/waterkyuu/go-intl` and the minimum Go
version remains 1.25. The v0.2 signatures for catalog construction, fallback
options and file loading still work. If you use v0.1.x, first follow the
[v0.2 migration guide](./MIGRATING-v0.2.md).

| What your application uses | What to change |
| --- | --- |
| `Locale.LanguageName` | Replace the removed method with `display.LanguageName`. |
| Clock output with named time zones | Pass `intl.WithTimeZoneNames()` when constructing or loading the catalog. |
| Exact localized strings in tests or exports | Check expected dates, currency symbols, spacing and plural forms. |
| TOML or YAML files | Run your existing catalogs through the updated loader and check diagnostics. |

## Move language names to the display package

Applications that display language names now import the name tables explicitly.
The new package ships in the same module. Add this import to the files that
display names.

```go
import "github.com/waterkyuu/go-intl/display"
```

Given an existing `locale` of type `intl.Locale` and a `language.Tag` named
`tag`, change the call as follows.

```diff
- name := locale.LanguageName(tag)
+ name := display.LanguageName(locale, tag)
```

The first argument still determines the UI language. For example,
`display.LanguageName(catalog.Locale("en"), language.French)` returns
`"French"`. Update any interfaces or method values that relied on the
removed method. Applications that only translate messages can omit this
import and its language-name data.

## Choose how to display time zones

Dates and times work by default. When a time pattern includes a zone,
`Locale.Time` and message placeholders now use a localized GMT offset.
The input time keeps its original location. To show localized names,
enable the name tables when constructing the catalog.

```go
catalog, err := intl.New("en", sources, intl.WithTimeZoneNames())
```

For an English full clock at 03:04:05 in `America/New_York` on January 2,
2026, the output is as follows.

| Configuration | Output |
| --- | --- |
| v0.2.0 | `3:04:05 am Eastern Standard Time` |
| v0.3 defaults | `3:04:05 AM GMT-05:00` |
| v0.3 with `WithTimeZoneNames()` | `3:04:05 AM Eastern Standard Time` |

The option controls zone names only. Other localized fields, such as
the case of the day period, can still change.

The compiled catalog format is unchanged. Runtime options are not stored
in generated Go data or binary catalogs. Pass the option to the constructor
you use, such as `intl.NewCompiled(data, intl.WithTimeZoneNames())`,
`intl.LoadCompiled(blob, intl.WithTimeZoneNames())` or
`locales.NewCatalog(intl.WithTimeZoneNames())`.

If you tested an intermediate development build, remove any
`intl.WithDateTime()` calls. That option never shipped in v0.2.0.

## Review localized output

The internal formatters use [Unicode CLDR 48.2 data](./internal/cldrtext/testdata/README.md).
The public number, percent and currency methods keep their signatures.
For example, formatting 12.34 CNY in `zh-CN` changed from `￥12.34`
(U+FFE5) to `¥12.34` (U+00A5). Review snapshot tests and any code
that compares formatted strings byte for byte.

## Check existing catalog files

`LoadFS` and `LoadNamespacesFS` now use internal TOML and YAML decoders.
Catalogs still require string keys and string leaves. Quote text such as
`"true"` when it should be treated as a message. YAML still accepts a
single mapping document with anchors and merge keys.

Malformed YAML that used to load can now produce an error. For example,
put a space before an inline comment after a quoted value. An anchor
such as `key: &an:chor value` now yields `value`. Check trailing whitespace
in multiline messages as well. Both decoders limit nesting to 256 levels,
and YAML limits alias expansion. See the [loader report](./benchmarks/results/loaders-2026-12-20.md#catalog-checks)
for the exact limits and compatibility results.
