<div align="center">
  <img src="./assets/logo-go-intl.png" width="300" alt="go-intl ロゴ"/>
  <h1>go-intl</h1>
  <p><em>シンプルな API でターミナル、デスクトップ、サーバーアプリケーション間の翻訳を共有できる、軽量で高性能な Go 国際化ライブラリ。</em></p>
  <p style="color: #2879c9"><strong><em>Go の国際化の決定版</em></strong></p>
  <p>
    <a href="https://waterkyuu.github.io/go-intl/"><img src="https://img.shields.io/badge/Docs-go--intl-ff8c1a.svg" alt="Docs"/></a>
    <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="MIT License"/></a>
    <a href="https://pkg.go.dev/github.com/waterkyuu/go-intl"><img src="https://pkg.go.dev/badge/github.com/waterkyuu/go-intl.svg" alt="Go Reference"/></a>
  </p>
  <p><a href="./README.md">English</a> · <a href="./README.zh-CN.md">简体中文</a> · <strong>日本語</strong> · <a href="./README.ko-KR.md">한국어</a> · <a href="./README.es-ES.md">Español</a> · <a href="./README.fr-FR.md">Français</a></p>
</div>

言語を一度選択すれば、あとはキーで翻訳を取得できます。

```go
t := catalog.Translations("en")
t("Inbox.title") // "Inbox"
```

Bubble Tea のモデル、Fyne や MyGo のウィンドウ、NSGo のビュー、Wails アプリのローカル Go バックエンド、HTTP ハンドラーは、同じ不変のカタログからそれぞれ言語を選択できます。

