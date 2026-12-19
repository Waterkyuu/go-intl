<div align="center">
  <img src="./assets/logo-go-intl.png" width="300" alt="Logotipo de go-intl"/>
  <h1>go-intl</h1>
  <p><em>Una biblioteca de internacionalización para Go, ligera y de alto rendimiento, con una API sencilla para compartir traducciones entre aplicaciones de terminal, escritorio y servidor.</em></p>
  <p style="color: #2879c9"><strong><em>La respuesta definitiva a la internacionalización en Go</em></strong></p>
  <p>
    <a href="https://waterkyuu.github.io/go-intl/"><img src="https://img.shields.io/badge/Docs-go--intl-ff8c1a.svg" alt="Docs"/></a>
    <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="MIT License"/></a>
    <a href="https://pkg.go.dev/github.com/waterkyuu/go-intl"><img src="https://pkg.go.dev/badge/github.com/waterkyuu/go-intl.svg" alt="Go Reference"/></a>
  </p>
  <p><a href="./README.md">English</a> · <a href="./README.zh-CN.md">简体中文</a> · <a href="./README.ja-JP.md">日本語</a> · <a href="./README.ko-KR.md">한국어</a> · <strong>Español</strong> · <a href="./README.fr-FR.md">Français</a></p>
</div>

Elige el idioma una vez y después traduce por clave.

```go
t := catalog.Translations("en")
t("Inbox.title") // "Inbox"
```

Un modelo de Bubble Tea, una ventana de Fyne o MyGo, una vista de NSGo, el backend local en Go de una aplicación Wails y un controlador HTTP pueden seleccionar su idioma a partir del mismo catálogo inmutable.

