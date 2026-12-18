// Search and sharing copy is independent of the headings, sidebar and homepage cards.
export const guideSeo: Record<
  string,
  { title: string; description: string; keywords: string[] } | undefined
> = {
  "guides/get-started": {
    title: "Go i18n tutorial for a bilingual app | go-intl",
    description:
      "Add internationalization to a Go app in one file. Translate a greeting, handle plurals and fall back to English when a French translation is missing.",
    keywords: [
      "Golang i18n tutorial",
      "Go localization",
      "translation catalog",
      "Simple Go i18n library",
    ],
  },
  "guides/catalogs": {
    title: "Go translation files in JSON, YAML, TOML and CSV | go-intl",
    description:
      "Compare four translation file formats, load messages from disk or embed them in a Go binary with go:embed. See how to define the same messages in Go maps.",
    keywords: [
      "Go translation files",
      "i18n catalogs",
      "go:embed",
      "Go translation library",
    ],
  },
  "guides/namespaces": {
    title: "Organize Go translations with namespaces | go-intl",
    description:
      "Split a locale file into smaller files by feature. Load translations from language directories and scope message keys to a namespace in Go.",
    keywords: ["translation namespaces", "Go i18n", "scoped translators"],
  },
  "guides/locales": {
    title: "Accept-Language and locale fallback in Go | go-intl",
    description:
      "Match HTTP Accept-Language preferences to supported locales, configure fallback languages and distinguish missing translations from empty strings in Go.",
    keywords: ["Go Accept-Language", "language negotiation", "locale fallback"],
  },
  "guides/messages": {
    title: "Pluralization and ICU-style messages in Go | go-intl",
    description:
      "Write translations with named placeholders, plural rules and ordinals. Run Go examples of ICU-style message patterns for counts, dates and rich text.",
    keywords: ["Go pluralization", "ICU-style messages", "interpolation"],
  },
  "guides/formatting": {
    title: "Go locale formatting for numbers, currency and dates | go-intl",
    description:
      "Format prices, percentages, dates and relative times for a selected locale in Go. Display lists and language names and detect text direction.",
    keywords: ["Go currency formatting", "localized dates", "relative time"],
  },
  "guides/aot": {
    title: "Compile Go translations ahead of time | go-intl",
    description:
      "Compile translation files during your Go build. Generate Go source, embed a binary catalog or load compiled translations from disk with go-intl.",
    keywords: ["Go i18n", "ahead-of-time compilation", "binary catalogs"],
  },
  "guides/cli": {
    title: "Go i18n CLI for translation checks and extraction | go-intl",
    description:
      "Use the go-intl CLI to extract messages from Go source, detect missing keys and mismatched arguments in CI, merge translations and compile catalogs.",
    keywords: ["Go i18n CLI", "translation extraction", "catalog validation"],
  },
  "guides/integrations": {
    title: "Go i18n for HTTP servers and desktop apps | go-intl",
    description:
      "Localize Go HTTP responses with Accept-Language, switch languages in a running client and serve translated text from a Wails backend.",
    keywords: [
      "Go HTTP localization",
      "Wails i18n",
      "language switching",
      "Go i18n framework",
    ],
  },
  "guides/performance": {
    title: "go-intl vs go-i18n benchmarks for Go localization",
    description:
      "Compare go-intl and go-i18n in 13 benchmarks. See time and allocations for Go translation lookups, interpolation and plurals, then run the tests locally.",
    keywords: [
      "go-intl vs go-i18n",
      "Go i18n benchmarks",
      "go-i18n alternative",
      "Fast Go i18n library",
    ],
  },
};
