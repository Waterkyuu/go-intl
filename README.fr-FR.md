<div align="center">
  <img src="./assets/logo-go-intl.png" width="300" alt="Logo de go-intl"/>
  <h1>go-intl</h1>
  <p><em>Une bibliothèque d’internationalisation Go légère et performante, avec une API simple pour partager les traductions entre applications de terminal, de bureau et serveur.</em></p>
  <p style="color: #2879c9"><strong><em>La réponse définitive à l’internationalisation en Go</em></strong></p>
  <p>
    <a href="https://waterkyuu.github.io/go-intl/"><img src="https://img.shields.io/badge/Docs-go--intl-ff8c1a.svg" alt="Docs"/></a>
    <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="MIT License"/></a>
    <a href="https://pkg.go.dev/github.com/waterkyuu/go-intl"><img src="https://pkg.go.dev/badge/github.com/waterkyuu/go-intl.svg" alt="Go Reference"/></a>
  </p>
  <p><a href="./README.md">English</a> · <a href="./README.zh-CN.md">简体中文</a> · <a href="./README.ja-JP.md">日本語</a> · <a href="./README.ko-KR.md">한국어</a> · <a href="./README.es-ES.md">Español</a> · <strong>Français</strong></p>
</div>

Choisissez la langue une fois, puis traduisez par clé.

```go
t := catalog.Translations("en")
t("Inbox.title") // "Inbox"
```

Un modèle Bubble Tea, une fenêtre Fyne ou MyGo, une vue NSGo, le backend Go local d’une application Wails et un gestionnaire HTTP peuvent chacun sélectionner une langue à partir du même catalogue immuable.

