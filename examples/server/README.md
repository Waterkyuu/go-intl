<div align="center">
  <img src="./cover.png" width="100%" alt="Go API Localization with Gin and go-intl. A gopher sells tickets in three languages."/>
  <h1>Localize a Gin API with go-intl</h1>
  <p><em>Return a stable business code and a message in the caller’s language.</em></p>
</div>

This example sells seven tickets for one time slot. All clients share the same
inventory. The client can display `message` directly and use `code`, `count`, or
`remaining` to update its interface.

## Try it

With Go 1.25 or later, run the example from the repository root. Its separate
[Go module](./go.mod) uses the local checkout of go-intl and keeps Gin out of
the core module.

```sh
go -C examples/server run .
```

In another terminal, run this loop once against a fresh server. It requests
two tickets at a time, changing only the language preference.

```sh
for lang in zh-CN en-US ja-JP zh-CN en-US ja-JP; do
  curl -sS -H "Accept-Language: $lang" -H 'Content-Type: application/json' \
    -d '{"count":2}' http://127.0.0.1:8080/tickets
  echo
done
```

The first three bookings succeed with HTTP 200 and leave one ticket.
The next three return HTTP 409 without changing the inventory.

| Accept-Language | BOOKED | NOT_ENOUGH_TICKETS |
| --- | --- | --- |
| `zh-CN` | 预订成功，共 2 张门票。 | 余票不足，仅剩 1 张。 |
| `en-US` | You booked 2 tickets. | Only 1 ticket left. |
| `ja-JP` | チケットを2枚予約しました。 | 残り1枚です。 |

To see the selected language and the English singular form, book the last ticket.

```sh
curl -i -H 'Accept-Language: en-US' -H 'Content-Type: application/json' \
  -d '{"count":1}' http://127.0.0.1:8080/tickets
```

The response includes `Content-Language: en` and `Vary: Accept-Language`.

```json
{"code":"BOOKED","count":1,"message":"You booked 1 ticket."}
```

Repeat the request to see the zero case.

```json
{"code":"NOT_ENOUGH_TICKETS","message":"Sold out.","remaining":0}
```

Missing, non-integer, or nonpositive counts return HTTP 400 with
`INVALID_COUNT`. Restart the process to reset the inventory. The mutex in this
example only protects one process. Multiple replicas need a shared store that
can reserve tickets atomically.

## How language selection works

[main.go](./main.go) embeds the [JSON files](./locales) and compiles one catalog
at startup. The Gin middleware matches `Accept-Language` and puts a translator
in the request context. Missing or unsupported preferences fall back to `zh-CN`.

The handler calls `t("ticket.short", intl.Values{"n": left})` for every
language. The [English catalog](./locales/en.json) selects the wording for
zero, one, or many tickets. To add another language, create a JSON file named
after its language tag, preserve the same keys and placeholders, and rebuild.

Arabic (`ar.json`) is included as well; its messages use all six CLDR plural categories (`zero`, `one`, `two`, `few`, `many`, `other`).

## Contributing

See the [contributing guide](../../CONTRIBUTING.md).

## License

This example is available under the [MIT License](../../LICENSE).
