package ops

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ZhijieGears/calendar/gen"
)

// The reasons of contract/openapi.yaml 0.14.0 DateTextMismatch.
const (
	mismatchText   = "text"
	mismatchDigits = "digits"
	mismatchName   = "name"
	mismatchSign   = "sign"
	mismatchValue  = "value"
	mismatchEnd    = "end"
)

var MismatchReasons = []string{mismatchText, mismatchDigits, mismatchName, mismatchSign, mismatchValue, mismatchEnd}

// ProblemPattern and ProblemConflict are the problems of contract/openapi.yaml 0.14.0 parseDateText.
const (
	ProblemPattern  gen.ValueProblem = "pattern"
	ProblemConflict gen.ValueProblem = "conflict"
)

// The quantities a field reads into (contract/openapi.yaml 0.14.0 parseDateText, What a reading gives).
const (
	qEra = iota
	qYearOfEra
	qYear
	qWeekYear
	qMonth
	qDay
	qDayOfYear
	qWeek
	qWeekOfMonth
	qDayOfWeekInMonth
	qJulianDay
	qWeekday
	qQuarter
	qAMPM
	qHour
	qHour12
	qHour11
	qHour24
	qMinute
	qSecond
	qMillisInDay
	qOffset
	quantities
)

type reading struct {
	set      [quantities]bool
	v        [quantities]int
	conflict bool
	// A year of era or week year read from exactly two digits by a field of two letters (contract/openapi.yaml
	// 0.14.0 parseDateText, Two-digit years).
	twoDigitYear, twoDigitWeekYear bool
	frac                           string
	fracSet                        bool
}

func (r *reading) put(q, v int) {
	if r.set[q] && r.v[q] != v {
		r.conflict = true
	}
	r.set[q], r.v[q] = true, v
}

type answer struct {
	hasDate, hasTime, hasOffset bool
	day                         int
	hour, minute, second        int
	frac                        string
	offset                      int
}

type mismatch struct {
	pos            int
	format, reason string
	expected       string
	set            bool
}

type textReader struct {
	g             *gregorianText
	text          string
	twoDigitStart int
	f             *dateFormat
	answers       []answer
	formats       []int
	problems      []gen.ValueProblem
	format        int
	miss          mismatch
	// steps counts the fields tried; past readingSteps the search stops (contract/openapi.yaml 0.14.0
	// parseDateText: such a value is incomplete), which bounds a pattern of many narrow names, each of several
	// readings, to a fixed cost.
	steps int
}

const readingSteps = 10000

func (t *textReader) fail(pos int, reason, expected string) {
	if !t.miss.set || pos > t.miss.pos {
		t.miss = mismatch{pos: pos, format: t.f.text, reason: reason, expected: expected, set: true}
	}
}

func fieldText(f *dateField) string { return strings.Repeat(string(f.letter), f.count) }

func spaceAt(s string, i int) bool { return i < len(s) && s[i] == ' ' }

// literal matches folded literal text at i: a run of spaces in it matches a run of spaces in the text or none
// (contract/openapi.yaml 0.14.0 parseDateText, Text).
func (t *textReader) literal(lit string, i int) (int, bool) {
	for j := 0; j < len(lit); {
		if lit[j] == ' ' {
			for j < len(lit) && lit[j] == ' ' {
				j++
			}
			for spaceAt(t.text, i) {
				i++
			}
			continue
		}
		r, n := utf8.DecodeRuneInString(lit[j:])
		tr, m := utf8.DecodeRuneInString(t.text[i:])
		if i >= len(t.text) || tr != r {
			return i, false
		}
		i, j = i+m, j+n
	}
	return i, true
}

// digitAt reads one digit of the locale or ASCII at i (contract/openapi.yaml 0.14.0 parseDateText, Numbers).
func digitAt(s string, i int, digits *[10]rune) (int, int) {
	if i >= len(s) {
		return -1, 0
	}
	if c := s[i]; c >= '0' && c <= '9' {
		return int(c - '0'), 1
	}
	r, n := utf8.DecodeRuneInString(s[i:])
	if k := slices.Index(digits[:], r); k >= 0 {
		return k, n
	}
	return -1, 0
}