Utilisez la [CLI go-intl](#catalog-cli) pour extraire, vérifier, fusionner et précompiler les catalogues de traduction.

## Pourquoi utiliser go-intl ?

### Simplicité

Les deux exemples utilisent les trois mêmes messages de la boîte de réception. Le catalogue est déjà chargé.

Avec **go-intl**, vous choisissez la langue et l’espace de noms une seule fois. Passez ensuite la clé à `t` et ajoutez des valeurs uniquement si le message en a besoin.

```go
t := catalog.Translations("en", "Inbox")

t("title")                             // Inbox
t("hello", intl.Values{"name": "Ada"}) // Hello, Ada!
t("count", intl.Values{"n": 2})        // 2 unread messages
```

Avec **go-i18n**, vous utilisez un `LocalizeConfig` pour chaque message.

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

### Performances

Dans les tests ci-dessous, go-intl a été **9,05 fois** plus rapide que go-i18n pour les recherches répétées d’une même clé (12,9 ns contre 116,8 ns). Aucune des deux bibliothèques n’a alloué de mémoire lors de ce test. Pour le traitement d’un pluriel en anglais, go-intl a été **4,14 fois** plus rapide (81,2 ns contre 336,5 ns).

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./assets/benchmark.dark.svg"/>
  <source media="(prefers-color-scheme: light)" srcset="./assets/benchmark.svg"/>
  <img src="./assets/benchmark.svg" width="100%" alt="13 tests de traduction comparant go-intl et go-i18n : durée, octets alloués, nombre d’allocations, rapports de vitesse et de mémoire"/>
</picture>

Apple M3 Pro, Go 1.27.1 (darwin/arm64). Les dix cas d’interpolation utilisent les médianes de six exécutions de la comparaison v0.1.1. Les deux recherches statiques et le pluriel anglais conservent les médianes initiales de trois exécutions. Chaque cellule indique `ns/op · B/op · allocs/op`. Les rapports de vitesse et de mémoire correspondent aux valeurs de go-i18n divisées par celles de go-intl pour `ns/op` et `B/op`, respectivement. Un tiret (`—`) signifie que les deux bibliothèques n’effectuent aucune allocation.

[Résultats des tests v0.1.1](https://github.com/Waterkyuu/go-intl/releases/tag/v0.1.1) · [Tests initiaux et méthodologie](./PERFORMANCE.md)

[La conception de go-intl](https://waterkyuu.hashnode.dev/the-definitive-answer-to-internationalization-in-go-behind-go-intl-s-high-performance-design)

### Des exécutables plus légers grâce aux données de formatage facultatives

Dans l’exemple qui traduit une seule clé, l’exécutable compilé avec go-intl occupe **26,3 % d’espace en moins sur macOS et 27,2 % de moins sur Linux** que celui compilé avec go-i18n. Le programme Go de référence affiche directement le même texte, `Ready`.

| Plateforme | Go de référence | go-intl | go-i18n | Taille ajoutée par go-intl |
| --- | ---: | ---: | ---: | ---: |
| macOS arm64 | 1,50 MiB | **2,53 MiB** | 3,43 MiB | +1,03 MiB |
| Linux amd64 | 1,44 MiB | **2,58 MiB** | 3,55 MiB | +1,14 MiB |

Dans un autre [exemple avec `LoadFS`](./benchmarks/results/loaders-2026-12-20.md#executable-sizes), le passage aux analyseurs TOML et YAML intégrés a réduit la taille de l’exécutable de 706,4 KiB sur macOS et de 772 KiB sur Linux.

Les dates et les heures fonctionnent sans configuration. Par défaut, le décalage par rapport à GMT suit le format local. Pour afficher les noms de fuseaux horaires, passez `intl.WithTimeZoneNames()`. Pour les noms de langues, importez `github.com/waterkyuu/go-intl/display`.

Vous pouvez [reproduire la comparaison](./benchmarks/README.md#executable-size) avec Go 1.27.1 et `-trimpath -ldflags='-s -w'`. Les tailles indiquées sont celles des exécutables complets. L’augmentation de taille dépend des bibliothèques déjà liées à votre application.

## Prise en main

Le paquet principal nécessite Go 1.25 ou une version ultérieure. Pour essayer l’exemple dans un nouveau module, exécutez les commandes ci-dessous. Dans un module Go existant, exécutez uniquement `go get`.

```sh
mkdir intl-demo
cd intl-demo
go mod init example.com/intl-demo
go get github.com/waterkyuu/go-intl
```

Enregistrez ce programme dans `main.go` au sein du module d’exemple, puis exécutez `go run .`. Le chemin d’importation se termine par `go-intl` et le nom du paquet est `intl`.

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

Pour omettre l’espace de noms, passez la clé complète. Cet exemple utilise le même catalogue :

```go
fr := catalog.Translations("fr")
fmt.Println(fr("Inbox.title"))                      // Boîte de réception
fmt.Println(fr("Inbox.count", intl.Values{"n": 2})) // 2 unread messages
```

Le premier argument de `intl.New` définit la langue par défaut, également consultée en dernier dans la chaîne de repli. Ici, `"en"` fournit la traduction de `Inbox.count` absente du français. Configurez les langues de repli supplémentaires avec `WithFallbacks` ou `WithLocaleFallbacks`. Consultez le [guide de migration vers v0.2](./MIGRATING-v0.2.md).

## Fichiers de traduction

Définissez les traductions dans des fichiers `.go` ordinaires avec `intl.Define`. La fonction crée une copie de la map au moment de l’appel. Vous pouvez charger les fichiers de données depuis le disque ou les intégrer au binaire de l’application. Avec `intl.LoadFS`, le nom du fichier sans extension correspond à son étiquette de langue BCP 47, comme dans `fr-CA.toml`. Plusieurs fichiers d’une même langue peuvent fournir des clés distinctes.

Placez `locales/en.json` à côté de ce fichier Go, puis ajoutez d’autres langues au répertoire selon vos besoins.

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

| Source | Exemple définissant la même clé |
| --- | --- |
| Go | `intl.Define("en", map[string]string{"Inbox.title": "Inbox"})` |
| JSON | `{"Inbox": {"title": "Inbox"}}` |
| TOML | `Inbox.title = "Inbox"` |
| YAML | `Inbox: {title: Inbox}` |
| CSV | En-tête `key,message`, suivi d’une ligne `Inbox.title,Inbox` |

JSON, TOML et YAML acceptent aussi les clés textuelles séparées par des points. CSV prend en charge les virgules entre guillemets et les messages sur plusieurs lignes. Les traductions vides sont valides. Les erreurs de décodage indiquent le fichier concerné. Lors de la construction du catalogue, les erreurs de motifs invalides et de définitions en conflit indiquent la langue, la clé et la source.

### Répartir les fichiers par espace de noms

Lorsqu’un fichier de traduction devient volumineux, répartissez-le par fonctionnalité. Utilisez `intl.LoadNamespacesFS` pour placer des fichiers comme `auth.json` et `common.json` dans le répertoire de chaque langue. Chaque fichier contient des clés relatives ; le chargeur ajoute le nom du fichier comme espace de noms, ce qui permet à différentes fonctionnalités d’utiliser les mêmes clés courtes.

```text
locales/
├── en/
│   ├── auth.json
│   └── common.json
└── fr/
    ├── auth.json
    └── common.json
```

Par exemple, `locales/en/auth.json` contient :

```json
{
  "title": "Sign in",
  "form": {
    "submit": "Submit"
  }
}
```

Dans l’exemple de chargement des fichiers intégrés ci-dessus, `files` est l’instance de `embed.FS` contenant le répertoire `locales`. Remplacez l’appel à `LoadFS` par :

```go
sources, err := intl.LoadNamespacesFS(files, "locales/*/*.json")
```

Le répertoire parent immédiat fournit la langue, et le nom du fichier sans extension fournit l’espace de noms, sensible à la casse. Ce fichier définit `auth.title` et `auth.form.submit`. Ne répétez pas le niveau `auth` dans le fichier. Les objets imbriqués et les clés séparées par des points restent relatifs à cet espace de noms.

Après compilation du catalogue, associez une fois l’espace de noms à la vue :

```go
t := catalog.Translations("en", "auth")
fmt.Println(t("title"))       // Sign in
fmt.Println(t("form.submit")) // Submit
```

Cet exemple d’affichage nécessite l’importation de `fmt`.

Tous les formats et règles glob de `LoadFS` s’appliquent. Compilez les sources renvoyées avec `intl.New` comme ci-dessus ; le repli linguistique et la validation des clés dupliquées restent inchangés. La convention de noms de fichiers de `LoadFS` reste disponible.

## Langues, espaces de noms et erreurs

`catalog.Locale("fr-CA")` associe la préférence d’un client. `catalog.Match(header)` négocie la langue à partir de l’en-tête HTTP `Accept-Language`. Les messages absents sont recherchés dans les langues parentes CLDR enregistrées, puis dans la langue par défaut configurée et ses parents enregistrés. Les pluriels et les paramètres de message suivent les règles de la langue qui a fourni le motif. Chaque requête peut conserver sa propre sélection en toute sécurité.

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

Dans une application de terminal ou de bureau, conservez `catalog.Translations(preference, "Inbox")` dans le modèle ou la fenêtre. Associez un nouveau traducteur lorsque l’utilisateur change de langue. Si l’application permet de recharger les traductions, construisez un catalogue de remplacement avant de publier la mise à jour.

| Appel | Résultat |
| --- | --- |
| `inbox := locale.Scope("Inbox")` | Un espace de noms proposant `Text`, `Format`, `Has` et `Raw` |
| `inbox.Scope("toolbar").Text("save")` | Le même message que `locale.Text("Inbox.toolbar.save")` |
| `inbox.Format("count", intl.Values{"n": 3})` | Le texte formaté et une erreur inspectable. Si une clé est absente, l’erreur encapsule `intl.ErrMissingMessage` |
| `inbox.Text("unknown")` | La clé complète en cas d’échec de recherche ou de formatage |
| `inbox.Raw("count")` | Le motif ICU original et un indicateur de présence |
| `inbox.Has("count")` | Indique si la clé existe quelque part dans la chaîne de repli |

## Syntaxe des messages

| Fonctionnalité | Motif |
| --- | --- |
| Valeur nommée | `Hello, {name}` |
| Booléen ou énumération | `{role, select, admin {Manage} other {View}}` |
| Cardinal | `{n, plural, =0 {Empty} one {# item} other {# items}}` |
| Ordinal | `{n, selectordinal, one {#st} two {#nd} few {#rd} other {#th}}` |
| Décalage | `{n, plural, offset:1 =1 {Just you} one {You and one guest} other {You and # guests}}` |
| Nombre | `{price, number}`, `{n, number, integer}`, `{share, number, percent}` |
| Date et heure | `{when, date, long}`, `{when, time, short}` avec un `time.Time` Go |
| Texte enrichi | `Read <strong>{title}</strong>` avec `intl.Values{"title": "Inbox", "strong": func(s string) string { return "**" + s + "**" }}` |
| Syntaxe littérale | `'{name}'` affiche les accolades littéralement. `''` affiche une apostrophe |

Chaque `select`, `plural` ou `selectordinal` nécessite un cas `other`. Chaque cas peut contenir des messages imbriqués. Les sélecteurs de pluriel exacts utilisent la quantité initiale ; la catégorie et `#` utilisent la quantité ajustée. Seule la branche sélectionnée nécessite des valeurs. Les fonctions de rappel du texte enrichi renvoient des chaînes, ce qui permet à l’interface d’appliquer des styles de terminal ou d’autres présentations. Pour une sortie HTML, échappez le texte traduit selon son contexte de sortie.

Les fonctions auxiliaires de la langue comprennent `Number`, `Percent`, `Currency`, `Date`, `Time`, [`display.LanguageName(locale, tag)`](README.md#optional-formatting-data), `List` et `RelativeTime`. Les dates conservent le fuseau horaire du `time.Time` fourni. `Currency` accepte un code ISO 4217 et renvoie une erreur pour les codes inconnus. `List` utilise les formes longues de conjonction. `RelativeTime` utilise les durées écoulées, avec des journées de 24 heures et des mois correspondant à un douzième d’une année de 365 jours.

Utilisez `locale.RightToLeft()` pour choisir le sens de mise en page selon la langue et le système d’écriture sélectionnés.

<a name="catalog-cli"></a>

## CLI des catalogues

Installez la commande `go-intl` avec Go 1.25 ou une version ultérieure.

```sh
go install github.com/waterkyuu/go-intl/cmd/go-intl@latest
go-intl --help
```

Depuis la racine du dépôt, essayez les commandes d’extraction, de validation et de fusion avec les messages anglais et espagnols partagés par les exemples clients.

```sh
catalogs=$(mktemp -d)
go-intl extract -locale en ./examples/clients/internal/counter > "$catalogs/en.json"
go-intl extract -locale es ./examples/clients/internal/counter > "$catalogs/es.json"
go-intl check -base "$catalogs/en.json" "$catalogs/es.json"
go-intl merge -base "$catalogs/en.json" "$catalogs/es.json"
```

- `extract` lit les appels à `intl.Define`, y compris ceux utilisant un alias d’importation, et écrit du JSON sur la sortie standard. L’étiquette de langue ainsi que les clés et valeurs du littéral `map[string]string` doivent être des chaînes littérales. Le code Go peut toujours appeler `intl.Define` avec des valeurs calculées à l’exécution.
- `check` valide les motifs de message et se termine avec un code non nul si un catalogue est invalide ou s’il lui manque des clés du catalogue de référence. Utilisez-le en CI pour détecter les traductions incomplètes.
- `merge` complète les clés manquantes avec le texte source, conserve les traductions existantes et écrit du JSON plat sur la sortie standard.
- `compile` valide les traductions à la compilation et produit les instructions compilées et les descriptions d’interpolation sous forme de code Go (`-format go`) ou de fichier de données binaires (`-format binary`). Voir [Compilation anticipée](#ahead-of-time-compilation).

### Organisation par espaces de noms

L’option par défaut `-layout files` utilise des noms de fichiers correspondant aux étiquettes de langue, comme `en.json`. Utilisez `-layout namespaces` pour des fichiers comme `locales/en/auth.json` : le répertoire parent immédiat fournit la langue, et le nom sans extension fournit l’espace de noms sensible à la casse, comme avec `LoadNamespacesFS`.

Cet exemple extrait les messages clients existants dans des fichiers par espace de noms et vérifie le JSON fusionné avant de remplacer la cible :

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

L’extraction par espace de noms nécessite `-namespace`, sélectionne les clés natives complètes sous ce préfixe séparé par des points et le retire une seule fois : `Counter.title` devient `title`. Les espaces de noms comme `auth.errors` fonctionnent aussi. Un message nommé exactement `auth` est distinct des clés descendantes sélectionnées par `-namespace auth`. L’extraction valide toutes les définitions de la langue sélectionnée avant le filtrage ; un espace de noms sans correspondance est une erreur.

`check` et `merge` prennent des chemins de fichiers explicites, pas des répertoires racines ni des motifs glob entre guillemets. La vérification utilise les clés complètes de tous les fichiers de chaque langue : `common.title` ne peut donc pas compenser l’absence de `auth.title`. La fusion nécessite que les noms de fichiers sans extension qui identifient l’espace de noms soient identiques, conserve les clés supplémentaires de la cible et les traductions vides, et écrit les clés relatives en JSON. Lors de la vérification du résultat fusionné, conservez le nom de fichier d’origine sans extension, utilisez la langue cible comme répertoire parent immédiat et l’extension `.json`. Ne redirigez jamais la sortie sur un fichier d’entrée ; remplacez la cible uniquement après validation.

<a name="ahead-of-time-compilation"></a>

## Compilation anticipée

AOT déplace le décodage des fichiers de traduction et l’analyse des motifs ICU dans le processus de compilation. Les deux approches suivantes sont disponibles.

Les deux exemples utilisent ces traductions. Enregistrez `locales/en.json` avec ce contenu :

```json
{"hello": "Hello, {name}!"}
```

Enregistrez `locales/fr.json` avec ce contenu :

```json
{"hello": "Bonjour, {name}!"}
```

### Première approche : générer des données Go

Exécutez cette commande depuis la racine du projet :

```sh
go-intl compile -default en -package locales \
  -out locales/locales_gen.go ./locales
```

La commande lit le JSON, analyse ses motifs et écrit les instructions de message compilées dans `locales/locales_gen.go`. Ce fichier appartient au paquet `locales` de votre application et le compilateur Go le compile avec celle-ci.

En reprenant le nom de module `example.com/intl-demo` de l’exemple initial, écrivez le fichier `main.go` de l’application ainsi :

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

Exécutez `go build .` pour compiler l’application. Au démarrage, la fonction générée `locales.NewCatalog()` appelle `intl.NewCompiled`, sans lire de JSON ni analyser de motifs ICU. Distribuez le binaire de l’application ; après modification des traductions, régénérez le fichier Go et recompilez l’application.

Pour utiliser `go generate`, ajoutez ceci à `locales/generate.go` :

```go
package locales

//go:generate go run github.com/waterkyuu/go-intl/cmd/go-intl compile -default en -package locales -out locales_gen.go .
```

Exécutez ensuite `go generate ./locales`, puis `go build .`. `go build` n’exécute pas automatiquement les générateurs.

Pour des fichiers organisés comme `locales/en/auth.json` et `locales/fr/auth.json`, ajoutez `-layout namespaces` à la commande de génération et utilisez `catalog.Translations("fr", "auth")`. Il s’agit d’une autre organisation des répertoires d’entrée pour la même approche.

### Deuxième approche : générer un fichier compilé distinct

Exécutez cette commande depuis la racine du projet :

```sh
go-intl compile -default en -format binary -out locales.intl ./locales
```

La commande compile les mêmes données JSON et motifs ICU dans `locales.intl`, un fichier de données binaires go-intl au format versionné contenant les instructions de message compilées. Écrivez le fichier `main.go` de l’application ainsi :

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

Après `go build .`, distribuez ensemble le binaire de l’application et `locales.intl`. Cet exemple recherche le fichier dans le répertoire de travail du processus. Après modification des traductions, régénérez `locales.intl` et rechargez le Catalog sans recompiler l’application. Le chargement valide la version du fichier, les longueurs, la somme de contrôle et la structure des instructions sans analyser de JSON ni de motifs ICU.

Pour distribuer uniquement le binaire de l’application, remplacez la lecture du fichier par `go:embed` et placez `locales.intl` à côté du fichier source Go correspondant :

```go
import _ "embed"

// compiledLocales stores the embedded precompiled catalog.
//go:embed locales.intl
var compiledLocales []byte

// Inside main:
catalog, err := intl.LoadCompiled(compiledLocales)
```

La modification d’un fichier intégré nécessite de recompiler l’application. `-format go` (par défaut) génère du code Go, tandis que `-format binary` génère un fichier de données distinct ; l’extension du fichier ne choisit pas le format. Les deux formats acceptent `-layout namespaces`. Les outils de compilation utilisant des sources définies en Go peuvent appeler `catalog.GenerateGo` ou `catalog.WriteCompiled` pour produire le fichier correspondant.

AOT réduit principalement le temps de démarrage et les allocations au démarrage ; le formatage des messages utilise le moteur existant. Alignez les versions du générateur et de la bibliothèque d’exécution, et régénérez les données si la version du format est incompatible. Le chargement dynamique reste disponible via `Source` et `New`.

### Performances AOT

Pour un fichier JSON unique de 19.35 MiB contenant 100 000 clés, AOT avec données Go a accéléré le chargement jusqu’à la première traduction de **6.45 à 7.33 fois** ; AOT avec fichier binaire l’a accéléré de **2.66 à 3.09 fois**. Chaque valeur est la moyenne de deux exécutions, avec dix nouveaux catalogues par cas et par exécution.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./assets/aot-benchmark.dark.svg"/>
  <source media="(prefers-color-scheme: light)" srcset="./assets/aot-benchmark.svg"/>
  <img src="./assets/aot-benchmark.svg" width="100%" alt="Durée du chargement jusqu’à la première traduction et allocations au démarrage pour JSON, AOT avec données Go et AOT avec fichier binaire, avec 100 000 clés"/>
</picture>

Le README sélectionne automatiquement le SVG clair ou sombre selon le thème de l’appareil.

Ces durées comprennent le chargement du catalogue et la première traduction, avec un cache de système de fichiers chaud. Elles excluent la compilation Go et le démarrage du processus, et ne représentent pas l’accélération du formatage d’une clé après échauffement. Consultez [PERFORMANCE.md](./PERFORMANCE.md#large-file-aot-first-translation) pour les mesures complètes et les commandes de reproduction.

## Exemples d’intégration exécutables

Les exemples clients se trouvent dans un module Go distinct afin de garder le cœur indépendant des frameworks d’interface. Les quatre exemples partagent une définition de messages en anglais et en espagnol et incluent des tests de vue sans interface graphique. Le module client nécessite Go 1.27.3 ou une version ultérieure.

```sh
cd examples/clients
go run ./bubbletea -locale es
go run ./fyne -locale es
go run ./mygo -locale es
go run ./nsgo -locale es
go test ./...
```

Exécutez l’exemple HTTP depuis la racine du dépôt avec `go test -run ExampleCatalog_Match -v`. Exécutez tous les tests du cœur et de la CLI avec `go test -race ./...`.

Le traducteur appelable comme une fonction et les conventions de message suivent le modèle de next-intl. L’extraction et la fusion des catalogues Go suivent le flux de travail familier aux utilisateurs de go-i18n. [Traductions next-intl](https://next-intl.dev/docs/usage/translations) · [go-i18n](https://github.com/nicksnyder/go-i18n)

## Compétence pour agents

Installez [go-intl-best-practice](skills/go-intl-best-practice/SKILL.md) pour apprendre à votre agent à utiliser go-intl.

[Codex Marketplace](https://developers.openai.com/plugins/build/plugins#add-a-marketplace-from-the-cli) :

```bash
codex plugin marketplace add Waterkyuu/go-intl
codex plugin add go-intl@go-intl
```

[Claude Code](https://code.claude.com/docs/en/plugins/create-marketplace) :

```bash
claude plugin marketplace add Waterkyuu/go-intl
claude plugin install go-intl@go-intl
```

## Contribuer

Pour signaler un bug, proposer un correctif ou mesurer les performances d’un changement, commencez par le [guide de contribution](CONTRIBUTING.md). Pour les questions liées à la communauté, consultez le [code de conduite](CODE_OF_CONDUCT.md). Pour signaler une vulnérabilité en privé, suivez la [politique de sécurité](SECURITY.md).

## Licence

go-intl est disponible sous [licence MIT](LICENSE). Les données CLDR générées sont soumises à la [licence Unicode v3](internal/cldrtext/LICENSE).
