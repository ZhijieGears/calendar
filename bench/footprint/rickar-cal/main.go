package main

import (
	"time"

	"github.com/rickar/cal/v2"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	c := cal.NewBusinessCalendar()
	c.WorkdayFunc = func(t time.Time) bool { return t.Weekday() != time.Saturday && t.Weekday() != time.Sunday }
	measure.Run(func(v string) { c.WorkdaysFrom(measure.Date(v), 3) })
}
