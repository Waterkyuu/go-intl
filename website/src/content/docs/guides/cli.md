---
title: Catalog CLI
description: Extract, check key coverage and cross-language arguments, merge, and compile catalogs with complete workflows.
sidebar:
  order: 8
---

## Install and run the CLI

The CLI supports `extract`, `check`, `merge`, and `compile`. Install the latest version:

```sh
go install github.com/waterkyuu/go-intl/cmd/go-intl@latest
go-intl help
```

If your shell cannot find `go-intl`, add your Go binary installation directory to `PATH`. Inside an application module you can also invoke the CLI through Go to use the module's selected version:

```sh
go run github.com/waterkyuu/go-intl/cmd/go-intl help
```

Use this invocation style for AOT generation to keep the compiler aligned with the runtime dependency.

Put flags before positional paths. The default layout is `-layout files`, where filenames such as `en.json` determine locales. `-layout namespaces` uses parent directories as locales and filename stems as namespace prefixes.

## Extract native Go definitions

Extraction reads literal `intl.Define` calls without executing the application. Prepare a project:

```sh
mkdir intl-cli
cd intl-cli
go mod init example.com/intl-cli
go get github.com/waterkyuu/go-intl
mkdir -p messages catalogs
```

Create this source file:

```go title="messages/messages.go"
package messages

import "github.com/waterkyuu/go-intl"

// English supplies the reference messages for the auth feature.
var English = intl.Define("en", map[string]string{
    "auth.hello": "Hello, {name}!",
    "auth.title": "Sign in",
})

// French intentionally omits the title to demonstrate checking and merging.
var French = intl.Define("fr", map[string]string{
    "auth.hello": "Bonjour, {name}!",
})
```

Extract each locale from the directory:

```sh
go-intl extract -locale en ./messages > catalogs/en.json
go-intl extract -locale fr ./messages > catalogs/fr.json
```

`catalogs/en.json` contains:

```json
{
  "auth.hello": "Hello, {name}!",
  "auth.title": "Sign in"
}
```

`catalogs/fr.json` contains:

```json
{
  "auth.hello": "Bonjour, {name}!"
}
```

The extractor requires literal locale strings and literal `map[string]string` keys and values. It does not evaluate functions or dynamically assembled maps. Directory traversal skips hidden directories, vendor directories, and test files; explicitly supplied Go files can be read directly. Duplicate keys and invalid patterns are errors.

## Check translation coverage and arguments

Use English as the reference:

```sh
go-intl check -base catalogs/en.json catalogs/fr.json
```

This intentionally exits with a nonzero status and reports:

```text
fr: missing "auth.title"
```

The command validates message patterns and compares each target against the language selected by `-base`. Runtime fallback does not count as a completed translation, so French can work in the application while this coverage check still fails. Empty strings count as present but must preserve any arguments and tags required by the base. Extra target keys are allowed. A successful check produces no output and exits with status zero.

### Check the argument contract

For each shared key, argument names and value families must match:

| Value family       | Message constructs                                                         |
| ------------------ | -------------------------------------------------------------------------- |
| Ordinary value     | `{name}`, `select`                                                         |
| Number             | `number` (including integer and percent styles), `plural`, `selectordinal` |
| Date/time          | `date`, `time`, with any supported width                                   |
| Rich-text callback | Paired tags such as `<link>...</link>`                                     |

Using a typed argument in ordinary interpolation as well does not add another type requirement. Replacing its only typed use with ordinary interpolation does change the contract and fails the check.

For a separate failing example, create a fixture directory:

```sh
mkdir -p argument-check
```

Save `argument-check/en.json` as:

```json
{
  "total": "<b>{name}</b>: {n, number}"
}
```

Save `argument-check/fr.json` as:

```json
{
  "total": "{username}: {n, date}"
}
```

Run:

```sh
go-intl check -base argument-check/en.json argument-check/fr.json
```

The command exits with a nonzero status and reports all mismatches, ordered by locale, full key and argument name:

```text
fr: key "total": missing rich-text tag "b"
fr: key "total": argument "n": expected number, got date/time
fr: key "total": missing argument "name"
fr: key "total": unexpected argument "username"
```

Changing the French pattern to `<b>{name}</b> : {n, number}` passes.

Argument order, repetition, tag nesting, number/date styles and branch selectors can differ. Every nested branch contributes to the message's argument set; the check compares those sets and types rather than individual branches or rendered output. Language-specific plural categories therefore do not need to match. Quoted ICU syntax and self-closing literal tags do not introduce arguments.

Both file and namespace layouts use these rules. The base language's messages are aggregated across its supplied files, and targets are checked using full keys. In Go, `catalog.ValidateTranslations()` applies the same checks against the catalog's default locale. Construction with `intl.New` still supports partial catalogs; actual Go value types and active-branch arguments are checked at render time.