[go-intl CLI](#catalog-cli) で翻訳カタログの抽出、検証、マージ、事前コンパイルを行えます。

## go-intl を選ぶ理由

### シンプルな API

どちらの例でも、読み込み済みのカタログから受信トレイ用の同じ 3 件のメッセージを取得します。

**go-intl** では、言語と名前空間を一度指定すれば、あとは `t` にキーを渡すだけです。値はメッセージに応じて必要なときだけ渡します。

```go
t := catalog.Translations("en", "Inbox")

t("title")                             // Inbox
t("hello", intl.Values{"name": "Ada"}) // Hello, Ada!
t("count", intl.Values{"n": 2})        // 2 unread messages
```

**go-i18n** では、メッセージごとに `LocalizeConfig` を指定します。

```go
loc := i18n.NewLocalizer(bundle, "en")

loc.MustLocalize(&i18n.LocalizeConfig{
	MessageID: "Inbox.title",
})
loc.MustLocalize(&i18n.LocalizeConfig{
	MessageID:    "Inbox.hello",
	TemplateData: map[string]any{"name": "Ada"},
})
loc.MustLocalize(&i18n.LocalizeConfig{
	MessageID:   "Inbox.count",
	PluralCount: 2,
})
```

### パフォーマンス

以下のベンチマークでは、同じキーを繰り返し検索したときの go-intl の処理速度は go-i18n の **9.05 倍**（12.9 ns 対 116.8 ns）でした。この検索では、どちらのライブラリもメモリを割り当てませんでした。英語の複数形の処理では、go-intl は go-i18n の **4.14 倍**（81.2 ns 対 336.5 ns）の速度でした。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./assets/benchmark.dark.svg"/>
  <source media="(prefers-color-scheme: light)" srcset="./assets/benchmark.svg"/>
  <img src="./assets/benchmark.svg" width="100%" alt="go-intl と go-i18n の 13 種類の翻訳ベンチマーク：実行時間、割り当てバイト数、割り当て回数、速度比、メモリ比"/>
</picture>

Apple M3 Pro、Go 1.27.1（darwin/arm64）で測定。10 種類の補間ケースは v0.1.1 の比較を 6 回実行した中央値です。2 種類の静的検索と英語の複数形は、元の 3 回実行の中央値を使用しています。各セルは `ns/op · B/op · allocs/op` を示します。速度比とメモリ比は、それぞれ go-i18n の `ns/op` と `B/op` を go-intl の値で割ったものです。ダッシュ（`—`）は両ライブラリとも割り当てがゼロであることを示します。

[v0.1.1 のベンチマーク結果](https://github.com/Waterkyuu/go-intl/releases/tag/v0.1.1) · [元のベンチマークと測定方法](./PERFORMANCE.md)

[go-intl の設計の背景](https://waterkyuu.hashnode.dev/the-definitive-answer-to-internationalization-in-go-behind-go-intl-s-high-performance-design)

### 必要な書式データだけをリンクして実行ファイルを小さく

1 つのキーを翻訳するサンプルでは、go-intl を使った実行ファイルは go-i18n を使った場合よりも **macOS で 26.3%、Linux で 27.2%** 小さくなりました。比較用の Go プログラムは、同じ文字列 `Ready` を直接出力します。

| 対象環境 | 翻訳ライブラリなし | go-intl | go-i18n | go-intl 導入による増加分 |
| --- | ---: | ---: | ---: | ---: |
| macOS arm64 | 1.50 MiB | **2.53 MiB** | 3.43 MiB | +1.03 MiB |
| Linux amd64 | 1.44 MiB | **2.58 MiB** | 3.55 MiB | +1.14 MiB |

別の [`LoadFS` の測定例](./benchmarks/results/loaders-2026-12-20.md#executable-sizes)では、内蔵の TOML・YAML パーサーへの切り替えにより、実行ファイルが macOS で 706.4 KiB、Linux で 772 KiB 小さくなりました。

日付と時刻は追加設定なしで書式化できます。タイムゾーンは既定でローカライズされた GMT オフセットで表示されます。タイムゾーン名を表示するには `intl.WithTimeZoneNames()` を指定します。言語名を表示する場合は `github.com/waterkyuu/go-intl/display` をインポートします。

表の値は Go 1.27.1 と `-trimpath -ldflags='-s -w'` でビルドした実行ファイル全体のサイズです。実際の増加分は、アプリケーションがすでにリンクしているライブラリによって異なります。[測定コードと再現手順](./benchmarks/README.md#executable-size)

## はじめに

コアパッケージには Go 1.25 以降が必要です。新しいモジュールで試すには以下のコマンドを実行してください。既存の Go モジュールでは `go get` のみを実行します。

```sh
mkdir intl-demo
cd intl-demo
go mod init example.com/intl-demo
go get github.com/waterkyuu/go-intl
```

次のプログラムをサンプルモジュールの `main.go` に保存し、`go run .` を実行します。インポートパスの末尾は `go-intl`、パッケージ名は `intl` です。

```go
package main

import (
	"fmt"
	"log"

	"github.com/waterkyuu/go-intl"
)

func main() {
	catalog, err := intl.New("en",
		[]intl.Source{
			intl.Define("en", map[string]string{
				"Inbox.title": "Inbox",
				"Inbox.hello": "Hello, {name}!",
				"Inbox.count": "{n, plural, =0 {No unread messages} one {# unread message} other {# unread messages}}",
				"Inbox.state": "{online, select, true {Online} other {Offline}}",
			}),
			intl.Define("fr", map[string]string{
				"Inbox.title": "Boîte de réception",
			}),
		})
	if err != nil {
		log.Fatal(err)
	}

	t := catalog.Translations("en", "Inbox")
	fmt.Println(t("title"))                              // Inbox
	fmt.Println(t("hello", intl.Values{"name": "Ada"}))  // Hello, Ada!
	fmt.Println(t("count", intl.Values{"n": 2}))         // 2 unread messages
	fmt.Println(t("state", intl.Values{"online": true})) // Online
}
```

名前空間を省略する場合は、完全なキーを渡します。以下は同じカタログを使う例です。

```go
fr := catalog.Translations("fr")
fmt.Println(fr("Inbox.title"))                      // Boîte de réception
fmt.Println(fr("Inbox.count", intl.Values{"n": 2})) // 2 unread messages
```

`intl.New` の第 1 引数は既定の言語を設定し、メッセージ検索の最後のフォールバックにも使われます。ここでは `"en"` が、フランス語に存在しない `Inbox.count` の翻訳を提供します。追加のフォールバックは `WithFallbacks` または `WithLocaleFallbacks` で設定します。[v0.2 移行ガイド](./MIGRATING-v0.2.md)も参照してください。

## 翻訳ファイル

通常の `.go` ファイルで `intl.Define` を呼び出し、翻訳を定義できます。この関数は渡された map のスナップショットを作成します。データファイルはディスクから読み込むか、アプリケーションのバイナリに埋め込めます。`intl.LoadFS` では、`fr-CA.toml` のように拡張子を除いたファイル名を BCP 47 言語タグとして使用します。同じ言語の複数のファイルに、重複しないキーを分けて定義できます。

この Go ファイルと同じディレクトリに `locales/en.json` を配置し、必要に応じて他の言語のファイルを追加します。

```go
package locales

import (
	"embed"

	"github.com/waterkyuu/go-intl"
)

//go:embed locales/*
var files embed.FS

// Load compiles the embedded translations at application startup.
func Load() (*intl.Catalog, error) {
	sources, err := intl.LoadFS(files, "locales/*")
	if err != nil {
		return nil, err
	}
	return intl.New("en", sources)
}
```

| ソース | 同じキーを定義する例 |
| --- | --- |
| Go | `intl.Define("en", map[string]string{"Inbox.title": "Inbox"})` |
| JSON | `{"Inbox": {"title": "Inbox"}}` |
| TOML | `Inbox.title = "Inbox"` |
| YAML | `Inbox: {title: Inbox}` |
| CSV | ヘッダー `key,message` に続けて `Inbox.title,Inbox` の行を記述 |

JSON、TOML、YAML はドット区切りの文字列キーにも対応しています。CSV は引用符で囲んだカンマや複数行のメッセージに対応しています。空の翻訳も有効です。ファイルのデコードエラーにはファイル名が含まれます。カタログ構築時に無効なパターンや重複する定義が見つかると、ロケール、キー、ソースが報告されます。

### 名前空間ごとにファイルを分割

翻訳ファイルが大きくなったら、機能ごとに分割できます。`intl.LoadNamespacesFS` を使い、各言語のディレクトリに `auth.json` や `common.json` を配置します。ファイル内には相対キーを記述し、ローダーがファイル名を名前空間として追加するため、異なる機能で同じ短いキーを使えます。

```text
locales/
├── en/
│   ├── auth.json
│   └── common.json
└── fr/
    ├── auth.json
    └── common.json
```

たとえば `locales/en/auth.json` の内容は次のようになります。

```json
{
  "title": "Sign in",
  "form": {
    "submit": "Submit"
  }
}
```

上の埋め込み例では、`files` は `locales` ディレクトリを含む `embed.FS` です。`LoadFS` の呼び出しを次のように置き換えます。

```go
sources, err := intl.LoadNamespacesFS(files, "locales/*/*.json")
```

直上の親ディレクトリが言語を、拡張子を除いたファイル名が大文字と小文字を区別する名前空間を指定します。このファイルは `auth.title` と `auth.form.submit` を定義します。ファイル内で再び `auth` で囲む必要はありません。ネストされたオブジェクトやドット区切りのキーも、その名前空間からの相対キーとして扱われます。

カタログをコンパイルしたら、ビュー用の名前空間を一度だけバインドします。

```go
t := catalog.Translations("en", "auth")
fmt.Println(t("title"))       // Sign in
fmt.Println(t("form.submit")) // Submit
```

この表示例には `fmt` のインポートが必要です。

対応する形式と glob の規則は `LoadFS` と同じです。返されたソースは上記と同様に `intl.New` でコンパイルします。言語のフォールバックと重複キーの検証は変わりません。既存の `LoadFS` のファイル名規則も引き続き使えます。

## 言語、名前空間、エラー

`catalog.Locale("fr-CA")` はクライアントの言語設定をバインドします。`catalog.Match(header)` は HTTP の `Accept-Language` ヘッダーから言語を決定します。メッセージが見つからない場合は、登録済みの CLDR 親言語、設定されたデフォルト言語、その登録済み親言語の順で検索します。複数形とプレースホルダーには、実際のパターンを提供した言語の規則が使われます。各リクエストは独立した言語選択を安全に保持できます。

```go
package web

import (
	"io"
	"net/http"

	"github.com/waterkyuu/go-intl"
)

// Inbox renders a title in the language negotiated for this request.
func Inbox(catalog *intl.Catalog) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		locale := catalog.Match(r.Header.Get("Accept-Language"))
		w.Header().Set("Content-Language", locale.Tag().String())
		w.Header().Add("Vary", "Accept-Language")
		t := locale.Translations("Inbox")
		_, _ = io.WriteString(w, t("title"))
	}
}
```

ターミナルやデスクトップアプリでは、`catalog.Translations(preference, "Inbox")` をモデルやウィンドウに保存します。ユーザーが言語を変更したら、新しい翻訳関数をバインドします。翻訳の再読み込みに対応する場合は、新しいカタログの構築が完了してから公開します。

| 呼び出し | 結果 |
| --- | --- |
| `inbox := locale.Scope("Inbox")` | `Text`、`Format`、`Has`、`Raw` を持つ名前空間 |
| `inbox.Scope("toolbar").Text("save")` | `locale.Text("Inbox.toolbar.save")` と同じメッセージ |
| `inbox.Format("count", intl.Values{"n": 3})` | 整形済みのテキストと検査可能なエラー。キーが見つからない場合、エラーは `intl.ErrMissingMessage` をラップ |
| `inbox.Text("unknown")` | 検索または書式設定に失敗した場合は完全修飾キー |
| `inbox.Raw("count")` | 元の ICU パターンと存在を示すフラグ |
| `inbox.Has("count")` | フォールバックチェーン内にキーが存在するかどうか |

## メッセージ構文

| 機能 | パターン |
| --- | --- |
| 名前付きの値 | `Hello, {name}` |
| 真偽値または列挙値 | `{role, select, admin {Manage} other {View}}` |
| 基数 | `{n, plural, =0 {Empty} one {# item} other {# items}}` |
| 序数 | `{n, selectordinal, one {#st} two {#nd} few {#rd} other {#th}}` |
| オフセット | `{n, plural, offset:1 =1 {Just you} one {You and one guest} other {You and # guests}}` |
| 数値 | `{price, number}`、`{n, number, integer}`、`{share, number, percent}` |
| 日付と時刻 | `{when, date, long}`、`{when, time, short}` に Go の `time.Time` を渡す |
| リッチテキスト | `Read <strong>{title}</strong>` と `intl.Values{"title": "Inbox", "strong": func(s string) string { return "**" + s + "**" }}` |
| リテラル構文 | `'{name}'` は波括弧をそのまま表示。`''` はアポストロフィを 1 つ表示 |

`select`、`plural`、`selectordinal` にはそれぞれ `other` 分岐が必要です。各分岐にはメッセージをネストできます。完全一致の複数形セレクターは元の数値を使い、カテゴリと `#` はオフセットを引いた数値を使います。値の指定は選択された分岐に必要なものだけで構いません。リッチテキストのコールバックは文字列を返すため、ターミナルのスタイルなどを適用できます。HTML に出力する場合は、出力先のコンテキストに応じたエスケープ処理を行ってください。

ロケールには `Number`、`Percent`、`Currency`、`Date`、`Time`、[`display.LanguageName(locale, tag)`](README.md#optional-formatting-data)、`List`、`RelativeTime` も用意されています。日付は渡された `time.Time` のタイムゾーンを維持します。`Currency` は ISO 4217 コードを受け取り、未知のコードにはエラーを返します。`List` は長い形式の接続表現を使います。`RelativeTime` は経過時間に基づき、1 日を 24 時間、1 か月を 365 日の 12 分の 1 として計算します。

`locale.RightToLeft()` で、選択した言語と文字体系に応じたレイアウト方向を判断できます。

<a name="catalog-cli"></a>

## カタログ CLI

Go 1.25 以降で `go-intl` コマンドをインストールします。

```sh
go install github.com/waterkyuu/go-intl/cmd/go-intl@latest
go-intl --help
```

リポジトリのルートから、クライアント例で共有されている英語とスペイン語のメッセージを使って、抽出、検証、マージを試せます。

```sh
catalogs=$(mktemp -d)
go-intl extract -locale en ./examples/clients/internal/counter > "$catalogs/en.json"
go-intl extract -locale es ./examples/clients/internal/counter > "$catalogs/es.json"
go-intl check -base "$catalogs/en.json" "$catalogs/es.json"
go-intl merge -base "$catalogs/en.json" "$catalogs/es.json"
```

- `extract` はインポートエイリアス経由を含む `intl.Define` 呼び出しを読み取り、JSON を標準出力に書き出します。言語タグと `map[string]string` リテラルのキーと値は、文字列リテラルである必要があります。Go コード内の `intl.Define` には引き続き実行時の値を渡せます。
- `check` はメッセージパターンを検証し、カタログが無効な場合や基準カタログのキーが欠けている場合に非ゼロで終了します。CI で翻訳の不足を検出できます。
- `merge` は欠けているキーをソースのテキストで補い、既存の翻訳を保持して、フラットな JSON を標準出力に書き出します。
- `compile` はビルド時に翻訳を検証し、コンパイル済みの命令と補間情報を Go ソース（`-format go`）またはバイナリデータファイル（`-format binary`）に出力します。[事前コンパイル](#ahead-of-time-compilation)を参照してください。

### 名前空間のレイアウト

デフォルトの `-layout files` は `en.json` のような言語タグのファイル名を使います。`locales/en/auth.json` のような構成には `-layout namespaces` を使います。`LoadNamespacesFS` と同様に、直上の親ディレクトリがロケールを、拡張子を除いたファイル名が大文字と小文字を区別する名前空間を指定します。

次の例では既存のクライアント翻訳を名前空間ファイルに抽出し、マージ後の JSON を検証してから置き換えられるようにします。

```sh
catalogs=$(mktemp -d)
mkdir -p "$catalogs/en" "$catalogs/es"
go-intl extract -layout namespaces -namespace Counter -locale en ./examples/clients/internal/counter > "$catalogs/en/Counter.json"
go-intl extract -layout namespaces -namespace Counter -locale es ./examples/clients/internal/counter > "$catalogs/es/Counter.json"
go-intl check -layout namespaces -base "$catalogs/en/Counter.json" "$catalogs/es/Counter.json"
merged=$(mktemp -d)
mkdir -p "$merged/es"
go-intl merge -layout namespaces -base "$catalogs/en/Counter.json" "$catalogs/es/Counter.json" > "$merged/es/Counter.json"
go-intl check -layout namespaces -base "$catalogs/en/Counter.json" "$merged/es/Counter.json"
```

名前空間の抽出には `-namespace` が必須です。指定されたドット区切りの接頭辞に属する完全なキーを選び、接頭辞を一度だけ除去します。`Counter.title` は `title` になります。`auth.errors` のような名前空間も使えます。キーがちょうど `auth` のメッセージは、`-namespace auth` が選択する子孫キーとは別です。抽出は、対象ロケールのすべての定義を検証した後に絞り込みます。一致する名前空間がない場合はエラーになります。

`check` と `merge` には明示的なファイルパスを渡します。ディレクトリのルートや引用符で囲んだ glob は受け付けません。検証はロケールごとにファイルをまたいだ完全なキーを使うため、`common.title` で欠けている `auth.title` を補うことはできません。マージするファイルは、名前空間を表す拡張子を除いたファイル名が一致している必要があります。翻訳先だけにあるキーと空の翻訳を保持し、相対キーを JSON として出力します。マージ結果の検証時は元の拡張子を除いたファイル名を保ち、直上の親ディレクトリを翻訳先のロケールにし、拡張子を `.json` にします。入力ファイルに出力を直接リダイレクトせず、検証が成功してから置き換えてください。

<a name="ahead-of-time-compilation"></a>

## 事前コンパイル

AOT は翻訳ファイルのデコードと ICU パターンの解析をビルド時に移します。以下の 2 つの方式に対応しています。

両方の例で次の翻訳を使います。`locales/en.json` を次の内容で保存します。

```json
{"hello": "Hello, {name}!"}
```

`locales/fr.json` を次の内容で保存します。

```json
{"hello": "Bonjour, {name}!"}
```

### 方式 1：Go データを生成

プロジェクトのルートで次のコマンドを実行します。

```sh
go-intl compile -default en -package locales \
  -out locales/locales_gen.go ./locales
```

JSON を読み込んでパターンを解析し、コンパイル済みのメッセージ命令を `locales/locales_gen.go` に書き出します。このファイルはアプリケーション自身の `locales` パッケージに属し、Go コンパイラでアプリケーションと一緒にビルドされます。

はじめの例と同じモジュール名 `example.com/intl-demo` を使い、アプリケーションの `main.go` を次のように記述します。

```go
package main

import (
    "fmt"
    "log"

    "example.com/intl-demo/locales"
    "github.com/waterkyuu/go-intl"
)

// main loads generated Go data and renders one message.
func main() {
    catalog, err := locales.NewCatalog()
    if err != nil {
        log.Fatal(err)
    }
    t := catalog.Translations("fr")
    fmt.Println(t("hello", intl.Values{"name": "Ada"})) // Bonjour, Ada!
}
```

`go build .` でアプリケーションをビルドします。起動時には、生成された `locales.NewCatalog()` が `intl.NewCompiled` を呼び出し、JSON の読み込みや ICU パターンの解析を行いません。配布するのはアプリケーションのバイナリです。翻訳の変更後は Go ファイルを再生成し、アプリケーションを再ビルドします。

`go generate` を使うには、`locales/generate.go` に次を追加します。

```go
package locales

//go:generate go run github.com/waterkyuu/go-intl/cmd/go-intl compile -default en -package locales -out locales_gen.go .
```

`go generate ./locales`、`go build .` の順に実行します。`go build` はコード生成を自動で実行しません。

`locales/en/auth.json`、`locales/fr/auth.json` の構成では、生成コマンドに `-layout namespaces` を追加し、`catalog.Translations("fr", "auth")` を使います。同じ方式で入力ディレクトリのレイアウトを変更したものです。

### 方式 2：独立したコンパイル済みファイルを生成

プロジェクトのルートで次のコマンドを実行します。

```sh
go-intl compile -default en -format binary -out locales.intl ./locales
```

同じ JSON と ICU パターンを、コンパイル済みのメッセージ命令を含む `locales.intl` にコンパイルします。これは形式のバージョン情報を持つ go-intl のバイナリデータファイルです。アプリケーションの `main.go` は次のようになります。

```go
package main

import (
    "fmt"
    "log"
    "os"

    "github.com/waterkyuu/go-intl"
)

// main loads a compiled file and renders one message.
func main() {
    data, err := os.ReadFile("locales.intl")
    if err != nil {
        log.Fatal(err)
    }
    catalog, err := intl.LoadCompiled(data)
    if err != nil {
        log.Fatal(err)
    }
    t := catalog.Translations("fr")
    fmt.Println(t("hello", intl.Values{"name": "Ada"})) // Bonjour, Ada!
}
```

`go build .` の後、アプリケーションのバイナリと `locales.intl` を一緒に配布します。この例ではプロセスの作業ディレクトリからファイルを読み込みます。翻訳の変更後は `locales.intl` を再生成し、アプリケーションを再ビルドせずに Catalog を再読み込みできます。読み込み時には、JSON や ICU パターンを解析する代わりに、ファイルのバージョン、長さ、チェックサム、命令構造を検証します。

アプリケーションのバイナリだけを配布するには、ファイル読み込みを `go:embed` に置き換え、対応する Go ソースファイルの隣に `locales.intl` を配置します。

```go
import _ "embed"

// compiledLocales stores the embedded precompiled catalog.
//go:embed locales.intl
var compiledLocales []byte

// Inside main:
catalog, err := intl.LoadCompiled(compiledLocales)
```

埋め込みファイルを変更した場合は、アプリケーションの再ビルドが必要です。`-format go`（デフォルト）は Go ソースを、`-format binary` は独立したデータファイルを生成します。拡張子では形式は切り替わりません。どちらも `-layout namespaces` に対応しています。Go で定義した翻訳ソースを扱うビルドツールでは、`catalog.GenerateGo` や `catalog.WriteCompiled` でそれぞれの成果物を生成できます。

AOT の主な効果は起動時間と起動時のメモリ割り当ての削減です。メッセージの生成には既存のエンジンを使います。ジェネレーターとランタイムのバージョンを揃え、データ形式のバージョンに互換性がない場合は再生成してください。`Source` と `New` による動的読み込みも引き続き利用できます。

### AOT のパフォーマンス

10 万キーを含む 19.35 MiB の単一 JSON ファイルでは、読み込みから最初の翻訳までの処理が Go データ AOT で **6.45～7.33 倍**、バイナリファイル AOT で **2.66～3.09 倍**高速になりました。各値は 2 回の実行の平均で、各実行ではケースごとに新しいカタログを 10 個作成しています。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./assets/aot-benchmark.dark.svg"/>
  <source media="(prefers-color-scheme: light)" srcset="./assets/aot-benchmark.svg"/>
  <img src="./assets/aot-benchmark.svg" width="100%" alt="10 万キーでの JSON、Go データ AOT、バイナリファイル AOT の読み込みから最初の翻訳までの時間と起動時のメモリ割り当て"/>
</picture>

README はデバイスのテーマに合わせてライトまたはダークの SVG を自動選択します。

測定時間にはカタログの読み込みと最初の翻訳を含み、ファイルシステムのキャッシュは温まった状態です。Go のコンパイルやプロセス起動は含まず、ウォームアップ後に単一キーのメッセージを生成する際の速度比を示すものではありません。測定結果と再現コマンドは [PERFORMANCE.md](./PERFORMANCE.md#large-file-aot-first-translation) を参照してください。

## 実行可能な連携例

クライアント例は、コアを UI フレームワークから独立させるために別の Go モジュールにあります。4 つの例は英語とスペイン語のメッセージ定義を共有し、ウィンドウを開かずに実行できるビューテストを含みます。クライアントモジュールには Go 1.27.3 以降が必要です。

```sh
cd examples/clients
go run ./bubbletea -locale es
go run ./fyne -locale es
go run ./mygo -locale es
go run ./nsgo -locale es
go test ./...
```

リポジトリのルートで `go test -run ExampleCatalog_Match -v` を実行すると HTTP の例を試せます。コアと CLI の全テストを実行するには `go test -race ./...` を使います。

呼び出し可能な翻訳関数とメッセージの規則は next-intl に倣っています。Go カタログの抽出とマージは go-i18n ユーザーに馴染みのあるワークフローです。[next-intl の翻訳 API](https://next-intl.dev/docs/usage/translations) · [go-i18n](https://github.com/nicksnyder/go-i18n)

## エージェントスキル

[go-intl-best-practice](skills/go-intl-best-practice/SKILL.md) をインストールして、エージェントに go-intl の使い方を教えられます。

[Codex Marketplace](https://developers.openai.com/plugins/build/plugins#add-a-marketplace-from-the-cli)：

```bash
codex plugin marketplace add Waterkyuu/go-intl
codex plugin add go-intl@go-intl
```

[Claude Code](https://code.claude.com/docs/en/plugins/create-marketplace)：

```bash
claude plugin marketplace add Waterkyuu/go-intl
claude plugin install go-intl@go-intl
```

## コントリビューション

バグ報告、パッチの提出、変更のベンチマークについては[コントリビューションガイド](CONTRIBUTING.md)を参照してください。コミュニティに関する事項は[行動規範](CODE_OF_CONDUCT.md)、脆弱性の非公開報告は[セキュリティポリシー](SECURITY.md)に従ってください。

## ライセンス

go-intl は [MIT ライセンス](LICENSE)で提供されています。生成された CLDR データには [Unicode ライセンス v3](internal/cldrtext/LICENSE) が適用されます。
