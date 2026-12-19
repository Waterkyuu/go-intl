package cldrtext

import (
	"hash/fnv"
	"math/bits"
	"time"
)

// zoneEntry stores one exact IANA key and its metazone without string headers.
type zoneEntry struct {
	// start is the byte offset in locationText.
	start uint16
	// size is the identifier's byte length. Zero marks an empty slot.
	size uint8
	// zone selects the adjacent standard and daylight entries.
	zone uint8
}

// zoneIndex validates the entire key after probing so custom locations cannot
// accidentally select a localized name on a hash collision.
func zoneIndex(name string) (uint16, bool) {
	if len(name) == 0 || len(name) > 255 {
		return 0, false
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(name))
	// mask wraps the probe within the generated power-of-two table.
	const mask = len(locationSlots) - 1
	idx := int(h.Sum32()) & mask
	for {
		entry := locationSlots[idx]
		if entry.size == 0 {
			return 0, false
		}
		start := int(entry.start)
		if int(entry.size) == len(name) && locationText[start:start+len(name)] == name {
			return uint16(entry.zone) * 2, true
		}
		idx = (idx + 1) & mask
	}
}

// zoneBlock indexes 32 consecutive standard or daylight slots in a shared row.
type zoneBlock struct {
	// mask has one set bit per available localized name.
	mask uint32
	// start points to the first populated pair in zoneParts.
	start uint16
}

// gmtFormat holds the CLDR localized GMT fallback for a numeric offset.
type gmtFormat struct {
	// zero is the text used at offset zero.
	zero string
	// signed contains prefix, minute separator and suffix for positive and negative offsets.
	signed [2][3]string
}

// appendGMT writes long offsets with padded hours and minutes. The short
// form omits leading hour zeros and suppresses minutes when they are zero.
func (c Calendar) appendGMT(dst []byte, seconds int, full bool) []byte {
	format := &gmtFormats[gmtRows[c]]
	if seconds == 0 {
		return append(dst, format.zero...)
	}
	sign := 0
	if seconds < 0 {
		sign = 1
		seconds = -seconds
	}
	parts := &format.signed[sign]
	dst = append(dst, parts[0]...)
	dst = c.decimal(dst, seconds/3600, full)
	if minutes := seconds / 60 % 60; full || minutes != 0 {
		dst = append(dst, parts[1]...)
		dst = c.decimal(dst, minutes, true)
	}
	return append(dst, parts[2]...)
}

// ZoneLookup returns two immutable fragments, both empty for a localized GMT fallback.
// Keeping the buffer out of the callback lets the clock render on the stack.
type ZoneLookup func(Calendar, time.Time, bool) (string, string)

// ZoneName resolves a CLDR name for the input location and its daylight status.
// Custom locations retain their own abbreviation when available.
func ZoneName(c Calendar, value time.Time, full bool) (string, string) {
	loc := value.Location()
	if loc == time.UTC {
		return loc.String(), ""
	}
	idx, ok := zoneIndex(loc.String())
	if !ok {
		name, _ := value.Zone()
		return name, ""
	}
	if value.IsDST() {
		idx++
	}
	return c.nameParts(idx, full)
}

// nameParts returns two slices of the packed name pool, or an empty pair for an unoccupied slot.
func (c Calendar) nameParts(idx uint16, full bool) (string, string) {
	width := 0
	if full {
		width = 1
	}
	block := zoneBlocks[zoneRows[c][width]][idx/32]
	bit := uint32(1) << (idx % 32)
	if block.mask&bit == 0 {
		return "", ""
	}
	index := int(block.start) + bits.OnesCount32(block.mask&(bit-1))
	pair := zoneParts[index]
	return zoneFragment(pair[0]), zoneFragment(pair[1])
}

// zoneFragment decodes one 24-bit byte offset and 8-bit length.
func zoneFragment(id uint16) string {
	span := zoneSpans[id]
	start := span >> 8
	return zoneText[start : start+(span&255)]
}

// appendZone uses a numeric offset when names are disabled or the requested label is absent.
func (c Calendar) appendZone(dst []byte, value time.Time, full bool, lookup ZoneLookup) []byte {
	if lookup != nil {
		first, last := lookup(c, value, full)
		if first != "" || last != "" {
			dst = append(dst, first...)
			return append(dst, last...)
		}
	}
	_, seconds := value.Zone()
	return c.appendGMT(dst, seconds, full)
}
