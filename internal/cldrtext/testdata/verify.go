// Command verify cross-checks the two fixed New York samples against unpacked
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

// samples fixes the independent civil date, clock and zone facts used by both CSV files.
var samples = []string{"2026-01-02T03:04:05-05:00", "2026-07-18T20:25:38-04:00"}

// fields recognizes only the tokens in the two fixtures. Quoted words are literals.
var fields = regexp.MustCompile(`'[^']*'|M+|y+|c+|E+|d+|m+|s+|z+|[a-zA-Z]`)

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
	return calendar{dates: dates, tag: tag, system: system, digits: digits}
}

// zone selects the specific name for the fixture's winter or summer instant.
func (c calendar) zone(width string, index int) string {
	zones := field(document("main/"+c.tag+"/timeZoneNames"), "main", c.tag, "dates", "timeZoneNames")
	locations := field(document("supplemental/metaZones"), "supplemental", "metaZones", "metazoneInfo", "timezone")
	rules := field(locations, "America", "New_York").([]any)
	if len(rules) != 1 {
		log.Fatal("review New York metazone intervals")
	}
	meta := field(rules[0], "usesMetazone", "_mzone").(string)
	names := field(zones, "metazone", meta).(object)
	if names[width] != nil {
		return field(names, width, []string{"standard", "daylight"}[index]).(string)
	}
	// Missing short names in these samples use whole-hour localized GMT offsets.
	if width != "short" || field(zones, "hourFormat") != "+HH:mm;-HH:mm" || c.system != "latn" {
		log.Fatal("unexpected offset format for ", c.tag)
	}
	return strings.ReplaceAll(field(zones, "gmtFormat").(string), "{0}", []string{"-5", "-4"}[index])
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
		"mm": samples[index][14:16],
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
			return strings.Map(func(r rune) rune {
				if r >= '0' && r <= '9' {
					return c.digits[r-'0']
				}
				return r
			}, value)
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
		case "z":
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

// main verifies the frozen expectations and recounts agreement before the fixes.
func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: go run ./internal/cldrtext/testdata PATH_TO_MERGED_CLDR_PACKAGE")
	}
	systems := field(document("supplemental/numberingSystems"), "supplemental", "numberingSystems")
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
	for _, row := range records("dates.csv", 766) {
		c := load(row[0], systems)
		for i, want := range row[1:] {
			_, text := c.render("date", []string{"short", "medium", "long", "full"}[i%4], i/4)
			if text != want {
				log.Fatalf("date mismatch %s column %d: %q, CLDR gives %q", row[0], i+2, want, text)
			}
		}
	}
	fmt.Println("Verified 6,128 dates and 527 original differences. Pre-fix matches", counts)
	fmt.Println("Original differences with root month labels", rootMonths)
}
