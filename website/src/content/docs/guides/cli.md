---
title: Catalog CLI
description: Use the go-intl CLI to extract Go messages, check translations in CI, and merge missing catalog keys.
sidebar:
  order: 5
---

## Install the CLI

```sh
go install github.com/waterkyuu/go-intl/cmd/go-intl@latest
```

## Extract messages

From a repository checkout, extract the example client's English and Spanish definitions. Extraction reads literal language tags and string map literals passed to `intl.Define`.

```sh
go-intl extract -locale en ./examples/clients/internal/counter > en.json
go-intl extract -locale es ./examples/clients/internal/counter > es.json
```

## Check and merge

Use `check` in CI to validate message patterns and catch missing translations. Use `merge` to fill missing keys with source text while keeping existing translations. Write to a separate output file so the shell preserves the input.

```sh
go-intl check -base en.json es.json
go-intl merge -base en.json es.json > es.merged.json
```

## Work with namespace files

The default layout is `-layout files`, which derives the locale from filenames such as `en.json`. Select `-layout namespaces` for files such as `locales/en/auth.json`: the immediate parent directory supplies the locale and the filename stem supplies the case-sensitive namespace. This matches `intl.LoadNamespacesFS` and supports every existing catalog input format.

From the repository root, extract the client example's `Counter.*` definitions into relative-key namespace files:

```sh
catalogs=$(mktemp -d)
mkdir -p "$catalogs/en" "$catalogs/es"
go-intl extract -layout namespaces -namespace Counter -locale en ./examples/clients/internal/counter > "$catalogs/en/Counter.json"
go-intl extract -layout namespaces -namespace Counter -locale es ./examples/clients/internal/counter > "$catalogs/es/Counter.json"
go-intl check -layout namespaces -base "$catalogs/en/Counter.json" "$catalogs/es/Counter.json"
```

`extract` requires `-namespace` in this layout, and rejects it in the default layout. It selects descendants of that dotted prefix and strips the prefix once. For example, `Counter.title` becomes `title`; `auth.errors.invalid` becomes `invalid` with `-namespace auth.errors`. A key named exactly `auth` is not a descendant of `auth.`. The extractor validates all definitions for the chosen locale before filtering and rejects namespaces without matching messages.

`check` accepts multiple explicit files and checks full keys for each locale. A translation in `common.json` cannot hide a missing message in `auth.json`. `merge` accepts one base and one target file with the same case-sensitive namespace stem; formats may differ. Existing target translations, extra keys and empty strings are preserved.

Merged output is always JSON with relative keys. Validate it under the same namespace stem and a target-locale parent directory before replacing the target:

```sh
merged=$(mktemp -d)
mkdir -p "$merged/es"
go-intl merge -layout namespaces -base "$catalogs/en/Counter.json" "$catalogs/es/Counter.json" > "$merged/es/Counter.json"
go-intl check -layout namespaces -base "$catalogs/en/Counter.json" "$merged/es/Counter.json"
```

Do not use `Counter.merged.json`: its namespace would be `Counter.merged`. JSON output must use `.json` even when its input was YAML, TOML or CSV. Never redirect over an input file. `check` and `merge` take explicit file paths, not directory roots or quoted globs. The `compile` command also supports `-layout namespaces` and retains its directory and glob expansion.
