package main

import (
	"bytes"
	"fmt"
	"strings"

	"golang.org/x/text/unicode/cldr"
)

// calendarSource holds inherited values only while building the runtime tables.
// Keys include the field width or context so partial locale overrides stay local.
type calendarSource map[string]string

// set skips alternate forms and explicit inheritance markers.
func (s calendarSource) set(key string, field *cldr.Common) {
	if text := field.Data(); field.Alt == "" && text != "" && text != "↑↑↑" {
		s[key] = text
	}
}

// overlay applies a child locale after its ancestors, including draft translations
// that the JSON distribution replaces with root placeholders such as M01.
func (s calendarSource) overlay(ldml *cldr.LDML) {
	if ldml == nil || ldml.Dates == nil {
		return
	}
	if zones := ldml.Dates.TimeZoneNames; zones != nil {
		for _, zone := range zones.Metazone {
			for _, names := range zone.Long {
				for _, name := range names.Standard {
					s.set("standard/"+zone.Type, name)
				}
				for _, name := range names.Daylight {
					s.set("daylight/"+zone.Type, name)
				}
			}
		}
	}
	if ldml.Dates.Calendars == nil {
		return
	}
	for _, cal := range ldml.Dates.Calendars.Calendar {
		if cal.Type == "gregorian" {
			s.calendar(cal)
		}
	}
}

// calendar extracts only the fields used by the four Gregorian widths.
func (s calendarSource) calendar(cal *cldr.Calendar) {
	if cal.DateFormats != nil {
		for _, width := range cal.DateFormats.DateFormatLength {
			for _, f := range width.DateFormat {
				for _, p := range f.Pattern {
					s.set("date/"+width.Type, &p.Common)
				}
			}
		}
	}
	if cal.TimeFormats != nil {
		for _, width := range cal.TimeFormats.TimeFormatLength {
			for _, f := range width.TimeFormat {
				for _, p := range f.Pattern {
					s.set("time/"+width.Type, &p.Common)
				}
			}
		}
	}
	if cal.Months != nil {
		for _, ctx := range cal.Months.MonthContext {
			if ctx.Type != "format" {
				continue
			}
			for _, w := range ctx.MonthWidth {
				for _, m := range w.Month {
					if m.Yeartype == "" {
						s.set("month/"+w.Type+"/"+m.Type, &m.Common)
					}
				}
			}
		}
	}
	if cal.Days != nil {
		for _, ctx := range cal.Days.DayContext {
			for _, w := range ctx.DayWidth {
				for _, d := range w.Day {
					s.set("day/"+ctx.Type+"/"+w.Type+"/"+d.Type, d)
				}
			}
		}
	}
	if cal.Eras != nil && cal.Eras.EraAbbr != nil {
		for _, era := range cal.Eras.EraAbbr.Era {
			s.set("era/"+era.Type, era)
		}
	}
	if cal.DayPeriods != nil {
		for _, ctx := range cal.DayPeriods.DayPeriodContext {
			if ctx.Type != "format" {
				continue
			}
			for _, w := range ctx.DayPeriodWidth {
				if w.Type != "abbreviated" {
					continue
				}
				for _, p := range w.DayPeriod {
					s.set("period/"+p.Type, p)
				}
			}
		}
	}
}

// readCalendars decodes the pinned Unicode XML release with CLDR parent overrides.
func readCalendars() (*cldr.CLDR, map[string]string, error) {
	data, err := download("cldr-common")
	if err != nil {
		return nil, nil, fmt.Errorf("download calendars: %w", err)
	}
	var decoder cldr.Decoder
	decoder.SetDirFilter("main", "supplemental")
	decoder.SetSectionFilter("dates")
	db, err := decoder.DecodeZip(bytes.NewReader(data))
	if err != nil {
		return nil, nil, fmt.Errorf("decode calendars: %w", err)
	}
	parents := make(map[string]string)
	for _, group := range db.Supplemental().ParentLocales.ParentLocale {
		for _, name := range strings.Fields(group.Locales) {
			parents[name] = group.Parent
		}
	}
	return db, parents, nil
}

// resolveCalendar applies the CLDR parent chain from root to the requested locale.
func resolveCalendar(db *cldr.CLDR, parents map[string]string, name string) calendarSource {
	if name == "root" {
		source := make(calendarSource)
		source.overlay(db.RawLDML(name))
		return source
	}
	parent := parents[name]
	if parent == "" {
		parent = "root"
		if i := strings.LastIndexByte(name, '_'); i >= 0 {
			parent = name[:i]
		}
	}
	source := resolveCalendar(db, parents, parent)
	source.overlay(db.RawLDML(name))
	return source
}
