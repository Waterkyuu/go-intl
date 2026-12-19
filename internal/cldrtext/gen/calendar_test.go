package main

import (
	"fmt"
	"slices"
	"testing"
)

// TestCompilePattern locks down escaping, legacy short years and generator failures.
func TestCompilePattern(t *testing.T) {
	var literals pool
	program, err := compilePattern("d 'o''clock' MMMM y", dateFields, true, &literals)
	if err != nil {
		t.Fatal(err)
	}
	if program != "{day,literal+0,longMonth,literal+1,shortYear}" ||
		!slices.Equal(literals.literals, []string{`" o'clock "`, `" "`}) {
		t.Fatalf("compiled %s with %q", program, literals.literals)
	}
	for _, pattern := range []string{"", "y 'open", "QQQ", "yyyyy", "HH:mm"} {
		if _, err := compilePattern(pattern, dateFields, false, &literals); err == nil {
			t.Errorf("accepted pattern %q", pattern)
		}
	}
	if _, err := compilePattern("MMM d", clockFields, false, &literals); err == nil {
		t.Fatal("clock accepted a date field")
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
