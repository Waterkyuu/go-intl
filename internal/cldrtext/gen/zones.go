package main

import (
	"bytes"
	"fmt"
	"hash/fnv"
	"maps"
	"math/bits"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/unicode/cldr"
)

// zoneTable builds shared sparse rows of standard and daylight names.
type zoneTable struct {
	// locations lists sorted IANA locations including aliases.
	locations []string
	// offsets maps each location to a metazone ID.
	offsets []int
	// ids interns current metazones in location order.
	ids pool
	// names deduplicates names across all languages.
	names pool
	// rows reuses entire translations across regional variants.
	rows pool
	// locales maps each calendar to its short and full name rows.
	locales []string
	// blocks holds one bitmap directory per distinct row.
	blocks []string
	// populated contains only the name IDs selected by set bits.
	populated []int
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
	for _, name := range table.locations {
		table.offsets = append(table.offsets, table.ids.add(zones[name]))
	}
	return table
}

// writeLocations builds a read-only linear-probing index. A power of two
// above 1.5 times the entry count always leaves an empty terminating slot.
func (z *zoneTable) writeLocations(out *bytes.Buffer) error {
	text := strings.Join(z.locations, "\x00")
	if len(text) >= 1<<16 || len(z.ids.literals) > 1<<8 {
		return fmt.Errorf("IANA names or metazone count exceed index limits")
	}
	slots := make([]string, 1<<bits.Len(uint(3*len(z.locations)/2)))
	start := 0
	for i, name := range z.locations {
		if len(name) == 0 || len(name) >= 1<<8 {
			return fmt.Errorf("unsupported location name %q", name)
		}
		h := fnv.New32a()
		_, _ = h.Write([]byte(name))
		idx := int(h.Sum32()) & (len(slots) - 1)
		for slots[idx] != "" {
			idx = (idx + 1) & (len(slots) - 1)
		}
		slots[idx] = fmt.Sprintf("{%d,%d,%d}", start, len(name), z.offsets[i])
		start += len(name) + 1
	}
	for i, slot := range slots {
		if slot == "" {
			slots[i] = "{}"
		}
	}
	fmt.Fprintf(out, "\nconst locationText = %s\n", quote(text))
	writePacked(out, "locationSlots", "zoneEntry", slots)
	return nil
}

// nameRow interns whole rows first so regional aliases share the same block offsets.
func (z *zoneTable) nameRow(source calendarSource, prefix string) int {
	names := make([]string, 0, 2*len(z.ids.literals))
	for _, id := range z.ids.literals {
		names = append(names, source[prefix+"standard/"+id], source[prefix+"daylight/"+id])
	}
	// U+0000 cannot occur in a CLDR XML label.
	index := z.rows.add(strings.Join(names, "\x00"))
	if index < len(z.blocks) {
		return index
	}
	blocks := []string{}
	for group := range slices.Chunk(names, 32) {
		start := len(z.populated)
		var mask uint32
		for i, name := range group {
			if name != "" {
				mask |= 1 << i
				z.populated = append(z.populated, z.names.add(name))
			}
		}
		blocks = append(blocks, fmt.Sprintf("{0x%x,%d}", mask, start))
	}
	z.blocks = append(z.blocks, "{"+strings.Join(blocks, ",")+"}")
	return index
}

// add binds both name widths and the fallback used by absent names.
func (z *zoneTable) add(source calendarSource) error {
	short, full := z.nameRow(source, "short/"), z.nameRow(source, "")
	z.locales = append(z.locales, fmt.Sprintf("{%d,%d}", short, full))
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

// joinFragments first drops contained strings, then chains the longest available
// suffix-to-prefix matches. All comparisons are at UTF-8 boundaries.
func joinFragments(parts []string) string {
	order := slices.Clone(parts)
	slices.SortStableFunc(order, func(a, b string) int { return len(b) - len(a) })
	var seen strings.Builder
	keys := []string{}
	prefixes := map[string][]int{}
	for _, part := range order {
		if strings.Contains(seen.String(), part) {
			continue
		}
		// The separator prevents a match spanning two unrelated fragments.
		seen.WriteString(part)
		seen.WriteByte(0)
		for i := range part {
			if i > 0 {
				prefixes[part[:i]] = append(prefixes[part[:i]], len(keys))
			}
		}
		keys = append(keys, part)
	}
	var text strings.Builder
	for i, part := range keys {
		if part == "" {
			continue
		}
		text.WriteString(part)
		keys[i] = ""
		for {
			next, overlap := nextFragment(part, keys, prefixes)
			if next < 0 {
				break
			}
			part = keys[next]
			text.WriteString(part[overlap:])
			keys[next] = ""
		}
	}
	return text.String()
}

// nextFragment takes the first unused candidate in stable length order.
func nextFragment(last string, keys []string, prefixes map[string][]int) (int, int) {
	for i := range last {
		if i == 0 {
			continue
		}
		suffix := last[i:]
		for _, j := range prefixes[suffix] {
			if keys[j] != "" {
				return j, len(suffix)
			}
		}
	}
	return -1, 0
}

// writeZoneText packs a 24-bit start and 8-bit length for each immutable slice.
func writeZoneText(out *bytes.Buffer, parts []string) error {
	text := joinFragments(parts)
	spans := make([]string, len(parts))
	for id, part := range parts {
		start := strings.Index(text, part)
		if start < 0 || start >= 1<<24 || len(part) >= 1<<8 {
			return fmt.Errorf("zone fragment exceeds packed range at %d with length %d", start, len(part))
		}
		spans[id] = strconv.FormatUint(uint64(start)<<8|uint64(len(part)), 10)
	}
	fmt.Fprintf(out, "\nconst zoneText = %s\n", quote(text))
	writePacked(out, "zoneSpans", "uint32", spans)
	return nil
}

// write emits compact immutable lookup tables without a runtime decompressor.
func (z *zoneTable) write(out *bytes.Buffer) error {
	parts, pairs := splitNames(z.names.literals)
	if len(z.locations) == 0 ||
		max(len(parts.literals), len(z.populated), len(z.blocks), 2*len(z.ids.literals)) >= 1<<16 {
		return fmt.Errorf("invalid zone table size")
	}
	names := make([]string, len(z.populated))
	for i, id := range z.populated {
		names[i] = pairs[id]
	}
	if err := z.writeLocations(out); err != nil {
		return err
	}
	writePacked(out, "zoneRows", "[2]uint16", z.locales)
	writeArray(out, "zoneBlocks", fmt.Sprintf("[%d]zoneBlock", (2*len(z.ids.literals)+31)/32), z.blocks)
	writePacked(out, "gmtRows", "uint16", z.offsetsByLocale)
	writeArray(out, "gmtFormats", "gmtFormat", z.formats.literals)
	writePacked(out, "zoneParts", "[2]uint16", names)
	return writeZoneText(out, parts.literals)
}
