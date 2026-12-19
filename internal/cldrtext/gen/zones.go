package main

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strconv"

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
}

// newZoneTable retains the current CLDR mapping for each IANA location.
func newZoneTable(db *cldr.CLDR) *zoneTable {
	zones := make(map[string]string)
	for _, zone := range db.Supplemental().MetaZones.MetazoneInfo.Timezone {
		for _, rule := range zone.UsesMetazone {
			if rule.To == "" {
				zones[zone.Type] = rule.Mzone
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
func (z *zoneTable) add(source calendarSource) {
	names := make([]string, 0, 2*len(z.ids.literals))
	for _, id := range z.ids.literals {
		names = append(names, source["standard/"+id], source["daylight/"+id])
	}
	z.locales = append(z.locales, strconv.Itoa(z.rows.add("{"+z.names.indices(names)+"}")))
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
	writePacked(out, "zoneParts", "[2]uint16", pairs)
	parts.writeText(out, "zone")
	return nil
}
