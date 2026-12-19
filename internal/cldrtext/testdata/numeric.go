package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// natural parses a nonnegative operand from a published rule or sample.
func natural(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		log.Fatalf("invalid number %q", s)
	}
	return n
}

// sampleRange enumerates a Unicode example interval without losing its written scale.
func sampleRange(s string) []string {
	a, b, span := strings.Cut(s, "~")
	if !span {
		return []string{s}
	}
	_, fraction, _ := strings.Cut(a, ".")
	scale := len(fraction)
	first := natural(strings.ReplaceAll(a, ".", ""))
	last := natural(strings.ReplaceAll(b, ".", ""))
	if last < first || last-first > 1000 {
		log.Fatalf("unexpected sample range %s", s)
	}
	values := make([]string, 0, last-first+1)
	for i := first; i <= last; i++ {
		v := fmt.Sprintf("%0*d", scale+1, i)
		if scale > 0 {
			v = v[:len(v)-scale] + "." + v[len(v)-scale:]
		}
		values = append(values, v)
	}
	return values
}

// publishedSamples copies Unicode's answers without evaluating a rule. Compact notation is outside the API.
func publishedSamples() [][]string {
	rows := [][]string{{"locale", "type", "form", "samples"}}
	for _, kind := range []string{"cardinal", "ordinal"} {
		name := "plurals"
		if kind == "ordinal" {
			name = "ordinals"
		}
		data := field(document("supplemental/"+name), "supplemental", "plurals-type-"+kind).(object)
		for _, tag := range slices.Sorted(maps.Keys(data)) {
			rules := data[tag].(object)
			for _, key := range slices.Sorted(maps.Keys(rules)) {
				values := []string{}
				for _, group := range strings.Split(rules[key].(string), "@")[1:] {
					for _, s := range strings.Fields(group)[1:] {
						s = strings.TrimSuffix(s, ",")
						if s != "…" && !strings.Contains(s, "c") {
							values = append(values, sampleRange(s)...)
						}
					}
				}
				rows = append(
					rows,
					[]string{tag, kind, strings.TrimPrefix(key, "pluralRule-count-"), strings.Join(values, " ")},
				)
			}
		}
	}
	return rows
}

// integerTest interprets one CLDR relation on a positive plain integer.
func integerTest(text string, count int) bool {
	parts := strings.Fields(text)
	value := 0
	switch parts[0] {
	case "n", "i":
		value = count
	case "e", "c", "v", "w", "f", "t":
	default:
		log.Fatalf("unknown operand %s", parts[0])
	}
	if len(parts) == 5 && parts[1] == "%" {
		value %= natural(parts[2])
		parts = parts[2:]
	}
	if len(parts) != 3 || (parts[1] != "=" && parts[1] != "!=") {
		log.Fatal(text)
	}
	for _, item := range strings.Split(parts[2], ",") {
		a, b, span := strings.Cut(item, "..")
		if !span {
			b = a
		}
		if value >= natural(a) && value <= natural(b) {
			return parts[1] == "="
		}
	}
	return parts[1] == "!="
}

// integerCategory interprets the JSON clauses directly, independently of the Go compiler for plural rules.
func integerCategory(rules any, count int) string {
	for _, form := range []string{"zero", "one", "two", "few", "many"} {
		expr, _, _ := strings.Cut(optionalName(rules, "pluralRule-count-"+form), "@")
		if strings.TrimSpace(expr) == "" {
			continue
		}
		for _, group := range strings.Split(strings.TrimSpace(expr), " or ") {
			match := true
			for _, test := range strings.Split(group, " and ") {
				match = match && integerTest(test, count)
			}
			if match {
				return form
			}
		}
	}
	return "other"
}

// referenceNumbers uses explicit splits for the fixture magnitudes and the three published masks.
func referenceNumbers(numbers object, system string, systems any) []string {
	digits := field(systems, system, "_digits").(string)
	alphabet := []rune(digits)
	signs := field(numbers, "symbols-numberSystem-"+system)
	group := field(signs, "group").(string)
	minimum := natural(field(numbers, "minimumGroupingDigits").(string))
	localize := func(s string) string {
		return strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return alphabet[r-'0']
			}
			return r
		}, s)
	}
	render := func(kind, whole, fraction string, negative bool) string {
		pattern := field(numbers, kind+"Formats-numberSystem-"+system, "standard").(string)
		pos, neg, ok := strings.Cut(pattern, ";")
		if !ok {
			neg = "-" + pos
		}
		if negative {
			pos = neg
		}
		mask := "#,##0"
		if strings.Contains(pos, "#,##,##0") {
			mask = "#,##,##0"
		} else if !strings.Contains(pos, mask) {
			mask = "#,#0"
		}
		groups := map[string]map[string]string{
			"#,##0":    {"100": "100", "101": "101", "1234": "1|234", "12345": "12|345", "1234567": "1|234|567"},
			"#,##,##0": {"100": "100", "101": "101", "1234": "1|234", "12345": "12|345", "1234567": "12|34|567"},
			"#,#0":     {"100": "1|00", "101": "1|01", "1234": "12|34", "12345": "1|23|45", "1234567": "1|23|45|67"},
		}
		text := groups[mask][whole]
		if text == "" {
			log.Fatalf("unknown magnitude %s", whole)
		}
		if len(whole) < len(mask[strings.LastIndex(mask, ",")+1:])+minimum {
			text = whole
		}
		if kind == "decimal" {
			mask += ".###"
		}
		if !strings.Contains(pos, mask) {
			log.Fatal(pos)
		}
		text = strings.ReplaceAll(text, "|", group)
		if fraction != "" {
			text += field(signs, "decimal").(string) + fraction
		}
		return strings.NewReplacer(mask, localize(text), "-", field(signs, "minusSign").(string),
			"%", field(signs, "percentSign").(string)).Replace(pos)
	}
	return []string{digits, render("decimal", "100", "", false), render("decimal", "101", "", false),
		render("decimal", "1234", "5", false), render("decimal", "12345", "", false),
		render("decimal", "1234567", "875", false), render("decimal", "1234567", "875", true),
		render("percent", "1234567", "", false), render("percent", "1234567", "", true),
		field(signs, "nan").(string), field(signs, "infinity").(string)}
}

