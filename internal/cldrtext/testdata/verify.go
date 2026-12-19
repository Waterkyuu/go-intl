// Command verify cross-checks CLDR fixtures against unpacked
// CLDR JSON. It deliberately imports neither go-intl nor its XML generator.
package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// object is a subtree of an official CLDR JSON document.
type object = map[string]any

// field follows a required JSON path, failing on a schema change.
func field(value any, keys ...string) any {
	for _, key := range keys {
		node, ok := value.(object)
		if !ok || node[key] == nil {
			log.Fatalf("missing %s in %v", key, keys)
		}
		value = node[key]
	}
	return value
}

// document reads the unpacked package under the supplied directory.
func document(name string) object {
	b, err := os.ReadFile(filepath.Join(os.Args[1], name+".json"))
	if err != nil {
		log.Fatal(err)
	}
	var data object
	if err := json.Unmarshal(b, &data); err != nil {
		log.Fatal(err)
	}
	return data
}

// samples fixes the civil date, clock and zone facts used by the calendar fixtures.
var samples = []string{"2026-01-02T03:04:05-05:00", "2026-07-18T20:25:38-04:00"}

// fields recognizes only the tokens in the fixtures. Quoted words are literals.
var fields = regexp.MustCompile(`'[^']*'|M+|y+|c+|E+|d+|h+|H+|m+|s+|z+|[a-zA-Z]`)

// offsetFields preserves the sign, direction marks and suffix of a localized GMT offset.
var offsetFields = regexp.MustCompile(`HH?([:.]?)mm`)

// calendar holds the resolved fields for one locale in the published JSON.
type calendar struct {
	// dates contains the Gregorian patterns and labels.
	dates any
	// system names the locale's default decimal numbering system.
	system string
	// digits lists the ten symbols in order from zero to nine.
	digits []rune
	// tag selects time zone names when needed.
	tag string
	// zones holds the resolved location, metazone and GMT labels for this locale.
	zones any
}

// load reads independent published data for one locale.
func load(tag string, systems any) calendar {
	base := "main/" + tag + "/"
	dates := field(document(base+"ca-gregorian"), "main", tag, "dates", "calendars", "gregorian")
	system := field(document(base+"numbers"), "main", tag, "numbers", "defaultNumberingSystem").(string)
	digits := []rune(field(systems, system, "_digits").(string))
	if len(digits) != 10 {
		log.Fatal("invalid digits for ", tag)
	}
	zones := field(document(base+"timeZoneNames"), "main", tag, "dates", "timeZoneNames")
	return calendar{dates: dates, tag: tag, system: system, digits: digits, zones: zones}
}

// checkNewYork verifies the fixed metazone used by both instants.
func checkNewYork() {
	locations := field(document("supplemental/metaZones"), "supplemental", "metaZones", "metazoneInfo", "timezone")
	rules := field(locations, "America", "New_York").([]any)
	if len(rules) != 1 || field(rules[0], "usesMetazone", "_mzone") != "America_Eastern" {
		log.Fatal("review New York metazone intervals")
	}
}

// optionalName returns an empty string for an absent localized string.
func optionalName(value any, keys ...string) string {
	for _, key := range keys {
		node, _ := value.(object)
		value = node[key]
	}
	name, _ := value.(string)
	return name
}

// zone tries the city and metazone before rendering the negative whole-hour
// offset of the sample. The long form always pads hours and minutes.
func (c calendar) zone(width string, index int) string {
	season := []string{"standard", "daylight"}[index]
	if name := optionalName(c.zones, "zone", "America", "New_York", width, season); name != "" {
		return name
	}
	if name := optionalName(c.zones, "metazone", "America_Eastern", width, season); name != "" {
		return name
	}
	_, negative, ok := strings.Cut(field(c.zones, "hourFormat").(string), ";")
	if !ok || !offsetFields.MatchString(negative) {
		log.Fatal("unexpected offset format for ", c.tag)
	}
	hour := samples[index][20:22]
	replacement := hour[1:]
	if width == "long" {
		replacement = hour + "${1}00"
	}
	offset := offsetFields.ReplaceAllString(negative, replacement)
	return strings.ReplaceAll(field(c.zones, "gmtFormat").(string), "{0}", c.localize(offset))
}