// numberRange is the range of the number each numeric letter reads (contract/openapi.yaml 0.14.0 DateTextMismatch
// value).
func numberRange(letter byte) (lo, hi int) {
	switch letter {
	case 'M', 'L':
		return 1, 12
	case 'd':
		return 1, 31
	case 'D':
		return 1, 366
	case 'w':
		return 1, 53
	case 'W':
		return 0, 6
	case 'F':
		return 1, 5
	case 'Q', 'q':
		return 1, 4
	case 'e', 'c':
		return 1, 7
	case 'h':
		return 1, 12
	case 'H':
		return 0, 23
	case 'K':
		return 0, 11
	case 'k':
		return 1, 24
	case 'm', 's':
		return 0, 59
	case 'A':
		return 0, 86399999
	case 'g':
		return julianDay(daysFromCivil(1, 1, 1)), julianDay(daysFromCivil(9999, 12, 31))
	}
	return 0, 999999999
}

func (t *textReader) match(k, i int, r reading) {
	// Two answers already make the value incomplete (contract/openapi.yaml 0.14.0 parseDateText, Several readings).
	if t.steps++; t.steps > readingSteps || len(t.answers) > 1 {
		return
	}
	fields := t.f.fields
	if k == len(fields) {
		for spaceAt(t.text, i) {
			i++
		}
		if i < len(t.text) {
			t.fail(i, mismatchEnd, "")
			return
		}
		t.resolve(&r)
		return
	}
	fd := &fields[k]
	switch {
	case fd.letter == 0:
		j, ok := t.literal(fd.folded, i)
		if !ok {
			t.fail(j, mismatchText, fd.literal)
			return
		}
		t.match(k+1, j, r)
	case fd.names != nil:
		found := false
		for _, n := range fd.names {
			if !strings.HasPrefix(t.text[i:], n.text) {
				continue
			}
			found = true
			s := r
			t.putName(&s, fd, n.key)
			t.match(k+1, i+len(n.text), s)
		}
		if !found {
			t.fail(i, mismatchName, fieldText(fd))
		}
	case fd.letter == 'X' || fd.letter == 'x' || fd.letter == 'Z' && fd.count != 4:
		t.isoOffset(k, i, r, fd)
	case fd.letter == 'O' || fd.letter == 'Z':
		t.gmtOffset(k, i, r, fd)
	case fd.system == "romanlow":
		table := numeralTables.get()["romanlow"]
		found := false
		for n := min(len(t.text)-i, table.longest); n > 0; n-- {
			if v, ok := table.values[t.text[i:i+n]]; ok && v <= 12 {
				found = true
				s := r
				s.put(qMonth, v)
				t.match(k+1, i+n, s)
			}
		}
		if !found {
			t.fail(i, mismatchDigits, fieldText(fd))
		}
	default:
		t.number(k, i, r, fd)
	}
}

func (t *textReader) number(k, i int, r reading, fd *dateField) {
	n, end := 0, i
	for {
		d, size := digitAt(t.text, end, &fd.digits)
		if d < 0 {
			break
		}
		n++
		end += size
	}
	take := n
	switch {
	case fd.fixed:
		take = fd.count
	case fd.rest > 0:
		take = n - fd.rest
	}
	if take < 1 || take > n {
		t.fail(i, mismatchDigits, fieldText(fd))
		return
	}
	v, j := 0, i
	var frac [9]byte
	for c := range take {
		d, size := digitAt(t.text, j, &fd.digits)
		if c < len(frac) {
			frac[c] = "0123456789"[d]
		}
		if v < 1e9 {
			v = v*10 + d
		}
		j += size
	}
	if fd.letter == 'S' {
		if take > 9 {
			t.fail(i, mismatchValue, fieldText(fd))
			return
		}
		r.frac, r.fracSet = string(frac[:take]), true
		t.match(k+1, j, r)
		return
	}
	lo, hi := numberRange(fd.letter)
	if v < lo || v > hi {
		t.fail(i, mismatchValue, fieldText(fd))
		return
	}
	t.putNumber(&r, fd, v, take)
	t.match(k+1, j, r)
}

