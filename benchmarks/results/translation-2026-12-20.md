# Translation benchmarks

The [translation suite](../translation_benchmark_test.go) compares the local
go-intl checkout at `35376e5` with go-i18n at `93061b1f8a26`. Both use
`golang.org/x/text` v0.43.0 in the benchmark module. The run used Go 1.27.1
on an Apple M3 Pro (darwin/arm64) with one logical processor.

Each row reports the median of seven measurements per library, with a
250 ms target per measurement. The two library columns show
`ns/op · B/op · allocs/op`. Speedup divides go-i18n time by go-intl time.
The allocation ratio uses the same calculation for bytes per operation.
A dash means both libraries allocated zero bytes.

| Case | go-intl | go-i18n | Speedup | Allocation ratio |
| --- | ---: | ---: | ---: | ---: |
| one | 25.68  ·  8  ·  1 | 290.50  ·  275  ·  7 | 11.31× | 34.38× |
| hello | 47.54  ·  24  ·  2 | 308.20  ·  288  ·  7 | 6.48× | 12.00× |
| integer | 84.75  ·  24  ·  3 | 319.50  ·  280  ·  7 | 3.77× | 11.67× |
| separated | 68.03  ·  24  ·  2 | 435.30  ·  320  ·  9 | 6.40× | 13.33× |
| adjacent | 67.11  ·  24  ·  2 | 414.80  ·  320  ·  9 | 6.18× | 13.33× |
| fields4 | 90.93  ·  24  ·  2 | 678.40  ·  384  ·  13 | 7.46× | 16.00× |
| fields8 | 146.00  ·  40  ·  2 | 1,213.00  ·  528  ·  21 | 8.31× | 13.20× |
| fields16 | 250.70  ·  136  ·  3 | 2,070.00  ·  816  ·  37 | 8.26× | 6.00× |
| fields32 | 444.80  ·  264  ·  3 | 4,116.00  ·  1,520  ·  70 | 9.25× | 5.76× |
| repeat16 | 261.60  ·  136  ·  3 | 2,195.00  ·  816  ·  37 | 8.39× | 6.00× |
| hot | 13.87  ·  0  ·  0 | 112.10  ·  0  ·  0 | 8.08× | — |
| spread | 16.96  ·  0  ·  0 | 130.10  ·  0  ·  0 | 7.67× | — |
| plural | 91.49  ·  16  ·  2 | 399.30  ·  344  ·  8 | 4.36× | 21.50× |

The ten interpolation cases use a single English message and prepared
arguments. The last three cases use the same 1,026-message workload in each
library. `hot` repeats one key, `spread` cycles through 1,024 keys and
`plural` renders `7 items`. The suite checks each translation before timing.
Catalog loading, compilation and language selection are outside the loop.

## Reproduction

Run from the repository root to collect the same 26 groups of samples.

```sh
go -C benchmarks test -run '^$' -bench '^BenchmarkTranslation$' -benchmem -cpu=1 -count=7 -benchtime=250ms .
```

[Raw results for all 182 measurements](translation-2026-12-20.txt)
