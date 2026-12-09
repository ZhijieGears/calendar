package ops

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ZhijieGears/calendar/gen"
)

// dateValue is a value of contract/openapi.yaml 0.14.0 formatDateText, or what parseDateText reads: a date (days
// from 1970-01-01), a time of day with the digits of its fraction, a UTC offset in seconds east.
type dateValue struct {
	hasDate, hasTime, hasOffset bool
	day                         int
	hour, minute, second        int
	frac                        string
	offset                      int
}

// readDateValue reads YYYY-MM-DD, then T and hh:mm[:ss[.f]], or the time alone, then Z or +hh:mm[:ss]
// (contract/openapi.yaml 0.14.0 formatDateText).
func readDateValue(s string) (dateValue, gen.ValueProblem) {
	var v dateValue
	if s == "" {
		return v, ProblemEmpty
	}
	rest := s
	if len(s) >= 10 && s[4] == '-' {
		day, p := parseDate(s[:10])
		if p != "" {
			return v, ProblemDateTime
		}
		v.hasDate, v.day, rest = true, day, s[10:]
		if rest == "" {
			return v, ""
		}
		if rest[0] != 'T' {
			return v, ProblemDateTime
		}
		rest = rest[1:]
	}
	if len(rest) < 5 || rest[2] != ':' || !twoDigits(rest[:2], 23) || !twoDigits(rest[3:5], 59) {
		return v, ProblemDateTime
	}
	v.hasTime = true
	v.hour, _ = digits(rest[:2])
	v.minute, _ = digits(rest[3:5])
	rest = rest[5:]
	if len(rest) >= 3 && rest[0] == ':' {
		if !twoDigits(rest[1:3], 59) {
			return v, ProblemDateTime
		}
		v.second, _ = digits(rest[1:3])
		rest = rest[3:]
		if len(rest) > 0 && rest[0] == '.' {
			n := 1
			for n < len(rest) && rest[n] >= '0' && rest[n] <= '9' {
				n++
			}
			if n == 1 || n > 10 {
				return v, ProblemDateTime
			}
			v.frac, rest = rest[1:n], rest[n:]
		}
	}
	switch rest {
	case "":
		return v, ""
	case "Z":
		v.hasOffset = true
		return v, ""
	}
	off, ok := readOffset(rest)
	if !ok {
		return v, ProblemDateTime
	}
	v.hasOffset, v.offset = true, off
	return v, ""
}

// readOffset reads +hh:mm or +hh:mm:ss, - for west (contract/openapi.yaml 0.14.0 formatDateText).
func readOffset(s string) (int, bool) {
	if (len(s) != 6 && len(s) != 9) || s[0] != '+' && s[0] != '-' || s[3] != ':' || !twoDigits(s[1:3], 23) || !twoDigits(s[4:6], 59) {
		return 0, false
	}
	h, _ := digits(s[1:3])
	m, _ := digits(s[4:6])
	sec := 0
	if len(s) == 9 {
		if s[6] != ':' || !twoDigits(s[7:9], 59) {
			return 0, false
		}
		sec, _ = digits(s[7:9])
	}
	off := h*3600 + m*60 + sec
	if s[0] == '-' {
		off = -off
	}
	return off, true
}

// FormatDateText writes one value in a compiled format (contract/openapi.yaml 0.14.0 formatDateText).
func FormatDateText(x DateTextFormats, v string) gen.DateTextResult {
	r := gen.DateTextResult{Value: v, Problems: []gen.ValueProblem{}}
	val, p := readDateValue(v)
	if p != "" {
		r.Problems = append(r.Problems, p)
		return r
	}
	f := x.formats[0]
	var buf [128]byte
	var b []byte
	if f.iso {
		b = appendISO(buf[:0], &val)
	} else {
		if f.date && !val.hasDate || f.time && !val.hasTime || f.zone && !val.hasOffset {
			r.Problems = append(r.Problems, ProblemIncomplete)
			return r
		}
		b = x.g.appendFormat(buf[:0], f, &val)
	}
	r.Valid = true
	r.Text = gen.NewOptString(string(b))
	return r
}

// appendISO writes a value in ISO 8601-1:2019 extended form, as readDateValue reads it.
func appendISO(b []byte, v *dateValue) []byte {
	if v.hasDate {
		b = append(b, dateText(v.day)...)
		if v.hasTime {
			b = append(b, 'T')
		}
	}
	if v.hasTime {
		b = appendTime(b, v)
		if v.hasOffset && v.offset == 0 {
			b = append(b, 'Z')
		} else if v.hasOffset {
			b = appendOffsetISO(b, v.offset, false, true, false)
		}
	}
	return b
}

func appendTime(b []byte, v *dateValue) []byte {
	b = append2(b, v.hour)
	b = append(b, ':')
	b = append2(b, v.minute)
	b = append(b, ':')
	b = append2(b, v.second)
	if v.frac != "" {
		b = append(b, '.')
		b = append(b, v.frac...)
	}
	return b
}

func append2(b []byte, n int) []byte { return append(b, "0123456789"[n/10%10], "0123456789"[n%10]) }

