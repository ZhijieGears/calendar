package ops

import (
	"time"

	"github.com/ZhijieGears/calendar/gen"
)

func floorDiv(a, b int) int {
	q := a / b
	if (a%b != 0) && ((a < 0) != (b < 0)) {
		q--
	}
	return q
}

func mod(a, b int) int { return a - b*floorDiv(a, b) }

// daysFromCivil and civilFromDays follow Howard Hinnant, "chrono-Compatible Low-Level Date Algorithms"
// (https://howardhinnant.github.io/date_algorithms.html).
func daysFromCivil(y, m, d int) int {
	if m <= 2 {
		y--
	}
	era := floorDiv(y, 400)
	yoe := y - era*400
	mp := (m + 9) % 12
	doy := (153*mp+2)/5 + d - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return era*146097 + doe - 719468
}

func civilFromDays(z int) (y, m, d int) {
	z += 719468
	era := floorDiv(z, 146097)
	doe := z - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	y = yoe + era*400
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	d = doy - (153*mp+2)/5 + 1
	if mp < 10 {
		m = mp + 3
	} else {
		m = mp - 9
	}
	if m <= 2 {
		y++
	}
	return y, m, d
}

func isLeapGregorian(y int) bool { return y%4 == 0 && (y%100 != 0 || y%400 == 0) }

func daysInGregorianMonth(y, m int) int {
	switch m {
	case 2:
		if isLeapGregorian(y) {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	}
	return 31
}

func digits(s string) (int, bool) {
	n := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, len(s) > 0
}

func parseDate(s string) (int, gen.ValueProblem) {
	if s == "" {
		return 0, ProblemEmpty
	}
	if len(s) != 10 || s[4] != '-' || s[7] != '-' {
		return 0, ProblemDate
	}
	y, ok1 := digits(s[:4])
	m, ok2 := digits(s[5:7])
	d, ok3 := digits(s[8:])
	if !ok1 || !ok2 || !ok3 || y < 1 || m < 1 || m > 12 || d < 1 || d > daysInGregorianMonth(y, m) {
		return 0, ProblemDate
	}
	return daysFromCivil(y, m, d), ""
}

func toTime(days int) time.Time {
	y, m, d := civilFromDays(days)
	return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
}

func dateText(days int) string {
	const d10 = "0123456789"
	y, m, d := civilFromDays(days)
	b := [10]byte{d10[y/1000], d10[y/100%10], d10[y/10%10], d10[y%10], '-', d10[m/10], d10[m%10], '-', d10[d/10], d10[d%10]}
	return string(b[:])
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// 0001-01-01 and 9999-12-31 as days since 1970-01-01 (daysFromCivil).
const minDay, maxDay = -719162, 2932896