Usa la [CLI de go-intl](#catalog-cli) para extraer, validar, combinar y precompilar catálogos de traducción.

## ¿Por qué usar go-intl?

### Sencillez

Ambos ejemplos usan los mismos tres mensajes de la bandeja de entrada. El catálogo ya está cargado.

Con **go-intl**, eliges el idioma y el espacio de nombres una sola vez. Después, pasa la clave a `t` y añade valores solo si el mensaje los necesita.

```go
t := catalog.Translations("en", "Inbox")

t("title")                             // Inbox
t("hello", intl.Values{"name": "Ada"}) // Hello, Ada!
t("count", intl.Values{"n": 2})        // 2 unread messages
```

Con **go-i18n**, usas un `LocalizeConfig` para cada mensaje.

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

### Rendimiento

En las pruebas siguientes, go-intl fue **9,05 veces** más rápido que go-i18n al consultar repetidamente la misma clave (12,9 ns frente a 116,8 ns). Ninguna de las dos bibliotecas asignó memoria en esa prueba. Al procesar un plural en inglés, go-intl fue **4,14 veces** más rápido (81,2 ns frente a 336,5 ns).

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./assets/benchmark.dark.svg"/>
  <source media="(prefers-color-scheme: light)" srcset="./assets/benchmark.svg"/>
  <img src="./assets/benchmark.svg" width="100%" alt="13 pruebas de traducción que comparan go-intl y go-i18n en tiempo, bytes asignados, número de asignaciones y factores de velocidad y memoria"/>
</picture>

Apple M3 Pro, Go 1.27.1 (darwin/arm64). Los diez casos de interpolación usan las medianas de seis ejecuciones de la comparación de v0.1.1. Las dos búsquedas estáticas y el plural en inglés conservan las medianas originales de tres ejecuciones. Cada celda muestra `ns/op · B/op · allocs/op`. Los factores de velocidad y memoria se calculan dividiendo los valores de go-i18n entre los de go-intl para `ns/op` y `B/op`, respectivamente. Un guion (`—`) indica que ambas bibliotecas realizan cero asignaciones.

[Resultados de rendimiento de v0.1.1](https://github.com/Waterkyuu/go-intl/releases/tag/v0.1.1) · [Pruebas originales y metodología](./PERFORMANCE.md)

[El diseño de go-intl](https://waterkyuu.hashnode.dev/the-definitive-answer-to-internationalization-in-go-behind-go-intl-s-high-performance-design)

### Ejecutables más pequeños con datos de formato opcionales

En el ejemplo que traduce una sola clave, el ejecutable de go-intl ocupó **un 26,3 % menos en macOS y un 27,2 % menos en Linux** que el de go-i18n. El programa de referencia en Go imprime directamente el mismo texto, `Ready`.

| Plataforma | Go de referencia | go-intl | go-i18n | Aumento con go-intl |
| --- | ---: | ---: | ---: | ---: |
| macOS arm64 | 1,50 MiB | **2,53 MiB** | 3,43 MiB | +1,03 MiB |
| Linux amd64 | 1,44 MiB | **2,58 MiB** | 3,55 MiB | +1,14 MiB |

En otro [ejemplo con `LoadFS`](./benchmarks/results/loaders-2026-12-20.md#executable-sizes), el cambio a los analizadores integrados de TOML y YAML redujo el tamaño del ejecutable en 706,4 KiB en macOS y 772 KiB en Linux.

Las fechas y horas funcionan de forma predeterminada. La zona horaria se muestra como una diferencia respecto a GMT en el formato local. Para mostrar nombres de zonas horarias, pasa `intl.WithTimeZoneNames()`. Para los nombres de idiomas, importa `github.com/waterkyuu/go-intl/display`.

Puedes [reproducir la comparación](./benchmarks/README.md#executable-size) con Go 1.27.1 y `-trimpath -ldflags='-s -w'`. Las cifras corresponden a los ejecutables completos. El aumento de tamaño depende de las bibliotecas que ya estén enlazadas en tu aplicación.

## Primeros pasos

El paquete principal requiere Go 1.25 o posterior. Para probar el ejemplo en un módulo nuevo, ejecuta estos comandos. En un módulo Go existente, ejecuta solo `go get`.

```sh
mkdir intl-demo
cd intl-demo
go mod init example.com/intl-demo
go get github.com/waterkyuu/go-intl
```

Guarda este programa como `main.go` en el módulo de ejemplo y ejecuta `go run .`. La ruta de importación termina en `go-intl` y el nombre del paquete es `intl`.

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

Para omitir el espacio de nombres, pasa la clave completa. Este ejemplo usa el mismo catálogo:

```go
fr := catalog.Translations("fr")
fmt.Println(fr("Inbox.title"))                      // Boîte de réception
fmt.Println(fr("Inbox.count", intl.Values{"n": 2})) // 2 unread messages
```

El primer argumento de `intl.New` establece el idioma predeterminado, que también se consulta al final de la cadena de respaldo. Aquí, `"en"` proporciona la traducción de `Inbox.count` que falta en francés. Los idiomas de respaldo adicionales se configuran con `WithFallbacks` o `WithLocaleFallbacks`. Consulta la [guía de migración a v0.2](./MIGRATING-v0.2.md).

## Archivos de traducción

Define las traducciones en archivos `.go` normales con `intl.Define`. La función crea una copia del mapa. Puedes cargar archivos de datos desde el disco o incrustarlos en el binario de la aplicación. Con `intl.LoadFS`, el nombre de cada archivo sin la extensión es su etiqueta de idioma BCP 47, como en `fr-CA.toml`. Varios archivos de un mismo idioma pueden aportar claves distintas.

Coloca `locales/en.json` junto a este archivo Go y añade otros idiomas al directorio según sea necesario.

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

| Fuente | Ejemplo que define la misma clave |
| --- | --- |
| Go | `intl.Define("en", map[string]string{"Inbox.title": "Inbox"})` |
| JSON | `{"Inbox": {"title": "Inbox"}}` |
| TOML | `Inbox.title = "Inbox"` |
| YAML | `Inbox: {title: Inbox}` |
| CSV | Cabecera `key,message`, seguida de la fila `Inbox.title,Inbox` |

JSON, TOML y YAML también admiten claves de texto separadas por puntos. CSV admite comas entre comillas y mensajes de varias líneas. Las traducciones vacías son válidas. Los errores de decodificación identifican el archivo. Al construir el catálogo, los errores de patrones no válidos y definiciones superpuestas indican el idioma, la clave y la fuente.

### Dividir archivos por espacio de nombres

Cuando un archivo de traducción crezca, divídelo por funcionalidad. Usa `intl.LoadNamespacesFS` para guardar archivos como `auth.json` y `common.json` dentro del directorio de cada idioma. Cada archivo contiene claves relativas; el cargador añade su nombre como espacio de nombres para que distintas funcionalidades puedan usar las mismas claves cortas.

```text
locales/
├── en/
│   ├── auth.json
│   └── common.json
└── fr/
    ├── auth.json
    └── common.json
```

Por ejemplo, `locales/en/auth.json` contiene:

```json
{
  "title": "Sign in",
  "form": {
    "submit": "Submit"
  }
}
```

En el ejemplo anterior, `files` es el `embed.FS` que contiene el directorio `locales`. Sustituye la llamada a `LoadFS` por:

```go
sources, err := intl.LoadNamespacesFS(files, "locales/*/*.json")
```

El directorio padre inmediato proporciona el idioma y el nombre del archivo sin extensión proporciona el espacio de nombres, que distingue mayúsculas de minúsculas. Este archivo define `auth.title` y `auth.form.submit`. No repitas el contenedor `auth` dentro del archivo. Los objetos anidados y las claves con puntos siguen siendo relativos a ese espacio de nombres.

Después de compilar el catálogo, vincula el espacio de nombres una sola vez para la vista:

```go
t := catalog.Translations("en", "auth")
fmt.Println(t("title"))       // Sign in
fmt.Println(t("form.submit")) // Submit
```

El ejemplo de visualización requiere importar `fmt`.

Se aplican todos los formatos y reglas glob de `LoadFS`. Compila las fuentes devueltas con `intl.New` como antes; el respaldo de idiomas y la validación de claves duplicadas no cambian. La convención de nombres de archivo de `LoadFS` sigue disponible.

## Idiomas, espacios de nombres y errores

`catalog.Locale("fr-CA")` vincula la preferencia de un cliente. `catalog.Match(header)` negocia el idioma mediante la cabecera HTTP `Accept-Language`. Los mensajes que faltan se buscan primero en los idiomas padre de CLDR registrados y después en el idioma predeterminado y sus padres registrados. Los plurales y marcadores de posición usan las reglas del idioma que proporcionó el patrón. Cada solicitud puede conservar su propia selección de forma segura.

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

En una aplicación de terminal o escritorio, guarda `catalog.Translations(preference, "Inbox")` en el modelo o la ventana. Vincula un nuevo traductor cuando el usuario cambie de idioma. Si la aplicación permite recargar traducciones, construye un catálogo de reemplazo antes de publicar las actualizaciones.

| Llamada | Resultado |
| --- | --- |
| `inbox := locale.Scope("Inbox")` | Un espacio de nombres con `Text`, `Format`, `Has` y `Raw` |
| `inbox.Scope("toolbar").Text("save")` | El mismo mensaje que `locale.Text("Inbox.toolbar.save")` |
| `inbox.Format("count", intl.Values{"n": 3})` | Texto formateado y un error inspeccionable. Si falta una clave, el error envuelve `intl.ErrMissingMessage` |
| `inbox.Text("unknown")` | La clave completa si falla la búsqueda o el formato |
| `inbox.Raw("count")` | El patrón ICU original y un indicador de presencia |
| `inbox.Has("count")` | Si la clave existe en algún punto de la cadena de respaldo |

## Sintaxis de los mensajes

| Función | Patrón |
| --- | --- |
| Valor con nombre | `Hello, {name}` |
| Booleano o enumeración | `{role, select, admin {Manage} other {View}}` |
| Cardinal | `{n, plural, =0 {Empty} one {# item} other {# items}}` |
| Ordinal | `{n, selectordinal, one {#st} two {#nd} few {#rd} other {#th}}` |
| Desplazamiento | `{n, plural, offset:1 =1 {Just you} one {You and one guest} other {You and # guests}}` |
| Número | `{price, number}`, `{n, number, integer}`, `{share, number, percent}` |
| Fecha y hora | `{when, date, long}`, `{when, time, short}` con un `time.Time` de Go |
| Texto enriquecido | `Read <strong>{title}</strong>` con `intl.Values{"title": "Inbox", "strong": func(s string) string { return "**" + s + "**" }}` |
| Sintaxis literal | `'{name}'` muestra las llaves literalmente. `''` muestra un apóstrofo |

Cada `select`, `plural` o `selectordinal` requiere un caso `other`. Los casos pueden contener mensajes anidados. Los selectores de plural exactos usan la cantidad original; la categoría y `#` usan la cantidad ajustada. Solo la rama seleccionada necesita valores. Las funciones de texto enriquecido devuelven cadenas, por lo que la interfaz puede aplicar estilos de terminal u otra presentación. Al generar HTML, escapa el texto traducido según el contexto de salida.

Las funciones auxiliares del idioma incluyen `Number`, `Percent`, `Currency`, `Date`, `Time`, [`display.LanguageName(locale, tag)`](README.md#optional-formatting-data), `List` y `RelativeTime`. Las fechas conservan la zona horaria del `time.Time` proporcionado. `Currency` acepta un código ISO 4217 y devuelve un error para códigos desconocidos. `List` usa patrones largos de conjunción. `RelativeTime` usa duraciones transcurridas con días de 24 horas y meses de una doceava parte de un año de 365 días.

Usa `locale.RightToLeft()` para elegir la dirección del diseño según el idioma y el sistema de escritura seleccionados.

<a name="catalog-cli"></a>

## CLI de catálogos

Instala el comando `go-intl` con Go 1.25 o posterior.

```sh
go install github.com/waterkyuu/go-intl/cmd/go-intl@latest
go-intl --help
```

Desde la raíz del repositorio, prueba los comandos de extracción, validación y combinación con los mensajes en inglés y español que comparten los ejemplos de cliente.

```sh
catalogs=$(mktemp -d)
go-intl extract -locale en ./examples/clients/internal/counter > "$catalogs/en.json"
go-intl extract -locale es ./examples/clients/internal/counter > "$catalogs/es.json"
go-intl check -base "$catalogs/en.json" "$catalogs/es.json"
go-intl merge -base "$catalogs/en.json" "$catalogs/es.json"
```

- `extract` lee llamadas a `intl.Define`, incluidas las que usan un alias de importación, y escribe JSON en la salida estándar. La etiqueta de idioma y las claves y valores del literal `map[string]string` deben ser literales de cadena. El código Go puede seguir llamando a `intl.Define` con valores calculados en tiempo de ejecución.
- `check` valida los patrones de mensaje y termina con un código distinto de cero si el catálogo no es válido o le faltan claves del catálogo base. Úsalo en CI para detectar traducciones incompletas.
- `merge` rellena las claves que faltan con el texto de origen, conserva las traducciones existentes y escribe JSON plano en la salida estándar.
- `compile` valida las traducciones durante la compilación y genera instrucciones compiladas y descripciones de interpolación como código Go (`-format go`) o un archivo de datos binarios (`-format binary`). Consulta [Compilación anticipada](#ahead-of-time-compilation).

### Organización por espacios de nombres

La opción predeterminada `-layout files` usa nombres de archivo con etiquetas de idioma, como `en.json`. Usa `-layout namespaces` para archivos como `locales/en/auth.json`: el directorio padre inmediato proporciona el idioma y el nombre sin extensión proporciona el espacio de nombres, sensible a mayúsculas, como en `LoadNamespacesFS`.

Este ejemplo extrae los mensajes existentes del cliente a archivos por espacio de nombres y valida el JSON combinado antes de reemplazar el destino:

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

La extracción por espacio de nombres requiere `-namespace`, selecciona las claves nativas completas bajo ese prefijo separado por puntos y lo elimina una sola vez: `Counter.title` pasa a ser `title`. También admite espacios de nombres como `auth.errors`. Un mensaje llamado exactamente `auth` es independiente de las claves descendientes que selecciona `-namespace auth`. La extracción valida todas las definiciones del idioma seleccionado antes de filtrarlas; un espacio de nombres sin coincidencias produce un error.

`check` y `merge` reciben rutas explícitas de archivos, no directorios raíz ni patrones glob entre comillas. La validación usa las claves completas de todos los archivos de cada idioma, por lo que `common.title` no puede suplir un `auth.title` ausente. La combinación requiere que coincidan los nombres de archivo sin extensión que identifican el espacio de nombres, conserva las claves adicionales del destino y las traducciones vacías, y escribe las claves relativas en JSON. Al validar el resultado combinado, conserva el nombre de archivo original sin extensión, usa el idioma de destino como directorio padre inmediato y la extensión `.json`. Nunca redirijas la salida sobre un archivo de entrada; reemplaza el destino solo después de validarlo.

<a name="ahead-of-time-compilation"></a>

## Compilación anticipada

AOT traslada la decodificación de archivos de traducción y el análisis de patrones ICU al proceso de compilación. Admite las dos modalidades siguientes.

Ambos ejemplos usan estas traducciones. Guarda `locales/en.json` con este contenido:

```json
{"hello": "Hello, {name}!"}
```

Guarda `locales/fr.json` con este contenido:

```json
{"hello": "Bonjour, {name}!"}
```

### Primera modalidad: generar datos Go

Ejecuta este comando desde la raíz del proyecto:

```sh
go-intl compile -default en -package locales \
  -out locales/locales_gen.go ./locales
```

El comando lee el JSON, analiza sus patrones y escribe las instrucciones de mensaje compiladas en `locales/locales_gen.go`. Este archivo pertenece al paquete `locales` de tu aplicación y el compilador de Go lo compila junto con ella.

Usando el nombre de módulo `example.com/intl-demo` del ejemplo inicial, escribe el `main.go` de la aplicación así:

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

Ejecuta `go build .` para compilar la aplicación. Al arrancar, la función generada `locales.NewCatalog()` llama a `intl.NewCompiled`, sin leer JSON ni analizar patrones ICU. Distribuye el binario de la aplicación; después de editar las traducciones, regenera el archivo Go y vuelve a compilarla.

Para usar `go generate`, añade esto a `locales/generate.go`:

```go
package locales

//go:generate go run github.com/waterkyuu/go-intl/cmd/go-intl compile -default en -package locales -out locales_gen.go .
```

Después ejecuta `go generate ./locales` seguido de `go build .`. `go build` no ejecuta los generadores automáticamente.

Para archivos organizados como `locales/en/auth.json` y `locales/fr/auth.json`, añade `-layout namespaces` al comando de generación y usa `catalog.Translations("fr", "auth")`. Es otra organización de directorios de entrada para la misma modalidad.

### Segunda modalidad: generar un archivo compilado independiente

Ejecuta este comando desde la raíz del proyecto:

```sh
go-intl compile -default en -format binary -out locales.intl ./locales
```

El comando compila el mismo JSON y los patrones ICU en `locales.intl`, un archivo de datos binarios de go-intl con formato versionado que contiene instrucciones de mensaje compiladas. Escribe el `main.go` de la aplicación así:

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

Después de `go build .`, distribuye juntos el binario de la aplicación y `locales.intl`. Este ejemplo busca el archivo en el directorio de trabajo del proceso. Tras editar las traducciones, regenera `locales.intl` y vuelve a cargar el Catalog sin recompilar la aplicación. La carga valida la versión del archivo, las longitudes, la suma de verificación y la estructura de las instrucciones sin analizar JSON ni patrones ICU.

Para distribuir solo el binario de la aplicación, sustituye la lectura del archivo por `go:embed` y coloca `locales.intl` junto al archivo fuente Go correspondiente:

```go
import _ "embed"

// compiledLocales stores the embedded precompiled catalog.
//go:embed locales.intl
var compiledLocales []byte

// Inside main:
catalog, err := intl.LoadCompiled(compiledLocales)
```

Los cambios en un archivo incrustado requieren recompilar la aplicación. `-format go` (predeterminado) genera código Go, mientras que `-format binary` genera un archivo de datos independiente; la extensión del archivo no selecciona el formato. Ambos admiten `-layout namespaces`. Las herramientas de compilación que usan fuentes definidas en Go pueden llamar a `catalog.GenerateGo` o `catalog.WriteCompiled` para producir el archivo correspondiente.

AOT reduce principalmente el tiempo y las asignaciones de memoria del arranque; el formateo de mensajes usa el motor existente. Mantén alineadas las versiones del generador y de la biblioteca de ejecución, y regenera los datos si la versión del formato es incompatible. La carga dinámica sigue disponible mediante `Source` y `New`.

### Rendimiento de AOT

Con un único archivo JSON de 19.35 MiB y 100 000 claves, AOT con datos Go aceleró la carga hasta la primera traducción **6.45–7.33 veces**; AOT con archivo binario la aceleró **2.66–3.09 veces**. Cada valor es la media de dos ejecuciones, con diez catálogos nuevos por caso en cada ejecución.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./assets/aot-benchmark.dark.svg"/>
  <source media="(prefers-color-scheme: light)" srcset="./assets/aot-benchmark.svg"/>
  <img src="./assets/aot-benchmark.svg" width="100%" alt="Tiempo de carga hasta la primera traducción y asignaciones de memoria al arrancar para JSON, AOT con datos Go y AOT con archivo binario con 100 000 claves"/>
</picture>

El README selecciona automáticamente el SVG claro u oscuro según el tema del dispositivo.

Estos tiempos incluyen la carga del catálogo y la primera traducción, con la caché del sistema de archivos precargada. Excluyen la compilación de Go y el arranque del proceso, y no representan la aceleración de una traducción individual tras el calentamiento. Consulta [PERFORMANCE.md](./PERFORMANCE.md#large-file-aot-first-translation) para ver las mediciones completas y los comandos para reproducirlas.

## Integraciones ejecutables

Los ejemplos de cliente están en un módulo Go independiente para mantener el núcleo separado de los frameworks de interfaz. Los cuatro ejemplos comparten una definición de mensajes en inglés y español e incluyen pruebas de vista sin interfaz gráfica. El módulo de cliente requiere Go 1.27.3 o posterior.

```sh
cd examples/clients
go run ./bubbletea -locale es
go run ./fyne -locale es
go run ./mygo -locale es
go run ./nsgo -locale es
go test ./...
```

Ejecuta el ejemplo HTTP desde la raíz del repositorio con `go test -run ExampleCatalog_Match -v`. Ejecuta todas las pruebas del núcleo y de la CLI con `go test -race ./...`.

El traductor invocable y las convenciones de los mensajes siguen el modelo de next-intl. La extracción y combinación de catálogos Go siguen el flujo de trabajo conocido por los usuarios de go-i18n. [Traducciones de next-intl](https://next-intl.dev/docs/usage/translations) · [go-i18n](https://github.com/nicksnyder/go-i18n)

## Habilidad para agentes

Instala [go-intl-best-practice](skills/go-intl-best-practice/SKILL.md) para enseñar a tu agente a usar go-intl.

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

## Contribuir

Para informar de un error, enviar un parche o medir el rendimiento de un cambio, empieza por la [guía de contribución](CONTRIBUTING.md). Para asuntos de la comunidad, consulta el [código de conducta](CODE_OF_CONDUCT.md). Para informar de una vulnerabilidad de forma privada, sigue la [política de seguridad](SECURITY.md).

## Licencia

go-intl está disponible bajo la [licencia MIT](LICENSE). Los datos CLDR generados están sujetos a la [licencia Unicode v3](internal/cldrtext/LICENSE).
