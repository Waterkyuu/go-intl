# Gregorian calendar audit

The reference is [Unicode CLDR 48.2](https://cldr.unicode.org/downloads/cldr-48)
with the [LDML date field rules](https://unicode.org/reports/tr35/tr35-dates.html).
The CSV inputs use the Gregorian calendar, local default decimal digits and
America/New_York at 03:04:05 on January 2 and 20:25:38 on July 18, 2026.
These are project test cases. The expected strings were derived from the
published JSON independently of the runtime and the XML table generator.
The data is covered by the [Unicode license](../LICENSE).

## Coverage

| Fixture | Inputs | Expectations |
| --- | --- | ---: |
| [dates.csv](dates.csv) | 766 locales × 2 instants × 4 date styles | 6,128 |
| [times.csv](times.csv) | 766 locales × 2 instants × 4 clock styles | 6,128 |
| [regions.csv](regions.csv) | 24 scriptless regional tags × 2 instants × 8 styles | 384 |

Each locale row stores January and then July in short, medium, long and
full order. Exact string comparison preserves localized digits, punctuation,
direction marks and narrow no-break spaces. The two New York instants
cover both Eastern Standard Time and Eastern Daylight Time. Missing zone
names use localized GMT offsets.

The regional fixture maps a short tag such as `zh-HK` to the published
`zh-Hant-HK` row using CLDR likely subtags. Tests check the short tag
directly against the frozen date and time strings for the expanded tag.
Each tag runs in an isolated catalog to prevent fallback to a sibling.

[The calendar tests](../../../calendar_correctness_test.go) compare each
answer through standalone helpers, helpers with `WithDateTime()`, runtime
messages, Go AOT and binary AOT. Extra English cases use UTC instants
converted to New York time to test leap day, the year boundary, the skipped
spring hour and the repeated autumn hour. These samples do not cover all
time zones or historical metazone changes.

## Historical comparisons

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

All 527 historical comparisons overlap the date and time fixtures. They
also exercise a shared catalog with 135 locales. Additional Go tests
check calendar names, English day periods, IANA aliases and unnamed offsets.

## Run offline

The regular Go test suite reads the committed fixtures offline. Run the
calendar and translation checks from the repository root with the following command.

```sh
go test -count=1 -v -run 'TestCalendar|TestRegionalCalendarTags|TestGeneratedCalendars|TestTranslationMock2000' . ./internal/cldrtext/...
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

The verifier reads the published locale list, resolved Gregorian patterns
and labels, default numbering systems, day period rules, metazones, time
zone names and likely subtags. It independently recomputes the date and
clock strings, reconstructs the regional mappings and recounts historical
matches. It uses only the Go standard library and supports the specific
patterns and instants in these fixtures. It never rewrites the CSV files.
Review changes against the source release before updating the answers.
