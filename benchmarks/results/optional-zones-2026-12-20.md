# Default calendars and optional time zone names

Go 1.27.1, root module with x/text v0.38.0, CGO disabled. All sizes are
complete stripped executables in bytes. The macOS programs ran on an
Apple M3 Pro. Linux sizes come from cross-compilation.

## What changed

The baseline is a development snapshot. Its `intl.WithDateTime()` option
never shipped in a release. Dates and times work by default. Use
`intl.WithTimeZoneNames()` for localized zone names in messages and
standalone `Locale.Time` calls. Apply the option at load time for compiled
catalogs. The message format on disk is unchanged.

The shared message renderer can always execute calendar instructions.
This adds about 205 KiB to the single-key macOS program and 200 KiB to
the Linux program. A date and time message now saves about 500 KiB and
488 KiB respectively if numeric offsets are sufficient.

| Target | Program | Before bddb6ee | After 58acf33 | Change |
| --- | --- | ---: | ---: | ---: |
| darwin/arm64 | Single key | 2,712,386 | 2,921,986 | +209,600 |
| darwin/arm64 | Standalone date | 2,902,210 | 2,921,890 | +19,680 |
| darwin/arm64 | Standalone clock, defaults | 3,285,106 | 2,921,890 | −363,216 |
| darwin/arm64 | Date and time message, new default offsets | 3,433,826 | 2,921,890 | −511,936 |
| darwin/arm64 | Same message, preserve names | 3,433,826 | 3,433,778 | −48 |
| linux/amd64 | Single key | 2,781,344 | 2,986,144 | +204,800 |
| linux/amd64 | Standalone date | 2,965,664 | 2,986,144 | +20,480 |
| linux/amd64 | Standalone clock, defaults | 3,346,592 | 2,986,144 | −360,448 |
| linux/amd64 | Date and time message, new default offsets | 3,485,856 | 2,986,144 | −499,712 |
| linux/amd64 | Same message, preserve names | 3,485,856 | 3,485,856 | 0 |

The old message program required the calendar option, which included
names. Both new message programs use the same source pattern and instant.
The English full clock ends in `GMT` by default and `UTC` with names.
In New York the localized offset follows the instant's daylight status.

## Reproduce

Run from the repository root at either revision. Using file paths keeps
the probes in the root module. The older revision has no separate
`named` probe.

```sh
out=$(mktemp -d)
for target in darwin/arm64 linux/amd64; do
  for probe in benchmarks/size/go_intl/main.go benchmarks/calendar_size/*/main.go; do
    CGO_ENABLED=0 GOOS=${target%/*} GOARCH=${target#*/} \
      go build -trimpath -ldflags='-s -w' -o "$out/probe" "$probe"
    echo "$target $probe $(wc -c < "$out/probe")"
  done
done
```

The Go linker retained `gmtFormats` in both macOS executables. Only the
named build contained `ZoneName`, `locationSlots`, `zoneBlocks`, `zoneParts`
and `zoneSpans`. To inspect the symbols, keep the symbol table.

```sh
for mode in message named; do
  CGO_ENABLED=0 go build -trimpath -o "$out/$mode" "benchmarks/calendar_size/$mode/main.go"
  go tool nm -size "$out/$mode" | grep -E 'cldrtext\.(gmtFormats|ZoneName|locationSlots|zoneBlocks|zoneParts|zoneSpans)'
done
```

## Clock rendering

Five-run medians on macOS arm64 for a preselected English calendar and
a full clock in New York on January 2, 2026. The two modes produce different
strings. These timings exclude catalog construction and message lookup.

| Mode | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| Offset | 94.76 | 24 | 1 |
| Standard name | 92.67 | 48 | 1 |

```sh
go test -run '^$' -bench '^BenchmarkZoneClock$/(standard|offset)$' -benchmem -benchtime=400ms -count=5 ./internal/cldrtext
```
