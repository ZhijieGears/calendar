// Package timefmt adapts github.com/itchyny/timefmt-go v0.1.9: strftime and strptime with English names.
package timefmt

import (
	"github.com/itchyny/timefmt-go"

	"github.com/ZhijieGears/calendar/bench/adapt/in"
)

func PrepareFormat(k map[string]any) any { return in.PrepareFormat(k, in.English, in.Strftime) }

func Format(v any) any {
	f, _ := v.(in.FormatIn)
	if !f.OK {
		return in.Unsupported
	}
	return timefmt.Format(f.T, f.Layout)
}

func PrepareParse(k map[string]any) any { return in.PrepareParse(k, in.English, in.Strftime) }

func Parse(v any) any {
	p, _ := v.(in.ParseIn)
	if !p.OK {
		return in.Unsupported
	}
	t, err := timefmt.Parse(p.Value, p.Layout)
	if err != nil {
		return "error"
	}
	return in.Reading(t, p.Date, p.Clock, p.Offset, p.Frac)
}