// localize replaces decimal digits only in numeric pattern fields.
func (c calendar) localize(value string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return c.digits[r-'0']
		}
		return r
	}, value)
}

// flexible selects the day period at one of the two non-boundary sample times.
func (c calendar) flexible(index int) string {
	lang, _, _ := strings.Cut(c.tag, "-")
	rules := field(document("supplemental/dayPeriods"), "supplemental", "dayPeriodRuleSet", lang).(object)
	clock := samples[index][11:16]
	for name, rule := range rules {
		start, ok := rule.(object)["_from"].(string)
		if ok && start <= clock && clock < field(rule, "_before").(string) {
			return field(c.dates, "dayPeriods", "format", "abbreviated", name).(string)
		}
	}
	log.Fatal("unknown day period for ", c.tag)
	return ""
}

// render substitutes the two known instants into published patterns using a token table.
func (c calendar) render(kind, width string, index int) (string, string) {
	raw := field(c.dates, kind+"Formats", width)
	pattern, plain := raw.(string)
	month := []string{"1", "7"}[index]
	day := []string{"2", "18"}[index]
	weekday := []string{"fri", "sat"}[index]
	nums := map[string]string{
		"y":  "2026",
		"yy": "26",
		"M":  month,
		"MM": "0" + month,
		"d":  day,
		"dd": samples[index][8:10],
		"h":  []string{"3", "8"}[index],
		"hh": []string{"03", "08"}[index],
		"H":  []string{"3", "20"}[index],
		"HH": samples[index][11:13],
		"m":  []string{"4", "25"}[index],
		"mm": samples[index][14:16],
		"s":  []string{"5", "38"}[index],
		"ss": samples[index][17:19],
	}
	if !plain {
		pattern = field(raw, "_value").(string)
		if field(raw, "_numbers") != "M=romanlow" {
			log.Fatal("unknown numbering override for ", c.tag)
		}
		nums["M"] = []string{"i", "vii"}[index]
	}
	text := fields.ReplaceAllStringFunc(pattern, func(key string) string {
		if strings.HasPrefix(key, "'") {
			return strings.Trim(key, "'")
		}
		if value, ok := nums[key]; ok {
			return c.localize(value)
		}
		switch key {
		case "MMM":
			return field(c.dates, "months", "format", "abbreviated", month).(string)
		case "MMMM":
			return field(c.dates, "months", "format", "wide", month).(string)
		case "EEE":
			return field(c.dates, "days", "format", "abbreviated", weekday).(string)
		case "EEEE":
			return field(c.dates, "days", "format", "wide", weekday).(string)
		case "cccc":
			return field(c.dates, "days", "stand-alone", "wide", weekday).(string)
		case "G":
			return field(c.dates, "eras", "eraAbbr", "1").(string)
		case "a":
			return field(c.dates, "dayPeriods", "format", "abbreviated", []string{"am", "pm"}[index]).(string)
		case "B":
			return c.flexible(index)
		case "z", "zz", "zzz":
			return c.zone("short", index)
		case "zzzz":
			return c.zone("long", index)
		default:
			log.Fatalf("unknown field %q for %s", key, c.tag)
			return ""
		}
	})
	return pattern, text
}

// records reads a fixture with a known number of data rows.
func records(name string, count int) [][]string {
	data, err := os.ReadFile(filepath.Join("internal/cldrtext/testdata", name))
	if err != nil {
		log.Fatal(err)
	}
	rows, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if err != nil || len(rows) != count+1 {
		log.Fatalf("%s: %d rows, %v", name, len(rows), err)
	}
	return rows[1:]
}

