package ptime

import (
	ptime "github.com/yaa110/go-persian-calendar"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

var Prepare = in.PrepareDate

func Run(v any) any {
	p := ptime.New(in.DateOf(v))
	return in.CalendarDate(p.Year(), in.MonthCode(int(p.Month()), false), p.Day())
}
