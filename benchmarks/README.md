# go-intl and go-i18n comparison benchmarks

This directory is a separate Go module dedicated to comparing the public APIs of
**go-intl** and **go-i18n**. Add future comparisons between these two libraries here.
The `replace` directive in `go.mod` uses the local go-intl checkout.

go-intl-only benchmarks, including AOT benchmarks, live beside the implementation
in the repository root.

## Run

Run these commands from the repository root:

```sh
go -C benchmarks test ./...
go -C benchmarks test -run '^$' -bench . -benchmem -cpu=1 -count=5 -benchtime=200ms .
```

The root module's `go test ./...` does not include this nested module.

## Executable size

Build three programs that each print `Ready`. The baseline prints a literal.
The other two register one English message in Go and look it up by key.
Run from the repository root.

```sh
out=$(mktemp -d)
go -C benchmarks build -trimpath -ldflags='-s -w' -o "$out/" ./size/plain ./size/go_intl ./size/go_i18n
"$out/plain"
"$out/go_intl"
"$out/go_i18n"
wc -c "$out/"*
```

Stripped executable sizes in bytes with Go 1.27.1 and x/text v0.43.0

| Program | darwin/arm64 | linux/amd64 |
| --- | ---: | ---: |
| Plain Go | 1,571,202 | 1,507,488 |
| go-intl before the split (`b48c1b6`) | 8,750,306 | 8,290,464 |
| go-intl with default options (`693b376`) | 2,651,074 | 2,707,616 |
| go-i18n (`93061b1f8a26`) | 3,597,842 | 3,719,328 |

The Linux builds used `GOOS=linux GOARCH=amd64 CGO_ENABLED=0`.
The earlier go-intl row used the same probe with the module replacement
pointing to the earlier checkout. Subtract the plain executable to estimate
the incremental cost for this program. Other applications may already link
some of the same code. File size does not measure runtime memory use.

The [loader size report](results/loaders-2026-12-20.md#executable-sizes)
compares go-intl before and after the switch to internal TOML and YAML
decoders. The single-key program shrank by 264.3 KiB on macOS and 272 KiB
on Linux. A separate program using `LoadFS` shrank by 706.4 KiB and
772 KiB, respectively.

The default catalog supports date and time placeholders and uses localized GMT
offsets. Passing `intl.WithTimeZoneNames()` links the zone name tables. See the
[calendar size comparison](results/optional-zones-2026-12-20.md) for the cost
of each mode and the change in the single-key baseline. The [shared decimal
engine report](results/decimal-engine-2026-12-20.md) covers number, percent
and currency performance. Importing
`github.com/waterkyuu/go-intl/display` adds localized language names.

## Suites and results

- `translation_benchmark_test.go` contains the original interpolation, lookup and
  cardinal plural comparisons used in the README.
- `syntax_benchmark_test.go` extends the comparison to additional syntax,
  languages, rich text and localized formatting.
- `results/` stores recorded benchmark output and summaries with environment and
  reproduction details.

Every comparison checks both implementations against the same expected output
before timing. Catalog construction and initial template parsing are excluded.
Prepared values are reused; per-call API work and formatting callbacks stay inside
the timed loops. Report all three metrics:

- `ns/op`: elapsed nanoseconds per translation.
- `B/op`: allocated bytes per translation.
- `allocs/op`: allocation count per translation.

## Comparison scope

Syntax comparisons distinguish native library capabilities (`native`), equivalent
Go template expressions (`template`), and go-i18n templates calling external
formatters (`formatter-adapter`). Formatting callbacks execute inside the measured
loop; formatted output is not precomputed. Both libraries use the dependency
versions selected by this module.

Ordinal rules, plural offsets and nested independent plural counts remain covered
by go-intl's root benchmarks because go-i18n has no native equivalent. Decimal
plural inputs use each library's accepted representation: a number for go-intl
and a prepared decimal string for go-i18n.
