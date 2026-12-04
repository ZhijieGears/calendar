package main

import (
	"github.com/ZhijieGears/calendar/gen"
	"github.com/ZhijieGears/calendar/ops"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) {
		for _, c := range []gen.Calendar{
			gen.CalendarChinese, gen.CalendarHebrew, gen.CalendarIslamicUmalqura,
			gen.CalendarIslamicCivil, gen.CalendarPersian,
		} {
			ops.ToCalendarDate(c, v)
		}
		ops.SolarTerms(measure.Date(v).Year())
	})
}
