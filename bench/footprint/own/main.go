package main

import (
	"strings"

	"github.com/ZhijieGears/calendar/gen"
	"github.com/ZhijieGears/calendar/ops"

	"github.com/ZhijieGears/calendar/bench/packs"

	"github.com/ZhijieGears/calendar/bench/footprint/measure"
)

func main() {
	zones := packs.Zones("..")
	texts := packs.Texts("..")
	var textContexts []ops.TextContext
	for _, c := range [][2]string{{"hebrew", "he"}, {"chinese", "zh"}, {"japanese", "ja"}, {"persian", "fa"}, {"islamic-umalqura", "ar-SA"}} {
		x, err := texts.Context(gen.Calendar(c[0]), c[1])
		if err != nil {
			panic(err)
		}
		textContexts = append(textContexts, x)
	}
	conversion := ops.NewZoneConversion(zones, &gen.ConvertTimeZoneRequest{From: gen.NewOptString("Europe/Madrid"), To: "Asia/Shanghai"})
	rules := ops.NewPeriodRules(&gen.PeriodRequest{Unit: gen.PeriodRequestUnitFiscalQuarter})
	add := gen.AddRequest{Unit: gen.AddRequestUnitBusinessDay, Amount: 3}
	working := ops.NewWorkingDays(gen.OptWorkingDays{}, nil)
	phrases := map[gen.RelativeTimeRequestLanguage][]string{
		gen.RelativeTimeRequestLanguageZh: {"下周三下午3点", "3天后", "月底前", "明年年底", "下午3:30", "这个月"},
		gen.RelativeTimeRequestLanguageEs: {"el próximo miércoles a las 10", "dentro de 3 días", "hace 2 horas", "3 días después", "en media hora", "a finales de mes", "este mes", "el lunes pasado", "este lunes", "el lunes de esta semana"},
		gen.RelativeTimeRequestLanguageEn: {"next wednesday at 3pm", "in 3 days", "2 hours ago", "3 days later", "in half an hour", "the end of the month", "next month"},
	}
	contexts := map[gen.RelativeTimeRequestLanguage]ops.RelativeContext{}
	for lang := range phrases {
		contexts[lang] = ops.NewRelativeContext(&gen.RelativeTimeRequest{Language: lang, Reference: "2026-12-02T10:15:00", TimeZone: "Asia/Shanghai"}, zones)
	}
	measure.Run(func(v string) {
		for _, c := range []gen.Calendar{
			gen.CalendarChinese, gen.CalendarDangi, gen.CalendarHebrew, gen.CalendarIslamicUmalqura,
			gen.CalendarIslamicCivil, gen.CalendarPersian,
		} {
			ops.ToCalendarDate(c, v)
		}
		ops.SolarTerms(measure.Date(v).Year())
		ops.PeriodOf(rules, v)
		ops.AddToDate(&add, working, v)
		ops.GenerateICalendar(ops.ParseICalendar("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nDTSTART;VALUE=DATE:" + strings.ReplaceAll(v, "-", "") + "\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n").Jcal)
		ops.GenerateVCard(ops.ParseVCard("BEGIN:VCARD\r\nVERSION:4.0\r\nBDAY:" + strings.ReplaceAll(v, "-", "") + "\r\nEND:VCARD\r\n").Jcard)
		for lang, list := range phrases {
			for _, p := range list {
				ops.ResolveRelativeTime(contexts[lang], p)
			}
		}
		ops.ExpandRecurrence(zones, gen.Recurrence{Recurrence: "DTSTART;TZID=Europe/Madrid:" + strings.ReplaceAll(v, "-", "") + "T100000\nRRULE:FREQ=WEEKLY;COUNT=10"})
		ops.ConvertTimeZone(conversion, v+"T02:30:00")
		for _, x := range textContexts {
			ops.ParseCalendarDate(x, ops.FormatCalendarDate(x, gen.FormatCalendarDateRequestStyleLong, v).Text.Value)
		}
	})
}