// appendOffsetISO writes a UTC offset in ISO 8601 as ICU 78.3 TimeZoneFormat.formatOffsetISO8601 does: basic
// (+hhmm) or extended (+hh:mm); short drops zero minutes (+hh); full adds the seconds when there are any,
// otherwise they are cut.
func appendOffsetISO(b []byte, off int, basic, full, short bool) []byte {
	sign := byte('+')
	if off < 0 {
		sign, off = '-', -off
	}
	h, m, s := off/3600, off/60%60, off%60
	if !full {
		s = 0
	}
	b = append(b, sign)
	b = append2(b, h)
	if short && m == 0 && s == 0 {
		return b
	}
	if !basic {
		b = append(b, ':')
	}
	b = append2(b, m)
	if s != 0 {
		if !basic {
			b = append(b, ':')
		}
		b = append2(b, s)
	}
	return b
}

// weekRules gives, for the locale's first day of week and minimal days in a first week (CLDR 48.0.0 weekData), the
// week year of a day and its week in that year, as ICU 78.3 Calendar computes YEAR_WOY and WEEK_OF_YEAR.
func (g *gregorianText) weekOfYear(day int) (year, week int) {
	y, _, _ := civilFromDays(day)
	year = y
	switch {
	case day < g.firstWeek(y):
		year = y - 1
	case day >= g.firstWeek(y+1):
		year = y + 1
	}
	return year, (day-g.firstWeek(year))/7 + 1
}

// firstWeek is the first day of week 1 of a year: the week holding at least the minimal days of the year (CLDR 48.0.0
// weekData minDays).
func (g *gregorianText) firstWeek(y int) int {
	s := daysFromCivil(y, 1, 1)
	offset := mod(mod(s+4, 7)-g.week[0], 7)
	if 7-offset >= g.week[1] {
		return s - offset
	}
	return s - offset + 7
}

// weekOfMonth is ICU 78.3 Calendar.weekNumber for WEEK_OF_MONTH: 0 for the days before the month's first week.
func (g *gregorianText) weekOfMonth(day, dom int) int {
	dow := mod(day+4, 7)
	start := mod(dow-g.week[0]-dom+1, 7)
	n := (dom + start - 1) / 7
	if 7-start >= g.week[1] {
		n++
	}
	return n
}

// localWeekday is the day's number in the locale's week, 1 for its first day
// (https://www.unicode.org/reports/tr35/tr35-dates.html#Date_Field_Symbol_Table, e and c).
func (g *gregorianText) localWeekday(day int) int { return mod(mod(day+4, 7)-g.week[0], 7) + 1 }

// julianDay is the Julian day number of a day (ICU 78.3 SimpleDateFormat g, JULIAN_DAY): 2440588 is 1970-01-01.
func julianDay(day int) int { return day + 2440588 }

func (g *gregorianText) appendFormat(b []byte, f *dateFormat, v *dateValue) []byte {
	y, m, d := civilFromDays(v.day)
	for i := range f.fields {
		fd := &f.fields[i]
		switch fd.letter {
		case 0:
			b = append(b, fd.literal...)
		case 'G':
			b = append(b, fd.set["1"]...)
		case 'y':
			if fd.count == 2 {
				b = g.appendNumber(b, y%100, 2, fd)
			} else {
				b = g.appendNumber(b, y, fd.count, fd)
			}
		case 'u', 'r':
			b = g.appendNumber(b, y, fd.count, fd)
		case 'Y':
			wy, _ := g.weekOfYear(v.day)
			if fd.count == 2 {
				wy %= 100
			}
			b = g.appendNumber(b, wy, fd.count, fd)
		case 'w':
			_, w := g.weekOfYear(v.day)
			b = g.appendNumber(b, w, fd.count, fd)
		case 'W':
			b = g.appendNumber(b, g.weekOfMonth(v.day, d), fd.count, fd)
		case 'Q', 'q':
			q := (m-1)/3 + 1
			if fd.count <= 2 {
				b = g.appendNumber(b, q, fd.count, fd)
			} else {
				b = append(b, fd.set[strconv.Itoa(q)]...)
			}
		case 'M', 'L':
			if fd.count <= 2 {
				b = g.appendNumber(b, m, fd.count, fd)
			} else {
				b = append(b, fd.set[strconv.Itoa(m)]...)
			}
		case 'd':
			b = g.appendNumber(b, d, fd.count, fd)
		case 'D':
			b = g.appendNumber(b, v.day-daysFromCivil(y, 1, 1)+1, fd.count, fd)
		case 'F':
			b = g.appendNumber(b, (d-1)/7+1, fd.count, fd)
		case 'g':
			b = g.appendNumber(b, julianDay(v.day), fd.count, fd)
		case 'E':
			b = append(b, fd.set[weekdayKeys[mod(v.day+4, 7)]]...)
		case 'e', 'c':
			switch {
			case fd.count >= 3:
				b = append(b, fd.set[weekdayKeys[mod(v.day+4, 7)]]...)
			case fd.letter == 'c':
				// ICU 78.3 SimpleDateFormat writes c and cc without padding.
				b = g.appendNumber(b, g.localWeekday(v.day), 1, fd)
			default:
				b = g.appendNumber(b, g.localWeekday(v.day), fd.count, fd)
			}
		case 'a':
			k := "am"
			if v.hour >= 12 {
				k = "pm"
			}
			b = append(b, fd.set[k]...)
		case 'h':
			h := v.hour % 12
			if h == 0 {
				h = 12
			}
			b = g.appendNumber(b, h, fd.count, fd)
		case 'H':
			b = g.appendNumber(b, v.hour, fd.count, fd)
		case 'K':
			b = g.appendNumber(b, v.hour%12, fd.count, fd)
		case 'k':
			h := v.hour
			if h == 0 {
				h = 24
			}
			b = g.appendNumber(b, h, fd.count, fd)
		case 'm':
			b = g.appendNumber(b, v.minute, fd.count, fd)
		case 's':
			b = g.appendNumber(b, v.second, fd.count, fd)
		case 'S':
			for i := range fd.count {
				n := 0
				if i < len(v.frac) {
					n = int(v.frac[i] - '0')
				}
				b = utf8.AppendRune(b, fd.digits[n])
			}
		case 'A':
			b = g.appendNumber(b, ((v.hour*60+v.minute)*60+v.second)*1000+fracMillis(v.frac), fd.count, fd)
		case 'X', 'x':
			if fd.letter == 'X' && v.offset == 0 {
				b = append(b, 'Z')
				break
			}
			c := min(fd.count, 5)
			b = appendOffsetISO(b, v.offset, c != 3 && c != 5, c >= 4, c == 1)
		case 'Z':
			switch {
			case fd.count <= 3:
				b = appendOffsetISO(b, v.offset, true, true, false)
			case fd.count == 4:
				b = g.appendGMT(b, v.offset, false)
			case v.offset == 0:
				b = append(b, 'Z')
			default:
				b = appendOffsetISO(b, v.offset, false, true, false)
			}
		case 'O':
			b = g.appendGMT(b, v.offset, fd.count < 4)
		}
	}
	return b
}

