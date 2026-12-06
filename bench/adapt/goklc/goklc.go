package goklc

import (
	klc "github.com/chunghha/go-klc"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

var Prepare = in.PrepareDate

func Run(v any) any {
	t := in.DateOf(v)
	if !klc.SetSolarDate(t.Year(), int(t.Month()), t.Day()) {
		return ""
	}
	return in.CalendarDate(klc.GetLunarYear(), in.MonthCode(klc.GetLunarMonth(), klc.IsIntercalation()), klc.GetLunarDay())
}