// numericRows freezes default systems and every alternate decimal system with published patterns.
func numericRows(systems any) [][]string {
	rows := [][]string{
		{
			"locale",
			"digits",
			"100",
			"101",
			"1234.5",
			"12345",
			"positive",
			"negative",
			"percent",
			"negativePercent",
			"nan",
			"infinity",
		},
	}
	for _, item := range field(document("availableLocales"), "availableLocales", "full").([]any) {
		tag := item.(string)
		doc := field(document("main/"+tag+"/numbers"), "main", tag, "numbers").(object)
		for _, key := range slices.Sorted(maps.Keys(doc)) {
			system, ok := strings.CutPrefix(key, "decimalFormats-numberSystem-")
			if !ok {
				continue
			}
			name := tag
			if system != doc["defaultNumberingSystem"] {
				name += "-u-nu-" + system
			}
			rows = append(rows, append([]string{name}, referenceNumbers(doc, system, systems)...))
		}
	}
	return rows
}

// relativeRows groups identical answers by input count and locale. No plural selection runs in the offline test.
func relativeRows() [][]string {
	cardinal := field(document("supplemental/plurals"), "supplemental", "plurals-type-cardinal").(object)
	parents := field(document("supplemental/parentLocales"), "supplemental", "parentLocales", "plurals")
	byAnswer := map[[4]string][]string{}
	for _, item := range field(document("availableLocales"), "availableLocales", "full").([]any) {
		tag := item.(string)
		lang, _, _ := strings.Cut(tag, "-")
		rules := cardinal[tag]
		if rules == nil {
			rules = cardinal[optionalName(parents, tag)]
		}
		if rules == nil {
			rules = cardinal[lang]
		}
		fields := field(document("main/"+tag+"/dateFields"), "main", tag, "dates", "fields")
		now := field(fields, "second", "relative-type-0").(string)
		key := [4]string{"second", "0", now, now}
		byAnswer[key] = append(byAnswer[key], tag)
		forms := [102]string{}
		for n := 1; n <= 101; n++ {
			forms[n] = integerCategory(rules, n)
		}
		for i, unit := range []string{"second", "minute", "hour", "day", "week", "month", "year"} {
			grouped := map[[2]string][]string{}
			for n := 1; n <= []int{59, 59, 23, 6, 4, 11, 101}[i]; n++ {
				pair := [2]string{}
				for j, dir := range []string{"past", "future"} {
					patterns := field(fields, unit, "relativeTime-type-"+dir)
					text := optionalName(patterns, "relativeTimePattern-count-"+forms[n])
					if text == "" {
						text = field(patterns, "relativeTimePattern-count-other").(string)
					}
					pair[j] = text
				}
				grouped[pair] = append(grouped[pair], strconv.Itoa(n))
			}
			for pair, counts := range grouped {
				k := [4]string{unit, strings.Join(counts, " "), pair[0], pair[1]}
				byAnswer[k] = append(byAnswer[k], tag)
			}
		}
	}
	rows := [][]string{{"locales", "unit", "counts", "past", "future"}}
	for key, tags := range byAnswer {
		rows = append(rows, append([]string{strings.Join(tags, " ")}, key[:]...))
	}
	slices.SortFunc(rows[1:], func(a, b []string) int { return slices.Compare(a, b) })
	return rows
}

// verifyNumeric prints a candidate CSV on request or compares all answers byte for byte.
func verifyNumeric(systems any, printName string) {
	for _, name := range []string{"plurals.csv", "numbers.csv", "relative.csv"} {
		if printName != "" && printName != name {
			continue
		}
		var rows [][]string
		switch name {
		case "plurals.csv":
			rows = publishedSamples()
		case "numbers.csv":
			rows = numericRows(systems)
		case "relative.csv":
			rows = relativeRows()
		}
		var buf bytes.Buffer
		if err := csv.NewWriter(&buf).WriteAll(rows); err != nil {
			log.Fatal(err)
		}
		if printName != "" {
			if _, err := os.Stdout.Write(buf.Bytes()); err != nil {
				log.Fatal(err)
			}
			return
		}
		saved, err := os.ReadFile(filepath.Join("internal/cldrtext/testdata", name))
		if err != nil || !bytes.Equal(saved, buf.Bytes()) {
			log.Fatalf("check %s: mismatch or read error %v", name, err)
		}
		fmt.Printf("Verified %s (%d rows).\n", name, len(rows)-1)
	}
	if printName != "" {
		log.Fatalf("unknown fixture %q", printName)
	}
}
