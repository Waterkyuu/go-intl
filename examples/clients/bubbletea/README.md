# Live language switching in Bubble Tea

Press **Space** to count, **Tab** to switch languages, and **q** to quit.
Try switching at 1, 2, and 5. Polish uses three different forms of the same noun.

![Annotated terminal recording showing the same count in English, Polish, and Spanish](counter.gif)

## Run it

From the repository root with Go 1.27.3 or later, run the following commands.

```sh
cd examples/clients
go run ./bubbletea -locale en
```

The [model](main.go) stores the count as an integer. At startup it binds one
translator per language to the same [catalog](../internal/counter/messages.go).
A Tab press changes the active index. The next frame reads the new translator.

```go
t := m.languages[m.active]
count := t("items", intl.Values{"n": m.count})
help := t("help")
```

The labels above the terminal recording show the equivalent calls for the
selected language and count. The model only binds the translators at startup.

## Measure the two calls

From `examples/clients`, run the [benchmark](main_test.go).

```sh
go test ./bubbletea -run '^$' -bench '^BenchmarkCounter$' -benchmem -count=5
```

| English lookup | Median ns/op | B/op | Allocs/op |
| --- | ---: | ---: | ---: |
| `t("help")` | 13.04 | 0 | 0 |
| `t("items", intl.Values{"n": 5})` | 157 | 352 | 4 |

Five runs on an Apple M3 Pro with Go 1.27.3 (darwin/arm64).
The second call constructs a fresh argument map each time. Both measurements
exclude catalog setup, language binding, view assembly, and terminal I/O.
