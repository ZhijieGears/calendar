package ops

import "github.com/ZhijieGears/calendar/gen"

// The arithmetic Hebrew calendar as given by E.M. Reingold and N. Dershowitz, Calendrical Calculations, 4th ed.
// (2018), chapter 8 (https://www.cs.tau.ac.il/~nachum/calendar-book/fourth-edition/): the molad of Tishrei, the
// four postponements (dehiyyot) and the month lengths.

type hebrew struct{}

// R.D. -1373427, 7 October 3761 BCE (Julian), counted here from 1970-01-01.
const hebrewEpoch = -1373427 - 719163

func hebrewLeap(y int) bool { return mod(7*y+1, 19) < 7 }

func hebrewElapsedDays(y int) int {
	months := floorDiv(235*y-234, 19)
	parts := 12084 + 13753*months
	days := 29*months + floorDiv(parts, 25920)
	if mod(3*(days+1), 7) < 3 {
		return days + 1
	}
	return days
}

func hebrewNewYear(y int) int {
	ny0, ny1, ny2 := hebrewElapsedDays(y-1), hebrewElapsedDays(y), hebrewElapsedDays(y+1)
	switch {
	case ny2-ny1 == 356:
		ny1 += 2
	case ny1-ny0 == 382:
		ny1++
	}
	return hebrewEpoch + ny1
}

func hebrewMonths(y int, f func(code string, length int) bool) {
	n := hebrewNewYear(y+1) - hebrewNewYear(y)
	heshvan, kislev := 29, 30
	if n%10 == 5 {
		heshvan = 30
	}
	if n%10 == 3 {
		kislev = 29
	}
	lengths := []int{30, heshvan, kislev, 29, 30, 29, 30, 29, 30, 29, 30, 29}
	for i, l := range lengths {
		if i == 5 && hebrewLeap(y) && !f("M05L", 30) {
			return
		}
		if !f(monthCode(i+1, false), l) {
			return
		}
	}
}

func (hebrew) bounds() (int, int) { return minDay, maxDay }

func (hebrew) monthOf(day int) (month, bool) {
	y := floorDiv((day-hebrewEpoch)*98496, 35975351) + 1
	for hebrewNewYear(y) > day {
		y--
	}
	for hebrewNewYear(y+1) <= day {
		y++
	}
	m := month{year: y, start: hebrewNewYear(y), monthsInYear: 12}
	if hebrewLeap(y) {
		m.monthsInYear = 13
	}
	hebrewMonths(y, func(code string, length int) bool {
		m.ordinal++
		m.code, m.length = code, length
		if day < m.start+length {
			return false
		}
		m.start += length
		return true
	})
	return m, true
}

func (h hebrew) month(year int, code string) (month, gen.ValueProblem) {
	if year < 3700 || year > 13800 {
		return month{}, ProblemRange
	}
	var m month
	found := false
	start := hebrewNewYear(year)
	ordinal := 0
	hebrewMonths(year, func(c string, length int) bool {
		ordinal++
		if c == code {
			m, found = month{year: year, ordinal: ordinal, code: c, start: start, length: length}, true
			return false
		}
		start += length
		return true
	})
	if !found {
		return month{}, ProblemMonth
	}
	return m, ""
}
