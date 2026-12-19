package cldrtext

import (
	"slices"
	"time"
)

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
	i, ok := slices.BinarySearch(locations[:], value.Location().String())
	if !ok {
		name, seconds := value.Zone()
		if name == "" {
			return c.appendGMT(dst, seconds, full)
		}
		return append(dst, name...)
	}
	idx := zoneIndexes[i]
	if value.IsDST() {
		idx++
	}
	var name uint16
	if full {
		name = zoneNames[zoneRows[c]][idx]
	} else {
		name = shortZoneNames[shortZoneRows[c]][idx]
	}
	start := len(dst)
	for _, part := range zoneParts[name] {
		dst = append(dst, zoneText[zoneOffsets[part]:zoneOffsets[int(part)+1]]...)
	}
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
