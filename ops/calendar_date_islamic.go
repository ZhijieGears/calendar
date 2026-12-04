package ops

import "github.com/ZhijieGears/calendar/gen"

// The tabular Islamic calendar as given by E.M. Reingold and N. Dershowitz, Calendrical Calculations, 4th ed.
// (2018), chapter 7 (https://www.cs.tau.ac.il/~nachum/calendar-book/fourth-edition/), with the epoch R.D. 227015
// (Friday 16 July 622, Julian).

type islamicCivil struct{}

const rdOffset = 719163

const islamicEpoch = 227015 - rdOffset

func islamicFixed(y, m, d int) int {
	return d + 29*(m-1) + floorDiv(6*m-1, 11) + (y-1)*354 + floorDiv(3+11*y, 30) + islamicEpoch - 1
}

func islamicMonthLength(y, m int) int {
	if m%2 == 1 || m == 12 && mod(14+11*y, 30) < 11 {
		return 30
	}
	return 29
}

func (islamicCivil) bounds() (int, int) { return islamicFixed(1, 1, 1), maxDay }

func (islamicCivil) monthOf(day int) (month, bool) {
	y := floorDiv(30*(day-islamicEpoch)+10646, 10631)
	m := floorDiv(11*(day-islamicFixed(y, 1, 1))+330, 325)
	return month{
		year: y, ordinal: m, code: monthCode(m, false), start: islamicFixed(y, m, 1),
		length: islamicMonthLength(y, m), monthsInYear: 12,
	}, true
}

func (islamicCivil) month(year int, code string) (month, gen.ValueProblem) {
	n, leap, _ := parseMonthCode(code)
	if leap {
		return month{}, ProblemMonth
	}
	if year < 1 || year > 10000 {
		return month{}, ProblemRange
	}
	return month{
		year: year, ordinal: n, code: code, start: islamicFixed(year, n, 1),
		length: islamicMonthLength(year, n), monthsInYear: 12,
	}, ""
}

type ummalqura struct{}

var ummalquraYearStarts = func() []int {
	start, _ := parseDate(ummalquraStart)
	out := make([]int, len(ummalquraMonths)+1)
	for i, months := range ummalquraMonths {
		out[i] = start
		for k := range 12 {
			start += ummalquraLength(months, k)
		}
	}
	out[len(ummalquraMonths)] = start
	return out
}()

func ummalquraLength(months string, k int) int { return int(months[k]-'a') + 28 }

func (ummalqura) bounds() (int, int) {
	return ummalquraYearStarts[0], ummalquraYearStarts[len(ummalquraMonths)] - 1
}

func (ummalqura) monthOf(day int) (month, bool) {
	i := 0
	for i+1 < len(ummalquraMonths) && ummalquraYearStarts[i+1] <= day {
		i++
	}
	start := ummalquraYearStarts[i]
	for k := range 12 {
		l := ummalquraLength(ummalquraMonths[i], k)
		if day < start+l {
			return month{year: 1356 + i, ordinal: k + 1, code: monthCode(k+1, false), start: start, length: l, monthsInYear: 12}, true
		}
		start += l
	}
	return month{}, false
}

func (ummalqura) month(year int, code string) (month, gen.ValueProblem) {
	n, leap, _ := parseMonthCode(code)
	if leap {
		return month{}, ProblemMonth
	}
	i := year - 1356
	if i < 0 || i >= len(ummalquraMonths) {
		return month{}, ProblemRange
	}
	start := ummalquraYearStarts[i]
	for k := range n - 1 {
		start += ummalquraLength(ummalquraMonths[i], k)
	}
	return month{year: year, ordinal: n, code: code, start: start, length: ummalquraLength(ummalquraMonths[i], n-1), monthsInYear: 12}, ""
}
