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