func fracMillis(frac string) int {
	n := 0
	for i := range 3 {
		n *= 10
		if i < len(frac) {
			n += int(frac[i] - '0')
		}
	}
	return n
}

func (g *gregorianText) appendNumber(b []byte, n, width int, fd *dateField) []byte {
	if fd.system == "romanlow" {
		return append(b, romanLower.get()(n)...)
	}
	var ascii [20]byte
	s := strconv.AppendInt(ascii[:0], int64(n), 10)
	for range width - len(s) {
		b = utf8.AppendRune(b, fd.digits[0])
	}
	for _, c := range s {
		b = utf8.AppendRune(b, fd.digits[c-'0'])
	}
	return b
}

// appendGMT writes the localized GMT format (UTS #35 part 4 section 7.3) as ICU 78.3
// TimeZoneFormat.formatOffsetLocalizedGMT does: the half of hourFormat for the sign, with seconds when the offset
// has any, without minutes when short and they are 0; hours of one digit when short; the locale's digits. ICU 78.3
// writes 0 this way too (GMT+0), not as gmtZeroFormat.
func (g *gregorianText) appendGMT(b []byte, off int, short bool) []byte {
	before, after, _ := strings.Cut(g.zone.GMT, "{0}")
	pos, neg, _ := strings.Cut(g.zone.Hour, ";")
	p := pos
	if off < 0 {
		p, off = neg, -off
	}
	h, m, s := off/3600, off/60%60, off%60
	mm := strings.Index(p, "mm")
	hEnd := strings.LastIndexByte(p[:max(mm, 0)], 'H') + 1
	switch {
	case mm < 0 || hEnd == 0:
	case s != 0:
		// ICU 78.3 TimeZoneFormat.expandOffsetPattern: the separator between H and mm again, then ss.
		p = p[:mm+2] + p[hEnd:mm] + "ss" + p[mm+2:]
	case m == 0 && short:
		// ICU 78.3 TimeZoneFormat.truncateOffsetPattern: up to the last H before mm.
		p = p[:hEnd]
	}
	b = append(b, before...)
	digits := g.digits
	pad := func(n, width int) {
		if width == 2 && n < 10 {
			b = utf8.AppendRune(b, digits[0])
		}
		for _, c := range strconv.Itoa(n) {
			b = utf8.AppendRune(b, digits[c-'0'])
		}
	}
	for i := 0; i < len(p); {
		switch {
		case p[i] == 'H':
			for i < len(p) && p[i] == 'H' {
				i++
			}
			if short {
				pad(h, 1)
			} else {
				pad(h, 2)
			}
		case strings.HasPrefix(p[i:], "mm"):
			pad(m, 2)
			i += 2
		case strings.HasPrefix(p[i:], "ss"):
			pad(s, 2)
			i += 2
		default:
			b = append(b, p[i])
			i++
		}
	}
	return append(b, after...)
}
