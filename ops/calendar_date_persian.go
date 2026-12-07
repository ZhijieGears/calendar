package ops

import (
	"sort"

	"github.com/ZhijieGears/calendar/gen"
)

type persian struct{}

var persianYearStarts = once[[]int]{build: func() []int {
	start, _ := parseDate(persianStart)
	out := make([]int, len(persianLeap)+1)
	for i := range persianLeap {
		out[i] = start
		start += 365 + int(persianLeap[i]-'0')
	}
	out[len(persianLeap)] = start
	return out
}}

func persianMonthLength(i, m int) int {
	switch {
	case m <= 6:
		return 31
	case m <= 11:
		return 30
	}
	return 29 + int(persianLeap[i]-'0')
}

func persianMonthStart(i, m int) int {
	// Month 7 starts 186 days in either way (31 × 6 and 186 + 30 × 0, Iran's calendar law (1925)).
	// equivalent mutant: CONDITIONALS_BOUNDARY: m <= 7 and m < 7 read the same.
	if m <= 7 {
		return persianYearStarts.get()[i] + 31*(m-1)
	}
	return persianYearStarts.get()[i] + 186 + 30*(m-7)
}

func (persian) bounds() (int, int) {
	return persianYearStarts.get()[0], persianYearStarts.get()[len(persianLeap)] - 1
}

func (persian) monthOf(day int) (month, bool) {
	starts := persianYearStarts.get()
	i := sort.SearchInts(starts[:len(persianLeap)], day+1) - 1
	doy := day - starts[i]
	m := doy/31 + 1
	// Day 186 of the year starts month 7 (Iran's calendar law (1925)) and 186/31 + 1 = 7.
	// equivalent mutant: CONDITIONALS_BOUNDARY: doy >= 186 and doy > 186 read the same.
	if doy >= 186 {
		m = (doy-186)/30 + 7
	}
	return month{
		year: 1206 + i, ordinal: m, code: monthCode(m, false), start: persianMonthStart(i, m),
		length: persianMonthLength(i, m), monthsInYear: 12,
	}, true
}

func (persian) month(year int, code string) (month, gen.ValueProblem) {
	n, leap, _ := parseMonthCode(code)
	if leap {
		return month{}, ProblemMonth
	}
	i := year - 1206
	if i < 0 || i >= len(persianLeap) {
		return month{}, ProblemRange
	}
	return month{
		year: year, ordinal: n, code: code, start: persianMonthStart(i, n),
		length: persianMonthLength(i, n), monthsInYear: 12,
	}, ""
}
