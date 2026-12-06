package rickar

import (
	"time"

	"github.com/rickar/cal/v2"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

var weekdays = map[string]time.Weekday{
	"sunday": time.Sunday, "monday": time.Monday, "tuesday": time.Tuesday, "wednesday": time.Wednesday,
	"thursday": time.Thursday, "friday": time.Friday, "saturday": time.Saturday,
}

type addIn struct {
	c *cal.BusinessCalendar
	t time.Time
	n int
}

func dateSet(v any) map[string]bool {
	out := map[string]bool{}
	list, _ := v.([]any)
	for _, d := range list {
		out[in.Str(d)] = true
	}
	return out
}

func Prepare(k map[string]any) any {
	wd, _ := in.Params(k)["working_days"].(map[string]any)
	weekend := map[time.Weekday]bool{time.Saturday: true, time.Sunday: true}
	if list, ok := wd["weekend"].([]any); ok {
		weekend = map[time.Weekday]bool{}
		for _, d := range list {
			weekend[weekdays[in.Str(d)]] = true
		}
	}
	holidays, working := dateSet(wd["holidays"]), dateSet(wd["working_days"])
	c := cal.NewBusinessCalendar()
	c.WorkdayFunc = func(t time.Time) bool {
		d := t.Format(time.DateOnly)
		return !holidays[d] && (!weekend[t.Weekday()] || working[d])
	}
	return addIn{c, in.Date(in.Value(k)), in.Int(in.Params(k)["amount"])}
}

// Run rolls forward itself for an offset of 0: rickar/cal v2.1.35 WorkdaysFrom returns the date unchanged then.
func Run(v any) any {
	a, _ := v.(addIn)
	t := a.t
	if a.n == 0 {
		for !a.c.IsWorkday(t) {
			t = t.AddDate(0, 0, 1)
		}
		return t.Format(time.DateOnly)
	}
	return a.c.WorkdaysFrom(t, a.n).Format(time.DateOnly)
}
