package own

import (
	"strings"
	"time"

	"github.com/ZhijieGears/calendar/gen"
	"github.com/ZhijieGears/calendar/ops"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

type calendarIn struct {
	cal   gen.Calendar
	value string
}

func PrepareCalendar(k map[string]any) any {
	return calendarIn{gen.Calendar(in.Param(k, "calendar")), in.Value(k)}
}

func Calendar(v any) any {
	c, _ := v.(calendarIn)
	r := ops.ToCalendarDate(c.cal, c.value)
	return in.CalendarDate(r.Year.Value, r.MonthCode.Value, r.Day.Value)
}

func Era(v any) any {
	c, _ := v.(calendarIn)
	r := ops.ToCalendarDate(c.cal, c.value)
	return in.EraDate(r.Era.Value, r.EraYear.Value, r.MonthCode.Value, r.Day.Value)
}

func PrepareYear(k map[string]any) any { return in.Int(k["value"]) }

func SolarTerms(v any) any {
	y, _ := v.(int)
	r := ops.SolarTerms(y)
	out := make([]string, len(r.Terms))
	for i, t := range r.Terms {
		out[i] = t.Date.Format(time.DateOnly)
	}
	return strings.Join(out, " ")
}

type periodIn struct {
	rules ops.PeriodRules
	value string
}

func PreparePeriod(k map[string]any) any {
	req := in.Request[gen.PeriodRequest](k)
	return periodIn{ops.NewPeriodRules(&req), in.Value(k)}
}

func Period(v any) any {
	p, _ := v.(periodIn)
	r := ops.PeriodOf(p.rules, p.value)
	return r.Start.Value.Format(time.DateOnly) + " " + r.End.Value.Format(time.DateOnly) + " " + r.Label.Value
}

type addIn struct {
	req   gen.AddRequest
	days  ops.WorkingDays
	value string
}

func PrepareAdd(k map[string]any) any {
	req := in.Request[gen.AddRequest](k)
	return addIn{req, ops.NewWorkingDays(req.WorkingDays, nil), in.Value(k)}
}

func Add(v any) any {
	a, _ := v.(addIn)
	return AddWith(a.req, a.days, a.value)
}

func AddWith(req gen.AddRequest, days ops.WorkingDays, value string) string {
	r := ops.AddToDate(&req, days, value)
	date := ""
	if r.Date.Set {
		date = r.Date.Value.Format(time.DateOnly)
	}
	problems := make([]string, len(r.Problems))
	for i, p := range r.Problems {
		problems[i] = string(p)
	}
	return strings.TrimSpace(date + " " + strings.Join(problems, " "))
}

func PrepareShifts(k map[string]any) any { return in.Decode[gen.ShiftPattern](k["value"]) }

func Shifts(v any) any {
	p, _ := v.(gen.ShiftPattern)
	return strings.Join(ops.ExpandShifts(p).Shifts, ",")
}

func PrepareText(k map[string]any) any { return in.Value(k) }

func ICalendar(v any) any {
	text, _ := v.(string)
	r := ops.ParseICalendar(text)
	if !r.Valid {
		return "error"
	}
	g := ops.GenerateICalendar(r.Jcal)
	if !g.Valid {
		return "error"
	}
	return in.NormalText(g.Text.Value)
}

func VCard(v any) any {
	text, _ := v.(string)
	r := ops.ParseVCard(text)
	if !r.Valid {
		return "error"
	}
	g := ops.GenerateVCard(r.Jcard)
	if !g.Valid {
		return "error"
	}
	return in.NormalText(g.Text.Value)
}
