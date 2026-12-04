// Calls what footprint/own calls, so the profile shows where its resident heap goes.
// Go 1.27: package initialisation runs before main, so full sampling is turned on from outside:
// GODEBUG=memprofilerate=1.
package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"

	"github.com/ZhijieGears/calendar/gen"
	"github.com/ZhijieGears/calendar/ops"
)

func main() {
	v := "2026-01-01"
	rules := ops.NewPeriodRules(&gen.PeriodRequest{Unit: gen.PeriodRequestUnitFiscalQuarter})
	add := gen.AddRequest{Unit: gen.AddRequestUnitBusinessDay, Amount: 3}
	working := ops.NewWorkingDays(gen.OptWorkingDays{})
	relative := ops.NewRelativeContext(&gen.RelativeTimeRequest{Language: gen.RelativeTimeRequestLanguageZh, Reference: "2026-12-02T10:15:00", TimeZone: "Asia/Shanghai"})
	for _, c := range []gen.Calendar{
		gen.CalendarChinese, gen.CalendarHebrew, gen.CalendarIslamicUmalqura,
		gen.CalendarIslamicCivil, gen.CalendarPersian,
	} {
		ops.ToCalendarDate(c, v)
	}
	ops.SolarTerms(2026)
	ops.PeriodOf(rules, v)
	ops.AddToDate(&add, working, v)
	ops.GenerateICalendar(ops.ParseICalendar("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nDTSTART;VALUE=DATE:20260101\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n").Jcal)
	ops.GenerateVCard(ops.ParseVCard("BEGIN:VCARD\r\nVERSION:4.0\r\nBDAY:20260101\r\nEND:VCARD\r\n").Jcard)
	ops.ResolveRelativeTime(relative, "下周三下午3点")
	ops.ExpandRecurrence(gen.Recurrence{Recurrence: "DTSTART;TZID=Europe/Madrid:20260101T100000\nRRULE:FREQ=WEEKLY;COUNT=10"})
	runtime.GC()
	runtime.GC()
	f, err := os.Create(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	err = pprof.Lookup("heap").WriteTo(f, 0)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
