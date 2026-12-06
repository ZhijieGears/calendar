package now

import (
	"fmt"
	"time"

	"github.com/jinzhu/now"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

var weekdays = map[string]time.Weekday{
	"sunday": time.Sunday, "monday": time.Monday, "tuesday": time.Tuesday, "wednesday": time.Wednesday,
	"thursday": time.Thursday, "friday": time.Friday, "saturday": time.Saturday,
}

type periodIn struct {
	t      time.Time
	unit   string
	config *now.Config
}

func Prepare(k map[string]any) any {
	start := time.Monday
	if ws := in.Param(k, "week_start"); ws != "" {
		start = weekdays[ws]
	}
	return periodIn{in.Date(in.Value(k)), in.Param(k, "unit"), &now.Config{WeekStartDay: start}}
}

// Run gives the start, end and label of the period: jinzhu/now v1.1.5 has no labels, so they are written here.
func Run(v any) any {
	p, _ := v.(periodIn)
	n := &now.Now{Time: p.t, Config: p.config}
	var a, b time.Time
	label := ""
	switch p.unit {
	case "week":
		a, b = n.BeginningOfWeek(), n.EndOfWeek()
		if p.config.WeekStartDay == time.Monday {
			y, w := p.t.ISOWeek()
			label = fmt.Sprintf("%04d-W%02d", y, w)
		}
	case "month":
		a, b = n.BeginningOfMonth(), n.EndOfMonth()
		label = p.t.Format("2006-01")
	case "quarter":
		a, b = n.BeginningOfQuarter(), n.EndOfQuarter()
		label = fmt.Sprintf("%04d-Q%d", p.t.Year(), n.Quarter())
	case "half_year":
		a, b = n.BeginningOfHalf(), n.EndOfHalf()
		label = fmt.Sprintf("%04d-H%d", p.t.Year(), (int(p.t.Month())-1)/6+1)
	case "year":
		a, b = n.BeginningOfYear(), n.EndOfYear()
		label = p.t.Format("2006")
	}
	return a.Format(time.DateOnly) + " " + b.Format(time.DateOnly) + " " + label
}