// verifyRegions reconstructs every scriptless regional spelling that resolves
// to a published language-script-region locale without its own direct entry.
func verifyRegions(tags []string) {
	likely := field(document("supplemental/likelySubtags"), "supplemental", "likelySubtags").(object)
	pairs := make(map[string]string)
	for _, tag := range tags {
		parts := strings.Split(tag, "-")
		if len(parts) != 3 || len(parts[1]) != 4 || len(parts[2]) > 3 {
			continue
		}
		short := parts[0] + "-" + parts[2]
		if slices.Contains(tags, short) {
			continue
		}
		expanded, ok := likely[short].(string)
		if !ok {
			base := strings.Split(field(likely, parts[0]).(string), "-")
			expanded = base[0] + "-" + base[1] + "-" + parts[2]
		}
		if expanded == tag {
			pairs[short] = tag
		}
	}
	for _, row := range records("regions.csv", 24) {
		if len(row) != 2 || row[1] == "" || pairs[row[0]] != row[1] {
			log.Fatalf("unexpected regional mapping %q", row)
		}
		delete(pairs, row[0])
	}
	if len(pairs) != 0 {
		log.Fatalf("missing regional mappings %v", pairs)
	}
}

// verifyMatrices checks every published locale against the same two instants.
func verifyMatrices(systems any) {
	var tags []string
	for _, tag := range field(document("availableLocales"), "availableLocales", "full").([]any) {
		tags = append(tags, tag.(string))
	}
	slices.Sort(tags)
	dates, times := records("dates.csv", 766), records("times.csv", 766)
	if len(tags) != len(dates) {
		log.Fatalf("unexpected CLDR locale count %d", len(tags))
	}
	for i, tag := range tags {
		c := load(tag, systems)
		for kind, row := range map[string][]string{"date": dates[i], "time": times[i]} {
			if len(row) != 9 || row[0] != tag {
				log.Fatalf("expected eight %s answers for %s in row %d", kind, tag, i+2)
			}
			for j, want := range row[1:] {
				width := []string{"short", "medium", "long", "full"}[j%4]
				pattern, text := c.render(kind, width, j/4)
				if text != want {
					log.Fatalf(
						"%s %s %s %s (%s): fixture %q, CLDR %q",
						tag,
						samples[j/4],
						kind,
						width,
						pattern,
						want,
						text,
					)
				}
			}
		}
	}
	verifyRegions(tags)
}

// main verifies the frozen expectations and recounts agreement before the fixes.
func main() {
	printCurrency := len(os.Args) == 3 && os.Args[2] == "--print-currency"
	printNumeric := len(os.Args) == 4 && os.Args[2] == "--print-numeric"
	if len(os.Args) != 2 && !printCurrency && !printNumeric {
		log.Fatal(
			"usage: go run ./internal/cldrtext/testdata PATH_TO_MERGED_CLDR_PACKAGE [--print-currency | --print-numeric FILE]",
		)
	}
	systems := field(document("supplemental/numberingSystems"), "supplemental", "numberingSystems")
	if printCurrency {
		printMoney(systems)
		return
	}
	if printNumeric {
		verifyNumeric(systems, os.Args[3])
		return
	}
	verifyNumeric(systems, "")
	verifyMoney(systems)
	checkNewYork()
	verifyMatrices(systems)
	counts := map[string]int{}
	rootMonths := 0
	for _, row := range records("calendar.csv", 527) {
		c := load(row[0], systems)
		index := 0
		if row[1] == samples[1] {
			index = 1
		}
		pattern, text := c.render(row[2], row[3], index)
		status := "neither"
		switch text {
		case row[6]:
			status = "golocales"
		case row[7]:
			status = "intl"
		}
		if strings.Contains(text, "M01") || strings.Contains(text, "M07") {
			rootMonths++
		}
		if row[1] != samples[index] || row[4] != pattern || row[5] != c.system || row[6] == row[7] || row[8] != text ||
			row[9] != status {
			log.Fatalf("audit mismatch %v, CLDR gives %q", row[:4], text)
		}
		counts[status]++
	}
	fmt.Println("Verified 6,128 dates, 6,128 times and 24 regional mappings (384 cases).")
	fmt.Println("Verified 527 original differences. Pre-fix matches", counts)
	fmt.Println("Original differences with root month labels", rootMonths)
}
