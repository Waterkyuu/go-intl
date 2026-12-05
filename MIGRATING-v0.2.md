# Migrating to go-intl v0.2

Version 0.2 adds optional message fallback configuration to `intl.New`. It changes the source parameter from variadic arguments to a slice. The module and import path remain `github.com/waterkyuu/go-intl`; there is no `/v2` suffix. The core module still requires Go 1.25 or later.

## Update catalog construction

The first argument is still the default language. Its translation source is required.

For sources returned by `LoadFS` or `LoadNamespacesFS`, remove the slice expansion:

```go
// Before: v0.1.x.
catalog, err := intl.New("en", sources...)

// After: v0.2.x. Extra fallback configuration is optional.
catalog, err := intl.New("en", sources)
```

For native Go definitions, wrap the source arguments in a slice:

```go
// Before: v0.1.x.
catalog, err := intl.New("en",
    intl.Define("en", map[string]string{"title": "Home"}),
    intl.Define("fr", map[string]string{"title": "Accueil"}),
)

// After: v0.2.x.
catalog, err := intl.New("en", []intl.Source{
    intl.Define("en", map[string]string{"title": "Home"}),
    intl.Define("fr", map[string]string{"title": "Accueil"}),
})
```

The new signature is:

```go
func New(defaultLocale string, sources []Source, options ...Option) (*Catalog, error)
```

Go permits only one variadic parameter, in the final position. That position now belongs to options. Existing wrappers and variables holding the old `New` function type must adopt the new signature as well.

## Configure fallback only when needed

The following examples assume every named language has a loaded source.

Use a shared ordered fallback list:

```go
catalog, err := intl.New("en", sources, intl.WithFallbacks("fr", "de"))
```

For Italian, lookup checks `it → fr → de → en`.

Use rules for specific selected languages:

```go
catalog, err := intl.New("en", sources,
    intl.WithFallbacks("fr"),
    intl.WithLocaleFallbacks(map[string][]string{
        "zh-HK": {"zh-TW"},
        "es-MX": {"es-ES", "es"},
    }),
)
```

This gives `zh-HK → zh-TW → fr → en` and `es-MX → es-ES → es → fr → en`.

Rules match the final selected, loaded locale, rather than the raw user preference. A rule replaces that locale's automatic CLDR parent lookup; a missing rule retains it. An explicit empty rule skips automatic parents but still checks shared fallbacks and the default. Explicit lists do not expand parents or recursively apply other rules. Without options, existing automatic parent lookup remains available.

Both options snapshot caller-owned maps and slices and may be reused concurrently. Repeated `WithFallbacks` calls replace the shared list; repeated `WithLocaleFallbacks` calls replace the entire rule map. Invalid or unloaded rule keys and targets, canonical duplicate rule keys, and nil options fail construction without returning a catalog. Repeated list entries are deduplicated after language-tag normalization.

## Default language is the final fallback

The default language is appended automatically, even without options. Do not add it manually. If a list or parent chain mentions it earlier, it is deferred until the end. When the default itself is selected, it remains the first lookup language and is not repeated at the end.

The default's loaded CLDR parents remain reachable before the final default. This changes priority for regional defaults: with default `en-GB`, a French lookup previously checked `fr → en-GB → en`; it now checks `fr → en → en-GB`. If both English sources define a key, the general English value wins for that French lookup. Selecting `en-GB` directly still prefers its own messages. Review overlapping keys when using a regional default.

Language negotiation is unchanged: invalid or unrelated preferences select the default. `Accept-Language` preferences select one supported locale; they do not become a per-key fallback list.

An empty string still counts as a translation and stops lookup. A formatting failure does not retry another language. Plural and placeholder formatting still use the message supplier's language. `Text`, callable translators, `Format`, `Has`, `Raw`, and scoped namespaces share the configured lookup chain. Missing messages still return the fully qualified key through `Text` or `ErrMissingMessage` through `Format`. Translation validation still checks explicit coverage without fallback.

## AOT catalogs

The compiled binary and instruction formats are unchanged. Existing artifacts can still be loaded. Runtime fallback options are not serialized by `WriteCompiled` or `GenerateGo`; pass them when constructing the runtime catalog:

```go
catalog, err := intl.NewCompiled(data, intl.WithFallbacks("fr"))
catalog, err := intl.LoadCompiled(binaryData, intl.WithFallbacks("fr"))
```

Regenerate Go output with the v0.2 compiler to configure a generated constructor:

```go
catalog, err := locales.NewCatalog(intl.WithFallbacks("fr"))
```

Calls without options still work. `NewCompiled`, `LoadCompiled`, and regenerated constructors now have a variadic `...intl.Option` parameter. If stored in a zero-argument function variable, wrap the call:

```go
load := func() (*intl.Catalog, error) {
    return locales.NewCatalog()
}
```

Keep compiler and runtime versions aligned. CLI `compile`, `check`, `merge`, and `extract` flags are unchanged; fallback configuration is supplied by the application at runtime.
