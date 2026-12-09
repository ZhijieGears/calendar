package ops

import (
	"slices"

	"github.com/ZhijieGears/calendar/gen"
)

// readISO reads the folded text from i as ISO 8601-1:2019 (contract/openapi.yaml 0.14.0 parseDateText, ISO 8601):
// calendar, ordinal and week dates, a time after T or a space (RFC 3339 section 5.6), or a time alone.
func (t *textReader) readISO(i int) {
	var a answer
	s := t.text
	extended := true
	switch {
	case i < len(s) && s[i] == 't':
		i++
		// T and three digits is the basic form (T1015); T and hh: the extended one (ISO 8601-1:2019, basic and extended formats).
		extended = len(s) < i+3 || !isDigit(s[i]) || !isDigit(s[i+1]) || !isDigit(s[i+2])
		t.isoTime(&a, i, extended)
		return
	case len(s) >= i+3 && isDigit(s[i]) && isDigit(s[i+1]) && s[i+2] == ':':
		t.isoTime(&a, i, true)
		return
	}
	y, ok := t.isoDigits(i, 4)
	if !ok {
		t.fail(i, mismatchDigits, "YYYY")
		return
	}
	i += 4
	if y < 1 {
		t.isoProblem(ProblemRange)
		return
	}
	switch {
	case i == len(s):
		t.isoProblem(ProblemIncomplete)
		return
	case s[i] == '-':
		i++
	case s[i] == 'w':
		extended = false
	case isDigit(s[i]):
		extended = false
	default:
		t.fail(i, mismatchText, "-")
		return
	}
	var p gen.ValueProblem
	switch {
	case i < len(s) && s[i] == 'w':
		i, p = t.isoWeekDate(&a, y, i+1, extended)
	case runDigits(s, i) == 3:
		doy, _ := t.isoDigits(i, 3)
		i += 3
		if doy < 1 || doy > 366 {
			t.fail(i-3, mismatchValue, "DDD")
			return
		}
		if doy > daysFromCivil(y+1, 1, 1)-daysFromCivil(y, 1, 1) {
			p = ProblemDay
		}
		a.day = daysFromCivil(y, 1, 1) + doy - 1
	default:
		i, p = t.isoMonthDay(&a, y, i, extended)
	}
	if i < 0 {
		return
	}
	a.hasDate = true
	if p != "" {
		t.isoProblem(p)
		return
	}
	switch {
	case i == len(s):
		t.give(a)
	case s[i] == 't' || s[i] == ' ':
		t.isoTime(&a, i+1, extended)
	default:
		t.fail(i, mismatchText, "T")
	}
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func runDigits(s string, i int) int {
	n := 0
	for i+n < len(s) && isDigit(s[i+n]) {
		n++
	}
	return n
}

func (t *textReader) isoDigits(i, n int) (int, bool) {
	if runDigits(t.text, i) < n {
		return 0, false
	}
	v, _ := digits(t.text[i : i+n])
	return v, true
}

// isoMonthDay reads MM-DD or MMDD (ISO 8601-1:2019 calendar dates); i is -1 after a mismatch.
func (t *textReader) isoMonthDay(a *answer, y, i int, extended bool) (int, gen.ValueProblem) {
	s := t.text
	m, ok := t.isoDigits(i, 2)
	switch {
	case !ok:
		t.fail(i, mismatchDigits, "MM")
		return -1, ""
	case m < 1 || m > 12:
		t.fail(i, mismatchValue, "MM")
		return -1, ""
	}
	i += 2
	switch {
	case extended && i == len(s):
		return -1, t.isoProblem(ProblemIncomplete)
	case extended && s[i] != '-':
		t.fail(i, mismatchText, "-")
		return -1, ""
	case extended:
		i++
	}
	d, ok := t.isoDigits(i, 2)
	switch {
	case !ok:
		t.fail(i, mismatchDigits, "DD")
		return -1, ""
	case d < 1 || d > 31:
		t.fail(i, mismatchValue, "DD")
		return -1, ""
	}
	if d > daysInGregorianMonth(y, m) {
		return i + 2, ProblemDay
	}
	a.day = daysFromCivil(y, m, d)
	return i + 2, ""
}

// isoWeekDate reads ww-D or wwD after the W, in the weeks of ISO 8601-1:2019: Monday first, week 1 holding 4 January.
func (t *textReader) isoWeekDate(a *answer, y, i int, extended bool) (int, gen.ValueProblem) {
	s := t.text
	w, ok := t.isoDigits(i, 2)
	switch {
	case !ok:
		t.fail(i, mismatchDigits, "ww")
		return -1, ""
	case w < 1 || w > 53:
		t.fail(i, mismatchValue, "ww")
		return -1, ""
	}
	i += 2
	if extended {
		if i == len(s) || s[i] != '-' {
			if i == len(s) {
				return -1, t.isoProblem(ProblemIncomplete)
			}
			t.fail(i, mismatchText, "-")
			return -1, ""
		}
		i++
	} else if i == len(s) {
		return -1, t.isoProblem(ProblemIncomplete)
	}
	d, ok := t.isoDigits(i, 1)
	switch {
	case !ok:
		t.fail(i, mismatchDigits, "D")
		return -1, ""
	case d < 1 || d > 7:
		t.fail(i, mismatchValue, "D")
		return -1, ""
	}
	iso := gregorianText{week: [2]int{1, 4}}
	day := iso.firstWeek(y) + (w-1)*7 + d - 1
	if wy, _ := iso.weekOfYear(day); wy != y {
		return i + 1, ProblemDay
	}
	a.day = day
	return i + 1, ""
}

// isoTime reads hh:mm[:ss[.f]] (extended) or hhmm[ss[.f]] (basic) and a zone designator (ISO 8601-1:2019).
func (t *textReader) isoTime(a *answer, i int, extended bool) {
	s := t.text
	var parts [3]int
	names := [3]string{"hh", "mm", "ss"}
	n := 0
	for n < 3 {
		if n > 0 && extended {
			if i >= len(s) || s[i] != ':' {
				break
			}
			i++
		}
		v, ok := t.isoDigits(i, 2)
		if !ok {
			// contract/openapi.yaml 0.14.0 parseDateText: seconds may be left out, hours and minutes may not.
			if n == 2 && !extended {
				break
			}
			t.fail(i, mismatchDigits, names[n])
			return
		}
		parts[n], i, n = v, i+2, n+1
	}
	if n < 2 {
		t.fail(i, mismatchText, ":")
		return
	}
	var frac []byte
	if n == 3 && i < len(s) && (s[i] == '.' || s[i] == ',') {
		k := runDigits(s, i+1)
		if k < 1 || k > 9 {
			t.fail(i+1, mismatchDigits, "s")
			return
		}
		frac = []byte(s[i+1 : i+1+k])
		i += 1 + k
	}
	switch {
	case parts[0] > 24 || parts[1] > 59 || parts[2] > 60:
		t.fail(i, mismatchValue, "hh:mm:ss")
		return
	case parts[0] == 24 || parts[2] == 60:
		t.isoProblem(ProblemRange)
		return
	}
	a.hasTime, a.hour, a.minute, a.second, a.frac = true, parts[0], parts[1], parts[2], string(frac)
	switch {
	case i == len(s):
		t.give(*a)
		return
	case s[i] == 'z' && i+1 == len(s):
		a.hasOffset = true
		t.give(*a)
		return
	}
	sign, k := signAt(s, i)
	if sign == 0 || k != 1 {
		t.fail(i, mismatchSign, "Z")
		return
	}
	i++
	h, ok := t.isoDigits(i, 2)
	if !ok {
		t.fail(i, mismatchDigits, "hh")
		return
	}
	i += 2
	m := 0
	if i < len(s) {
		if extended {
			if s[i] != ':' {
				t.fail(i, mismatchText, ":")
				return
			}
			i++
		}
		if m, ok = t.isoDigits(i, 2); !ok {
			t.fail(i, mismatchDigits, "mm")
			return
		}
		i += 2
	}
	if h > 23 || m > 59 {
		t.fail(i, mismatchValue, "hh:mm")
		return
	}
	if i < len(s) {
		t.fail(i, mismatchEnd, "")
		return
	}
	a.hasOffset, a.offset = true, sign*(h*3600+m*60)
	t.give(*a)
}

func (t *textReader) give(a answer) {
	if !slices.Contains(t.answers, a) {
		t.answers = append(t.answers, a)
		t.formats = append(t.formats, t.format)
	}
}

func (t *textReader) isoProblem(p gen.ValueProblem) gen.ValueProblem {
	if !slices.Contains(t.problems, p) {
		t.problems = append(t.problems, p)
	}
	return p
}
