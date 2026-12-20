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
- Date and time placeholders work by default. Zone fields use localized GMT offsets. For names, pass `intl.WithTimeZoneNames()` to `intl.New`, `intl.NewCompiled`, `intl.LoadCompiled` or the generated constructor. This also affects `Locale.Time`.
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

Date width constants are `intl.Short`, `intl.Medium`, `intl.Long`, and `intl.Full`. Date/Time require the second argument. An empty style uses Medium. Formatting preserves the location of the supplied `time.Time`. To use the user's time zone, first convert with `value.In(userLocation)`.

RelativeTime uses the elapsed duration between target and reference. A day is 24 hours, and a month is one twelfth of a 365-day year.

Use `locale.RightToLeft()` to select the UI layout direction.

## Display language names

In v0.3.0, import `github.com/waterkyuu/go-intl/display` for the name tables and `golang.org/x/text/language` for language tags. The first argument selects the UI language. The second is the language being named. With English loaded, this example returns `"French"`.

```go
name := display.LanguageName(catalog.Locale("en"), language.French)
```

## Check localized output on upgrade

The v0.3.0 formatters use Unicode CLDR 48.2. Review exact strings for dates, day periods, spacing, currency symbols, cardinal and ordinal plurals, lists and relative time. For example, `Currency(12.34, "CNY")` in `zh-CN` changed from `￥12.34` (U+FFE5) to `¥12.34` (U+00A5).

Test zone fields with a fixed instant and location. For an English full clock in `America/New_York` on January 2, 2026, expect `GMT-05:00` by default or `Eastern Standard Time` with `intl.WithTimeZoneNames()`. This option only changes zone fields. Remove any `intl.WithDateTime()` calls left over from development builds.
