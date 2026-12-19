<div align="center">
  <img src="./assets/logo-go-intl.png" width="300" alt="go-intl 标志"/>
  <h1>go-intl</h1>
  <p><em>轻量、高性能的 Go 国际化库，用简单的 API 让终端、桌面和服务端应用共用一套翻译。</em></p>
  <p style="color: #2879c9"><strong><em>The ultimate answer to Go internationalization</em></strong></p>
  <p>
    <a href="https://waterkyuu.github.io/go-intl/"><img src="https://img.shields.io/badge/Docs-go--intl-ff8c1a.svg" alt="Docs"/></a>
    <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="MIT License"/></a>
    <a href="https://pkg.go.dev/github.com/waterkyuu/go-intl"><img src="https://pkg.go.dev/badge/github.com/waterkyuu/go-intl.svg" alt="Go Reference"/></a>
  </p>
  <p><a href="./README.md">English</a> · <strong>简体中文</strong> · <a href="./README.ja-JP.md">日本語</a> · <a href="./README.ko-KR.md">한국어</a> · <a href="./README.es-ES.md">Español</a> · <a href="./README.fr-FR.md">Français</a></p>
</div>

选一次语言，之后按键取译文。

```go
t := catalog.Translations("en")
t("Inbox.title") // "Inbox"
```

Bubble Tea 模型、Fyne 或 MyGo 窗口、NSGo 视图、Wails 应用的本地 Go 后端和 HTTP 处理函数都可以各自选择语言，共享同一个只读的翻译目录。

