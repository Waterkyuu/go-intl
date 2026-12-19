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

// appendName copies two immutable UTF-8 fragments or leaves dst unchanged for GMT fallback.
func (c Calendar) appendName(dst []byte, idx uint16, full bool) []byte {
	width := 0
	if full {
		width = 1
	}
	block := zoneBlocks[zoneRows[c][width]][idx/32]
	bit := uint32(1) << (idx % 32)
	if block.mask&bit == 0 {
		return dst
	}
	// Only earlier occupied slots contribute to the packed index.
	index := int(block.start) + bits.OnesCount32(block.mask&(bit-1))
	for _, part := range zoneParts[index] {
		span := zoneSpans[part]
		start := span >> 8
		dst = append(dst, zoneText[start:start+(span&255)]...)
	}
	return dst
}

// gmtFormat holds the CLDR localized GMT fallback for a numeric offset.
type gmtFormat struct {
	// zero is the text used at offset zero.
	zero string
	// signed contains prefix, minute separator and suffix for positive and negative offsets.
	signed [2][3]string
}

// appendZone resolves standard and daylight names. Custom locations without
// a CLDR mapping keep the abbreviation supplied by the caller.
func (c Calendar) appendZone(dst []byte, value time.Time, full bool) []byte {
	// The built-in UTC location has no metazone in the pinned CLDR release.
	// Its location name is the same abbreviation returned by value.Zone.
	loc := value.Location()
	if loc == time.UTC {
		return append(dst, loc.String()...)
	}
	idx, ok := zoneIndex(loc.String())
	if !ok {
		name, seconds := value.Zone()
		if name == "" {
			return c.appendGMT(dst, seconds, full)
		}
		return append(dst, name...)
	}
	if value.IsDST() {
		idx++
	}
	start := len(dst)
	dst = c.appendName(dst, idx, full)
	if len(dst) > start {
		return dst
	}
	_, seconds := value.Zone()
	return c.appendGMT(dst, seconds, full)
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
