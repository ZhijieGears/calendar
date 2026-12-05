package ops

import "github.com/ZhijieGears/calendar/gen"

func monthStart(y, m int) int {
	t := y*12 + m - 1
	return daysFromCivil(floorDiv(t, 12), mod(t, 12)+1, 1)
}

func addMonths(day, n int, lastDay bool) int {
	y, m, d := civilFromDays(day)
	t := y*12 + m - 1 + n
	ny, nm := floorDiv(t, 12), mod(t, 12)+1
	dim := daysInGregorianMonth(ny, nm)
	if d > dim || lastDay && d == daysInGregorianMonth(y, m) {
		d = dim
	}
	return daysFromCivil(ny, nm, d)
}

func inRange(day int) bool { return day >= minDay && day <= maxDay }

func AddToDate(req *gen.AddRequest, w WorkingDays, value string) gen.DateResult {
	r := gen.DateResult{Value: value, Problems: []gen.ValueProblem{}}
	day, p := parseDate(value)
	if p != "" {
		r.Problems = append(r.Problems, p)
		return r
	}
	lastDay := req.EndOfMonth.Value == gen.AddRequestEndOfMonthLastDay
	switch req.Unit {
	case gen.AddRequestUnitDay:
		day += req.Amount
	case gen.AddRequestUnitWeek:
		day += 7 * req.Amount
	case gen.AddRequestUnitMonth:
		day = addMonths(day, req.Amount, lastDay)
	case gen.AddRequestUnitYear:
		day = addMonths(day, 12*req.Amount, lastDay)
	case gen.AddRequestUnitBusinessDay:
		start := day
		day = w.add(day, req.Amount)
		if !w.Covers(start, day) {
			r.Problems = append(r.Problems, ProblemRange)
			return r
		}
	}
	if !inRange(day) {
		r.Problems = append(r.Problems, ProblemRange)
		return r
	}
	r.Valid = true
	r.Date = gen.NewOptDate(toTime(day))
	return r
}

func wholeMonths(start, end int) int {
	y1, m1, _ := civilFromDays(start)
	y2, m2, _ := civilFromDays(end)
	m := (y2-y1)*12 + m2 - m1
	switch {
	case m > 0 && addMonths(start, m, false) > end:
		m--
	case m < 0 && addMonths(start, m, false) < end:
		m++
	}
	return m
}

func CountBetween(unit gen.BetweenRequestUnit, w WorkingDays, v gen.DateRange) gen.CountResult {
	r := gen.CountResult{Value: v, Problems: []gen.ValueProblem{}}
	start, p1 := parseDate(v.Start)
	end, p2 := parseDate(v.End)
	for _, p := range []gen.ValueProblem{p1, p2} {
		if p != "" {
			r.Problems = append(r.Problems, p)
			return r
		}
	}
	var n int
	switch unit {
	case gen.BetweenRequestUnitDay:
		n = end - start
	case gen.BetweenRequestUnitBusinessDay:
		if !w.Covers(start, end) {
			r.Problems = append(r.Problems, ProblemRange)
			return r
		}
		n = w.between(start, end)
	case gen.BetweenRequestUnitMonth:
		n = wholeMonths(start, end)
	case gen.BetweenRequestUnitYear:
		n = wholeMonths(start, end) / 12
	}
	r.Valid = true
	r.Count = gen.NewOptInt(n)
	return r
}
