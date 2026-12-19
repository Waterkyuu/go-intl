package main

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/unicode/cldr"
)

// dateFields limits date programs to operations supported by Calendar.Date.
var dateFields = map[string]string{
	"y":    "year",
	"yy":   "shortYear",
	"M":    "month",
	"MM":   "paddedMonth",
	"MMM":  "shortMonth",
	"MMMM": "longMonth",
	"d":    "day",
	"dd":   "paddedDay",
	"EEE":  "shortWeekday",
	"EEEE": "longWeekday",
	"cccc": "standaloneWeekday",
	"G":    "era",
}

// clockFields limits clock programs to operations supported by Calendar.Time.
var clockFields = map[string]string{
	"H":    "hour24",
	"HH":   "paddedHour24",
	"h":    "hour12",
	"hh":   "paddedHour12",
	"m":    "minute",
	"mm":   "paddedMinute",
	"s":    "second",
	"ss":   "paddedSecond",
	"a":    "amPM",
	"B":    "flexPeriod",
	"z":    "shortZone",
	"zzz":  "shortZone",
	"zzzz": "fullZone",
}

// compilePattern decodes quoting once and folds adjacent literal bytes into a single operation.
func compilePattern(pattern string, fields map[string]string, literals *pool) (string, error) {
	if pattern == "" {
		return "", fmt.Errorf("empty calendar pattern")
	}
	ops := []string{}
	var text strings.Builder
	flush := func() {
		if text.Len() > 0 {
			ops = append(ops, "literal+"+strconv.Itoa(literals.add(quote(text.String()))))
			text.Reset()
		}
	}
	quoted := false
	for i := 0; i < len(pattern); {
		c := pattern[i]
		i++
		if c == '\'' {
			if i < len(pattern) && pattern[i] == '\'' {
				text.WriteByte(c)
				i++
			} else {
				quoted = !quoted
			}
			continue
		}
		letter := c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
		if quoted || !letter {
			text.WriteByte(c)
			continue
		}
		flush()
		start := i - 1
		for i < len(pattern) && pattern[i] == c {
			i++
		}
		op, ok := fields[pattern[start:i]]
		if !ok {
			return "", fmt.Errorf("unsupported field %q in %q", pattern[start:i], pattern)
		}
		ops = append(ops, op)
	}
	if quoted {
		return "", fmt.Errorf("unclosed quote in %q", pattern)
	}
	flush()
	return "{" + strings.Join(ops, ",") + "}", nil
}

// dayPeriodNames maps each hour of a flexible time pattern to a localized name.
func dayPeriodNames(db *cldr.CLDR, lang string, source calendarSource) ([]string, error) {
	hours := make([]string, 24)
	for _, set := range db.Supplemental().DayPeriodRuleSet {
		if set.Type != "" {
			continue
		}
		for _, group := range set.DayPeriodRules {
			if !slices.Contains(strings.Fields(group.Locales), lang) {
				continue
			}
			for _, r := range group.DayPeriodRule {
				if r.From == "" {
					continue
				}
				from, e1 := strconv.Atoi(strings.TrimSuffix(r.From, ":00"))
				end, e2 := strconv.Atoi(strings.TrimSuffix(r.Before, ":00"))
				if e1 != nil || e2 != nil || from < 0 || from >= end || end > 24 {
					return nil, fmt.Errorf("unsupported %s interval for %s", r.Type, lang)
				}
				for h := from; h < end; h++ {
					hours[h] = source["period/"+r.Type]
				}
			}
		}
	}
	if slices.Contains(hours, "") {
		return nil, fmt.Errorf("missing flexible periods for %s", lang)
	}
	return hours, nil
}

