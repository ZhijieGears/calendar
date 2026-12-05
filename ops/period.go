package ops

import (
	"fmt"

	"github.com/ZhijieGears/calendar/gen"
)

type PeriodRules struct {
	unit        gen.PeriodRequestUnit
	weekStart   int
	fiscalMonth int
	fiscalDay   int
	namedByEnd  bool
}

func NewPeriodRules(req *gen.PeriodRequest) PeriodRules {
	r := PeriodRules{
		unit: req.Unit, weekStart: 1, fiscalMonth: 1, fiscalDay: 1,
		namedByEnd: req.FiscalYearNamedBy.Value == gen.PeriodRequestFiscalYearNamedByEnd,
	}
	if req.WeekStart.Set {
		r.weekStart = weekdays.get()[req.WeekStart.Value]
	}
	if s := req.FiscalYearStart.Value; len(s) == 5 {
		r.fiscalMonth, _ = digits(s[:2])
		r.fiscalDay, _ = digits(s[3:])
	}
	return r
}

func calendarPeriod(day, months int) (start, end int, y, k int) {
	y, m, _ := civilFromDays(day)
	k = (m - 1) / months
	start = monthStart(y, k*months+1)
	return start, monthStart(y, k*months+months+1) - 1, y, k + 1
}

func (r PeriodRules) fiscalPeriod(day, months int) (start, end, fy, k int) {
	y, m, d := civilFromDays(day)
	if d < r.fiscalDay {
		m--
	}
	t := y*12 + m - 1
	yearStart := t - mod(t-(r.fiscalMonth-1), 12)
	fy = floorDiv(yearStart, 12)
	k = (t - yearStart) / months
	from := yearStart + k*months
	start = monthStart(floorDiv(from, 12), mod(from, 12)+1) + r.fiscalDay - 1
	to := from + months
	end = monthStart(floorDiv(to, 12), mod(to, 12)+1) + r.fiscalDay - 2
	return start, end, fy, k + 1
}

func (r PeriodRules) fiscalLabel(fy int) string {
	if r.namedByEnd && (r.fiscalMonth != 1 || r.fiscalDay != 1) {
		fy++
	}
	return fmt.Sprintf("FY%d", fy)
}

func PeriodOf(r PeriodRules, value string) gen.PeriodResult {
	res := gen.PeriodResult{Value: value, Problems: []gen.ValueProblem{}}
	day, p := parseDate(value)
	if p != "" {
		res.Problems = append(res.Problems, p)
		return res
	}
	var start, end int
	label := ""
	switch r.unit {
	case gen.PeriodRequestUnitWeek:
		start = day - mod(weekday(day)-r.weekStart, 7)
		end = start + 6
		if r.weekStart == 1 {
			ty, _, _ := civilFromDays(start + 3)
			label = fmt.Sprintf("%04d-W%02d", ty, (start+3-daysFromCivil(ty, 1, 1))/7+1)
		}
	case gen.PeriodRequestUnitMonth:
		var y, m int
		start, end, y, m = calendarPeriod(day, 1)
		label = fmt.Sprintf("%04d-%02d", y, m)
	case gen.PeriodRequestUnitQuarter:
		var y, q int
		start, end, y, q = calendarPeriod(day, 3)
		label = fmt.Sprintf("%04d-Q%d", y, q)
	case gen.PeriodRequestUnitHalfYear:
		var y, h int
		start, end, y, h = calendarPeriod(day, 6)
		label = fmt.Sprintf("%04d-H%d", y, h)
	case gen.PeriodRequestUnitYear:
		var y int
		start, end, y, _ = calendarPeriod(day, 12)
		label = fmt.Sprintf("%04d", y)
	case gen.PeriodRequestUnitFiscalMonth:
		var fy, k int
		start, end, fy, k = r.fiscalPeriod(day, 1)
		label = fmt.Sprintf("%s-M%02d", r.fiscalLabel(fy), k)
	case gen.PeriodRequestUnitFiscalQuarter:
		var fy, k int
		start, end, fy, k = r.fiscalPeriod(day, 3)
		label = fmt.Sprintf("%s-Q%d", r.fiscalLabel(fy), k)
	case gen.PeriodRequestUnitFiscalHalfYear:
		var fy, k int
		start, end, fy, k = r.fiscalPeriod(day, 6)
		label = fmt.Sprintf("%s-H%d", r.fiscalLabel(fy), k)
	case gen.PeriodRequestUnitFiscalYear:
		var fy int
		start, end, fy, _ = r.fiscalPeriod(day, 12)
		label = r.fiscalLabel(fy)
	}
	if !inRange(start) || !inRange(end) {
		res.Problems = append(res.Problems, ProblemRange)
		return res
	}
	res.Valid = true
	res.Start = gen.NewOptDate(toTime(start))
	res.End = gen.NewOptDate(toTime(end))
	if label != "" {
		res.Label = gen.NewOptString(label)
	}
	return res
}