func (t *textReader) putNumber(r *reading, fd *dateField, v, digits int) {
	switch fd.letter {
	case 'y':
		r.put(qYearOfEra, v)
		r.twoDigitYear = r.twoDigitYear || fd.count == 2 && digits == 2
	case 'u', 'r':
		r.put(qYear, v)
	case 'Y':
		r.put(qWeekYear, v)
		r.twoDigitWeekYear = r.twoDigitWeekYear || fd.count == 2 && digits == 2
	case 'w':
		r.put(qWeek, v)
	case 'W':
		r.put(qWeekOfMonth, v)
	case 'Q', 'q':
		r.put(qQuarter, v)
	case 'M', 'L':
		r.put(qMonth, v)
	case 'd':
		r.put(qDay, v)
	case 'D':
		r.put(qDayOfYear, v)
	case 'F':
		r.put(qDayOfWeekInMonth, v)
	case 'g':
		r.put(qJulianDay, v)
	case 'e', 'c':
		r.put(qWeekday, mod(v-1+t.g.week[0], 7))
	case 'h':
		r.put(qHour12, v)
	case 'H':
		r.put(qHour, v)
	case 'K':
		r.put(qHour11, v)
	case 'k':
		r.put(qHour24, v)
	case 'm':
		r.put(qMinute, v)
	case 's':
		r.put(qSecond, v)
	case 'A':
		r.put(qMillisInDay, v)
	}
}

func (t *textReader) putName(r *reading, fd *dateField, key string) {
	switch fd.letter {
	case 'G':
		n, _ := strconv.Atoi(key)
		r.put(qEra, n)
	case 'M', 'L':
		n, _ := strconv.Atoi(key)
		r.put(qMonth, n)
	case 'Q', 'q':
		n, _ := strconv.Atoi(key)
		r.put(qQuarter, n)
	case 'E', 'e', 'c':
		r.put(qWeekday, slices.Index(weekdayKeys[:], key))
	case 'a':
		n := 0
		if key == "pm" {
			n = 1
		}
		r.put(qAMPM, n)
	}
}

// signAt reads + or -, U+2212 or U+2013 at i (contract/openapi.yaml 0.14.0 parseDateText, Numbers): 1 or -1, and
// its length.
func signAt(s string, i int) (int, int) {
	switch {
	case i >= len(s):
	case s[i] == '+':
		return 1, 1
	case s[i] == '-':
		return -1, 1
	case strings.HasPrefix(s[i:], "−") || strings.HasPrefix(s[i:], "–"):
		return -1, len("−")
	}
	return 0, 0
}

func (t *textReader) twoASCII(i int) (int, bool) {
	if i+2 > len(t.text) || !twoDigits(t.text[i:i+2], 99) {
		return 0, false
	}
	n, _ := digits(t.text[i : i+2])
	return n, true
}

