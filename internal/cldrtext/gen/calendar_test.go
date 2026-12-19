package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// TestCompilePattern keeps literal escaping and the distinction between y and yy.
func TestCompilePattern(t *testing.T) {
	var literals pool
	program, err := compilePattern("d 'o''clock' MMMM y yy", dateFields, &literals)
	if err != nil {
		t.Fatal(err)
	}
	if program != "{day,literal+0,longMonth,literal+1,year,literal+1,shortYear}" ||
		!slices.Equal(literals.literals, []string{`" o'clock "`, `" "`}) {
		t.Fatalf("compiled %s with %q", program, literals.literals)
	}
	for _, pattern := range []string{"", "y 'open", "QQQ", "yyyyy", "HH:mm"} {
		if _, err := compilePattern(pattern, dateFields, &literals); err == nil {
			t.Errorf("accepted pattern %q", pattern)
		}
	}
	if _, err := compilePattern("MMM d", clockFields, &literals); err == nil {
		t.Fatal("clock accepted a date field")
	}
}

// TestCalendarParents prevents collation inheritance from overriding date formats.
func TestCalendarParents(t *testing.T) {
	data := `<supplementalData>
		<parentLocales><parentLocale parent="root" locales="zh_Hant yue_Hans"/></parentLocales>
		<parentLocales component="collations"><parentLocale parent="zh_Hant" locales="yue yue_Hant"/></parentLocales>
	</supplementalData>`
	parents, err := calendarParents(xml.NewDecoder(strings.NewReader(data)))
	if err != nil {
		t.Fatal(err)
	}
	if len(parents) != 2 || parents["zh_Hant"] != "root" || parents["yue_Hans"] != "root" {
		t.Fatalf("unexpected calendar parents %v", parents)
	}
}

// TestDateRecordMissingMonths rejects incomplete calendars even with valid weekdays.
func TestDateRecordMissingMonths(t *testing.T) {
	source := calendarSource{}
	for _, key := range []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"} {
		source["day/format/wide/"+key] = key
	}
	var labels pool
	if _, err := dateRecord(source, []string{"0", "1", "2", "3"}, &labels); err == nil {
		t.Fatal("missing months accepted")
	}
}

// TestSplitNames verifies that arbitrary scripts and missing labels survive interning.
func TestSplitNames(t *testing.T) {
	names := []string{"", "Eastern Standard Time", "Eastern Daylight Time", "北美东部标准时间", "北美东部夏令时间"}
	parts, pairs := splitNames(names)
	for i, pair := range pairs {
		var prefix, suffix int
		if _, err := fmt.Sscanf(pair, "{%d,%d}", &prefix, &suffix); err != nil {
			t.Fatal(err)
		}
		if got := parts.literals[prefix] + parts.literals[suffix]; got != names[i] {
			t.Fatalf("got %q, want %q", got, names[i])
		}
	}
}

// TestJoinFragments checks containment, overlapping UTF-8 boundaries and deterministic ordering.
func TestJoinFragments(t *testing.T) {
	parts := []string{"", "夜間時間", "時間帯", "帯域", "間時", "UTC", "UTC"}
	got := joinFragments(parts)
	if !strings.Contains(got, "夜間時間帯域") || strings.Count(got, "UTC") != 1 {
		t.Fatalf("unexpected packing %q", got)
	}
	for _, part := range parts {
		if !strings.Contains(got, part) {
			t.Fatalf("lost %q in %q", part, got)
		}
	}
	if again := joinFragments(parts); again != got {
		t.Fatalf("second packing changed to %q", again)
	}
}

// TestZoneSpanLimits protects the eight-bit fragment length from silent truncation.
func TestZoneSpanLimits(t *testing.T) {
	var buf bytes.Buffer
	if err := writeZoneText(&buf, []string{strings.Repeat("x", 255)}); err != nil {
		t.Fatal(err)
	}
	if err := writeZoneText(&buf, []string{strings.Repeat("x", 256)}); err == nil {
		t.Fatal("accepted an overflowing span")
	}
}
