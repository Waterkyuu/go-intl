package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"

	"golang.org/x/text/unicode/cldr"
)

// calendarSource holds inherited values only while building the runtime tables.
// Keys include the field width or context so partial locale overrides stay local.
type calendarSource map[string]string

// set uses the contributed-or-better threshold of the published CLDR JSON.
func (s calendarSource) set(key string, field *cldr.Common) bool {
	if field.Draft == "unconfirmed" || field.Draft == "provisional" {
		return false
	}
	if text := field.Data(); field.Alt == "" && text != "" && text != "↑↑↑" {
		// An empty override blocks the parent value, unlike an inheritance marker.
		if text == "∅∅∅" {
			delete(s, key)
			return false
		}
		s[key] = text
		return true
	}
	return false
}

// overlay applies a child locale after its ancestors.
func (s calendarSource) overlay(ldml *cldr.LDML) {
	if ldml == nil {
		return
	}
	if ldml.Numbers != nil {
		for _, system := range ldml.Numbers.DefaultNumberingSystem {
			s.set("digits", system)
		}
	}
	if ldml.Dates == nil {
		return
	}
	if zones := ldml.Dates.TimeZoneNames; zones != nil {
		for _, value := range zones.HourFormat {
			s.set("offset", value)
		}
		for _, value := range zones.GmtFormat {
			s.set("gmt", value)
		}
		for _, value := range zones.GmtZeroFormat {
			s.set("zero", value)
		}
		for _, zone := range zones.Metazone {
			for _, names := range zone.Short {
				for _, name := range names.Standard {
					s.set("short/standard/"+zone.Type, name)
				}
				for _, name := range names.Daylight {
					s.set("short/daylight/"+zone.Type, name)
				}
			}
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
					if s.set("date/"+width.Type, &p.Common) {
						s["numbers/date/"+width.Type] = p.Numbers
					}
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
func readCalendars() (*cldr.CLDR, map[string]string, *zoneTable, error) {
	data, err := download("cldr-common")
	if err != nil {
		return nil, nil, nil, fmt.Errorf("download calendars: %w", err)
	}
	var decoder cldr.Decoder
	decoder.SetDirFilter("main", "supplemental")
	decoder.SetSectionFilter("dates", "numbers")
	db, err := decoder.DecodeZip(bytes.NewReader(data))
	if err != nil {
		return nil, nil, nil, fmt.Errorf("decode calendars: %w", err)
	}
	// x/text flattens multiple parentLocales elements, which would apply
	// collation-only parents to dates (for example yue-Hant to zh-Hant).
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, nil, nil, fmt.Errorf("open CLDR archive: %w", err)
	}
	file, err := archive.Open("common/supplemental/supplementalData.xml")
	if err != nil {
		return nil, nil, nil, fmt.Errorf("open CLDR parents: %w", err)
	}
	defer func() { _ = file.Close() }()
	parents, err := calendarParents(xml.NewDecoder(file))
	if err != nil {
		return nil, nil, nil, fmt.Errorf("decode CLDR parents: %w", err)
	}
	// The nonlikelyScript rule also applies to scripts omitted from the
	// explicit list, such as Latin-script Chinese.
	scripts := make(map[string]string)
	for _, likely := range db.Supplemental().LikelySubtags.LikelySubtag {
		if strings.Contains(likely.From, "_") {
			continue
		}
		_, tail, _ := strings.Cut(likely.To, "_")
		script, _, _ := strings.Cut(tail, "_")
		scripts[likely.From] = script
	}
	for _, name := range db.Locales() {
		base, suffix, _ := strings.Cut(name, "_")
		if len(suffix) == 4 && parents[name] == "" && scripts[base] != "" && scripts[base] != suffix {
			parents[name] = "root"
		}
	}
	// x/text's BCP47 accessor returns nil. Decode the timezone file directly.
	zones, err := archive.Open("common/bcp47/timezone.xml")
	if err != nil {
		return nil, nil, nil, fmt.Errorf("open CLDR zone aliases: %w", err)
	}
	defer func() { _ = zones.Close() }()
	var aliases cldr.LDMLBCP47
	if err := xml.NewDecoder(zones).Decode(&aliases); err != nil {
		return nil, nil, nil, fmt.Errorf("decode CLDR zone aliases: %w", err)
	}
	return db, parents, newZoneTable(db, &aliases), nil
}

// calendarParents keeps only inheritance rules that apply to all components.
func calendarParents(decoder *xml.Decoder) (map[string]string, error) {
	var doc struct {
		// Groups separates general inheritance from component overrides.
		Groups []struct {
			// Component is empty for general rules.
			Component string `xml:"component,attr"`
			// Rules assigns each group of locales to its parent.
			Rules []struct {
				// Parent is the locale inherited by all listed children.
				Parent string `xml:"parent,attr"`
				// Locales is the space-separated set of children.
				Locales string `xml:"locales,attr"`
			} `xml:"parentLocale"`
		} `xml:"parentLocales"`
	}
	if err := decoder.Decode(&doc); err != nil {
		return nil, err
	}
	parents := make(map[string]string)
	for _, group := range doc.Groups {
		if group.Component != "" {
			continue
		}
		for _, rule := range group.Rules {
			for _, name := range strings.Fields(rule.Locales) {
				parents[name] = rule.Parent
			}
		}
	}
	return parents, nil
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
