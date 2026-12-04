package main

import (
	"strings"

	"github.com/ZhijieGears/calendar/gen"
	"github.com/ZhijieGears/calendar/ops"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	rules := ops.NewPeriodRules(&gen.PeriodRequest{Unit: gen.PeriodRequestUnitFiscalQuarter})
	add := gen.AddRequest{Unit: gen.AddRequestUnitBusinessDay, Amount: 3}
	working := ops.NewWorkingDays(gen.OptWorkingDays{})
	relative := ops.NewRelativeContext(&gen.RelativeTimeRequest{Language: gen.RelativeTimeRequestLanguageZh, Reference: "2026-12-02T10:15:00", TimeZone: "Asia/Shanghai"})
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
		ops.GenerateICalendar(ops.ParseICalendar("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nDTSTART;VALUE=DATE:" + strings.ReplaceAll(v, "-", "") + "\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n").Jcal)
		ops.GenerateVCard(ops.ParseVCard("BEGIN:VCARD\r\nVERSION:4.0\r\nBDAY:" + strings.ReplaceAll(v, "-", "") + "\r\nEND:VCARD\r\n").Jcard)
		ops.ResolveRelativeTime(relative, "下周三下午3点")
		ops.ExpandRecurrence(gen.Recurrence{Recurrence: "DTSTART;TZID=Europe/Madrid:" + strings.ReplaceAll(v, "-", "") + "T100000\nRRULE:FREQ=WEEKLY;COUNT=10"})
	})
}