// dateRecord resolves CLDR name aliases before interning the labels.
func dateRecord(s calendarSource, indexes []string, labels *pool) (string, error) {
	months := []string{}
	for _, width := range []string{"abbreviated", "wide"} {
		values := make([]string, 12)
		for n := 1; n <= 12; n++ {
			key := strconv.Itoa(n)
			name := firstLabel(s["month/"+width+"/"+key], s["month/wide/"+key])
			// Root month names such as M01 are text, including the leading M.
			values[n-1] = name
		}
		if slices.Contains(values, "") {
			return "", fmt.Errorf("missing %s month", width)
		}
		months = append(months, "{"+labels.indices(values)+"}")
	}
	days := []string{}
	for _, path := range []string{"format/abbreviated", "format/wide", "stand-alone/wide"} {
		values := make([]string, 0, 7)
		for _, key := range []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"} {
			values = append(values, firstLabel(s["day/"+path+"/"+key], s["day/format/wide/"+key]))
		}
		if slices.Contains(values, "") {
			return "", fmt.Errorf("missing %s weekday", path)
		}
		days = append(days, "{"+labels.indices(values)+"}")
	}
	return fmt.Sprintf("{patterns:[4]uint16{%s},months:[2][12]uint16{%s},days:[3][7]uint16{%s},eras:[2]uint16{%s}}",
		strings.Join(indexes, ","), strings.Join(months, ","), strings.Join(days, ","),
		labels.indices([]string{s["era/0"], s["era/1"]})), nil
}

// firstLabel resolves the CLDR root aliases for abbreviated and stand-alone names.
func firstLabel(value, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}

// calendarLocales applies CLDR likely scripts to parent overrides and
// indexes regional calendars under both full and scriptless tags.
func calendarLocales(db *cldr.CLDR, parents map[string]string) map[string]string {
	scripts := make(map[string]string)
	for _, rule := range db.Supplemental().LikelySubtags.LikelySubtag {
		_, rest, _ := strings.Cut(rule.To, "_")
		script, _, _ := strings.Cut(rest, "_")
		scripts[rule.From] = script
	}
	locales := make(map[string]string)
	for _, name := range db.Locales() {
		parts := strings.Split(name, "_")
		// BCP 47 variants are lowercase in language.Tag, uppercase in CLDR XML.
		for i, part := range parts {
			if len(part) >= 5 {
				parts[i] = strings.ToLower(part)
			}
		}
		locales[strings.Join(parts, "-")] = name
		// A non-default script such as zh-Latn inherits from root unless
		// CLDR specifies an explicit parent.
		if len(parts) == 2 && len(parts[1]) == 4 && parents[name] == "" {
			if likely := scripts[parts[0]]; likely != "" && likely != parts[1] {
				parents[name] = "root"
			}
		}
		if len(parts) != 3 || len(parts[1]) != 4 || len(parts[2]) > 3 {
			continue
		}
		lang, script, region := parts[0], parts[1], parts[2]
		likely := scripts[lang+"_"+region]
		if likely == "" {
			likely = scripts[lang]
		}
		tag := lang + "-" + region
		// Explicit regional data takes priority regardless of iteration order.
		if script == likely && locales[tag] == "" {
			locales[tag] = name
		}
	}
	return locales
}

