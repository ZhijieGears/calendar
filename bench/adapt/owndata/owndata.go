package owndata

import (
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"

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
	a, _ := v.(addIn)
	return own.AddWith(a.req, a.days, a.value)
}

func PrepareRecurrence(k map[string]any) any {
	packs.Zones()
	return in.Decode[gen.Recurrence](k["value"])
}

func Recurrence(v any) any {
	rec, _ := v.(gen.Recurrence)
	r := ops.ExpandRecurrence(packs.Zones(), rec)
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
	r, _ := v.(relativeIn)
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
	z, _ := v.(zoneIn)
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
	t, _ := v.(textIn)
	return ops.FormatCalendarDate(t.x, t.style, t.value).Text.Value
}

func Parse(v any) any {
	t, _ := v.(textIn)
	return ops.ParseCalendarDate(t.x, t.value).Date.Value.Format(time.DateOnly)
}

type dateTextIn struct {
	x     ops.DateTextFormats
	start int
	value string
}

func prepareDateText(k map[string]any, formats []string, reading bool) any {
	locale, ok := in.Params(k)["locale"].(string)
	texts := packs.Texts
	if !ok {
		// iso8601 alone reads no package (contract/openapi.yaml parseDateText locale), so the footprint of the ISO 8601
		// part does not count the calendar-text package built from its sources.
		texts = noTexts
	}
	x, err := texts().DateTextFormats(locale, ok, formats, reading)
	if err != nil {
		panic(err)
	}
	return dateTextIn{x, in.Int(in.Params(k)["two_digit_year_start"]), in.Value(k)}
}

func PrepareFormatText(k map[string]any) any {
	return prepareDateText(k, []string{in.Param(k, "format")}, false)
}

func FormatText(v any) any {
	t, _ := v.(dateTextIn)
	return ops.FormatDateText(t.x, t.value).Text.Value
}

func PrepareParseText(k map[string]any) any {
	formats, _ := in.Params(k)["formats"].([]any)
	fs := make([]string, len(formats))
	for i, f := range formats {
		fs[i] = in.Str(f)
	}
	return prepareDateText(k, fs, true)
}

func ParseText(v any) any {
	t, _ := v.(dateTextIn)
	r := ops.ParseDateText(t.x, t.start, t.value)
	date := ""
	if r.Date.Set {
		date = r.Date.Value.Format(time.DateOnly)
	}
	return date + "|" + r.Time.Value + "|" + r.Offset.Value
}

func noTexts() *ops.CalendarTexts {
	return ops.NewCalendarTexts(func(string) (*datapack.Pack, error) { return nil, datapack.ErrMissing })
}
