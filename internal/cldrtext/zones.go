package cldrtext

import (
	"slices"
	"time"
)

// appendZone reads up to two immutable slices for a translated zone name.
// Unknown locations and missing translations retain the supplied abbreviation.
func (c Calendar) appendZone(dst []byte, value time.Time, full bool) []byte {
	if full {
		if i, ok := slices.BinarySearch(locations[:], value.Location().String()); ok {
			idx := zoneIndexes[i]
			if value.IsDST() {
				idx++
			}
			start := len(dst)
			for _, part := range zoneParts[zoneNames[zoneRows[c]][idx]] {
				dst = append(dst, zoneText[zoneOffsets[part]:zoneOffsets[int(part)+1]]...)
			}
			if len(dst) > start {
				return dst
			}
		}
	}
	name, _ := value.Zone()
	return append(dst, name...)
}
