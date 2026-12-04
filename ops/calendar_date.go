package ops

import (
	"fmt"

	"github.com/ZhijieGears/calendar/gen"
)

type month struct {
	year, ordinal int
	code          string
	start, length int
	monthsInYear  int
}

type calendar interface {
	monthOf(day int) (month, bool)
	month(year int, code string) (month, gen.ValueProblem)
	bounds() (first, last int)
}

var calendars = map[gen.Calendar]calendar{
	gen.CalendarChinese:         chinese{},
	gen.CalendarHebrew:          hebrew{},
	gen.CalendarIslamicUmalqura: ummalqura{},
	gen.CalendarIslamicCivil:    islamicCivil{},
	gen.CalendarPersian:         persian{},
}

var monthCodes = func() (out [2][13]string) {
	for n := 1; n <= 12; n++ {
		out[0][n] = fmt.Sprintf("M%02d", n)
		out[1][n] = out[0][n] + "L"
	}
	return out
}()

func monthCode(n int, leap bool) string {
	if leap {
		return monthCodes[1][n]
	}
	return monthCodes[0][n]
}

func parseMonthCode(code string) (n int, leap, ok bool) {
	if len(code) == 4 && code[3] == 'L' {
		leap, code = true, code[:3]
	}
	if len(code) != 3 || code[0] != 'M' {
		return 0, false, false
	}
	n, ok = digits(code[1:])
	return n, leap, ok && n >= 1 && n <= 12
}

func ToCalendarDate(cal gen.Calendar, value string) gen.CalendarDateResult {
	r := gen.CalendarDateResult{Value: value, Problems: []gen.ValueProblem{}}
	day, p := parseDate(value)
	if p != "" {
		r.Problems = append(r.Problems, p)
		return r
	}
	c := calendars[cal]
	if !within(c, day) {
		r.Problems = append(r.Problems, ProblemRange)
		return r
	}
	m, ok := c.monthOf(day)
	if !ok {
		r.Problems = append(r.Problems, ProblemRange)
		return r
	}
	r.Valid = true
	r.Year = gen.NewOptInt(m.year)
	r.MonthCode = gen.NewOptString(m.code)
	r.Month = gen.NewOptInt(m.ordinal)
	r.Day = gen.NewOptInt(day - m.start + 1)
	r.DaysInMonth = gen.NewOptInt(m.length)
	r.MonthsInYear = gen.NewOptInt(m.monthsInYear)
	if cal == gen.CalendarChinese {
		chineseExtras(&r, m, day)
	}
	return r
}

func FromCalendarDate(cal gen.Calendar, v gen.CalendarDate) gen.GregorianDateResult {
	r := gen.GregorianDateResult{Value: v, Problems: []gen.ValueProblem{}}
	if _, _, ok := parseMonthCode(v.MonthCode); !ok {
		r.Problems = append(r.Problems, ProblemMonth)
		return r
	}
	m, p := calendars[cal].month(v.Year, v.MonthCode)
	switch {
	case p != "":
		r.Problems = append(r.Problems, p)
	case v.Day < 1 || v.Day > m.length:
		r.Problems = append(r.Problems, ProblemDay)
	case !within(calendars[cal], m.start+v.Day-1):
		r.Problems = append(r.Problems, ProblemRange)
	default:
		r.Valid = true
		r.Date = gen.NewOptDate(toTime(m.start + v.Day - 1))
	}
	return r
}

func within(c calendar, day int) bool {
	first, last := c.bounds()
	return day >= first && day <= last
}
