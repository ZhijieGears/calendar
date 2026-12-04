package main

import (
	"github.com/ZhijieGears/calendar/gen"
	"github.com/ZhijieGears/calendar/ops"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	rules := ops.NewPeriodRules(&gen.PeriodRequest{Unit: gen.PeriodRequestUnitFiscalQuarter})
	add := gen.AddRequest{Unit: gen.AddRequestUnitBusinessDay, Amount: 3}
	working := ops.NewWorkingDays(gen.OptWorkingDays{})
	measure.Run(func(v string) {
		for _, c := range []gen.Calendar{
			gen.CalendarChinese, gen.CalendarHebrew, gen.CalendarIslamicUmalqura,
			gen.CalendarIslamicCivil, gen.CalendarPersian,
		} {
			ops.ToCalendarDate(c, v)
		}
		ops.SolarTerms(measure.Date(v).Year())
		ops.PeriodOf(rules, v)
		ops.AddToDate(&add, working, v)
	})
}