// writeCalendars creates immutable programs and separate date, clock and time zone indexes.
func writeCalendars(out *bytes.Buffer) error {
	db, parents, zones, err := readCalendars()
	if err != nil {
		return err
	}
	locales := calendarLocales(db, parents)
	tags := slices.Sorted(maps.Keys(locales))
	digits := make(map[string][]rune)
	for _, system := range db.Supplemental().NumberingSystems.NumberingSystem {
		digits[system.Id] = []rune(system.Digits)
	}
	zeros := make([]string, len(tags))
	var labels, dates, clocks, periods, programs, literals pool
	dateIDs, clockIDs := make([]string, len(tags)), make([]string, len(tags))
	for i, tag := range tags {
		source := resolveCalendar(db, parents, locales[tag])
		zero, err := decimalZero(digits[source["digits"]])
		if err != nil {
			return fmt.Errorf("%s numbering system %s: %w", tag, source["digits"], err)
		}
		zeros[i] = strconv.Itoa(int(zero))
		indexes := make([]string, 0, 8)
		flexible := false
		for _, kind := range []string{"date/", "time/"} {
			fields := dateFields
			if kind == "time/" {
				fields = clockFields
			}
			// Keep the same order as the AOT message width field.
			for _, width := range []string{"medium", "short", "long", "full"} {
				selected := fields
				switch override := source["numbers/"+kind+width]; override {
				case "":
				case "M=romanlow":
					selected = maps.Clone(fields)
					selected["M"] = "romanMonth"
				default:
					return fmt.Errorf("%s %s%s: unsupported numbering override %q", tag, kind, width, override)
				}
				program, err := compilePattern(source[kind+width], selected, &literals)
				if err != nil {
					return fmt.Errorf("%s %s%s: %w", tag, kind, width, err)
				}
				flexible = flexible || strings.Contains(program, "flexPeriod")
				indexes = append(indexes, strconv.Itoa(programs.add(program)))
			}
		}
		date, err := dateRecord(source, indexes[:4], &labels)
		if err != nil {
			return fmt.Errorf("calendar %s: %w", tag, err)
		}
		dateIDs[i] = strconv.Itoa(dates.add(date))
		period := -1
		if flexible {
			lang, _, _ := strings.Cut(tag, "-")
			hours, err := dayPeriodNames(db, lang, source)
			if err != nil {
				return err
			}
			for h, name := range hours {
				hours[h] = quote(name)
			}
			period = periods.add("{" + strings.Join(hours, ",") + "}")
		}
		am, pm := source["period/am"], source["period/pm"]
		// Preserve the public English spelling used in existing messages.
		if tag == "en" || strings.HasPrefix(tag, "en-") {
			am, pm = "am", "pm"
		}
		clockIDs[i] = strconv.Itoa(clocks.add(fmt.Sprintf(
			"{patterns:[4]uint16{%s},period:%d,halfDay:[2]string{%s,%s}}",
			strings.Join(indexes[4:], ","), period, quote(am), quote(pm),
		)))
		if err := zones.add(source); err != nil {
			return fmt.Errorf("zone %s: %w", tag, err)
		}
		tags[i] = quote(tag)
	}
	if max(len(tags), len(programs.literals), len(labels.literals), len(dates.literals), len(clocks.literals)) > 1<<16 {
		return fmt.Errorf("calendar data exceeds uint16 index width")
	}
	out.WriteString(
		"\n// Calendar data © 2019-2025 Unicode, Inc. Licensed under the Unicode License v3. See LICENSE.\n",
	)
	writeArray(out, "calendarTags", "string", tags)
	writePacked(out, "calendarZeros", "rune", zeros)
	writeArray(out, "calendarPrograms", "[]field", programs.literals)
	writeArray(out, "calendarLiterals", "string", literals.literals)
	labels.writeText(out, "calendar")
	writePacked(out, "dateRows", "uint16", dateIDs)
	writeArray(out, "dateFormats", "dateFormat", dates.literals)
	writePacked(out, "clockRows", "uint16", clockIDs)
	writeArray(out, "clockFormats", "clockFormat", clocks.literals)
	writeArray(out, "dayPeriods", "[24]string", periods.literals)
	return zones.write(out)
}

// decimalZero validates the compact representation used by the numeric fields.
func decimalZero(digits []rune) (rune, error) {
	if len(digits) != 10 {
		return 0, fmt.Errorf("expected ten decimal digits")
	}
	for i, digit := range digits {
		if digit != digits[0]+rune(i) {
			return 0, fmt.Errorf("non-consecutive digits %q", string(digits))
		}
	}
	return digits[0], nil
}

// indices interns text and returns the IDs as a generated initializer.
func (p *pool) indices(values []string) string {
	ids := make([]string, len(values))
	for i, value := range values {
		ids[i] = strconv.Itoa(p.add(value))
	}
	return strings.Join(ids, ",")
}

// writeText replaces string headers with offsets into one shared UTF-8 string.
func (p *pool) writeText(out *bytes.Buffer, name string) {
	offsets := []string{"0"}
	var text strings.Builder
	for _, s := range p.literals {
		text.WriteString(s)
		offsets = append(offsets, strconv.Itoa(text.Len()))
	}
	fmt.Fprintf(out, "\n// %sText stores deduplicated UTF-8 labels indexed by %sOffsets.\n", name, name)
	fmt.Fprintf(out, "const %sText = %s\n", name, quote(text.String()))
	writePacked(out, name+"Offsets", "uint32", offsets)
}

// writePacked groups small integer entries to keep the generated source compact.
func writePacked(out *bytes.Buffer, name, kind string, items []string) {
	lines := []string{}
	for group := range slices.Chunk(items, 12) {
		lines = append(lines, strings.Join(group, ","))
	}
	writeArray(out, name, kind, lines)
}
