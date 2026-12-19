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

// zoneTable builds a dense locale by metazone matrix of name IDs.
type zoneTable struct {
	// locations lists sorted IANA locations for binary search.
	locations []string
	// offsets maps each location to adjacent standard and daylight entries.
	offsets []string
	// ids interns current metazones in location order.
	ids pool
	// names deduplicates names across all languages.
	names pool
	// rows reuses entire translations across regional variants.
	rows pool
	// locales maps each calendar to its shared row.
	locales []string
	// shortRows shares short zone names without duplicating long translations.
	shortRows pool
	// shortLocales selects one short name row per calendar.
	shortLocales []string
	// offsetsByLocale indexes the localized GMT fallback patterns.
	offsetsByLocale []string
	// formats interns GMT wrappers and signed hour patterns.
	formats pool
}

// newZoneTable retains the current CLDR mapping for each IANA location.
func newZoneTable(db *cldr.CLDR, aliases *cldr.LDMLBCP47) *zoneTable {
	zones := make(map[string]string)
	for _, zone := range db.Supplemental().MetaZones.MetazoneInfo.Timezone {
		for _, rule := range zone.UsesMetazone {
			if rule.To == "" {
				zones[zone.Type] = rule.Mzone
			}
		}
	}
	// The first ID in each CLDR tz alias list is the canonical CLDR ID.
	// Share its metazone index so an alias needs no second lookup at runtime.
	for _, keyword := range aliases.Keyword {
		for _, key := range keyword.Key {
			if key.Name != "tz" {
				continue
			}
			for _, entry := range key.Type {
				ids := strings.Fields(entry.Alias)
				if len(ids) < 2 || zones[ids[0]] == "" {
					continue
				}
				for _, alias := range ids[1:] {
					zones[alias] = zones[ids[0]]
				}
			}
		}
	}
	table := &zoneTable{locations: slices.Sorted(maps.Keys(zones))}
	for i, name := range table.locations {
		table.offsets = append(table.offsets, strconv.Itoa(2*table.ids.add(zones[name])))
		table.locations[i] = quote(name)
	}
	return table
}

// add appends one row with adjacent standard and daylight IDs for each zone.
func (z *zoneTable) add(source calendarSource) error {
	row := func(prefix string, rows *pool) string {
		names := make([]string, 0, 2*len(z.ids.literals))
		for _, id := range z.ids.literals {
			names = append(names, source[prefix+"standard/"+id], source[prefix+"daylight/"+id])
		}
		return strconv.Itoa(rows.add("{" + z.names.indices(names) + "}"))
	}
	z.locales = append(z.locales, row("", &z.rows))
	z.shortLocales = append(z.shortLocales, row("short/", &z.shortRows))
	pre, post, ok := strings.Cut(source["gmt"], "{0}")
	signs := strings.Split(source["offset"], ";")
	if !ok || len(signs) != 2 || source["zero"] == "" {
		return fmt.Errorf("invalid GMT or offset pattern")
	}
	for i, pattern := range signs {
		sign, rest, found := strings.Cut(pattern, "H")
		sep, end, minutes := strings.Cut(strings.TrimPrefix(rest, "H"), "mm")
		if !found || !minutes {
			return fmt.Errorf("unsupported hour pattern %q", pattern)
		}
		signs[i] = "{" + quote(pre+sign) + "," + quote(sep) + "," + quote(end+post) + "}"
	}
	format := "{" + quote(source["zero"]) + ",[2][3]string{" + strings.Join(signs, ",") + "}}"
	z.offsetsByLocale = append(z.offsetsByLocale, strconv.Itoa(z.formats.add(format)))
	return nil
}

// splitNames chooses a shared prefix and suffix per name at generation time.
// Each lookup then needs only two slices, without decompression or a shared cache.
func splitNames(names []string) (pool, []string) {
	frequencies := make(map[string]int)
	for _, name := range names {
		for i := range name {
			frequencies[name[:i]]++
			frequencies[name[i:]]++
		}
	}
	var parts pool
	pairs := make([]string, len(names))
	for n, name := range names {
		best, cost := 0, float64(len(name)+4)
		for i := range name {
			if i == 0 {
				continue
			}
			size := float64(i+4)/float64(frequencies[name[:i]]) + float64(len(name)-i+4)/float64(frequencies[name[i:]])
			if size < cost {
				best, cost = i, size
			}
		}
		pairs[n] = "{" + parts.indices([]string{name[:best], name[best:]}) + "}"
	}
	return parts, pairs
}

// write emits compact immutable lookup tables without a runtime decompressor.
func (z *zoneTable) write(out *bytes.Buffer) error {
	parts, pairs := splitNames(z.names.literals)
	if len(z.locations) == 0 || max(len(parts.literals), len(pairs), len(z.rows.literals)) > 1<<16 {
		return fmt.Errorf("invalid zone table size")
	}
	writeArray(out, "locations", "string", z.locations)
	writePacked(out, "zoneIndexes", "uint16", z.offsets)
	writePacked(out, "zoneRows", "uint16", z.locales)
	writeArray(out, "zoneNames", fmt.Sprintf("[%d]uint16", 2*len(z.ids.literals)), z.rows.literals)
	writePacked(out, "shortZoneRows", "uint16", z.shortLocales)
	writeArray(out, "shortZoneNames", fmt.Sprintf("[%d]uint16", 2*len(z.ids.literals)), z.shortRows.literals)
	writePacked(out, "gmtRows", "uint16", z.offsetsByLocale)
	writeArray(out, "gmtFormats", "gmtFormat", z.formats.literals)
	writePacked(out, "zoneParts", "[2]uint16", pairs)
	parts.writeText(out, "zone")
	return nil
}