使用 [go-intl CLI](#翻译目录-cli) 提取、校验、合并和预编译翻译目录。

## 为什么选择 go-intl？

### 简洁

下面两个示例都已加载翻译目录，分别用两个库翻译收件箱标题、问候语和未读消息数。

使用 **go-intl** 时，只需指定一次语言和命名空间。之后把消息键传给 `t`，需要插值或处理复数时再传入相应的值。

```go
t := catalog.Translations("en", "Inbox")

t("title")                             // Inbox
t("hello", intl.Values{"name": "Ada"}) // Hello, Ada!
t("count", intl.Values{"n": 2})        // 2 unread messages
```

使用 **go-i18n** 时，每条消息都用一个 `LocalizeConfig` 指定翻译参数。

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

### 性能

在下方的基准测试中，go-intl 重复查询同一个键的速度是 go-i18n 的 **9.05 倍**（12.9 ns 对 116.8 ns）。这项测试中，两个库都没有分配内存。处理英文复数时，go-intl 的速度是 go-i18n 的 **4.14 倍**（81.2 ns 对 336.5 ns）。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./assets/benchmark.zh-CN.dark.svg"/>
  <source media="(prefers-color-scheme: light)" srcset="./assets/benchmark.zh-CN.svg"/>
  <img src="./assets/benchmark.zh-CN.svg" width="100%" alt="go-intl 与 go-i18n 在 13 个翻译场景中的耗时、分配字节数、分配次数、加速倍数及分配字节倍数"/>
</picture>

测试平台为 Apple M3 Pro，Go 1.27.1（darwin/arm64）。10 组插值取 v0.1.1 六轮对照测试的中位数。两组静态查找和一组英文复数沿用原图的三轮中位数。每个单元格依次显示单次耗时、分配字节数和分配次数（`ns/op · B/op · allocs/op`）。加速倍数和分配字节倍数分别为 go-i18n 的 `ns/op` 和 `B/op` 除以 go-intl 对应值。破折号（`—`）表示两个库均为零分配。

[v0.1.1 基准结果](https://github.com/Waterkyuu/go-intl/releases/tag/v0.1.1) · [原始基准数据与测试方法](./PERFORMANCE.md)

[go-intl 背后的设计思路](https://waterkyuu.hashnode.dev/the-definitive-answer-to-internationalization-in-go-behind-go-intl-s-high-performance-design)

### 按需链接，减小可执行文件体积

在只翻译一个键的示例中，与 go-i18n 相比，使用 go-intl 构建的可执行文件**在 macOS 上小 26.3%，在 Linux 上小 27.2%**。三个程序都输出 `Ready`，其中原生 Go 程序直接打印字符串。

| 目标平台 | 原生 Go | go-intl | go-i18n | go-intl 相对原生 Go 的增量 |
| --- | ---: | ---: | ---: | ---: |
| macOS arm64 | 1.50 MiB | **2.53 MiB** | 3.43 MiB | +1.03 MiB |
| Linux amd64 | 1.44 MiB | **2.58 MiB** | 3.55 MiB | +1.14 MiB |

在另一组 [`LoadFS` 示例测试](./benchmarks/results/loaders-2026-12-20.md#executable-sizes)中，改用内置 TOML 和 YAML 解析器后，可执行文件在 macOS 上缩小了 706.4 KiB，在 Linux 上缩小了 772 KiB。

日期和时间默认可用。时间格式包含时区时，默认显示本地化的 GMT 偏移量。需要显示“北美东部标准时间”等时区名称时，传入 `intl.WithTimeZoneNames()`。需要显示本地化语言名称时，再导入 `github.com/waterkyuu/go-intl/display`。

以上为 Go 1.27.1 使用 `-trimpath -ldflags='-s -w'` 构建的完整可执行文件大小。实际增量取决于应用已链接的依赖。[查看测试代码与复现步骤](./benchmarks/README.md#executable-size)

## 快速开始

核心库需要 Go 1.25 或更高版本。运行以下命令创建示例模块。如果项目已有 `go.mod`，在项目目录执行最后一行 `go get` 即可。

```sh
mkdir intl-demo
cd intl-demo
go mod init example.com/intl-demo
go get github.com/waterkyuu/go-intl
```

将下面的程序保存为示例模块的 `main.go`，然后运行 `go run .`。导入路径以 `go-intl` 结尾，代码中的包名为 `intl`。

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

也可以省略命名空间，直接传入完整的键。下面的写法复用上面的翻译目录：

```go
fr := catalog.Translations("fr")
fmt.Println(fr("Inbox.title"))                      // Boîte de réception
fmt.Println(fr("Inbox.count", intl.Values{"n": 2})) // 2 unread messages
```

`intl.New` 的第一个参数设置默认语言，同时用于消息查找的最终兜底。这里传入 `"en"`，所以法语目录缺少的 `Inbox.count` 会使用英语译文。额外回退语言通过可选的 `WithFallbacks` 或 `WithLocaleFallbacks` 配置。v0.2 将翻译源参数改为切片，详见 [v0.2 migration guide](./MIGRATING-v0.2.md)。

## 翻译文件

在普通的 `.go` 文件中调用 `intl.Define` 即可定义翻译，它会复制传入的 map。也可以从磁盘加载翻译文件，或将它们嵌入可执行文件。使用 `intl.LoadFS` 时，文件名使用 BCP 47 语言标签，例如 `fr-CA.toml`。同一种语言的翻译可以拆成多个文件，每个键只定义一次。

下面的示例从 Go 源文件旁边的 `locales/en.json` 加载默认语言。其他语言文件也放在 `locales` 目录中。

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

| 来源 | 定义同一个键的写法 |
| --- | --- |
| Go | `intl.Define("en", map[string]string{"Inbox.title": "Inbox"})` |
| JSON | `{"Inbox": {"title": "Inbox"}}` |
| TOML | `Inbox.title = "Inbox"` |
| YAML | `Inbox: {title: Inbox}` |
| CSV | 第一行为 `key,message`，接着写入一行 `Inbox.title,Inbox` |

JSON、TOML 和 YAML 都支持用点分隔的键。CSV 字段用双引号包裹后可以包含逗号和换行符。空字符串是有效的译文。解码失败时，错误信息会指出文件名。构建目录时若发现模板无效或键重复，错误信息还会给出语言和键。

### 按命名空间拆分文件

当一个翻译文件越来越大时，可以按业务功能拆开存放。使用 `intl.LoadNamespacesFS`，在每种语言的目录下分别保存 `auth.json`、`common.json` 等文件。文件内只写相对键，加载器会把文件名作为命名空间前缀，因此不同业务可以使用相同的短键。

```text
locales/
├── en/
│   ├── auth.json
│   └── common.json
└── fr/
    ├── auth.json
    └── common.json
```

例如，`locales/en/auth.json` 的内容是：

```json
{
  "title": "Sign in",
  "form": {
    "submit": "Submit"
  }
}
```

上面嵌入加载示例中的 `files` 是包含 `locales` 目录的 `embed.FS`。将其中的 `LoadFS` 调用替换为：

```go
sources, err := intl.LoadNamespacesFS(files, "locales/*/*.json")
```

文件的直接父目录提供语言标签，文件名（去掉扩展名）提供区分大小写的命名空间。上面的文件会定义 `auth.title` 和 `auth.form.submit`。文件内容不需要再包一层 `auth`；嵌套对象和点分键都相对于该命名空间解析。

编译得到 Catalog 后，为当前视图绑定一次命名空间即可：

```go
t := catalog.Translations("en", "auth")
fmt.Println(t("title"))       // Sign in
fmt.Println(t("form.submit")) // Submit
```

上面的调用示例需要导入 `fmt`。

支持的格式和 glob 规则与 `LoadFS` 相同。返回的翻译源仍交给 `intl.New` 编译，语言回退和重复键检查规则不变。原有的 `LoadFS` 文件名约定仍可继续使用。

## 语言选择、命名空间与错误处理

在客户端调用 `catalog.Locale("fr-CA")` 可以选择语言。服务端可以将 HTTP 请求的 `Accept-Language` 值传给 `catalog.Match(header)`。某个键缺少译文时，先查找已注册的 CLDR 父语言，再查找配置的默认语言及其已注册的父语言。消息中的复数和占位符遵循实际译文的语言规则，每个请求独立保存自己的语言选择。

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

在终端或桌面应用中，可以把 `catalog.Translations(preference, "Inbox")` 保存在模型或窗口状态里。用户切换语言时重新绑定即可。如果应用支持热更新，可以先构建新的翻译目录，成功后再替换旧目录。

| 调用 | 结果 |
| --- | --- |
| `inbox := locale.Scope("Inbox")` | 绑定命名空间，随后可以调用 `Text`、`Format`、`Has` 和 `Raw` |
| `inbox.Scope("toolbar").Text("save")` | 与 `locale.Text("Inbox.toolbar.save")` 访问同一条译文 |
| `inbox.Format("count", intl.Values{"n": 3})` | 返回译文和错误。键缺失时可用 `errors.Is(err, intl.ErrMissingMessage)` 判断 |
| `inbox.Text("unknown")` | 查找或格式化失败时返回带命名空间的完整键 |
| `inbox.Raw("count")` | 返回原始 ICU 模板和表示键是否存在的布尔值 |
| `inbox.Has("count")` | 检查当前语言及回退语言中是否存在该键 |

## 消息语法

| 用途 | 模板或用法 |
| --- | --- |
| 命名插值 | `Hello, {name}` |
| 布尔或枚举分支 | `{role, select, admin {Manage} other {View}}` |
| 基数复数 | `{n, plural, =0 {Empty} one {# item} other {# items}}` |
| 序数 | `{n, selectordinal, one {#st} two {#nd} few {#rd} other {#th}}` |
| 复数偏移量 | `{n, plural, offset:1 =1 {Just you} one {You and one guest} other {You and # guests}}` |
| 数字 | `{price, number}`、`{n, number, integer}`、`{share, number, percent}` |
| 日期和时间 | 向 `{when, date, long}` 或 `{when, time, short}` 传入 Go 的 `time.Time` 值 |
| 富文本 | `Read <strong>{title}</strong>` 配合 `intl.Values{"title": "Inbox", "strong": func(s string) string { return "**" + s + "**" }}` |
| 转义 | `'{name}'` 输出带花括号的字面文本，`''` 输出一个单引号 |

`select`、`plural` 和 `selectordinal` 都需要提供 `other` 分支，分支内可以继续嵌套消息。精确匹配（如 `=1`）使用原始数量，复数类别和 `#` 使用扣除偏移量后的数量。只需提供实际选中分支所用的参数。富文本回调返回字符串，适合添加终端样式。输出 HTML 时，应按插入位置对文本做相应的转义。

选定语言后，也可以直接调用 `Number`、`Percent`、`Currency`、`Date`、`Time`、[`display.LanguageName(locale, tag)`](README.md#optional-formatting-data)、`List` 和 `RelativeTime`。日期保留传入 `time.Time` 的时区。`Currency` 接受 ISO 4217 货币代码，遇到未知代码会返回错误。`List` 使用完整形式的连词连接各项。`RelativeTime` 按经过的时间计算，一天取 24 小时，一个月取 365 天的十二分之一。

用 `locale.RightToLeft()` 判断当前语言和书写系统是否需要从右向左布局。

<a name="翻译目录工具"></a>

## 翻译目录 CLI

使用 Go 1.25 或更高版本安装 `go-intl` 命令。

```sh
go install github.com/waterkyuu/go-intl/cmd/go-intl@latest
go-intl --help
```

从仓库根目录执行以下命令，可以用客户端示例中的英西双语翻译试用提取、检查和合并。

```sh
catalogs=$(mktemp -d)
go-intl extract -locale en ./examples/clients/internal/counter > "$catalogs/en.json"
go-intl extract -locale es ./examples/clients/internal/counter > "$catalogs/es.json"
go-intl check -base "$catalogs/en.json" "$catalogs/es.json"
go-intl merge -base "$catalogs/en.json" "$catalogs/es.json"
```

- `extract` 从 `intl.Define` 调用中提取翻译，支持导入别名，并将 JSON 写到标准输出。语言标签和 `map[string]string` 字面量中的键和值都必须是字符串字面量。在 Go 程序中调用 `intl.Define` 时仍可传入运行时的值。
- `check` 以 `-base` 指定的语言为基准，校验消息模板、翻译键覆盖情况和参数兼容性。目录无效、缺少键、参数改名或增删、值类型冲突、富文本标签增删时返回非零退出码，可在 CI 中提前发现翻译问题。
- `merge` 用源语言文本补齐缺失的键，保留已有译文，并将扁平 JSON 写到标准输出。
- `compile` 在构建时校验翻译，将已编译指令和插值描述输出为 Go 源码（`-format go`）或二进制数据文件（`-format binary`），详见 [AOT 预编译](#aot-预编译)。

### 跨语言参数校验

对于基准语言中的每个 key，目标语言必须保留相同的参数名和值类型：普通插值/select、数字/复数、日期/时间、富文本回调。数字格式样式属于同一类型，日期和时间样式也属于同一类型。允许调整参数顺序、重复次数、标签嵌套和分支选择器。校验汇总消息所有分支中的参数，不逐个比较分支。ICU 转义文本和作为字面量的自闭合标签不引入参数。

例如，基准文案为 `"total": "<b>{name}</b>: {n, number}"`，法语译文为 `"total": "{username}: {n, date}"`，检查会报告：

```text
fr: key "total": missing rich-text tag "b"
fr: key "total": argument "n": expected number, got date/time
fr: key "total": missing argument "name"
fr: key "total": unexpected argument "username"
```

诊断按语言、完整 key 和参数名排序。允许目标语言拥有额外 key。空译文视为 key 已存在，但基准文案包含参数或标签时仍会校验失败。运行时回退不计入翻译覆盖。在 Go 中可显式调用 `catalog.ValidateTranslations()`，以目录默认语言为基准执行相同检查；`intl.New` 继续允许不完整的翻译。实际传入的 Go 值仍在渲染时检查。

### 命名空间布局

默认的 `-layout files` 使用 `en.json` 等语言标签文件名。对于 `locales/en/auth.json` 这样的布局，使用 `-layout namespaces`：直接父目录提供语言，文件名主体提供区分大小写的命名空间，与 `LoadNamespacesFS` 一致。

以下示例将现有客户端翻译提取为命名空间文件，并在替换目标文件前检查合并后的 JSON：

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

命名空间提取必须指定 `-namespace`，从原生完整 key 中选择该点分前缀的后代，并仅移除一次前缀：`Counter.title` 输出为 `title`。也支持 `auth.errors` 等点分命名空间。独立消息 `auth` 不属于 `-namespace auth` 选择的后代。提取仍会先校验所选语言的全部定义，再进行筛选；没有匹配消息时返回错误。

`check` 和 `merge` 接收显式文件路径，不接收目录根路径或带引号的 glob。检查时按语言聚合完整 key，因此 `common.title` 不能补足缺失的 `auth.title`。合并要求两边的命名空间文件名主体相同，保留目标额外 key 和空译文，并输出相对 key 的 JSON。检查合并产物时，保留原命名空间文件名主体、以目标语言作为直接父目录，并使用 `.json` 扩展名。不要将输出直接重定向到输入文件；应在校验通过后再替换目标。

## AOT 预编译

AOT 把翻译文件和 ICU 模板的解析工作移到构建阶段，支持下面两种方式。

下面两种方案都以这份翻译为例。`locales/en.json`：

```json
{"hello": "Hello, {name}!"}
```

`locales/fr.json`：

```json
{"hello": "Bonjour, {name}!"}
```

### 方案一：生成 Go 数据

在项目根目录运行：

```sh
go-intl compile -default en -package locales \
  -out locales/locales_gen.go ./locales
```

命令读取 JSON，解析模板，把已编译的消息指令写入 `locales/locales_gen.go`。这个文件属于项目自己的 `locales` 包，随应用一起交给 Go 编译器构建。

沿用快速开始中的模块名 `example.com/intl-demo`，应用的 `main.go` 写为：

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

执行 `go build .` 构建应用。启动时，生成的 `locales.NewCatalog()` 会调用 `intl.NewCompiled`，不再读取 JSON 或解析 ICU 模板。发布时只需应用二进制；修改翻译后，需要重新生成 Go 文件并重新构建应用。

如果想使用 `go generate`，在 `locales/generate.go` 中加入：

```go
package locales

//go:generate go run github.com/waterkyuu/go-intl/cmd/go-intl compile -default en -package locales -out locales_gen.go .
```

然后依次运行 `go generate ./locales` 和 `go build .`。`go build` 不会自动执行生成指令。

若文件按 `locales/en/auth.json`、`locales/fr/auth.json` 存放，生成命令增加 `-layout namespaces`，调用时使用 `catalog.Translations("fr", "auth")`。这是同一方案的另一种输入目录布局。

### 方案二：生成独立预编译文件

在项目根目录运行：

```sh
go-intl compile -default en -format binary -out locales.intl ./locales
```

命令把相同的 JSON 和 ICU 模板编译为 `locales.intl`。这是 go-intl 的版本化二进制数据文件，包含已编译的消息指令。应用的 `main.go` 写为：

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

执行 `go build .` 后，将应用二进制和 `locales.intl` 一起发布。示例按进程工作目录查找文件。修改翻译后，重新生成 `locales.intl` 并重新加载 Catalog 即可，无需重新构建应用。加载器校验文件版本、长度、校验和及指令结构，不再解析 JSON 或 ICU 模板。

如果希望只发布应用二进制，可以用 `go:embed` 替换文件读取；将 `locales.intl` 放在对应 Go 源文件旁：

```go
import _ "embed"

// compiledLocales stores the embedded precompiled catalog.
//go:embed locales.intl
var compiledLocales []byte

// Inside main:
catalog, err := intl.LoadCompiled(compiledLocales)
```

嵌入文件发生变化时，需要重新构建应用。`-format go`（默认）生成 Go 源码，`-format binary` 生成独立数据文件；文件扩展名不会自动切换格式。两个格式都支持 `-layout namespaces`。使用 Go 定义翻译源时，也可在构建工具中通过 `catalog.GenerateGo` 或 `catalog.WriteCompiled` 生成对应产物。

AOT 的主要收益是减少启动耗时和启动分配，渲染仍由现有引擎完成。生成器与运行库应保持版本一致；生成数据的格式版本不兼容时，需要重新生成。动态加载仍可使用 `Source` 和 `New`。

### AOT 性能对比

单个翻译 JSON 文件包含 10 万个 key，大小为 19.35 MiB。加载到首次译文返回，Go 数据 AOT 加速 **6.45–7.33 倍**，独立文件 AOT 加速 **2.66–3.09 倍**。数据取两轮均值，每轮每个场景构建 10 个新 Catalog。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./assets/aot-benchmark.zh-CN.dark.svg"/>
  <source media="(prefers-color-scheme: light)" srcset="./assets/aot-benchmark.zh-CN.svg"/>
  <img src="./assets/aot-benchmark.zh-CN.svg" width="100%" alt="10 万个 key 下普通 JSON、Go 数据 AOT 和独立文件 AOT 的加载到首次翻译耗时及启动分配对比"/>
</picture>

README 会根据设备的浅色或深色主题自动选择对应 SVG。

图中耗时包含 Catalog 加载和第一次翻译，文件缓存已预热；不含 Go 编译或进程启动，也不表示预热后的单次 key 渲染加速倍数。[完整数据与复现命令](./PERFORMANCE.md#large-file-aot-first-translation)。

## 运行客户端和服务端示例

四个客户端示例位于独立的 Go 模块中，共用一份英文和西班牙文翻译，核心库可以独立于 UI 框架使用。该示例模块需要 Go 1.27.3 或更高版本，所有示例都有无需打开窗口的测试。

```sh
cd examples/clients
go run ./bubbletea -locale es
go run ./fyne -locale es
go run ./mygo -locale es
go run ./nsgo -locale es
go test ./...
```

在仓库根目录运行 `go test -run ExampleCatalog_Match -v` 可以执行 HTTP 语言协商示例。运行 `go test -race ./...` 可以测试核心库和命令行工具，并启用数据竞争检测。

翻译函数的调用方式和消息语法参考了 next-intl。Go 翻译目录的提取与合并沿用了 go-i18n 用户熟悉的工作流程。[next-intl 翻译 API](https://next-intl.dev/docs/usage/translations) · [go-i18n](https://github.com/nicksnyder/go-i18n)

## Agent Skill

安装 [go-intl-best-practice](skills/go-intl-best-practice/SKILL.md)，让 Agent 学习如何使用 go-intl。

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

## 参与贡献

欢迎报告问题、提交补丁或改进性能。[贡献指南](CONTRIBUTING.md) 说明了如何运行测试、对比基准结果和提交拉取请求。参与社区讨论时请遵守[行为准则](CODE_OF_CONDUCT.md)。如需私下报告安全漏洞，请参阅[安全报告指引](SECURITY.md)。

## 许可证

go-intl 使用 [MIT 许可证](LICENSE)。生成的 CLDR 数据使用 [Unicode 许可证 v3](internal/cldrtext/LICENSE)。