## Merge missing keys

Create a separate output directory and retain the target locale filename:

```sh
mkdir -p merged
go-intl merge -base catalogs/en.json catalogs/fr.json > merged/fr.json
```

`merged/fr.json` contains:

```json
{
  "auth.hello": "Bonjour, {name}!",
  "auth.title": "Sign in"
}
```

Existing translations, extra target keys, and intentionally empty values are preserved. Missing keys receive reference text. This is a translation starting point; it does not translate English into French. Once copied into the French source, a plural pattern is a French-locale pattern, unlike runtime fallback where the English source retains English plural rules.

Validate before replacing the target:

```sh
go-intl check -base catalogs/en.json merged/fr.json
```

Expected result: no output and exit status zero. Review and translate the inserted text, then copy the reviewed file into your catalog directory. Never redirect output over an input file: the shell truncates the file before the CLI can read it.

## Work with namespace files

Continue in the same project. Extract only `auth.*` into relative-key files:

```sh
mkdir -p namespaces/en namespaces/fr
go-intl extract -layout namespaces -namespace auth -locale en ./messages > namespaces/en/auth.json
go-intl extract -layout namespaces -namespace auth -locale fr ./messages > namespaces/fr/auth.json
```

The English file contains:

```json
{
  "hello": "Hello, {name}!",
  "title": "Sign in"
}
```

The French file contains only `hello`. Check it:

```sh
go-intl check -layout namespaces -base namespaces/en/auth.json namespaces/fr/auth.json
```

Expected failure:

```text
fr: missing "auth.title"
```

Merge into the same namespace stem under a target-locale directory:

```sh
mkdir -p merged/fr
go-intl merge -layout namespaces -base namespaces/en/auth.json namespaces/fr/auth.json > merged/fr/auth.json
go-intl check -layout namespaces -base namespaces/en/auth.json merged/fr/auth.json
```

The check succeeds silently. `merged/fr/auth.json` contains:

```json
{
  "hello": "Bonjour, {name}!",
  "title": "Sign in"
}
```

Namespace rules:

- `extract` requires `-namespace` with this layout and rejects it in the default layout. It selects descendants of the prefix and removes that prefix once. `auth.errors.invalid` becomes `invalid` with `-namespace auth.errors`; a key named exactly `auth` is not a descendant of `auth.`.
- The extractor validates the selected locale before filtering. A namespace without matching descendants is an error.
- `check` accepts multiple target files and compares full keys for each locale. A key in `common.json` cannot satisfy a missing `auth` key.
- `merge` accepts exactly one target, with the same case-sensitive namespace stem as the base. Input formats may differ.
- Merge output is always flat JSON, even when inputs are YAML, TOML, or CSV. Save it as a JSON catalog with the correct locale and namespace identity.

Do not name the output `auth.merged.json`: that creates the namespace `auth.merged`. Likewise, in the default layout use `merged/fr.json` rather than a filename that no longer identifies French.

## Compile AOT artifacts

Using the complete English and merged French catalogs from the earlier file-layout workflow:

```sh
mkdir -p generated
go-intl compile -default en -format go -package generated -out generated/locales_gen.go catalogs/en.json merged/fr.json
go-intl compile -default en -format binary -out locales.intl catalogs/en.json merged/fr.json
```

These commands create a Go source file and a binary catalog; successful named-output compilation produces no stdout. Use `-layout namespaces` for language directories. See [AOT](../aot/) for complete applications that load each artifact and show their translation output.

| Compile option | Default         | Meaning                                         |
| -------------- | --------------- | ----------------------------------------------- |
| `-default`     | Required        | Application fallback locale; must have a source |
| `-layout`      | `files`         | `files` or `namespaces`                         |
| `-format`      | `go`            | `go` or `binary`; not inferred from extension   |
| `-package`     | `locales`       | Generated Go package                            |
| `-func`        | `NewCatalog`    | Generated Go constructor                        |
| `-out`         | Standard output | Named output file; `-` also means stdout        |

Named outputs are written through a temporary file and replaced after successful generation. Create the output directory first. The compiler rejects output paths aliasing an input catalog.

## Path handling and CI

`check` and `merge` take explicit files, not directory roots or quoted glob patterns. `compile` accepts supported files, globs, and directories. Directory compilation scans one level for locale files, or language-directory children in namespace layout. Use quoted globs when you want the compiler to expand them rather than the shell.

For this example, a CI coverage step after reviewing the merged French file can run:

```sh
go run github.com/waterkyuu/go-intl/cmd/go-intl check -base catalogs/en.json merged/fr.json
```

Any validation or coverage error fails the command. AOT projects should also regenerate artifacts before tests and builds, as shown in the [generation workflow](../aot/#regenerate-during-builds).
