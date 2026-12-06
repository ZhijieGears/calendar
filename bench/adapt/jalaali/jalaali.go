package jalaali

import (
	jalaali "github.com/jalaali/go-jalaali"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

var Prepare = in.PrepareDate

func Run(v any) any {
	t := in.DateOf(v)
	y, m, d, err := jalaali.ToJalaali(t.Year(), t.Month(), t.Day())
	if err != nil {
		return ""
	}
	return in.CalendarDate(y, in.MonthCode(int(m), false), d)
}