// isoOffset reads X, x and Z but ZZZZ (contract/openapi.yaml 0.14.0 parseDateText, Numbers): Z where the letter
// writes it (X, ZZZZZ), or a sign and hh, hhmm, hh:mm, hhmmss or hh:mm:ss.
func (t *textReader) isoOffset(k, i int, r reading, fd *dateField) {
	if (fd.letter == 'X' || fd.letter == 'Z' && fd.count >= 5) && strings.HasPrefix(t.text[i:], "z") {
		r.put(qOffset, 0)
		t.match(k+1, i+1, r)
		return
	}
	sign, n := signAt(t.text, i)
	if sign == 0 {
		t.fail(i, mismatchSign, fieldText(fd))
		return
	}
	j := i + n
	h, ok := t.twoASCII(j)
	if !ok {
		t.fail(j, mismatchDigits, fieldText(fd))
		return
	}
	j += 2
	parts := [3]int{h}
	for p := 1; p < 3; p++ {
		at := j
		if at < len(t.text) && t.text[at] == ':' {
			at++
		}
		v, ok := t.twoASCII(at)
		if !ok {
			break
		}
		parts[p], j = v, at+2
	}
	if parts[0] > 23 || parts[1] > 59 || parts[2] > 59 {
		t.fail(i, mismatchValue, fieldText(fd))
		return
	}
	r.put(qOffset, sign*(parts[0]*3600+parts[1]*60+parts[2]))
	t.match(k+1, j, r)
}

// gmtOffset reads the localized GMT format (O, ZZZZ): the locale's gmtFormat around a signed offset of its
// hourFormat, hours of one or two digits, minutes and seconds optional; or gmtFormat with nothing in it, or
// gmtZeroFormat, for 0 (UTS #35 part 4 section 7.3).
func (t *textReader) gmtOffset(k, i int, r reading, fd *dateField) {
	if z := foldText(t.g.zone.GMTZero); z != "" && strings.HasPrefix(t.text[i:], z) {
		s := r
		s.put(qOffset, 0)
		t.match(k+1, i+len(z), s)
	}
	j, ok := t.literal(fd.gmt[0], i)
	if !ok {
		t.fail(j, mismatchText, t.g.zone.GMT)
		return
	}
	if e, ok := t.literal(fd.gmt[1], j); ok {
		s := r
		s.put(qOffset, 0)
		t.match(k+1, e, s)
	}
	read := false
	for half, hp := range fd.hour {
		at := j
		sign := 1 - 2*half
		if hp.sign != "" && strings.HasPrefix(t.text[at:], hp.sign) {
			at += len(hp.sign)
		} else if sg, n := signAt(t.text, at); sg == sign {
			at += n
		} else {
			continue
		}
		read = true
		var parts [3]int
		h, n := 0, 0
		for n < 2 {
			d, size := digitAt(t.text, at, &t.g.digits)
			if d < 0 {
				break
			}
			h, at, n = h*10+d, at+size, n+1
		}
		if n == 0 {
			t.fail(at, mismatchDigits, fieldText(fd))
			continue
		}
		parts[0] = h
		for p := 1; p < 3; p++ {
			e, ok := t.literal(hp.sep, at)
			if !ok {
				break
			}
			d1, s1 := digitAt(t.text, e, &t.g.digits)
			d2, s2 := digitAt(t.text, e+s1, &t.g.digits)
			if d1 < 0 || d2 < 0 {
				break
			}
			parts[p], at = d1*10+d2, e+s1+s2
		}
		if parts[0] > 23 || parts[1] > 59 || parts[2] > 59 {
			t.fail(j, mismatchValue, fieldText(fd))
			continue
		}
		e, ok := t.literal(hp.after, at)
		if ok {
			e, ok = t.literal(fd.gmt[1], e)
		}
		if !ok {
			t.fail(e, mismatchText, t.g.zone.GMT)
			continue
		}
		s := r
		s.put(qOffset, sign*(parts[0]*3600+parts[1]*60+parts[2]))
		t.match(k+1, e, s)
	}
	if !read {
		t.fail(j, mismatchSign, fieldText(fd))
	}
}

// resolve turns a complete reading into an answer, or the problems it has (contract/openapi.yaml 0.14.0
// parseDateText, What a reading gives).
func (t *textReader) resolve(r *reading) {
	a, p := t.answerOf(r)
	if p != "" {
		if !slices.Contains(t.problems, p) {
			t.problems = append(t.problems, p)
		}
		return
	}
	if !slices.Contains(t.answers, a) {
		t.answers = append(t.answers, a)
		t.formats = append(t.formats, t.format)
	}
}

