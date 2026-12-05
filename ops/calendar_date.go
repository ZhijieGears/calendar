package ops

import (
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

var calendars = once[map[gen.Calendar]calendar]{build: func() map[gen.Calendar]calendar {
	return map[gen.Calendar]calendar{
		gen.CalendarChinese:         chineseCalendar.get(),
		gen.CalendarDangi:           dangiCalendar.get(),
		gen.CalendarHebrew:          hebrew{},
		gen.CalendarIslamicUmalqura: ummalqura{},
		gen.CalendarIslamicCivil:    islamicCivil,
		gen.CalendarIslamicTbla:     islamicTBLA,
		gen.CalendarPersian:         persian{},
		gen.CalendarBuddhist:        gregorianYears{yearOffset: 543},
		gen.CalendarRoc:             gregorianYears{yearOffset: -1911},
		gen.CalendarJapanese:        gregorianYears{},
		gen.CalendarCoptic:          copticCalendar,
		gen.CalendarEthiopic:        ethiopicCalendar,
		gen.CalendarEthioaa:         ethioaaCalendar,
		gen.CalendarIndian:          indian{},
	}
}}

var monthCodes = [2][14]string{{"", "M01", "M02", "M03", "M04", "M05", "M06", "M07", "M08", "M09", "M10", "M11", "M12", "M13"}, {"", "M01L", "M02L", "M03L", "M04L", "M05L", "M06L", "M07L", "M08L", "M09L", "M10L", "M11L", "M12L", "M13L"}}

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
	return n, leap, ok && n >= 1 && (n <= 12 || n == 13 && !leap)
}

func ToCalendarDate(cal gen.Calendar, value string) gen.CalendarDateResult {
	r := gen.CalendarDateResult{Value: value, Problems: []gen.ValueProblem{}}
	day, p := parseDate(value)
	if p != "" {
		r.Problems = append(r.Problems, p)
		return r
	}
	c := calendars.get()[cal]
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
	if era, eraYear, ok := eraOf(cal, day, m.year); ok {
		r.Era = gen.NewOptString(era)
		r.EraYear = gen.NewOptInt(eraYear)
	}
	if cyclicYears(cal) {
		cyclicExtras(&r, m)
	}
	if cal == gen.CalendarChinese {
		chineseExtras(&r, m, day)
	}
	return r
}

func FromCalendarDate(cal gen.Calendar, v gen.CalendarDate) gen.GregorianDateResult {
	r := gen.GregorianDateResult{Value: v, Problems: []gen.ValueProblem{}}
	n, _, ok := parseMonthCode(v.MonthCode)
	if !ok || n == 13 && !thirteenMonths(cal) {
		r.Problems = append(r.Problems, ProblemMonth)
		return r
	}
	year, ok := calendarYear(cal, v)
	if !ok {
		r.Problems = append(r.Problems, ProblemEra)
		return r
	}
	m, p := calendars.get()[cal].month(year, v.MonthCode)
	switch {
	case p != "":
		r.Problems = append(r.Problems, p)
	case v.Day < 1 || v.Day > m.length:
		r.Problems = append(r.Problems, ProblemDay)
	case !within(calendars.get()[cal], m.start+v.Day-1):
		r.Problems = append(r.Problems, ProblemRange)
	case !eraMatches(cal, m.start+v.Day-1, year, v):
		r.Problems = append(r.Problems, ProblemEra)
	default:
		r.Valid = true
		r.Date = gen.NewOptDate(toTime(m.start + v.Day - 1))
	}
	return r
}

func thirteenMonths(cal gen.Calendar) bool {
	return cal == gen.CalendarCoptic || cal == gen.CalendarEthiopic || cal == gen.CalendarEthioaa
}

func calendarYear(cal gen.Calendar, v gen.CalendarDate) (int, bool) {
	code, codeSet := v.Era.Get()
	eraYear, eraYearSet := v.EraYear.Get()
	year, yearSet := v.Year.Get()
	switch {
	case codeSet != eraYearSet:
		return 0, false
	case !codeSet:
		return year, yearSet
	}
	fromEra, ok := yearOfEra(cal, code, eraYear)
	return fromEra, ok && (!yearSet || year == fromEra)
}

func eraMatches(cal gen.Calendar, day, year int, v gen.CalendarDate) bool {
	code, set := v.Era.Get()
	if !set {
		return true
	}
	got, eraYear, _ := eraOf(cal, day, year)
	return got == code && eraYear == v.EraYear.Value
}

func within(c calendar, day int) bool {
	first, last := c.bounds()
	return day >= first && day <= last
}
