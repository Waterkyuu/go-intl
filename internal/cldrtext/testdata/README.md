# Gregorian calendar audit

The reference is [Unicode CLDR 48.2](https://cldr.unicode.org/downloads/cldr-48)
with the [LDML date field rules](https://unicode.org/reports/tr35/tr35-dates.html).
The inputs use the Gregorian calendar, local default decimal digits and
America/New_York at 03:04:05 on January 2 and 20:25:38 on July 18, 2026.
These are project test cases. The expected strings were derived from the
published JSON independently of the runtime and the XML table generator.
The data is covered by the [Unicode license](../LICENSE).

## What changed

[calendar.csv](calendar.csv) records every differing pair from 766 locales,
two instants and eight date or time styles. Each row preserves the exact
input, CLDR pattern and numbering system, both historical outputs, the
independent answer and which historical implementation matched. Whitespace
is significant. The 527 differences span 135 locales, 502 dates and 25 times.

| Match before correction | Cases |
| --- | ---: |
| go-intl at ee0f08c | 72 |
| golocales v0.2.0 | 160 |
| Neither | 295 |

These counts describe the selected disagreements only. They cannot establish
the error rate for all translations. The 455 go-intl differences include
policy changes. For example, 370 answers contain the official root labels
`M01` or `M07`. They retain the Latin letter and digits even when numeric
fields use a different numbering system. The XML generator now excludes
unconfirmed and provisional entries, keeps collation overrides out of date
inheritance, respects year width and localizes numeric fields and day periods.
Where CLDR lacks a specific zone name for a mapped location, the formatter
uses a localized GMT offset.

[dates.csv](dates.csv) covers all 766 locales at both instants for short,
medium, long and full dates. The 6,128 entries include the 502 dates above.
This wider check also exercises the root locale, Latin-script Chinese and
the Hawaiian lowercase Roman month override. The CSV fixtures cover the
25 selected time cases. Additional Go tests check regional tags, English
day periods, IANA aliases and time zone fallbacks. A blocked zone name
or unnamed offset uses localized GMT. Unmapped custom locations with
a nonempty abbreviation retain that abbreviation.

## Run offline

From the repository root, run the following tests. The 527 rows exercise
standalone and prebound helpers, runtime messages, Go AOT and binary AOT.

```sh
go test -count=1 -v -run 'TestCalendar|TestTranslationMock2000' . ./internal/cldrtext/...
```

## Verify the answers against Unicode data

Use the three published npm archives listed below. Check each SHA-256
against [the pinned digests](../gen/archive.go). Extract them into the
same temporary directory so their shared `package/` contains both
`main/` and `supplemental/`.

- [cldr-dates-full 48.2.0](https://registry.npmjs.org/cldr-dates-full/-/cldr-dates-full-48.2.0.tgz)
- [cldr-numbers-full 48.2.0](https://registry.npmjs.org/cldr-numbers-full/-/cldr-numbers-full-48.2.0.tgz)
- [cldr-core 48.2.0](https://registry.npmjs.org/cldr-core/-/cldr-core-48.2.0.tgz)

```sh
go run ./internal/cldrtext/testdata /path/to/package
```

The verifier reads the resolved Gregorian patterns and labels, default
numbering systems, day period rules, metazones and time zone names. It
recomputes each answer and the historical match counts without importing
go-intl. It has a deliberately limited vocabulary for these two instants.
It does not rewrite either fixture. Review any changes against the source
release before updating the frozen expectations.