func (t *textReader) twoDigit(n int) (int, bool) {
	if t.twoDigitStart == 0 {
		return 0, false
	}
	return t.twoDigitStart + mod(n-t.twoDigitStart, 100), true
}

func (t *textReader) answerOf(r *reading) (answer, gen.ValueProblem) {
	var a answer
	if r.conflict {
		return a, ProblemConflict
	}
	g, s, v := t.g, &r.set, &r.v
	if s[qYearOfEra] {
		y := v[qYearOfEra]
		if r.twoDigitYear {
			var ok bool
			if y, ok = t.twoDigit(y); !ok {
				return a, ProblemIncomplete
			}
		}
		if s[qEra] && v[qEra] == 0 {
			y = 1 - y
		}
		r.put(qYear, y)
	}
	if s[qWeekYear] && r.twoDigitWeekYear {
		y, ok := t.twoDigit(v[qWeekYear])
		if !ok {
			return a, ProblemIncomplete
		}
		v[qWeekYear] = y
	}
	if r.conflict {
		return a, ProblemConflict
	}
	inRange := func(y int) bool { return y >= 1 && y <= 9999 }
	switch {
	case s[qYear] && s[qMonth] && s[qDay]:
		y, m, d := v[qYear], v[qMonth], v[qDay]
		if !inRange(y) {
			return a, ProblemRange
		}
		if d > daysInGregorianMonth(y, m) {
			return a, ProblemDay
		}
		a.hasDate, a.day = true, daysFromCivil(y, m, d)
	case s[qYear] && s[qDayOfYear]:
		y := v[qYear]
		if !inRange(y) {
			return a, ProblemRange
		}
		start := daysFromCivil(y, 1, 1)
		if v[qDayOfYear] > daysFromCivil(y+1, 1, 1)-start {
			return a, ProblemDay
		}
		a.hasDate, a.day = true, start+v[qDayOfYear]-1
	case s[qWeekYear] && s[qWeek] && s[qWeekday]:
		y := v[qWeekYear]
		if !inRange(y) {
			return a, ProblemRange
		}
		day := g.firstWeek(y) + (v[qWeek]-1)*7 + mod(v[qWeekday]-g.week[0], 7)
		if wy, _ := g.weekOfYear(day); wy != y {
			return a, ProblemDay
		}
		a.hasDate, a.day = true, day
	case s[qJulianDay]:
		a.hasDate, a.day = true, v[qJulianDay]-2440588
	}
	if a.hasDate {
		y, m, d := civilFromDays(a.day)
		if !inRange(y) {
			return a, ProblemRange
		}
		wy, w := g.weekOfYear(a.day)
		var want [quantities]int
		want[qYear], want[qMonth], want[qDay], want[qDayOfYear] = y, m, d, a.day-daysFromCivil(y, 1, 1)+1
		want[qWeekYear], want[qWeek], want[qWeekOfMonth] = wy, w, g.weekOfMonth(a.day, d)
		want[qDayOfWeekInMonth], want[qJulianDay], want[qWeekday] = (d-1)/7+1, julianDay(a.day), mod(a.day+4, 7)
		// contract/openapi.yaml 0.14.0 parseDateText reads years 0001 to 9999, all of era 1 (AD, CLDR era key 1).
		want[qQuarter], want[qEra] = (m-1)/3+1, 1
		for _, q := range []int{qYear, qMonth, qDay, qDayOfYear, qWeekYear, qWeek, qWeekOfMonth, qDayOfWeekInMonth, qJulianDay, qWeekday, qQuarter, qEra} {
			if s[q] && v[q] != want[q] {
				return a, ProblemConflict
			}
		}
	}
	if s[qHour] || s[qHour24] || s[qHour12] || s[qHour11] || s[qMillisInDay] {
		hour := -1
		pm := v[qAMPM]
		switch {
		case s[qHour]:
			hour = v[qHour]
		case s[qHour24]:
			hour = v[qHour24] % 24
		case s[qHour12] && s[qAMPM]:
			hour = v[qHour12]%12 + 12*pm
		case s[qHour11] && s[qAMPM]:
			hour = v[qHour11] + 12*pm
		}
		minute, second, frac := v[qMinute], v[qSecond], r.frac
		if s[qMillisInDay] {
			ms := v[qMillisInDay]
			mh, mm, msec, mfrac := ms/3600000, ms/60000%60, ms/1000%60, ms%1000
			mf := strings.TrimRight(strconv.Itoa(1000 + mfrac)[1:], "0")
			if hour >= 0 && hour != mh || s[qMinute] && minute != mm || s[qSecond] && second != msec ||
				r.fracSet && strings.TrimRight(frac, "0") != strings.TrimRight(mf, "0") {
				return a, ProblemConflict
			}
			hour, minute, second = mh, mm, msec
			if !r.fracSet {
				frac = mf
			}
		}
		if s[qHour24] && hour != v[qHour24]%24 || s[qHour12] && hour%12 != v[qHour12]%12 ||
			s[qHour11] && hour%12 != v[qHour11] || s[qAMPM] && hour/12 != pm {
			return a, ProblemConflict
		}
		a.hasTime, a.hour, a.minute, a.second, a.frac = true, hour, minute, second, frac
	}
	if s[qOffset] {
		a.hasOffset, a.offset = true, v[qOffset]
	}
	return a, ""
}

