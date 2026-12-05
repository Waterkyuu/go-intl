---
title: Client and server integrations
description: Use complete HTTP and client-model examples, negotiate request languages, switch UI languages, and connect a Wails backend.
sidebar:
  order: 9
---

## HTTP language negotiation

Construct a shared catalog at startup. For each request, match `Accept-Language`, bind a translator, and return the selected tag in `Content-Language`. `Vary: Accept-Language` lets caches distinguish responses by that request header.

In a new directory, initialize the module:

```sh
go mod init example.com/intl-http
go get github.com/waterkyuu/go-intl
```

Save this complete server as `main.go`:

```go title="main.go"
package main

import (
    "io"
    "log"
    "net/http"

    "github.com/waterkyuu/go-intl"
)

// main initializes translations before serving requests.
func main() {
    catalog, err := intl.New("en",
        []intl.Source{
            intl.Define("en", map[string]string{"Inbox.title": "Inbox"}),
            intl.Define("fr", map[string]string{"Inbox.title": "Boîte de réception"}),
        })
    if err != nil {
        log.Fatal(err)
    }
    http.HandleFunc("/inbox", inbox(catalog))
    log.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))
}

// inbox binds request language preferences without changing the shared catalog.
func inbox(catalog *intl.Catalog) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        locale := catalog.Match(r.Header.Get("Accept-Language"))
        w.Header().Set("Content-Type", "text/plain; charset=utf-8")
        w.Header().Set("Content-Language", locale.Tag().String())
        w.Header().Add("Vary", "Accept-Language")
        _, _ = io.WriteString(w, locale.Text("Inbox.title"))
    }
}
```

Start the server:

```sh
go run .
```

Then, in another terminal:

```sh
curl -i -H 'Accept-Language: fr, en;q=0.5' http://127.0.0.1:8080/inbox
```

The response has status `200`, these headers, and this body (the automatic `Date` header varies):

```text
Content-Language: fr
Content-Type: text/plain; charset=utf-8
Vary: Accept-Language

Boîte de réception
```

Without a preference:

```sh
curl http://127.0.0.1:8080/inbox
```

The body is `Inbox`, and the selected language is English. Use a stored account preference with `catalog.Locale` when it takes precedence over the request header. Keep the bound locale local to the request; changing a global translator per request would mix concurrent users' languages.

## Client models and language switching

A terminal or desktop model can own the translator for its current language. This standalone example uses the same ownership pattern without depending on a UI toolkit. In a separate module initialized with the same dependency command, save this as `main.go`:

```go title="main.go (client model alternative)"
package main

import (
    "fmt"
    "log"

    "github.com/waterkyuu/go-intl"
)

// Model owns the translator used by one view.
type Model struct {
    // catalog provides immutable shared locale data.
    catalog *intl.Catalog
    // t renders the view's current language and namespace.
    t intl.Translator
}

// NewModel binds a language for one inbox view.
func NewModel(catalog *intl.Catalog, locale string) *Model {
    return &Model{catalog: catalog, t: catalog.Translations(locale, "Inbox")}
}

// SetLocale replaces the view's translator when its language changes.
func (m *Model) SetLocale(locale string) {
    m.t = m.catalog.Translations(locale, "Inbox")
}

// Title renders the current view title.
func (m *Model) Title() string {
    return m.t("title")
}

// main demonstrates a language change in a single-owner model.
func main() {
    catalog, err := intl.New("en",
        []intl.Source{
            intl.Define("en", map[string]string{"Inbox.title": "Inbox"}),
            intl.Define("fr", map[string]string{"Inbox.title": "Boîte de réception"}),
        })
    if err != nil {
        log.Fatal(err)
    }
    model := NewModel(catalog, "en")
    fmt.Println(model.Title())
    model.SetLocale("fr")
    fmt.Println(model.Title())
}
```

Run:

```sh
go run .
```

Output:

```text
Inbox
Boîte de réception
```

Apply language changes through the UI's normal state-update mechanism, then rerender. The example assumes one owner; coordinate access if your toolkit invokes rendering and language changes concurrently. A new translator affects future renders, so update any already stored labels as part of the same UI change.

## Run the toolkit examples

The repository contains Bubble Tea, Fyne, MyGo, and NSGo clients sharing native English and Spanish messages. Clone the repository and enter its separate client module:

```sh
git clone https://github.com/Waterkyuu/go-intl.git
cd go-intl/examples/clients
go run ./bubbletea -locale es
```

For another toolkit, run one of these commands from that same directory:

```sh
go run ./fyne -locale es
go run ./mygo -locale es
go run ./nsgo -locale es
```

The client module currently declares Go 1.27.3 or later; check its `go.mod` when using a different revision. Desktop applications require their toolkit's native build dependencies and an available graphical session. These commands open interactive clients, so they do not have a fixed terminal-output transcript. Read the [shared counter and toolkit source](https://github.com/Waterkyuu/go-intl/tree/main/examples/clients) to see translator ownership and UI updates.

## Wails backend integration

A Wails application can keep translation in Go and return rendered strings to the frontend. In an existing Wails v2 project, add the following backend type, or adapt its fields and methods to the existing `App` type. Do not define a second `App` if the project already has one.

```go title="app.go (inside an existing Wails project)"
package main

import "github.com/waterkyuu/go-intl"

// App exposes translated text to the web frontend.
type App struct {
    // t renders the current inbox language.
    t intl.Translator
}

// NewApp binds the startup language from a previously constructed catalog.
func NewApp(catalog *intl.Catalog) *App {
    return &App{t: catalog.Translations("fr", "Inbox")}
}

// InboxTitle returns a localized title through the generated frontend binding.
func (a *App) InboxTitle() string {
    return a.t("title")
}
```

In the existing Wails `main`, construct the catalog using the English and French definitions from the client example, check its error, then create `app := NewApp(catalog)`. Pass that instance in the existing `options.App` configuration's `Bind: []interface{}{app}` field. Keep the rest of your Wails application setup.

Generate bindings:

```sh
wails dev
```

In a frontend module under `frontend/src/`, call the bound method:

```js
import { InboxTitle } from "../wailsjs/go/main/App.js";

const title = await InboxTitle();
console.log(title);
```

With those definitions, the console prints `Boîte de réception`. Assign the result to your frontend state to display it. If language can change while backend calls run concurrently, synchronize translator replacement or bind from an immutable language preference per call. This section assumes an existing Wails project; go-intl itself does not generate the Wails application or its bindings.

See the [Wails v2 method-binding documentation](https://v2.wails.io/docs/howdoesitwork/#method-binding) for the framework's binding lifecycle and generated files.

## Handle rendering failures

A callable translator returns the full key on failure, which can be useful as a visible signal during development. For required user-facing content, use `Locale.Format` and handle its error according to the application. See [locale error handling](../locales/#handle-missing-messages-and-invalid-arguments). All these integration patterns also accept catalogs loaded through [AOT](../aot/).
