package gohijri

import (
	"github.com/hablullah/go-hijri"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

var Prepare = in.PrepareDate

func UmmAlQura(v any) any {
	d, err := hijri.CreateUmmAlQuraDate(in.DateOf(v))
	if err != nil {
		return ""
	}
	return in.CalendarDate(int(d.Year), in.MonthCode(int(d.Month), false), int(d.Day))
}

func Civil(v any) any {
	d, err := hijri.CreateHijriDate(in.DateOf(v), hijri.Default)
	if err != nil {
		return ""
	}
	return in.CalendarDate(int(d.Year), in.MonthCode(int(d.Month), false), int(d.Day))
}
