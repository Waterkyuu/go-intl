package cldrtext

import (
	"slices"
	"strconv"
	"time"
	"unicode/utf8"

	"golang.org/x/text/language"
)

// Calendar is a read-only locale index shared by the date and clock tables.
type Calendar uint16

// CalendarFor follows the same parent chain as the public date helpers.
func CalendarFor(tag language.Tag) Calendar {
	if tag == language.Und {
		index, _ := slices.BinarySearch(calendarTags[:], "root")
		return Calendar(index)
	}
	for tag != language.Und {
		if index, ok := slices.BinarySearch(calendarTags[:], tag.String()); ok {
			return Calendar(index)
		}
		tag = tag.Parent()
	}
	index, _ := slices.BinarySearch(calendarTags[:], "en")
	return Calendar(index)
}

// field encodes one field or a literal in a generated pattern.
type field uint16

const (
	// year emits the Gregorian year of era.
	year field = iota
	// shortYear emits the last two digits of the year.
	shortYear
	// month emits the numeric month.
	month
	// paddedMonth pads a numeric month to two digits.
	paddedMonth
	// romanMonth formats a month using CLDR's M=romanlow override.
	romanMonth
	// shortMonth emits an abbreviated month name.
	shortMonth
	// longMonth emits a full month name.
	longMonth
	// day emits the day of the month.
	day
	// paddedDay pads the day to two digits.
	paddedDay
	// shortWeekday emits an abbreviated weekday.
	shortWeekday
	// longWeekday emits the weekday in date context.
	longWeekday
	// standaloneWeekday emits the independent form of the weekday.
	standaloneWeekday
	// era emits the abbreviated calendar era.
	era
	// hour24 uses hours from 0 to 23.
	hour24
	// paddedHour24 pads a 24-hour clock value.
	paddedHour24
	// hour12 uses hours from 1 to 12.
	hour12
	// paddedHour12 pads a 12-hour clock value.
	paddedHour12
	// minute emits the minute.
	minute
	// paddedMinute pads the minute to two digits.
	paddedMinute
	// second emits the second.
	second
	// paddedSecond pads the second to two digits.
	paddedSecond
	// amPM selects the localized half-day marker.
	amPM
	// flexPeriod selects a localized part of the day by hour.
	flexPeriod
	// shortZone selects the short standard or daylight name.
	shortZone
	// fullZone requests a localized standard or daylight name.
	fullZone
	// literal starts the range of indexes into calendarLiterals.
	literal
)

// dateFormat stores name IDs without pointers or per-language string headers.
type dateFormat struct {
	// patterns follows the compiled message order of medium, short, long and full.
	patterns [4]uint16
	// months holds abbreviated and full names in January-first order.
	months [2][12]uint16
	// days holds abbreviated, full and stand-alone names in Sunday-first order.
	days [3][7]uint16
	// eras indexes abbreviated labels before and during the common era.
	eras [2]uint16
}

// clockFormat indexes four clock programs and optional flexible day periods.
type clockFormat struct {
	// patterns follows the width order of the compiled message format.
	patterns [4]uint16
	// period indexes the hourly names, or is -1 for clocks without a B field.
	period int
	// halfDay stores the abbreviated morning and afternoon labels.
	halfDay [2]string
}

// label returns a zero-copy view of a calendar name.
func label(id uint16) string {
	return calendarText[calendarOffsets[id]:calendarOffsets[int(id)+1]]
}

// decimal localizes numeric fields only. Literal text such as M01 stays intact.
func (c Calendar) decimal(dst []byte, n int, pad bool) []byte {
	zero := calendarZeros[c]
	if zero != '0' {
		if pad && n < 10 {
			dst = utf8.AppendRune(dst, zero)
		}
		var buf [20]byte
		for _, d := range strconv.AppendInt(buf[:0], int64(n), 10) {
			dst = utf8.AppendRune(dst, zero+rune(d-'0'))
		}
		return dst
	}
	if pad && n < 10 {
		dst = append(dst, '0')
	}
	return strconv.AppendInt(dst, int64(n), 10)
}

// Date executes a Gregorian pattern using the width ID of the validated message.
func (c Calendar) Date(value time.Time, width int) string {
	row := &dateFormats[dateRows[c]]
	y, m, d := value.Date()
	var buf [96]byte
	dst := buf[:0]
	for _, op := range calendarPrograms[row.patterns[width]] {
		switch op {
		case year, shortYear:
			n := y
			if n <= 0 {
				n = 1 - n
			}
			if op == shortYear {
				n %= 100
			}
			dst = c.decimal(dst, n, op == shortYear)
		case month, paddedMonth:
			dst = c.decimal(dst, int(m), op == paddedMonth)
		case romanMonth:
			roman := [...]string{"i", "ii", "iii", "iv", "v", "vi", "vii", "viii", "ix", "x", "xi", "xii"}
			dst = append(dst, roman[m-1]...)
		case shortMonth, longMonth:
			dst = append(dst, label(row.months[op-shortMonth][m-1])...)
		case day, paddedDay:
			dst = c.decimal(dst, d, op == paddedDay)
		case shortWeekday, longWeekday, standaloneWeekday:
			dst = append(dst, label(row.days[op-shortWeekday][value.Weekday()])...)
		case era:
			id := 0
			if y > 0 {
				id++
			}
			dst = append(dst, label(row.eras[id])...)
		default:
			dst = append(dst, calendarLiterals[op-literal]...)
		}
	}
	return string(dst)
}

// Time executes a clock pattern without changing the input location.
func (c Calendar) Time(value time.Time, width int) string {
	return c.FormatTime(value, width, ZoneName)
}

// FormatTime renders a clock with numeric offsets unless a name resolver is supplied.
func (c Calendar) FormatTime(value time.Time, width int, lookup ZoneLookup) string {
	row := &clockFormats[clockRows[c]]
	h, m, s := value.Clock()
	var buf [128]byte
	dst := buf[:0]
	for _, op := range calendarPrograms[row.patterns[width]] {
		switch op {
		case hour24, paddedHour24:
			dst = c.decimal(dst, h, op == paddedHour24)
		case hour12, paddedHour12:
			dst = c.decimal(dst, (h+11)%12+1, op == paddedHour12)
		case minute, paddedMinute:
			dst = c.decimal(dst, m, op == paddedMinute)
		case second, paddedSecond:
			dst = c.decimal(dst, s, op == paddedSecond)
		case amPM:
			dst = append(dst, row.halfDay[h/12]...)
		case flexPeriod:
			dst = append(dst, dayPeriods[row.period][h]...)
		case shortZone, fullZone:
			dst = c.appendZone(dst, value, op == fullZone, lookup)
		default:
			dst = append(dst, calendarLiterals[op-literal]...)
		}
	}
	return string(dst)
}
