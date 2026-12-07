package ops

import (
	"sort"

	"github.com/ZhijieGears/calendar/gen"
)

// The tabular Islamic calendar as given by E.M. Reingold and N. Dershowitz, Calendrical Calculations, 4th ed.
// (2018), chapter 7 (https://www.cs.tau.ac.il/~nachum/calendar-book/fourth-edition/), with the epoch R.D. 227015
// (Friday 16 July 622, Julian); islamic-tbla takes the astronomical epoch a day earlier (ICU 78
// IslamicTBLACalendar).
type islamicTabular struct{ rd int }

// The epochs stay in R.D. as the book gives them: an initializer that computed days since 1970-01-01 would run
// before coverage counts (gremlins v0.7.0 reports it not covered), so epoch converts them where it is used.
var (
	islamicCivil = islamicTabular{rd: 227015}
	islamicTBLA  = islamicTabular{rd: 227014}
)

// rdOffset is R.D. 1 (0001-01-01, proleptic Gregorian) less one in days before 1970-01-01 (TestRDOffset).
const rdOffset = 719163

func (c islamicTabular) epoch() int { return c.rd - rdOffset }

func (c islamicTabular) fixed(y, m, d int) int {
	return d + 29*(m-1) + floorDiv(6*m-1, 11) + (y-1)*354 + floorDiv(3+11*y, 30) + c.epoch() - 1
}

func islamicMonthLength(y, m int) int {
	if m%2 == 1 || m == 12 && mod(14+11*y, 30) < 11 {
		return 30
	}
	return 29
}

func (c islamicTabular) bounds() (int, int) { return c.fixed(1, 1, 1), maxDay }

func (c islamicTabular) monthOf(day int) (month, bool) {
	y := floorDiv(30*(day-c.epoch())+10646, 10631)
	m := floorDiv(11*(day-c.fixed(y, 1, 1))+330, 325)
	return month{
		year: y, ordinal: m, code: monthCode(m, false), start: c.fixed(y, m, 1),
		length: islamicMonthLength(y, m), monthsInYear: 12,
	}, true
}

func (c islamicTabular) month(year int, code string) (month, gen.ValueProblem) {
	n, leap, _ := parseMonthCode(code)
	if leap || n > 12 {
		return month{}, ProblemMonth
	}
	// Only keeps fixed from overflowing: any year outside 1 to 10000 AH also falls outside 0001 to 9999
	// (contract/openapi.yaml 0.13.0) and gets range from within.
	// equivalent mutant: INVERT_LOGICAL, CONDITIONALS_BOUNDARY: || and && or > and >= give the same answers.
	if year < 1 || year > 10000 {
		return month{}, ProblemRange
	}
	return month{
		year: year, ordinal: n, code: code, start: c.fixed(year, n, 1),
		length: islamicMonthLength(year, n), monthsInYear: 12,
	}, ""
}

type ummalqura struct{}

var ummalquraYearStarts = once[[]int]{build: func() []int {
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
}}

func ummalquraLength(months string, k int) int { return int(months[k]-'a') + 28 }

func (ummalqura) bounds() (int, int) {
	// A day past the end of the table (1500 AH, van Gent) that this lets through finds no month in monthOf and gets
	// range there too.
	// equivalent mutant: ARITHMETIC_BASE, INVERT_NEGATIVES: a bound past the table's end changes no answer.
	return ummalquraYearStarts.get()[0], ummalquraYearStarts.get()[len(ummalquraMonths)] - 1
}

func (ummalqura) monthOf(day int) (month, bool) {
	starts := ummalquraYearStarts.get()
	i := sort.SearchInts(starts[:len(ummalquraMonths)], day+1) - 1
	start := starts[i]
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
	start := ummalquraYearStarts.get()[i]
	for k := range n - 1 {
		start += ummalquraLength(ummalquraMonths[i], k)
	}
	return month{year: year, ordinal: n, code: code, start: start, length: ummalquraLength(ummalquraMonths[i], n-1), monthsInYear: 12}, ""
}