// foldedPosition is the character of s where a folded position (foldText(s)) falls: contract/openapi.yaml 0.14.0
// DateTextMismatch counts Unicode code points of the value.
func foldedPosition(s string, pos int) int {
	n, at := 0, 0
	for _, r := range s {
		if at >= pos {
			return n
		}
		if f, keep := foldRune(r); keep {
			at += utf8.RuneLen(f)
		}
		n++
	}
	return n
}

// ParseDateText reads one value with every format of the request (contract/openapi.yaml 0.14.0 parseDateText).
func ParseDateText(x DateTextFormats, twoDigitStart int, v string) gen.ParsedDateText {
	r := gen.ParsedDateText{Value: v, Problems: []gen.ValueProblem{}}
	if strings.TrimSpace(v) == "" {
		r.Problems = append(r.Problems, ProblemEmpty)
		return r
	}
	t := &textReader{g: x.g, text: strings.TrimRight(foldText(v), " "), twoDigitStart: twoDigitStart}
	start := 0
	for spaceAt(t.text, start) {
		start++
	}
	for i, f := range x.formats {
		t.f, t.format = f, i
		if f.iso {
			t.readISO(start)
			continue
		}
		t.match(0, start, reading{})
	}
	switch {
	case len(t.answers) > 1 || t.steps > readingSteps:
		r.Problems = append(r.Problems, ProblemIncomplete)
		return r
	case len(t.answers) == 0 && len(t.problems) > 0:
		r.Problems = append(r.Problems, t.problems...)
		return r
	case len(t.answers) == 0:
		r.Problems = append(r.Problems, ProblemPattern)
		r.Mismatch = gen.NewOptDateTextMismatch(gen.DateTextMismatch{
			Format: t.miss.format, Position: foldedPosition(v, t.miss.pos), Reason: t.miss.reason, Expected: t.miss.expected,
		})
		return r
	}
	a := t.answers[0]
	r.Valid = true
	r.Format = gen.NewOptString(x.formats[t.formats[0]].text)
	if a.hasDate {
		r.Date = gen.NewOptDate(toTime(a.day))
	}
	if a.hasTime {
		var buf [32]byte
		r.Time = gen.NewOptString(string(appendTime(buf[:0], &dateValue{hour: a.hour, minute: a.minute, second: a.second, frac: a.frac})))
	}
	if a.hasOffset {
		var buf [16]byte
		r.Offset = gen.NewOptString(string(appendOffsetISO(buf[:0], a.offset, false, true, false)))
	}
	return r
}
