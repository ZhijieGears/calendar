package ops

import "github.com/ZhijieGears/calendar/gen"

type gregorianYears struct{ yearOffset int }

func (gregorianYears) bounds() (int, int) { return minDay, maxDay }

func (c gregorianYears) monthOf(day int) (month, bool) {
	y, m, d := civilFromDays(day)
	return month{
		year: y + c.yearOffset, ordinal: m, code: monthCode(m, false), start: day - d + 1,
		length: daysInGregorianMonth(y, m), monthsInYear: 12,
	}, true
}

func (c gregorianYears) month(year int, code string) (month, gen.ValueProblem) {
	n, leap, _ := parseMonthCode(code)
	y := year - c.yearOffset
	switch {
	case leap || n > 12:
		return month{}, ProblemMonth
	case y < 1 || y > 9999:
		return month{}, ProblemRange
	}
	return month{
		year: year, ordinal: n, code: code, start: daysFromCivil(y, n, 1),
		length: daysInGregorianMonth(y, n), monthsInYear: 12,
	}, ""
}

// The Coptic and Ethiopian calendars after E.M. Reingold and N. Dershowitz, Calendrical Calculations, 4th ed.
// (2018), chapter 4 (https://www.cs.tau.ac.il/~nachum/calendar-book/fourth-edition/): twelve months of 30 days and
// a thirteenth of 5 days, 6 when the year leaves 3 divided by 4. The epochs are R.D. 103605 (Coptic, 29 August 284
// Julian) and R.D. 2796 (Ethiopic, 29 August 8 Julian); ethioaa counts the Ethiopic years 5500 later (ICU 78
// EthiopicCalendar, AMETE_MIHRET_DELTA). The epochs stay in R.D., as for islamicTabular.
type coptic struct{ rd, yearOffset int }

var (
	copticCalendar   = coptic{rd: 103605}
	ethiopicCalendar = coptic{rd: 2796}
	ethioaaCalendar  = coptic{rd: 2796, yearOffset: 5500}
)

func (c coptic) epoch() int { return c.rd - rdOffset }

func (c coptic) fixed(y, m, d int) int {
	return c.epoch() - 1 + 365*(y-1) + floorDiv(y, 4) + 30*(m-1) + d
}

func copticMonthLength(y, m int) int {
	switch {
	case m < 13:
		return 30
	case mod(y, 4) == 3:
		return 6
	}
	return 5
}

func (coptic) bounds() (int, int) { return minDay, maxDay }

func (c coptic) monthOf(day int) (month, bool) {
	y := floorDiv(4*(day-c.epoch())+1463, 1461)
	m := floorDiv(day-c.fixed(y, 1, 1), 30) + 1
	return month{
		year: y + c.yearOffset, ordinal: m, code: monthCode(m, false), start: c.fixed(y, m, 1),
		length: copticMonthLength(y, m), monthsInYear: 13,
	}, true
}

func (c coptic) month(year int, code string) (month, gen.ValueProblem) {
	n, leap, _ := parseMonthCode(code)
	y := year - c.yearOffset
	switch {
	case leap:
		return month{}, ProblemMonth
	case y < -1000 || y > 11000:
		return month{}, ProblemRange
	}
	return month{
		year: year, ordinal: n, code: code, start: c.fixed(y, n, 1),
		length: copticMonthLength(y, n), monthsInYear: 13,
	}, ""
}

// The Indian national calendar as ICU 78 IndianCalendar computes it
// (https://github.com/unicode-org/icu/blob/release-78.3/icu4c/source/i18n/indiancal.cpp): Saka year y begins on 22 March of Gregorian
// year y + 78, on 21 March when that Gregorian year is a leap year; Chaitra has 30 days (31 in those years), the
// next five months 31 and the last six 30.
type indian struct{}

func indianYearStart(y int) (start int, leap bool) {
	g := y + 78
	leap = isLeapGregorian(g)
	if leap {
		return daysFromCivil(g, 3, 21), true
	}
	return daysFromCivil(g, 3, 22), false
}

func indianMonth(y, m int) month {
	start, leap := indianYearStart(y)
	first := 30
	if leap {
		first = 31
	}
	out := month{year: y, ordinal: m, code: monthCode(m, false), start: start, length: first, monthsInYear: 12}
	switch {
	case m == 1:
	case m <= 6:
		out.start, out.length = start+first+31*(m-2), 31
	default:
		out.start, out.length = start+first+31*5+30*(m-7), 30
	}
	return out
}

func (indian) bounds() (int, int) { return minDay, maxDay }

func (indian) monthOf(day int) (month, bool) {
	gy, _, _ := civilFromDays(day)
	y := gy - 78
	if start, _ := indianYearStart(y); day < start {
		y--
	}
	m := 12
	// equivalent mutant: CONDITIONALS_BOUNDARY: day is on or after the start of Chaitra (month 1), so the loop stops at m == 1 either way.
	for m > 1 && indianMonth(y, m).start > day {
		m--
	}
	return indianMonth(y, m), true
}

func (indian) month(year int, code string) (month, gen.ValueProblem) {
	n, leap, _ := parseMonthCode(code)
	switch {
	case leap || n > 12:
		return month{}, ProblemMonth
	case year < -78 || year > 9922:
		return month{}, ProblemRange
	}
	return indianMonth(year, n), ""
}
