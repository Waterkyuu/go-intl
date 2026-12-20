# Messages and Formatting

## Supported patterns

| Purpose | Pattern | Caller-supplied values |
| --- | --- | --- |
| Interpolation | `Hello, {name}!` | `intl.Values{"name": "Ada"}` |
| Boolean or enum selection | `{online, select, true {Online} other {Offline}}` | `intl.Values{"online": true}` |
| Cardinal plural | `{n, plural, =0 {Empty} one {# item} other {# items}}` | `intl.Values{"n": 2}` |
| Ordinal | `{n, selectordinal, one {#st} two {#nd} few {#rd} other {#th}}` | `intl.Values{"n": 3}`; these suffixes are for English |
| Offset | `{n, plural, offset:1 =1 {Just you} one {You and one guest} other {You and # guests}}` | `intl.Values{"n": 3}` |
| Number | `{n, number}` or `{n, number, integer}` | A numeric value |
| Percent | `{share, number, percent}` | A ratio, such as `0.25` for 25% |
| Date | `{when, date, long}` | `time.Time` |
| Time | `{when, time, short}` | `time.Time` |
| Literal syntax | `'{name}'` and `''` | Render `{name}` and one apostrophe, respectively |

- `select`, `plural`, and `selectordinal` each require an `other` branch. Branches can nest, and only the selected branch needs argument values.
- Plural categories follow the CLDR rules of the language supplying the message. Provide the categories needed for that language in the pattern.
- Exact selectors such as `=0` compare the original count. With an offset, category selection and `#` use the count minus the offset. Offsets are nonnegative integers.
- Pass Go numeric values for numbers and plurals, and `time.Time` values for dates and times.
- `{name}` converts its argument to text. Use `number` or a Locale helper for localized numeric formatting.
- Number patterns support no style, `integer`, or `percent`. Date/time patterns support no style, `short`, `medium`, `long`, or `full`. Use `Locale.Currency` for currency.

## Rich text uses string callbacks

For the pattern `Read <strong>{title}</strong>`, pass:

```go
text := t("link", intl.Values{
	"title": "Inbox",
	"strong": func(s string) string { return "**" + s + "**" },
})
```

A tag value is a non-nil `func(string) string`. It receives the rendered text inside the tag and returns its replacement. The final translation is an ordinary string; use contextual template escaping when rendering it as HTML.

## Standalone Locale helpers

These signatures are methods on a bound `intl.Locale`:

| Method | Behavior |
| --- | --- |
| `Number(value float64) string` | Round to at most three decimal places with ties to even |
| `Percent(ratio float64) string` | Round a ratio to a whole percentage with ties to even |
| `Currency(value float64, code string) (string, error)` | Format major units at the currency's standard precision with ties away from zero. Unknown codes return an error |
| `Date(value time.Time, style intl.DateStyle) string` | Format a date |
| `Time(value time.Time, style intl.DateStyle) string` | Format a time |
| `List(items []string) string` | Join items with long conjunction patterns, preserving each item verbatim |
| `RelativeTime(target, reference time.Time) string` | Describe relative time using elapsed duration |
| `RightToLeft() bool` | Determine layout direction from the selected language and script |

RelativeTime uses the elapsed duration between target and reference. A day is 24 hours, and a month is one twelfth of a 365-day year.

Use `locale.RightToLeft()` to select the UI layout direction.

## Display language names

For a language picker, import `github.com/waterkyuu/go-intl/display` and `golang.org/x/text/language`. Pass the UI locale first and the language to name second. With English loaded, this example returns `"French"`.

```go
name := display.LanguageName(catalog.Locale("en"), language.French)
```

## Format dates and times

Pass `intl.Short`, `intl.Medium`, `intl.Long` or `intl.Full` as the second argument to `locale.Date` and `locale.Time`. An empty style selects `intl.Medium`. Formatting preserves the location of the supplied `time.Time`. Convert the instant to the user's time zone before formatting it.

```go
local := when.In(userLocation)
date := locale.Date(local, intl.Long)
clock := locale.Time(local, intl.Full)
```

Zone fields in `locale.Time` and `{when, time, full}` use localized GMT offsets by default. To display localized zone names, construct the catalog with `intl.New("en", sources, intl.WithTimeZoneNames())`. For [compiled catalogs](aot.md#configure-a-compiled-catalog-at-load-time), pass the option at load time.
