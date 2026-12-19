<div align="center">
  <img src="./assets/logo-go-intl.png" width="300" alt="go-intl 로고"/>
  <h1>go-intl</h1>
  <p><em>간단한 API로 터미널, 데스크톱, 서버 애플리케이션에서 번역을 공유할 수 있는 가볍고 빠른 Go 국제화 라이브러리입니다.</em></p>
  <p style="color: #2879c9"><strong><em>Go 국제화를 위한 궁극의 해답</em></strong></p>
  <p>
    <a href="https://waterkyuu.github.io/go-intl/"><img src="https://img.shields.io/badge/Docs-go--intl-ff8c1a.svg" alt="Docs"/></a>
    <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="MIT License"/></a>
    <a href="https://pkg.go.dev/github.com/waterkyuu/go-intl"><img src="https://pkg.go.dev/badge/github.com/waterkyuu/go-intl.svg" alt="Go Reference"/></a>
  </p>
  <p><a href="./README.md">English</a> · <a href="./README.zh-CN.md">简体中文</a> · <a href="./README.ja-JP.md">日本語</a> · <strong>한국어</strong> · <a href="./README.es-ES.md">Español</a> · <a href="./README.fr-FR.md">Français</a></p>
</div>

언어를 한 번 선택한 뒤 키로 번역을 가져오세요.

```go
t := catalog.Translations("en")
t("Inbox.title") // "Inbox"
```

Bubble Tea 모델, Fyne 또는 MyGo 창, NSGo 뷰, Wails 앱의 로컬 Go 백엔드, HTTP 핸들러는 모두 동일한 불변 카탈로그에서 각자의 언어를 선택할 수 있습니다.

