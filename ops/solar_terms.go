package ops

import "github.com/ZhijieGears/calendar/gen"

var solarTermNames = []string{
	"小寒", "大寒", "立春", "雨水", "惊蛰", "春分", "清明", "谷雨", "立夏", "小满", "芒种", "夏至",
	"小暑", "大暑", "立秋", "处暑", "白露", "秋分", "寒露", "霜降", "立冬", "小雪", "大雪", "冬至",
}

func SolarTerms(year int) gen.SolarTermsResult {
	r := gen.SolarTermsResult{Value: year, Problems: []gen.ValueProblem{}}
	if year < 1901 || year > 2100 {
		r.Problems = append(r.Problems, ProblemRange)
		return r
	}
	r.Valid = true
	r.Terms = make([]gen.SolarTerm, 24)
	for k, d := range solarTermDays[year-1901] {
		r.Terms[k] = gen.SolarTerm{
			Name:      solarTermNames[k],
			Longitude: (285 + 15*k) % 360,
			Date:      toTime(daysFromCivil(year, k/2+1, int(d))),
		}
	}
	return r
}
