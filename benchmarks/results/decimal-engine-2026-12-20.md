# Shared decimal formatting

This compares `e2fd6c9` with `8e1a728`. The three public helpers use one decimal writer
for scaling, rounding, carrying, grouping and localizing digits. Each
dictionary keeps its CLDR numbering-system index. Reusing that index
avoids a locale search on every currency call. Currency symbols and
patterns remain independently linkable.

## Time per call

Go 1.27.1 on an Apple M3 Pro, darwin/arm64. The table uses medians of
seven runs with one logical processor and 250 ms per case. Each pair
alternated which binary ran first. Smaller times are better. The last
column shows bytes and allocations per call before and after the change.

[Currency](../../currency_benchmark_test.go) covers seven combinations
of language, currency and amount. [Numeric](../../numeric_benchmark_test.go)
uses −1234567.875 for decimal, 0.375 for percent and 12343 for the count
rendered by `#`. [Translation](../../benchmark_test.go) includes a hot
static key as a control. Catalog construction is outside the timed loops.

| Case | Before ns/op | After ns/op | Time change | B/allocs before → after |
| --- | ---: | ---: | ---: | ---: |
| Currency/ar-EG/USD | 229.60 | 155.20 | -32.4% | 53/2 → 48/1 |
| Currency/de/EUR | 185.60 | 140.80 | -24.1% | 24/1 → 24/1 |
| Currency/en/KWD | 188.40 | 139.00 | -26.2% | 16/1 → 16/1 |
| Currency/en/USD | 188.00 | 144.90 | -22.9% | 16/1 → 16/1 |
| Currency/hi/INR | 211.50 | 178.90 | -15.4% | 16/1 → 16/1 |
| Currency/ja/JPY | 187.10 | 147.60 | -21.1% | 8/1 → 8/1 |
| Currency/zh/CNY | 197.70 | 158.10 | -20.0% | 16/1 → 16/1 |
| Numeric/ar-EG/decimal | 81.66 | 80.60 | -1.3% | 32/1 → 32/1 |
| Numeric/ar-EG/percent | 55.18 | 57.08 | +3.4% | 8/1 → 8/1 |
| Numeric/ar-EG/pound | 144.00 | 145.00 | +0.7% | 77/5 → 77/5 |
| Numeric/en/decimal | 72.00 | 68.68 | -4.6% | 16/1 → 16/1 |
| Numeric/en/percent | 51.14 | 50.66 | -0.9% | 3/1 → 3/1 |
| Numeric/en/pound | 133.30 | 135.50 | +1.7% | 48/5 → 48/5 |
| Numeric/ru/decimal | 71.68 | 69.77 | -2.7% | 16/1 → 16/1 |
| Numeric/ru/percent | 52.28 | 52.18 | -0.2% | 5/1 → 5/1 |
| Numeric/ru/pound | 133.70 | 136.00 | +1.7% | 48/5 → 48/5 |
| Translate/hot | 12.86 | 12.32 | -4.2% | 0/0 → 0/0 |
| Translate/plural | 83.33 | 83.15 | -0.2% | 16/2 → 16/2 |

Currency time fell by 15.4% to 32.4%. Egyptian Arabic USD dropped from
two allocations to one. Decimal times fell by 1.3% to 4.6%. Percent
results were mixed. The Egyptian Arabic median rose by 1.90 ns, with
overlapping sample ranges. Small timing differences also appeared in
the static control, so these runs do not establish a consistent speedup
for percent or translation. See the raw samples [before](decimal-engine-before-2026-12-20.txt)
and [after](decimal-engine-after-2026-12-20.txt).

## Stripped executable size in bytes

The root module uses x/text v0.38.0. The Linux binaries were cross-compiled.
All four macOS probes printed identical output across revisions. The
[combined probe](../size/combined/main.go) calls all three helpers.
Executable alignment affects the measured deltas.

| Target | Probe | Before | After | Change |
| --- | --- | ---: | ---: | ---: |
| darwin/arm64 | go_intl | 2,921,986 | 2,921,762 | −224 |
| darwin/arm64 | numeric | 3,142,610 | 3,142,402 | −208 |
| darwin/arm64 | currency | 2,995,330 | 2,978,610 | −16,720 |
| darwin/arm64 | combined | 2,995,234 | 2,978,498 | −16,736 |
| linux/amd64 | go_intl | 2,986,144 | 2,986,144 | 0 |
| linux/amd64 | numeric | 3,174,560 | 3,170,464 | −4,096 |
| linux/amd64 | currency | 3,063,968 | 3,055,776 | −8,192 |
| linux/amd64 | combined | 3,059,872 | 3,055,776 | −4,096 |

## Reproduce

Copy the new combined probe to the same relative path in the earlier
checkout. Use the following commands from each module root. Alternate
the timing commands between builds for seven pairs.

```sh
out=$(mktemp -d)
go test -c -o "$out/intl.test" .
for pattern in '^BenchmarkCurrency$' '^BenchmarkNumeric$/.*/^(decimal|percent|pound)$' '^BenchmarkTranslate$/^(hot|plural)$'; do
  "$out/intl.test" -test.run='^$' -test.bench="$pattern" -test.cpu=1 -test.benchmem -test.benchtime=250ms -test.count=1
done
for target in darwin/arm64 linux/amd64; do
  for probe in go_intl numeric currency combined; do
    CGO_ENABLED=0 GOOS=${target%/*} GOARCH=${target#*/} \
      go build -trimpath -ldflags='-s -w' -o "$out/$probe" "benchmarks/size/$probe/main.go"
    echo "$target $probe $(wc -c < "$out/$probe")"
  done
done
```

## Correctness

The CLDR 48.2 tests checked 13,076 numeric outputs, 486,640 signed
currency outputs across locales and regions, and 416,330 relative times.
The 2,000 translation cases passed all four execution paths. New tests
exercise conflicting decimal separators in Swiss French, distinct tie
rules, negative zero, nonconsecutive digits and Indian grouping.
