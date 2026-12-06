// Package own adapts the Gear's own code (ops) that reads no data package to the bench: each Prepare builds what a
// request builds once (rules, working days) and Run is the per-value call. bench/adapt/owndata adapts the rest.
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
	c := v.(calendarIn)
	r := ops.ToCalendarDate(c.cal, c.value)
	return in.CalendarDate(r.Year.Value, r.MonthCode.Value, r.Day.Value)
}

func Era(v any) any {
	c := v.(calendarIn)
	r := ops.ToCalendarDate(c.cal, c.value)
	return in.EraDate(r.Era.Value, r.EraYear.Value, r.MonthCode.Value, r.Day.Value)
}

func PrepareYear(k map[string]any) any { return in.Int(k["value"]) }

func SolarTerms(v any) any {
	r := ops.SolarTerms(v.(int))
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
	p := v.(periodIn)
	r := ops.PeriodOf(p.rules, p.value)
	return r.Start.Value.Format(time.DateOnly) + " " + r.End.Value.Format(time.DateOnly) + " " + r.Label.Value
}

type addIn struct {
	req   gen.AddRequest
	days  ops.WorkingDays
	value string
}

// PrepareAdd builds the working days the request gives (bench/adapt/owndata reads a country's from the packages).
func PrepareAdd(k map[string]any) any {
	req := in.Request[gen.AddRequest](k)
	return addIn{req, ops.NewWorkingDays(req.WorkingDays, nil), in.Value(k)}
}

func Add(v any) any { return AddWith(v.(addIn).req, v.(addIn).days, v.(addIn).value) }

// AddWith is the answer of add-to-date: the date, then the problems.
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

func Shifts(v any) any { return strings.Join(ops.ExpandShifts(v.(gen.ShiftPattern)).Shifts, ",") }

func PrepareText(k map[string]any) any { return in.Value(k) }

func ICalendar(v any) any {
	r := ops.ParseICalendar(v.(string))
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
	r := ops.ParseVCard(v.(string))
	if !r.Valid {
		return "error"
	}
	g := ops.GenerateVCard(r.Jcard)
	if !g.Valid {
		return "error"
	}
	return in.NormalText(g.Text.Value)
}
