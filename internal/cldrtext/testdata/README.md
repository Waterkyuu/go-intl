# CLDR formatting and plural tests

The reference is [Unicode CLDR 48.2](https://cldr.unicode.org/downloads/cldr-48)
with the [LDML date rules](https://unicode.org/reports/tr35/tr35-dates.html)
and [currency rules](https://unicode.org/reports/tr35/tr35-numbers.html).
The date and time inputs use the Gregorian calendar, local default decimal digits and
America/New_York at 03:04:05 on January 2 and 20:25:38 on July 18, 2026.
These are project test cases. The expected strings were derived from the
published JSON independently of the runtime and the production table generator.
The data is covered by the [Unicode license](../LICENSE).

## Numeric and relative-time coverage

[plurals.csv](plurals.csv) contains Unicode's own sample categories from
`plurals.json` and `ordinals.json`. Expanding ranges at their original scale
gives 12,180 cardinal and 2,645 ordinal examples. The parser keeps trailing
zeros such as `1.00` in these tests. Public Go float arguments use their
shortest decimal representation. Compact exponents such as `1c6` are outside
the plain-number API. Plural inheritance uses the separate
[plural component](https://unicode.org/reports/tr35/tr35.html#Parent_Locales).

[numbers.csv](numbers.csv) covers 766 default systems and 144 alternate
systems selected by the Unicode `nu` extension. The first four numeric
columns identify their own inputs. Signed decimals use ±1234567.875 and
percentages use ±12345.67. The last columns contain NaN and positive infinity.
The verifier substitutes independently specified digit splits into the
published patterns. The offline tests also run 24 regional aliases and
check four ICU messages per configuration, for 13,076 outputs.

[relative.csv](relative.csv) freezes the selected past and future phrases for
every combination of locales and counts on each row. The verifier interprets
integer cardinal rules and reads `dateFields.json` directly. The offline test
only substitutes digits from the number fixtures. For 100 and 101 it uses the
full localized strings to preserve two-digit grouping in Toki Pona.

Each locale has one current instant plus positive and negative exact multiples
of seconds (1–59), minutes (1–59), hours (1–23), days (1–6), weeks (1–4),
months (1–11) and years (1–101). This gives 403,682 answers for the published
locales and 12,648 for their regional aliases. Separate tests exercise elapsed
time rounding to the nanosecond, signed zero and large operands. Another
960 checks derive rounded decimal, integer and percent answers from signed
integer arithmetic across ties and carry boundaries.

## Currency coverage

[currency.csv](currency.csv) freezes the standard display of the exactly
representable amounts 1234567.875 and −1234567.875 in 766 locales for all
308 codes in CLDR region history. These include 153 open-ended tender codes
as well as historical and special units. Code recognition alone does not
indicate current legal tender status.

Each row applies to every combination of the space-separated locales and
codes in the first two columns. The last two columns contain the complete
positive and negative strings. The literal `{code}` stands for the uppercase
identifier when CLDR displays the identifier itself. This grouping preserves
all 471,856 answers without repeating identical strings.

[The currency tests](../../../currency_correctness_test.go) also run the 24
regional tags against their expanded labels for 14,784 more answers. Another
432 checks derive rounding expectations using integer arithmetic at zero,
two, three and four decimal places. Small amounts, grouping thresholds,
explicit numbering systems and invalid codes have separate regression cases.

The independent [currency verifier](currency.go) reads `currencies.json`,
`numbers.json`, `currencyData.json` and `numberingSystems.json`. It uses
fixed decimal answers and explicit digit splits for each supported mask.
It applies the standard scale and selects the alphabetic-symbol pattern
before grouping. Cash increments and accounting patterns are outside this API.

## Calendar coverage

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
answer through helpers with and without messages, runtime messages, Go AOT
and binary AOT. All five paths request `WithTimeZoneNames()` for the named
fixtures. [Zone policy tests](../../../date_time_test.go) check both modes
with the same compiled messages. Extra English cases use UTC instants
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
currency, calendar and translation checks from the repository root.

```sh
go test -count=1 -v -run 'TestNumeric|TestPlural|TestRelative|TestCurrency|TestCalendar|TestRegionalCalendarTags|TestGeneratedCalendars|TestTranslationMock2000' . ./internal/cldrtext/...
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

The command also verifies all three numeric CSV files byte for byte.
To review a candidate separately, replace the filename below with
`numbers.csv`, `plurals.csv` or `relative.csv`.

```sh
go run ./internal/cldrtext/testdata /path/to/package --print-numeric relative.csv > /tmp/relative-candidate.csv
diff -u internal/cldrtext/testdata/relative.csv /tmp/relative-candidate.csv
```

The verifier reads the published locale list, resolved Gregorian patterns
and labels, default numbering systems, day period rules, metazones, time
zone names and likely subtags. It independently recomputes the date and
clock strings, reconstructs the regional mappings and recounts historical
matches. It uses only the Go standard library and supports the specific
patterns and instants in these fixtures. It never rewrites the CSV files.
To inspect the generated currency answers before any fixture update, write
a candidate outside the repository and review the diff against the release.

```sh
go run ./internal/cldrtext/testdata /path/to/package --print-currency > /tmp/currency-candidate.csv
diff -u internal/cldrtext/testdata/currency.csv /tmp/currency-candidate.csv
```
