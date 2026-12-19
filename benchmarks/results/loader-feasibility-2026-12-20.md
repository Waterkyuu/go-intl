# YAML and TOML loader feasibility

The measurements use go-intl at `ed3cb27`, Go 1.27.1, go-toml/v2 v2.4.3
and go.yaml.in/yaml/v3 v3.0.6. They evaluate the current dependencies.
No replacement decoder was installed or measured.

## Size budget

The [static program](../size/go_intl/main.go) calls `Define` and translates
one message. The file program loads the same message from `en.json` via
`LoadFS`. Both programs print `Ready`. Each row gives stripped bytes
with CGO disabled, trimmed paths and `-ldflags='-s -w'`. Linux builds
were cross-compiled from macOS. All native builds produced the same text.

| Target | Entry point | Both decoders | YAML only | TOML only | Neither |
| --- | --- | ---: | ---: | ---: | ---: |
| darwin/arm64 | Define | 2,921,762 | 2,854,962 | 2,717,874 | 2,651,074 |
| darwin/arm64 | LoadFS | 3,642,418 | 3,342,034 | 3,185,490 | 2,785,298 |
| linux/amd64 | Define | 2,986,144 | 2,920,608 | 2,773,152 | 2,707,616 |
| linux/amd64 | LoadFS | 3,809,440 | 3,473,568 | 3,309,728 | 2,887,840 |

For each variant, a temporary Go build overlay removed the respective
imports and extension branches from [source.go](../../source.go).
Removing YAML also removed its node helpers. JSON and CSV remained.
The last column measures the lower bound for this experiment. A custom
decoder adds its own code and data. The deltas include shared dependencies
and executable alignment, so individual savings do not add linearly.

The unstripped macOS `Define` probe retained package initialization symbols
for both libraries. The file loader chooses the decoder at runtime, so
even a JSON-only input links both decoder paths. Moving an import to a
different file within the same Go package would retain the initialization.

## Decoder and catalog checks

The tests used temporary copies of the upstream data. The decoder and
catalog counts below measure different contracts. A catalog needs one
mapping with string values, nested namespaces and unique dotted paths.

### TOML

The [toml-test v2.2.0 manifest](https://github.com/toml-lang/toml-test/blob/v2.2.0/tests/files-toml-1.1.0)
selects the [TOML 1.1](https://toml.io/en/v1.1.0) decoder inputs.
A Go harness decoded each file into a map and compared keys, arrays,
scalar types and values recursively against the tagged JSON answers.
It compared floats numerically with special handling for NaN, offset
timestamps by instant and local dates and times by their textual values.

- All 214 valid results matched. The decoder rejected all 467 invalid inputs.
- The catalog loader accepted 71 valid catalogs, matching all 71 flattenable
  string maps. It rejected the other 143 valid documents and all 467 invalid inputs.
- The test used upstream fixtures directly. It did not run an encoder suite.

A replacement that rejects numbers, arrays and dates inside its parser
could meet the narrow catalog contract while failing the decoder suite.
Test these layers separately.

### YAML

The [YAML test suite](https://github.com/yaml/yaml-test-suite) release
[data-2022-01-17](https://github.com/yaml/yaml-test-suite/tree/data-2022-01-17)
has 402 inputs. A Go harness decoded each stream into successive
`yaml.Node` documents until an error or EOF. This checks syntax acceptance
only. Full parser conformance also requires checking the expected
`test.event` stream, including scalar styles, anchors and document markers.

- Of 308 valid streams, 250 reached EOF and 58 returned errors.
- Of 94 invalid streams, 79 returned errors and 15 reached EOF.
- The catalog loader accepted 6 invalid streams, identified by `DK95/01`,
  `HRE5`, `QB6E`, `S98Z`, `SU5Z` and `X4QW`.
- Among 67 valid fixtures whose JSON answer was a single flattenable
  string map, 44 matched, 21 were rejected, and 2 returned different text.
  This sample includes features such as explicit non-string tags and alias
  keys that the catalog deliberately restricts. JSON cannot preserve all
  YAML type and key information.

| Fixture | Expected message | Loaded message |
| --- | --- | --- |
| [Y2GN](https://github.com/yaml/yaml-test-suite/tree/data-2022-01-17/Y2GN) | `"value"` | `":chor value"` |
| [L24T/01](https://github.com/yaml/yaml-test-suite/tree/data-2022-01-17/L24T/01) | `"x\n \n"` | `"x\n "` |

## Decision

A full decoder effort should start with TOML, which has a versioned
manifest and a clean comparison baseline. For YAML, preserve the existing
[anchor and merge tests](../../source_test.go), collision checks and
recursive alias rejection alongside the upstream events. Check bounded
nesting and alias expansion independently. Keep replacement experiments
isolated until the complete decoder and catalog suites agree on their
respective contracts. Rebuild the same probes with the replacement before
claiming any size reduction.
