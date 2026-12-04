package ops

import "github.com/ZhijieGears/calendar/gen"

func ExpandShifts(v gen.ShiftPattern) gen.ShiftResult {
	r := gen.ShiftResult{Value: v, Problems: []gen.ValueProblem{}}
	anchor, p1 := parseDate(v.Anchor)
	from, p2 := parseDate(v.From)
	to, p3 := parseDate(v.To)
	for _, p := range []gen.ValueProblem{p1, p2, p3} {
		if p != "" {
			r.Problems = append(r.Problems, p)
			return r
		}
	}
	if to < from || to-from > 3660 {
		r.Problems = append(r.Problems, ProblemRange)
		return r
	}
	n := len(v.Pattern)
	r.Shifts = make([]string, 0, to-from+1)
	for d := from; d <= to; d++ {
		r.Shifts = append(r.Shifts, v.Pattern[mod(d-anchor, n)])
	}
	r.Valid = true
	return r
}
