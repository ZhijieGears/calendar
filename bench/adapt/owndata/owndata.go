// Package owndata adapts the Gear's own code that reads a data package to the bench, with the packages built by
// bench/packs.
package owndata

import (
	"time"

	"github.com/ZhijieGears/calendar/gen"
	"github.com/ZhijieGears/calendar/ops"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
	"github.com/ZhijieGears/calendar/bench/adapt/own"
	"github.com/ZhijieGears/calendar/bench/packs"
)

type addIn struct {
	req   gen.AddRequest
	days  ops.WorkingDays
	value string
}

// PrepareAdd builds the working days of a request naming a country from the holidays or trading package, as the
// Gear does.
func PrepareAdd(k map[string]any) any {
	req := in.Request[gen.AddRequest](k)
	w := req.WorkingDays.Value
	var d *ops.DaysOff
	var err error
	if w.Market.Set {
		d, err = packs.Markets().Market(w.Country.Value, w.Market.Value)
	} else {
		var h *ops.CountryHolidays
		if h, err = packs.Holidays().Country(w.Country.Value); h != nil {
			d = h.DaysOff(w.Subdivision.Value)
		}
	}
	if err != nil {
		panic(err)
	}
	return addIn{req, ops.NewWorkingDays(req.WorkingDays, d), in.Value(k)}
}

func Add(v any) any {
	a := v.(addIn)
	return own.AddWith(a.req, a.days, a.value)
}

func PrepareRecurrence(k map[string]any) any {
	packs.Zones()
	return in.Decode[gen.Recurrence](k["value"])
}

func Recurrence(v any) any {
	r := ops.ExpandRecurrence(packs.Zones(), v.(gen.Recurrence))
	return in.Occurrences(r.Occurrences, r.More.Value)
}

type relativeIn struct {
	c     ops.RelativeContext
	value string
}

func PrepareRelative(k map[string]any) any {
	req := in.Request[gen.RelativeTimeRequest](k)
	return relativeIn{ops.NewRelativeContext(&req, packs.Zones()), in.Value(k)}
}

func Relative(v any) any {
	r := v.(relativeIn)
	return ops.ResolveRelativeTime(r.c, r.value).Start.Value
}

type zoneIn struct {
	c     ops.ZoneConversion
	value string
}

func PrepareZone(k map[string]any) any {
	req := in.Request[gen.ConvertTimeZoneRequest](k)
	return zoneIn{ops.NewZoneConversion(packs.Zones(), &req), in.Value(k)}
}

func Zone(v any) any {
	z := v.(zoneIn)
	r := ops.ConvertTimeZone(z.c, z.value)
	return r.Instant.Value + " " + r.Local.Value
}

type textIn struct {
	x     ops.TextContext
	style gen.FormatCalendarDateRequestStyle
	value string
}

func PrepareDateText(k map[string]any) any {
	x, err := packs.Texts().Context(gen.Calendar(in.Param(k, "calendar")), in.Param(k, "locale"))
	if err != nil {
		panic(err)
	}
	return textIn{x, gen.FormatCalendarDateRequestStyle(in.Param(k, "style")), in.Value(k)}
}

func Format(v any) any {
	t := v.(textIn)
	return ops.FormatCalendarDate(t.x, t.style, t.value).Text.Value
}

func Parse(v any) any {
	t := v.(textIn)
	return ops.ParseCalendarDate(t.x, t.value).Date.Value.Format(time.DateOnly)
}