[go-intl CLI](#catalog-cli)로 번역 카탈로그를 추출, 검증, 병합하고 사전 컴파일할 수 있습니다.

## go-intl을 선택하는 이유

### 간결한 API

두 예제 모두 미리 불러온 카탈로그에서 받은편지함에 쓰이는 동일한 메시지 세 개를 가져옵니다.

**go-intl**에서는 언어와 네임스페이스를 한 번만 지정합니다. 이후에는 `t`에 키를 전달하고 메시지에 필요한 경우에만 값을 함께 넘깁니다.

```go
t := catalog.Translations("en", "Inbox")

t("title")                             // Inbox
t("hello", intl.Values{"name": "Ada"}) // Hello, Ada!
t("count", intl.Values{"n": 2})        // 2 unread messages
```

**go-i18n**에서는 메시지마다 `LocalizeConfig`를 지정합니다.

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

### 성능

아래 벤치마크에서 같은 키를 반복해서 조회할 때 go-intl은 go-i18n보다 **9.05배** 빨랐습니다(12.9 ns 대 116.8 ns). 이때 두 라이브러리 모두 메모리를 할당하지 않았습니다. 영어 복수형을 처리할 때는 go-intl이 **4.14배** 빨랐습니다(81.2 ns 대 336.5 ns).

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./assets/benchmark.dark.svg"/>
  <source media="(prefers-color-scheme: light)" srcset="./assets/benchmark.svg"/>
  <img src="./assets/benchmark.svg" width="100%" alt="번역 벤치마크 13개에서 go-intl과 go-i18n의 실행 시간, 할당 바이트 수, 할당 횟수, 속도 비율, 메모리 비율 비교"/>
</picture>

Apple M3 Pro, Go 1.27.1(darwin/arm64)에서 측정했습니다. 보간 사례 10개는 v0.1.1 비교를 6회 실행한 중앙값을 사용합니다. 정적 조회 2개와 영어 복수형 사례는 기존 3회 실행의 중앙값을 유지합니다. 각 셀은 `ns/op · B/op · allocs/op`를 표시합니다. 속도 비율과 메모리 비율은 각각 go-i18n의 `ns/op`와 `B/op`를 go-intl의 값으로 나눈 것입니다. 대시(`—`)는 두 라이브러리 모두 메모리 할당이 없음을 뜻합니다.

[v0.1.1 벤치마크 결과](https://github.com/Waterkyuu/go-intl/releases/tag/v0.1.1) · [기존 벤치마크와 측정 방법](./PERFORMANCE.md)

[go-intl 설계의 배경](https://waterkyuu.hashnode.dev/the-definitive-answer-to-internationalization-in-go-behind-go-intl-s-high-performance-design)

### 필요한 서식 데이터만 링크해 실행 파일 크기 줄이기

키 하나를 번역하는 예제에서 go-intl로 빌드한 실행 파일은 go-i18n으로 빌드한 실행 파일보다 **macOS에서 26.3%, Linux에서 27.2% 작았습니다**. 비교 기준으로 사용한 Go 프로그램은 같은 문자열 `Ready`를 직접 출력합니다.

| 대상 플랫폼 | 번역 라이브러리 없이 빌드 | go-intl | go-i18n | go-intl 사용 시 증가량 |
| --- | ---: | ---: | ---: | ---: |
| macOS arm64 | 1.50 MiB | **2.53 MiB** | 3.43 MiB | +1.03 MiB |
| Linux amd64 | 1.44 MiB | **2.58 MiB** | 3.55 MiB | +1.14 MiB |

별도의 [`LoadFS` 예제](./benchmarks/results/loaders-2026-12-20.md#executable-sizes)에서 내장 TOML 및 YAML 파서로 전환한 후 실행 파일 크기가 macOS에서 706.4 KiB, Linux에서 772 KiB 줄었습니다.

날짜와 시간은 별도 설정 없이 사용할 수 있습니다. 시간대는 기본적으로 각 언어에 맞는 GMT 오프셋으로 표시됩니다. 현지화된 시간대 이름을 표시하려면 `intl.WithTimeZoneNames()`을 전달하세요. 언어 이름이 필요할 때는 `github.com/waterkyuu/go-intl/display`를 가져오세요.

표의 수치는 Go 1.27.1에서 `-trimpath -ldflags='-s -w'`로 빌드한 실행 파일 전체의 크기입니다. 실제 증가량은 애플리케이션에 이미 링크된 라이브러리에 따라 달라집니다. [측정 코드와 재현 방법](./benchmarks/README.md#executable-size)

## 시작하기

핵심 패키지는 Go 1.25 이상이 필요합니다. 새 모듈에서 예제를 실행하려면 다음 명령을 사용하세요. 기존 Go 모듈에서는 `go get` 명령만 실행하면 됩니다.

```sh
mkdir intl-demo
cd intl-demo
go mod init example.com/intl-demo
go get github.com/waterkyuu/go-intl
```

다음 프로그램을 예제 모듈의 `main.go`로 저장하고 `go run .`를 실행하세요. 임포트 경로는 `go-intl`로 끝나며 패키지 이름은 `intl`입니다.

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

네임스페이스를 생략하려면 전체 키를 전달하세요. 다음 예제는 위와 같은 카탈로그를 사용합니다.

```go
fr := catalog.Translations("fr")
fmt.Println(fr("Inbox.title"))                      // Boîte de réception
fmt.Println(fr("Inbox.count", intl.Values{"n": 2})) // 2 unread messages
```

`intl.New`의 첫 번째 인수는 기본 언어를 설정하며, 메시지 검색의 마지막 대체 언어로도 사용됩니다. 여기서는 `"en"`이 프랑스어에 없는 `Inbox.count`의 번역을 제공합니다. 추가 대체 언어는 `WithFallbacks` 또는 `WithLocaleFallbacks`로 설정합니다. [v0.2 마이그레이션 가이드](./MIGRATING-v0.2.md)를 참고하세요.

## 번역 파일

일반 `.go` 파일에서 `intl.Define`으로 번역을 정의할 수 있습니다. 이 함수는 전달된 맵의 스냅샷을 만듭니다. 데이터 파일은 디스크에서 읽거나 애플리케이션 바이너리에 포함할 수 있습니다. `intl.LoadFS`에서는 `fr-CA.toml`처럼 확장자를 제외한 파일 이름을 BCP 47 언어 태그로 사용합니다. 같은 언어의 여러 파일에 서로 겹치지 않는 키를 나누어 정의할 수 있습니다.

이 Go 파일 옆에 `locales/en.json`을 배치하고 필요에 따라 다른 언어 파일을 디렉터리에 추가하세요.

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

| 소스 | 같은 키를 정의하는 예제 |
| --- | --- |
| Go | `intl.Define("en", map[string]string{"Inbox.title": "Inbox"})` |
| JSON | `{"Inbox": {"title": "Inbox"}}` |
| TOML | `Inbox.title = "Inbox"` |
| YAML | `Inbox: {title: Inbox}` |
| CSV | 헤더 `key,message` 다음에 `Inbox.title,Inbox` 행 작성 |

JSON, TOML, YAML은 점으로 구분한 문자열 키도 지원합니다. CSV는 따옴표로 감싼 필드 안의 쉼표와 여러 줄 메시지를 지원합니다. 빈 번역도 유효합니다. 파일 디코딩 오류에는 파일 이름이 표시됩니다. 카탈로그를 구성할 때 유효하지 않은 패턴이나 중복 정의가 발견되면 로캘, 키, 소스가 보고됩니다.

### 네임스페이스별로 파일 나누기

번역 파일이 커지면 기능별로 나누세요. `intl.LoadNamespacesFS`를 사용하면 각 언어 디렉터리에 `auth.json`, `common.json` 같은 파일을 둘 수 있습니다. 각 파일에는 상대 키를 작성합니다. 로더가 파일 이름을 네임스페이스로 추가하므로 서로 다른 기능에서 같은 짧은 키를 사용할 수 있습니다.

```text
locales/
├── en/
│   ├── auth.json
│   └── common.json
└── fr/
    ├── auth.json
    └── common.json
```

예를 들어 `locales/en/auth.json`의 내용은 다음과 같습니다.

```json
{
  "title": "Sign in",
  "form": {
    "submit": "Submit"
  }
}
```

위의 파일 포함 예제에서 `files`는 `locales` 디렉터리를 담은 `embed.FS`입니다. `LoadFS` 호출을 다음과 같이 바꾸세요.

```go
sources, err := intl.LoadNamespacesFS(files, "locales/*/*.json")
```

바로 위 부모 디렉터리는 언어를 지정하고, 확장자를 제외한 파일 이름은 대소문자를 구분하는 네임스페이스를 지정합니다. 이 파일은 `auth.title`과 `auth.form.submit`을 정의합니다. 파일 안에서 다시 `auth`로 감싸지 마세요. 중첩 객체와 점으로 구분한 키도 해당 네임스페이스를 기준으로 해석됩니다.

카탈로그를 컴파일한 뒤 뷰에 사용할 네임스페이스를 한 번 바인딩하세요.

```go
t := catalog.Translations("en", "auth")
fmt.Println(t("title"))       // Sign in
fmt.Println(t("form.submit")) // Submit
```

위 출력 예제에는 `fmt` 임포트가 필요합니다.

지원하는 형식과 glob 규칙은 모두 `LoadFS`와 같습니다. 위와 같이 반환된 소스를 `intl.New`로 컴파일하세요. 대체 언어 처리와 중복 키 검증은 달라지지 않습니다. 기존 `LoadFS`의 파일 이름 규칙도 계속 사용할 수 있습니다.

## 언어, 네임스페이스, 오류

`catalog.Locale("fr-CA")`는 클라이언트의 언어 설정을 바인딩합니다. `catalog.Match(header)`는 HTTP `Accept-Language` 헤더를 바탕으로 언어를 협상합니다. 메시지가 없으면 등록된 CLDR 상위 언어를 먼저 찾고, 이어서 설정된 기본 언어와 그 기본 언어의 등록된 상위 언어를 찾습니다. 복수형과 메시지 자리표시자에는 실제 패턴을 제공한 언어의 규칙이 적용됩니다. 각 요청은 자체 언어 선택을 안전하게 유지할 수 있습니다.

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

터미널 또는 데스크톱 앱에서는 `catalog.Translations(preference, "Inbox")`를 모델이나 창에 저장하세요. 사용자가 언어를 바꾸면 새 번역 함수를 바인딩합니다. 번역 다시 불러오기를 지원하는 앱에서는 새 카탈로그를 먼저 구성한 뒤 업데이트된 번역을 공개하세요.

| 호출 | 결과 |
| --- | --- |
| `inbox := locale.Scope("Inbox")` | `Text`, `Format`, `Has`, `Raw`를 제공하는 네임스페이스 |
| `inbox.Scope("toolbar").Text("save")` | `locale.Text("Inbox.toolbar.save")`와 같은 메시지 |
| `inbox.Format("count", intl.Values{"n": 3})` | 형식이 적용된 텍스트와 검사 가능한 오류. 키가 없으면 오류가 `intl.ErrMissingMessage`를 래핑 |
| `inbox.Text("unknown")` | 조회 또는 서식 지정에 실패하면 네임스페이스를 포함한 전체 키 |
| `inbox.Raw("count")` | 원본 ICU 패턴과 존재 여부를 나타내는 플래그 |
| `inbox.Has("count")` | 대체 언어 체인 어디에든 키가 존재하는지 여부 |

## 메시지 문법

| 기능 | 패턴 |
| --- | --- |
| 이름이 있는 값 | `Hello, {name}` |
| 불리언 또는 열거형 | `{role, select, admin {Manage} other {View}}` |
| 기수 | `{n, plural, =0 {Empty} one {# item} other {# items}}` |
| 서수 | `{n, selectordinal, one {#st} two {#nd} few {#rd} other {#th}}` |
| 오프셋 | `{n, plural, offset:1 =1 {Just you} one {You and one guest} other {You and # guests}}` |
| 숫자 | `{price, number}`, `{n, number, integer}`, `{share, number, percent}` |
| 날짜와 시간 | `{when, date, long}`, `{when, time, short}`에 Go의 `time.Time` 전달 |
| 서식 있는 텍스트 | `Read <strong>{title}</strong>`와 `intl.Values{"title": "Inbox", "strong": func(s string) string { return "**" + s + "**" }}` 사용 |
| 리터럴 문법 | `'{name}'`은 중괄호를 그대로 출력하고, `''`는 작은따옴표 하나를 출력 |

`select`, `plural`, `selectordinal`에는 각각 `other` 분기가 필요합니다. 각 분기에는 메시지를 중첩할 수 있습니다. 정확한 수를 지정하는 복수형 선택자는 원래 수량을 사용하고, 범주와 `#`는 오프셋을 뺀 수량을 사용합니다. 값은 선택된 분기에서 필요한 것만 제공하면 됩니다. 서식 있는 텍스트의 콜백은 문자열을 반환하므로 UI에서 터미널 스타일이나 다른 표시 방식을 적용할 수 있습니다. HTML로 출력할 때는 출력 위치의 문맥에 맞게 번역문을 이스케이프하세요.

로캘의 보조 함수로는 `Number`, `Percent`, `Currency`, `Date`, `Time`, [`display.LanguageName(locale, tag)`](README.md#optional-formatting-data), `List`, `RelativeTime`이 있습니다. 날짜는 전달된 `time.Time`의 시간대를 유지합니다. `Currency`는 ISO 4217 코드를 받고 알 수 없는 코드에는 오류를 반환합니다. `List`는 긴 형식의 접속 패턴을 사용합니다. `RelativeTime`은 경과 시간을 기준으로 하며 하루는 24시간, 한 달은 365일의 12분의 1로 계산합니다.

`locale.RightToLeft()`로 선택된 언어와 문자 체계에 맞는 레이아웃 방향을 결정하세요.

<a name="catalog-cli"></a>

## 카탈로그 CLI

Go 1.25 이상으로 `go-intl` 명령을 설치하세요.

```sh
go install github.com/waterkyuu/go-intl/cmd/go-intl@latest
go-intl --help
```

저장소 루트에서 클라이언트 예제가 공유하는 영어와 스페인어 메시지로 추출, 검증, 병합 명령을 실행해 볼 수 있습니다.

```sh
catalogs=$(mktemp -d)
go-intl extract -locale en ./examples/clients/internal/counter > "$catalogs/en.json"
go-intl extract -locale es ./examples/clients/internal/counter > "$catalogs/es.json"
go-intl check -base "$catalogs/en.json" "$catalogs/es.json"
go-intl merge -base "$catalogs/en.json" "$catalogs/es.json"
```

- `extract`는 임포트 별칭을 사용하는 호출을 포함해 `intl.Define` 호출을 읽고 JSON을 표준 출력에 씁니다. 언어 태그와 `map[string]string` 리터럴의 키 및 값은 문자열 리터럴이어야 합니다. Go 코드에서는 계속 `intl.Define`에 런타임 값을 전달할 수 있습니다.
- `check`는 메시지 패턴을 검증합니다. 카탈로그가 유효하지 않거나 기준 카탈로그의 키가 빠져 있으면 0이 아닌 종료 코드를 반환합니다. CI에서 불완전한 번역을 감지하는 데 사용하세요.
- `merge`는 누락된 키를 원본 텍스트로 채우고 기존 번역은 보존하며, 평면 JSON을 표준 출력에 씁니다.
- `compile`은 빌드 시 번역을 검증하고 컴파일된 명령과 보간 정보를 Go 소스(`-format go`) 또는 바이너리 데이터 파일(`-format binary`)로 출력합니다. [사전 컴파일](#ahead-of-time-compilation)을 참고하세요.

### 네임스페이스 디렉터리 구조

기본값인 `-layout files`는 `en.json`과 같은 언어 태그 파일 이름을 사용합니다. `locales/en/auth.json` 같은 파일에는 `-layout namespaces`를 사용하세요. `LoadNamespacesFS`와 마찬가지로 바로 위 부모 디렉터리가 로캘을, 확장자를 제외한 파일 이름이 대소문자를 구분하는 네임스페이스를 지정합니다.

다음 예제는 기존 클라이언트 메시지를 네임스페이스 파일로 추출하고, 대상 파일을 교체하기 전에 병합한 JSON을 검증합니다.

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

네임스페이스 추출에는 `-namespace`가 필요합니다. 지정한 점 구분 접두사 아래에 있는 전체 네이티브 키를 선택하고 접두사를 한 번만 제거합니다. `Counter.title`은 `title`이 됩니다. `auth.errors`처럼 점으로 구분한 네임스페이스도 사용할 수 있습니다. 이름이 정확히 `auth`인 메시지는 `-namespace auth`가 선택하는 하위 키와 별개입니다. 추출은 선택한 로캘의 모든 정의를 먼저 검증한 뒤 필터링합니다. 일치하는 네임스페이스가 없으면 오류가 발생합니다.

`check`와 `merge`에는 명시적인 파일 경로를 전달합니다. 루트 디렉터리나 따옴표로 감싼 glob은 받지 않습니다. 검증은 로캘별로 여러 파일의 전체 키를 사용하므로 `common.title`로 누락된 `auth.title`을 대신할 수 없습니다. 병합하려는 파일은 네임스페이스를 나타내는 확장자 제외 파일 이름이 일치해야 합니다. 대상에만 있는 키와 빈 번역은 보존되며, 상대 키가 JSON으로 출력됩니다. 병합 결과를 검증할 때는 원래의 확장자 제외 파일 이름을 유지하고, 대상 로캘을 바로 위 부모 디렉터리로 사용하며, 확장자는 `.json`으로 지정하세요. 출력으로 입력 파일을 직접 덮어쓰지 말고 검증에 성공한 뒤 대상 파일을 교체하세요.

<a name="ahead-of-time-compilation"></a>

## 사전 컴파일

AOT는 번역 파일 디코딩과 ICU 패턴 분석을 빌드 단계로 옮깁니다. 다음 두 가지 방식을 지원합니다.

두 예제 모두 다음 번역을 사용합니다. `locales/en.json`을 다음과 같이 저장하세요.

```json
{"hello": "Hello, {name}!"}
```

`locales/fr.json`을 다음과 같이 저장하세요.

```json
{"hello": "Bonjour, {name}!"}
```

### 방식 1: Go 데이터 생성

프로젝트 루트에서 다음 명령을 실행하세요.

```sh
go-intl compile -default en -package locales \
  -out locales/locales_gen.go ./locales
```

이 명령은 JSON을 읽고 패턴을 분석한 뒤 컴파일된 메시지 명령을 `locales/locales_gen.go`에 씁니다. 이 파일은 애플리케이션 자체의 `locales` 패키지에 속하며 Go 컴파일러가 애플리케이션과 함께 빌드합니다.

시작하기 예제의 모듈 이름인 `example.com/intl-demo`를 사용해 애플리케이션의 `main.go`를 다음과 같이 작성하세요.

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

`go build .`로 애플리케이션을 빌드하세요. 시작 시 생성된 `locales.NewCatalog()`는 JSON을 읽거나 ICU 패턴을 분석하지 않고 `intl.NewCompiled`를 호출합니다. 애플리케이션 바이너리를 배포하세요. 번역을 수정한 뒤에는 Go 파일을 다시 생성하고 애플리케이션을 다시 빌드해야 합니다.

`go generate`를 사용하려면 `locales/generate.go`에 다음 내용을 추가하세요.

```go
package locales

//go:generate go run github.com/waterkyuu/go-intl/cmd/go-intl compile -default en -package locales -out locales_gen.go .
```

그런 다음 `go generate ./locales`를 실행하고 `go build .`를 실행하세요. `go build`는 생성기를 자동으로 실행하지 않습니다.

파일이 `locales/en/auth.json`, `locales/fr/auth.json` 형태라면 생성 명령에 `-layout namespaces`를 추가하고 `catalog.Translations("fr", "auth")`를 사용하세요. 같은 방식에서 입력 디렉터리 구조만 바꾼 경우입니다.

### 방식 2: 별도의 컴파일된 파일 생성

프로젝트 루트에서 다음 명령을 실행하세요.

```sh
go-intl compile -default en -format binary -out locales.intl ./locales
```

이 명령은 동일한 JSON과 ICU 패턴을 `locales.intl`로 컴파일합니다. 이 파일은 컴파일된 메시지 명령을 담고 있으며 형식 버전이 있는 go-intl 바이너리 데이터 파일입니다. 애플리케이션의 `main.go`를 다음과 같이 작성하세요.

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

`go build .`를 실행한 뒤 애플리케이션 바이너리와 `locales.intl`을 함께 배포하세요. 이 예제는 프로세스의 작업 디렉터리를 기준으로 파일을 찾습니다. 번역을 수정한 뒤에는 애플리케이션을 다시 빌드하지 않고 `locales.intl`을 다시 생성하고 Catalog를 다시 불러올 수 있습니다. 로더는 JSON이나 ICU 패턴을 분석하는 대신 파일 버전, 길이, 체크섬, 명령 구조를 검증합니다.

애플리케이션 바이너리만 배포하려면 파일 읽기를 `go:embed`로 바꾸고 해당 Go 소스 파일 옆에 `locales.intl`을 배치하세요.

```go
import _ "embed"

// compiledLocales stores the embedded precompiled catalog.
//go:embed locales.intl
var compiledLocales []byte

// Inside main:
catalog, err := intl.LoadCompiled(compiledLocales)
```

포함된 파일이 바뀌면 애플리케이션을 다시 빌드해야 합니다. `-format go`(기본값)는 Go 소스를, `-format binary`는 별도의 데이터 파일을 생성합니다. 파일 확장자로 형식이 결정되지는 않습니다. 두 형식 모두 `-layout namespaces`를 지원합니다. Go로 정의된 번역 소스를 사용하는 빌드 도구는 `catalog.GenerateGo` 또는 `catalog.WriteCompiled`를 호출해 해당 결과물을 만들 수 있습니다.

AOT의 주된 효과는 시작 시간과 시작 시 메모리 할당을 줄이는 것입니다. 메시지 생성에는 기존 엔진을 사용합니다. 생성기와 런타임의 버전을 맞추고 데이터 형식 버전이 호환되지 않으면 다시 생성하세요. `Source`와 `New`를 통한 동적 로딩도 계속 사용할 수 있습니다.

### AOT 성능

키 100,000개를 포함한 19.35 MiB 크기의 단일 JSON 파일에서, 로딩부터 첫 번역까지의 처리는 Go 데이터 AOT로 **6.45–7.33배**, 바이너리 파일 AOT로 **2.66–3.09배** 빨라졌습니다. 각 값은 두 번 실행한 평균이며, 매 실행에서 사례별로 새 카탈로그 10개를 구성했습니다.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./assets/aot-benchmark.dark.svg"/>
  <source media="(prefers-color-scheme: light)" srcset="./assets/aot-benchmark.svg"/>
  <img src="./assets/aot-benchmark.svg" width="100%" alt="키 100,000개에서 JSON, Go 데이터 AOT, 바이너리 파일 AOT의 로딩부터 첫 번역까지의 시간과 시작 시 메모리 할당 비교"/>
</picture>

README는 기기 테마에 맞춰 밝은 테마 또는 어두운 테마의 SVG를 자동으로 선택합니다.

측정 시간에는 파일 시스템 캐시에 데이터가 이미 올라온 상태에서 카탈로그 로딩과 첫 번역이 포함됩니다. Go 컴파일과 프로세스 시작은 포함하지 않으며, 워밍업 후 단일 키의 메시지를 생성하는 속도 향상을 나타내지는 않습니다. 전체 측정 결과와 재현 명령은 [PERFORMANCE.md](./PERFORMANCE.md#large-file-aot-first-translation)를 참고하세요.

## 실행 가능한 연동 예제

핵심 라이브러리가 UI 프레임워크에 의존하지 않도록 클라이언트 예제는 별도의 Go 모듈에 있습니다. 네 예제 모두 영어와 스페인어 메시지 정의를 공유하며, 그래픽 화면 없이 실행하는 뷰 테스트를 포함합니다. 클라이언트 모듈은 Go 1.27.3 이상이 필요합니다.

```sh
cd examples/clients
go run ./bubbletea -locale es
go run ./fyne -locale es
go run ./mygo -locale es
go run ./nsgo -locale es
go test ./...
```

저장소 루트에서 `go test -run ExampleCatalog_Match -v`로 HTTP 예제를 실행하세요. 핵심 라이브러리와 CLI의 모든 테스트는 `go test -race ./...`로 실행할 수 있습니다.

함수처럼 호출하는 번역기와 메시지 규칙은 next-intl을 따릅니다. Go 카탈로그 추출과 병합은 go-i18n 사용자에게 익숙한 작업 흐름을 따릅니다. [next-intl 번역 API](https://next-intl.dev/docs/usage/translations) · [go-i18n](https://github.com/nicksnyder/go-i18n)

## 에이전트 스킬

[go-intl-best-practice](skills/go-intl-best-practice/SKILL.md)를 설치해 에이전트가 go-intl 사용법을 배우도록 할 수 있습니다.

[Codex Marketplace](https://developers.openai.com/plugins/build/plugins#add-a-marketplace-from-the-cli):

```bash
codex plugin marketplace add Waterkyuu/go-intl
codex plugin add go-intl@go-intl
```

[Claude Code](https://code.claude.com/docs/en/plugins/create-marketplace):

```bash
claude plugin marketplace add Waterkyuu/go-intl
claude plugin install go-intl@go-intl
```

## 기여하기

버그 보고, 패치 제출, 변경 사항의 성능 측정은 [기여 가이드](CONTRIBUTING.md)에서 시작하세요. 커뮤니티 관련 사항은 [행동 강령](CODE_OF_CONDUCT.md)을 참고하세요. 보안 취약점을 비공개로 보고하려면 [보안 정책](SECURITY.md)을 따르세요.

## 라이선스

go-intl은 [MIT 라이선스](LICENSE)로 제공됩니다. 생성된 CLDR 데이터에는 [Unicode 라이선스 v3](internal/cldrtext/LICENSE)가 적용됩니다.
